package calendar

import "time"

// expand_recurrences is expand_recurrences_in over the default window
// around the current time.
func expand_recurrences(events []raw_event) []raw_event {
	from, until := default_window(time.Now())
	return expand_recurrences_in(events, from, until)
}

// expand_recurrences_in is expand_window with the error dropped: a feed past
// the expansion limits yields nothing.
func expand_recurrences_in(events []raw_event, from, until time.Time) []raw_event {
	out, _ := expand_window(events, from, until)
	return out
}

// expand_master_alone is expand_master with a budget of its own.
func expand_master_alone(master raw_event, from, until time.Time) []raw_event {
	out, _ := expand_master(master, from, until, new_expansion_budget())
	return out
}
