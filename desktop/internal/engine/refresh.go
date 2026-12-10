package engine

// Refresh asks the engine to fetch every calendar now instead of waiting for
// the next scheduled check. It returns at once with a channel that is closed
// when a fetch that started after this call has finished (successfully or
// not; Status says which), or when the engine stops. An engine that is not
// running (settings invalid, not started) returns a closed channel, so a
// caller that waits is never left hanging. Callers that only want
// to trigger a fetch can ignore the channel.
func (e *Engine) Refresh() <-chan struct{} {
	done := make(chan struct{})
	e.refresh_mu.Lock()
	if !e.refresh_open {
		e.refresh_mu.Unlock()
		close(done)
		return done
	}
	e.refresh_waiters = append(e.refresh_waiters, done)
	e.refresh_mu.Unlock()
	e.poke()
	return done
}

// take_refresh_waiters removes and returns the callers waiting for a fetch.
// tick calls it before fetching, so a Refresh that arrives mid-fetch waits
// for the next one rather than being told about stale data.
func (e *Engine) take_refresh_waiters() []chan struct{} {
	e.refresh_mu.Lock()
	defer e.refresh_mu.Unlock()
	w := e.refresh_waiters
	e.refresh_waiters = nil
	return w
}

// has_refresh_waiters reports whether a Refresh is waiting for a fetch.
func (e *Engine) has_refresh_waiters() bool {
	e.refresh_mu.Lock()
	defer e.refresh_mu.Unlock()
	return len(e.refresh_waiters) > 0
}

func close_all(waiters []chan struct{}) {
	for _, w := range waiters {
		close(w)
	}
}
