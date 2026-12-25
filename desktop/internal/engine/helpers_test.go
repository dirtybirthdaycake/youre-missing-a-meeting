package engine

import (
	"context"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// fetch_one is fetch_feed for one calendar, keeping its parse in e.parsed.
// Loop goroutine only.
func (e *Engine) fetch_one(ctx context.Context, cal config.CalendarConfig, auth *calendar.FetchAuth, idx int) ([]calendar.Meeting, error) {
	prev, had := e.parsed[idx]
	meetings, entry, err := e.fetch_feed(ctx, cal, auth, idx, prev, had)
	if err != nil {
		return nil, err
	}
	if e.parsed == nil {
		e.parsed = map[int]parsed_feed{}
	}
	e.parsed[idx] = entry
	return meetings, nil
}

// dispatch announces one reminder; see dispatch_all.
func (e *Engine) dispatch(ctx context.Context, r calendar.Reminder) {
	e.dispatch_all(ctx, []calendar.Reminder{r})
}
