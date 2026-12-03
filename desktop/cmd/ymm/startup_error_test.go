package main

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestStartupFailureMessageNamesFileProblemAndLog(t *testing.T) {
	f := startup_failure{
		what:     "read the settings file",
		path:     "/home/me/.config/ymm/.env",
		err:      errors.New("permission denied"),
		log_path: "/home/me/.config/ymm/ymm.log",
	}
	msg := f.message()
	for _, want := range []string{
		"could not read the settings file",
		"File: /home/me/.config/ymm/.env",
		"Problem: permission denied",
		"Details are in the log: /home/me/.config/ymm/ymm.log",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
	if got, want := f.log_line(), "start-up failed: could not read the settings file /home/me/.config/ymm/.env: permission denied"; got != want {
		t.Errorf("log_line = %q, want %q", got, want)
	}
}

func TestStartupFailureMessageWithoutPathOrLog(t *testing.T) {
	f := startup_failure{what: "find the settings folder", err: errors.New("no home")}
	msg := f.message()
	if strings.Contains(msg, "File:") {
		t.Errorf("message names a file when there is none:\n%s", msg)
	}
	if !strings.Contains(msg, "No log could be written.") {
		t.Errorf("message should say there is no log:\n%s", msg)
	}
	if got, want := f.log_line(), "start-up failed: could not find the settings folder: no home"; got != want {
		t.Errorf("log_line = %q, want %q", got, want)
	}
}

func TestStartupErrorTimeout(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want time.Duration
	}{
		{"", 0},
		{"5s", 5 * time.Second},
		{"soon", 0},
		{"-1s", 0},
	} {
		t.Setenv(startup_error_timeout_env, tc.raw)
		if got := startup_error_timeout(); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestStartupFailureExplainsAnOverlongLine(t *testing.T) {
	f := startup_failure{what: "read the settings file", err: fmt.Errorf("read: %w", bufio.ErrTooLong)}
	if msg := f.message(); !strings.Contains(msg, "longer than 1 MB") {
		t.Errorf("message does not explain the long line:\n%s", msg)
	}
}
