package settings

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// refresh_counter counts how often Fyne refreshes it.
type refresh_counter struct {
	widget.BaseWidget
	n int
}

func new_refresh_counter() *refresh_counter {
	c := &refresh_counter{}
	c.ExtendBaseWidget(c)
	return c
}

func (c *refresh_counter) Refresh() {
	c.n++
	c.BaseWidget.Refresh()
}

func (c *refresh_counter) CreateRenderer() fyne.WidgetRenderer {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(10, 10))
	return widget.NewSimpleRenderer(r)
}

// A pane laid out again after a row's detail is shown must not refresh the
// other widgets in it: each refresh clears Fyne's text and icon caches
// (#202).
func TestRelayout_DoesNotRefreshTheWholePane(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	counter := new_refresh_counter()
	detail := widget.NewLabel("detail")
	detail.Hide()
	s.builders["probe"] = func() fyne.CanvasObject {
		return w.NewVStack(8, counter, detail)
	}
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width, 400))
	s.show_pane("probe")
	before := s.pane_scroll.Content.MinSize()
	n := counter.n

	detail.Show()
	s.relayout()

	if counter.n != n {
		t.Errorf("a relayout refreshed an unrelated widget %d times", counter.n-n)
	}
	after := s.pane_scroll.Content.MinSize()
	if after.Height <= before.Height {
		t.Fatalf("the detail did not add height: %v then %v", before, after)
	}
	if got := s.pane_scroll.Content.Size().Height; got < after.Height {
		t.Errorf("the content was not laid out again: height %v, needs %v", got, after.Height)
	}

	// A refresh from Fyne itself, a theme change for one, still reaches it.
	s.pane_host.Refresh()
	if counter.n == n {
		t.Error("a full refresh must still reach every widget")
	}
}

func TestAppriseEditor_RawTypingSameServiceKeepsForm(t *testing.T) {
	use_fake_catalog(t, fake_services())
	s, root := apprise_state(t, "")
	service_button(root, "Chatty Chat").OnTapped()
	root = s.pane_host
	for _, e := range of_type[*widget.Entry](root) {
		if e.Password {
			e.SetText("tok")
		}
	}
	raw := entry_placeholder(root, "tgram://bot_token/chat_id")
	if raw == nil {
		t.Fatal("no raw box")
	}
	form_objects := func() []fyne.CanvasObject {
		var out []fyne.CanvasObject
		for _, o := range of_type[*widget.Entry](root) {
			out = append(out, o)
		}
		return out
	}
	before := form_objects()

	raw.SetText("chat://other")

	if got := s.cfg.Webhooks[0].URL; got != "chat://other" {
		t.Errorf("URL = %q", got)
	}
	after := form_objects()
	if len(before) != len(after) {
		t.Fatalf("entries before %d, after %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatal("typing in the raw box rebuilt the form although the service is the same")
		}
	}
	// The form still follows the typed URL, and does not write it back.
	for _, e := range of_type[*widget.Entry](root) {
		if e.Password && e.Text != "other" {
			t.Errorf("secret field = %q, want other", e.Text)
		}
	}
	if got := s.cfg.Webhooks[0].URL; got != "chat://other" {
		t.Errorf("the form rewrote the URL to %q", got)
	}
}
