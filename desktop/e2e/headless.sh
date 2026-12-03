#!/usr/bin/env bash
# End-to-end test of the headless service: runs ymmd against a local calendar
# feed and a local webhook receiver, then checks reminder delivery (through a
# failing first attempt), the health endpoints, change alerts, recovery from
# a feed outage, no repeats after a restart, the single-instance lock and a
# clean exit on SIGTERM.
#
# Usage: headless.sh path/to/ymmd
set -euo pipefail

if [ $# -lt 1 ]; then
    echo "usage: $0 path/to/ymmd" >&2
    exit 2
fi
ymmd_bin="$(realpath "$1")"

work_dir="$(mktemp -d)"
log_dir="$work_dir/logs"
feed_dir="$work_dir/feed"
state_dir="$work_dir/state"
mkdir -p "$log_dir" "$feed_dir"

server_pid=""
ymmd_pid=""

cleanup() {
    for pid in "$ymmd_pid" "$server_pid"; do
        if [ -n "$pid" ]; then
            kill "$pid" 2>/dev/null || true
        fi
    done
    wait 2>/dev/null || true
    echo "logs: $log_dir"
}
trap cleanup EXIT

failures=0
check() {
    if [ "$1" = "ok" ]; then
        echo "ok    $2"
    else
        echo "FAIL  $2"
        failures=$((failures + 1))
    fi
}

dump_logs() {
    for f in ymmd.log ymmd_restart.log server.log; do
        echo "--- $f ---"
        cat "$log_dir/$f" 2>/dev/null || true
    done
}

# wait_until runs a command once a second until it succeeds or $1 seconds pass.
wait_until() {
    local limit="$1"
    shift
    for _ in $(seq "$limit"); do
        if "$@" >/dev/null 2>&1; then
            return 0
        fi
        sleep 1
    done
    return 1
}

hook_count() {
    grep -c "$1" "$work_dir/hooks.jsonl" 2>/dev/null || true
}

has_hooks() {
    [ "$(hook_count "$1")" -ge "$2" ]
}

# ---- calendar feed ----
# The 15-minute reminder is 9 minutes overdue at start, inside the 20-minute
# late window, so it fires on the first check, and it is still inside the
# window at the restart below: only the saved state keeps it from repeating.
write_feed() {
    cat > "$feed_dir/calendar.ics" <<ICS
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ymm e2e//EN
BEGIN:VEVENT
UID:e2e-headless@ymm
SUMMARY:E2E Headless Meeting
DTSTART:$1
DTEND:$2
LOCATION:https://meet.google.com/abc-defg-hij
END:VEVENT
END:VCALENDAR
ICS
}
soon_start="$(date -u -d '+6 minutes' +%Y%m%dT%H%M%SZ)"
soon_end="$(date -u -d '+36 minutes' +%Y%m%dT%H%M%SZ)"
write_feed "$soon_start" "$soon_end"

# ---- feed server and webhook receiver ----
# GET serves the feed unless feed_dir/outage exists (then 500). POST appends
# the body as one line to hooks.jsonl; the very first POST gets a 503 so the
# retry path is exercised.
python3 -I -c '
import http.server, json, os, socketserver, sys
feed_dir, hooks_path, log_path, port_path = sys.argv[1:5]
state = {"posts": 0}
class handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=feed_dir, **kwargs)
    def do_GET(self):
        if os.path.exists(os.path.join(feed_dir, "outage")):
            self.send_error(500)
            return
        super().do_GET()
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        state["posts"] += 1
        if state["posts"] == 1:
            self.send_error(503)
            return
        with open(hooks_path, "a") as f:
            f.write(json.dumps(json.loads(body)) + "\n")
        self.send_response(204)
        self.end_headers()
    def log_message(self, fmt, *args):
        with open(log_path, "a") as f:
            f.write((fmt % args) + "\n")
class server(socketserver.ThreadingMixIn, socketserver.TCPServer):
    daemon_threads = True
with server(("127.0.0.1", 0), handler) as httpd:
    with open(port_path, "w") as f:
        f.write(str(httpd.server_address[1]))
    httpd.serve_forever()
' "$feed_dir" "$work_dir/hooks.jsonl" "$log_dir/server.log" "$work_dir/port" &
server_pid=$!
if ! wait_until 10 test -s "$work_dir/port"; then
    echo "FAIL: feed server did not start"
    exit 1
fi
base_url="http://127.0.0.1:$(cat "$work_dir/port")"

# ---- settings, from the environment only ----
export OUTLOOK_ALERTS_CALENDAR_URL="$base_url/calendar.ics"
export OUTLOOK_ALERTS_CALENDAR_NAME="E2E"
export OUTLOOK_ALERTS_REMINDER_MINUTES="15"
export OUTLOOK_ALERTS_WEBHOOK_URL="$base_url/hook"
export OUTLOOK_ALERTS_WEBHOOK_FORMAT="json"
export OUTLOOK_ALERTS_CHECK_INTERVAL="10"
export OUTLOOK_ALERTS_LATE_WINDOW_MINUTES="20"
export YMM_STATE_DIR="$state_dir"

start_ymmd() {
    "$ymmd_bin" --listen 127.0.0.1:0 > "$log_dir/$1" 2>&1 &
    ymmd_pid=$!
    if ! wait_until 10 grep -q 'health check on' "$log_dir/$1"; then
        echo "FAIL: ymmd did not start"
        dump_logs
        exit 1
    fi
    health_url="$(grep -oE 'http://[0-9.:]+/healthz' "$log_dir/$1" | head -n1)"
    next_url="${health_url%/healthz}/next"
}

health_code() {
    curl -s -o /dev/null -w '%{http_code}' "$health_url"
}

# health_is is a command, so wait_until asks the server again on every try.
health_is() {
    [ "$(health_code)" = "$1" ]
}

echo "binary: $ymmd_bin ($("$ymmd_bin" --version))"

# ---- invalid settings are refused ----
invalid_status=0
OUTLOOK_ALERTS_WEBHOOK_URL="" "$ymmd_bin" > "$log_dir/invalid.log" 2>&1 || invalid_status=$?
if [ "$invalid_status" -ne 0 ] && grep -q 'webhook is required' "$log_dir/invalid.log"; then
    check ok "settings without a webhook are refused"
else
    check fail "settings without a webhook are refused (exit $invalid_status: $(cat "$log_dir/invalid.log"))"
fi

# ---- reminder delivery ----
start_ymmd ymmd.log
echo "running ymmd (meeting at $soon_start, health $health_url)"

if wait_until 30 has_hooks '"kind": "reminder"' 1; then
    check ok "reminder delivered to the webhook after a failed first attempt"
else
    check fail "reminder delivered to the webhook after a failed first attempt"
fi
if grep -q 'E2E Headless Meeting' "$work_dir/hooks.jsonl" 2>/dev/null; then
    check ok "reminder names the meeting"
else
    check fail "reminder names the meeting ($(cat "$work_dir/hooks.jsonl" 2>/dev/null))"
fi

if wait_until 10 health_is 200; then
    check ok "/healthz is 200 after a good fetch"
else
    check fail "/healthz is 200 after a good fetch (got $(health_code))"
fi

next_body="$(curl -s "$next_url")"
if echo "$next_body" | grep -q '"summary":"E2E Headless Meeting"' \
    && echo "$next_body" | grep -q '"join_url":"https://meet.google.com/abc-defg-hij"'; then
    check ok "/next lists the meeting with its join link"
else
    check fail "/next lists the meeting with its join link (got $next_body)"
fi

# ---- change alert ----
moved_start="$(date -u -d '+46 minutes' +%Y%m%dT%H%M%SZ)"
moved_end="$(date -u -d '+76 minutes' +%Y%m%dT%H%M%SZ)"
write_feed "$moved_start" "$moved_end"
if wait_until 30 has_hooks '"change": "moved"' 1; then
    check ok "moving the meeting sends a change alert"
else
    check fail "moving the meeting sends a change alert ($(cat "$work_dir/hooks.jsonl" 2>/dev/null))"
fi

# ---- feed outage and recovery ----
touch "$feed_dir/outage"
if wait_until 30 health_is 503; then
    check ok "/healthz is 503 while the feed fails"
else
    check fail "/healthz is 503 while the feed fails (got $(health_code))"
fi
rm "$feed_dir/outage"
if wait_until 30 health_is 200; then
    check ok "/healthz recovers once the feed is back"
else
    check fail "/healthz recovers once the feed is back (got $(health_code))"
fi
cancelled_before="$(hook_count '"change": "cancelled"')"
if [ "$cancelled_before" -eq 0 ]; then
    check ok "an outage is not reported as a cancellation"
else
    check fail "an outage is not reported as a cancellation"
fi

# ---- single instance ----
second_status=0
"$ymmd_bin" > "$log_dir/second.log" 2>&1 || second_status=$?
if [ "$second_status" -ne 0 ] && grep -q 'already' "$log_dir/second.log" && kill -0 "$ymmd_pid" 2>/dev/null; then
    check ok "a second instance on the same state is refused"
else
    check fail "a second instance on the same state is refused (exit $second_status)"
fi

# ---- clean shutdown ----
kill -TERM "$ymmd_pid"
term_status=0
wait_until 10 bash -c "! kill -0 $ymmd_pid" || true
wait "$ymmd_pid" || term_status=$?
ymmd_pid=""
if [ "$term_status" -eq 0 ] && grep -q 'shutting down' "$log_dir/ymmd.log"; then
    check ok "SIGTERM shuts down cleanly"
else
    check fail "SIGTERM shuts down cleanly (exit $term_status)"
fi

# ---- restart: nothing is sent twice ----
# Put the meeting back where it was; its 15-minute reminder is still due,
# but it was already sent and the state on disk must say so.
write_feed "$soon_start" "$soon_end"
reminders_before="$(hook_count '"kind": "reminder"')"
start_ymmd ymmd_restart.log
wait_until 15 grep -q "GET /calendar.ics" "$log_dir/server.log" || true
sleep 12
reminders_after="$(hook_count '"kind": "reminder"')"
if [ "$reminders_after" -eq "$reminders_before" ]; then
    check ok "a restart does not repeat a sent reminder"
else
    check fail "a restart does not repeat a sent reminder ($reminders_before before, $reminders_after after)"
fi

if grep -qE 'panic:|fatal error:|DATA RACE' "$log_dir"/*.log; then
    check fail "no panics or runtime errors"
else
    check ok "no panics or runtime errors"
fi

if [ "$failures" -gt 0 ]; then
    dump_logs
    echo "FAIL: $failures check(s) failed"
    exit 1
fi
echo "PASS"
