#!/usr/bin/env bash
# End-to-end smoke test: runs ymm under Xvfb + D-Bus against a local calendar
# feed with a meeting 6 minutes out, then checks it stays up, polls the feed,
# and sends the right desktop notifications in the right order.
#
# Usage: smoke.sh [path/to/ymm]
# With no argument, downloads the Linux build from the newest GitHub release
# (pre-releases included) using the gh CLI.
set -euo pipefail

run_seconds="${YMM_E2E_SECONDS:-90}"
repo="${YMM_E2E_REPO:-dirtybirthdaycake/youre-missing-a-meeting}"

work_dir="$(mktemp -d)"
log_dir="$work_dir/logs"
feed_dir="$work_dir/feed"
mkdir -p "$log_dir" "$feed_dir"

xvfb_pid=""
http_pid=""
ymm_pid=""

cleanup() {
    for pid in "$ymm_pid" "$http_pid" "$xvfb_pid"; do
        if [ -n "$pid" ]; then
            kill "$pid" 2>/dev/null || true
        fi
    done
    wait 2>/dev/null || true
    echo "logs: $log_dir"
}
trap cleanup EXIT

dump_logs() {
    for f in ymm_stderr.log ymm_stdout.log dbus_monitor.log; do
        echo "--- $f ---"
        cat "$log_dir/$f" 2>/dev/null || true
    done
}

wait_for_file() {
    for _ in $(seq 100); do
        if [ -s "$1" ]; then
            return 0
        fi
        sleep 0.1
    done
    return 1
}

# ---- binary ----
if [ $# -ge 1 ]; then
    ymm_bin="$(realpath "$1")"
else
    asset_api_url="$(gh api "repos/$repo/releases?per_page=1" \
        --jq '.[0].assets[] | select(.name | test("_linux_amd64\\.tar\\.gz$")) | .url')"
    if [ -z "$asset_api_url" ]; then
        echo "FAIL: newest release of $repo has no linux_amd64 tarball"
        exit 1
    fi
    mkdir "$work_dir/release"
    gh api "$asset_api_url" -H "Accept: application/octet-stream" > "$work_dir/release/ymm.tar.gz"
    tar -xzf "$work_dir/release/ymm.tar.gz" -C "$work_dir/release" ymm
    ymm_bin="$work_dir/release/ymm"
fi
echo "binary: $ymm_bin ($("$ymm_bin" --version))"

# ---- isolated environment ----
export HOME="$work_dir/home"
export XDG_CONFIG_HOME="$HOME/.config"
export XDG_CACHE_HOME="$HOME/.cache"
export XDG_RUNTIME_DIR="$work_dir/run"
mkdir -p "$XDG_CONFIG_HOME" "$XDG_CACHE_HOME"
mkdir -m 700 "$XDG_RUNTIME_DIR"
unset WAYLAND_DISPLAY

# ---- virtual display ----
Xvfb -displayfd 3 -screen 0 1024x768x24 -nolisten tcp \
    3> "$work_dir/display_num" 2> "$log_dir/xvfb.log" &
xvfb_pid=$!
if ! wait_for_file "$work_dir/display_num"; then
    echo "FAIL: Xvfb did not start"
    cat "$log_dir/xvfb.log"
    exit 1
fi
export DISPLAY=":$(head -n1 "$work_dir/display_num")"

# ---- calendar feed ----
# 15-min reminder is 9 min overdue at launch (inside the 10-min late window)
# and reports the real 6 minutes left; the 5-min reminder comes due ~60 s in;
# the 1-min one is outside the run.
soon_start="$(date -u -d '+6 minutes' +%Y%m%dT%H%M%SZ)"
soon_end="$(date -u -d '+36 minutes' +%Y%m%dT%H%M%SZ)"
past_start="$(date -u -d '-2 hours' +%Y%m%dT%H%M%SZ)"
past_end="$(date -u -d '-1 hours' +%Y%m%dT%H%M%SZ)"
tomorrow="$(date -u -d '+1 day' +%Y%m%d)"
day_after="$(date -u -d '+2 days' +%Y%m%d)"
weekly_start="$(date -u -d 'tomorrow 14:00' +%Y%m%dT%H%M%SZ)"
weekly_end="$(date -u -d 'tomorrow 15:00' +%Y%m%dT%H%M%SZ)"
cat > "$feed_dir/calendar.ics" <<ICS
BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//ymm e2e//EN
BEGIN:VEVENT
UID:e2e-soon@ymm
SUMMARY:E2E Imminent Meeting
DTSTART:$soon_start
DTEND:$soon_end
LOCATION:https://meet.google.com/abc-defg-hij
END:VEVENT
BEGIN:VEVENT
UID:e2e-past@ymm
SUMMARY:E2E Past Meeting
DTSTART:$past_start
DTEND:$past_end
END:VEVENT
BEGIN:VEVENT
UID:e2e-allday@ymm
SUMMARY:E2E All Day Event
DTSTART;VALUE=DATE:$tomorrow
DTEND;VALUE=DATE:$day_after
TRANSP:TRANSPARENT
END:VEVENT
BEGIN:VEVENT
UID:e2e-weekly@ymm
SUMMARY:E2E Weekly Sync
DTSTART:$weekly_start
DTEND:$weekly_end
RRULE:FREQ=WEEKLY;COUNT=4
END:VEVENT
END:VCALENDAR
ICS

python3 -I -c '
import http.server, socketserver, sys
feed_dir, log_path, port_path = sys.argv[1:4]
class handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, directory=feed_dir, **kwargs)
    def log_message(self, fmt, *args):
        with open(log_path, "a") as f:
            f.write((fmt % args) + "\n")
with socketserver.TCPServer(("127.0.0.1", 0), handler) as httpd:
    with open(port_path, "w") as f:
        f.write(str(httpd.server_address[1]))
    httpd.serve_forever()
' "$feed_dir" "$log_dir/http_access.log" "$work_dir/port" &
http_pid=$!
if ! wait_for_file "$work_dir/port"; then
    echo "FAIL: feed server did not start"
    exit 1
fi
feed_url="http://127.0.0.1:$(cat "$work_dir/port")/calendar.ics"

# ---- config ----
config_path="$work_dir/ymm.env"
cat > "$config_path" <<ENV
OUTLOOK_ALERTS_CALENDAR_URL=$feed_url
OUTLOOK_ALERTS_CALENDAR_NAME=E2E
OUTLOOK_ALERTS_REMINDER_MINUTES=15,5,1
OUTLOOK_ALERTS_SKIP_ALL_DAY=true
OUTLOOK_ALERTS_DESKTOP_NOTIFICATIONS=true
OUTLOOK_ALERTS_START_AT_LOGIN=false
OUTLOOK_ALERTS_DAILY_AGENDA=false
OUTLOOK_ALERTS_CHECK_INTERVAL=10
OUTLOOK_ALERTS_LATE_WINDOW_MINUTES=10
ENV

# ---- run ----
export ymm_bin config_path log_dir
dbus-run-session -- bash -c '
    dbus-monitor "interface=org.freedesktop.Notifications" > "$log_dir/dbus_monitor.log" 2>&1 &
    sleep 0.5
    exec "$ymm_bin" --env "$config_path"
' > "$log_dir/ymm_stdout.log" 2> "$log_dir/ymm_stderr.log" &
ymm_pid=$!
echo "running ymm for ${run_seconds}s (meeting at $soon_start, feed $feed_url)"

for elapsed in $(seq "$run_seconds"); do
    if ! kill -0 "$ymm_pid" 2>/dev/null; then
        echo "FAIL: ymm exited after ${elapsed}s"
        dump_logs
        exit 1
    fi
    sleep 1
done

# ---- checks ----
failures=0
check() {
    if [ "$1" = "ok" ]; then
        echo "ok    $2"
    else
        echo "FAIL  $2"
        failures=$((failures + 1))
    fi
}

if grep -qE 'panic:|fatal error:|SIGSEGV|runtime error' "$log_dir/ymm_stderr.log"; then
    check fail "no panics or runtime errors"
else
    check ok "no panics or runtime errors"
fi

if grep -q 'config invalid' "$log_dir/ymm_stderr.log"; then
    check fail "config accepted"
else
    check ok "config accepted"
fi

fetch_count="$(grep -c 'GET /calendar.ics' "$log_dir/http_access.log" || true)"
if [ "$fetch_count" -ge 2 ]; then
    check ok "feed polled repeatedly ($fetch_count fetches)"
else
    check fail "feed polled repeatedly ($fetch_count fetches)"
fi

titles="$(grep -oE 'string "Meeting (in [0-9]+ min|starting now)"' "$log_dir/dbus_monitor.log" \
    | sed -E 's/^string "(.*)"$/\1/' | paste -sd '|' - || true)"
expected_titles="Meeting in 6 min|Meeting in 5 min"
if [ "$titles" = "$expected_titles" ]; then
    check ok "notifications on time and in order ($titles)"
else
    check fail "notifications on time and in order (got '$titles', want '$expected_titles')"
fi

if grep -q 'E2E Past Meeting' "$log_dir/dbus_monitor.log"; then
    check fail "no notification for a past meeting"
else
    check ok "no notification for a past meeting"
fi

second_status=0
"$ymm_bin" --env "$config_path" > "$log_dir/second_launch.log" 2>&1 || second_status=$?
sleep 1
if [ "$second_status" -ne 0 ] && grep -q 'already running' "$log_dir/second_launch.log" \
    && kill -0 "$ymm_pid" 2>/dev/null; then
    check ok "second launch exits and leaves the running instance up"
else
    check fail "second launch exits and leaves the running instance up (exit $second_status: $(cat "$log_dir/second_launch.log"))"
fi

# An unreadable settings file must stop start-up with a window that says why,
# not a silent exit. Its own config dir keeps the running instance's lock out
# of the way; the timeout closes the window, since no one clicks Quit here.
bad_config_home="$work_dir/bad_config"
mkdir -p "$bad_config_home"
bad_env="$work_dir/unreadable.env"
cp "$config_path" "$bad_env"
if [ "$(id -u)" -ne 0 ]; then
    chmod 000 "$bad_env"
else
    # root reads any file, so make it unreadable another way: a line over 1 MB.
    head -c 2000000 /dev/zero | tr '\0' 'x' >> "$bad_env"
fi
bad_status=0
XDG_CONFIG_HOME="$bad_config_home" YMM_STARTUP_ERROR_TIMEOUT=3s \
    timeout 60 "$ymm_bin" --env "$bad_env" > "$log_dir/unreadable_settings.log" 2>&1 || bad_status=$?
bad_log="$bad_config_home/youre-missing-a-meeting/ymm.log"
if [ "$bad_status" -ne 0 ] && [ "$bad_status" -ne 124 ] \
    && grep -qF "start-up failed: could not read the settings file $bad_env" "$bad_log" \
    && grep -q 'showing start-up error window' "$bad_log"; then
    check ok "unreadable settings file shows an error window, logs why and exits non-zero"
else
    check fail "unreadable settings file shows an error window, logs why and exits non-zero (exit $bad_status: $(cat "$log_dir/unreadable_settings.log"))"
fi

if [ "$failures" -gt 0 ]; then
    dump_logs
    echo "FAIL: $failures check(s) failed"
    exit 1
fi
echo "PASS"
