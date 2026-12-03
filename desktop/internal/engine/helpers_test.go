package engine

import (
	"context"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// fetch_one downloads and parses one calendar the way fetchAll does.
func (e *Engine) fetch_one(ctx context.Context, cal config.CalendarConfig, _ *calendar.FetchAuth, idx int) ([]calendar.Meeting, error) {
	return e.parse_one(cal, idx, fetch_bodies(ctx, []config.CalendarConfig{cal})[0])
}
