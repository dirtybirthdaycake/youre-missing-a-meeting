package settings

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// new_themed_app is a test app using the real theme, so custom colour
// tokens resolve.
func new_themed_app() fyne.App {
	a := test.NewApp()
	a.Settings().SetTheme(theme.New())
	return a
}
