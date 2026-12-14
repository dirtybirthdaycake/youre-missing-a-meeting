// Command ymmd is the headless reminder service: the same engine as the
// desktop app with no tray, settings window or desktop notifications.
// Reminders go out through webhooks only. It builds with CGO_ENABLED=0 for
// servers, NAS boxes, Raspberry Pis and containers.
//
// Settings come from a .env file (--config) and/or OUTLOOK_ALERTS_*
// environment variables, which win.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	// The embedded zone database answers time.LoadLocation on hosts without
	// zoneinfo on disk, such as Windows or a scratch container (#197).
	_ "time/tzdata"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/headless"
)

// version is set at build time by GoReleaser via -ldflags.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Environ(), os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run parses args and runs the service until ctx is done. It returns the
// process exit code.
func run(ctx context.Context, args, environ []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ymmd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	env_path := fs.String("config", "", "path to a .env settings file (optional; OUTLOOK_ALERTS_* environment variables override it)")
	state_dir := fs.String("state-dir", "", "directory for reminder state (default $"+headless.StateDirEnv+", else the per-user settings directory)")
	listen := fs.String("listen", "", "serve /healthz and /next on this address, e.g. 127.0.0.1:8080 (off by default). The endpoints have no authentication and /next returns meeting titles and join links: do not expose them beyond a trusted network, or put them behind a reverse proxy with auth")
	show_version := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		// -h and --help are a request, not a mistake.
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	// "ymmd settings.env" would otherwise run with no settings file and
	// fail later with a confusing validation error.
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "ymmd: unexpected argument %q (use --config to name a settings file)\n", fs.Arg(0))
		return 2
	}
	if *show_version {
		fmt.Fprintln(stdout, "ymmd", version)
		return 0
	}

	dir, err := headless.StateDir(*state_dir, environ)
	if err != nil {
		fmt.Fprintln(stderr, "ymmd:", err)
		return 1
	}
	err = headless.Run(ctx, headless.Options{
		EnvPath:  *env_path,
		Environ:  environ,
		StateDir: dir,
		Listen:   *listen,
	})
	if err != nil {
		fmt.Fprintln(stderr, "ymmd:", err)
		return 1
	}
	return 0
}
