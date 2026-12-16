package popover

import (
	"os"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
)

// TestMain runs the popover tests with 24-hour times, the form their expected
// strings use. TestClock_FollowsTimeFormat covers 12-hour times.
func TestMain(m *testing.M) {
	clockfmt.Set24h(true)
	os.Exit(m.Run())
}
