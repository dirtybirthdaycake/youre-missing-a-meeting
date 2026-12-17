package engine

import (
	"errors"
	"testing"
)

func TestLastFetch(t *testing.T) {
	e := &Engine{}
	if !e.LastFetch().IsZero() {
		t.Fatal("want zero before any fetch")
	}
	e.set_status(StatusFetching, nil)
	if !e.LastFetch().IsZero() {
		t.Fatal("fetching must not count as a finished fetch")
	}
	e.set_status(StatusFetchFail, errors.New("x"))
	first := e.LastFetch()
	if first.IsZero() {
		t.Fatal("a failed fetch still finished")
	}
	e.set_status(StatusOK, nil)
	if e.LastFetch().Before(first) {
		t.Fatal("last fetch went backwards")
	}
}
