package settings

import (
	"image/color"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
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

// font_counting_theme counts the font lookups Fyne makes when it measures
// text it has no size cached for.
type font_counting_theme struct {
	fyne.Theme
	n *atomic.Int64
}

func (t font_counting_theme) Font(s fyne.TextStyle) fyne.Resource {
	t.n.Add(1)
	return t.Theme.Font(s)
}

// cache_probe tells whether Fyne's text measurement cache was cleared, as
// a change of the app's theme does (#202). Since Fyne 2.8.4 a theme override
// caches its faces in a scope of its own and leaves the app's cache alone,
// so ThemeWalks, not the probe, counts the overrides applied.
type cache_probe struct {
	fonts *atomic.Int64
}

const probe_text = "cache probe 9f2c"

// new_cache_probe puts a counting theme on the app. Call it before the pane
// is built, so the overrides in it wrap the counting theme.
func new_cache_probe(s *state) *cache_probe {
	p := &cache_probe{fonts: &atomic.Int64{}}
	s.app.Settings().SetTheme(font_counting_theme{Theme: theme.New(), n: p.fonts})
	return p
}

// check fails t unless the probe sees the app's theme change clear the cache,
// so that a probe that reports nothing has looked.
func (p *cache_probe) check(t *testing.T, s *state) {
	t.Helper()
	p.arm()
	s.app.Settings().SetTheme(s.app.Settings().Theme())
	if !p.cleared() {
		t.Fatal("the cache probe did not see a theme change clear Fyne's text cache")
	}
}

// arm measures the probe text so that it is cached.
func (p *cache_probe) arm() {
	fyne.MeasureText(probe_text, 13, fyne.TextStyle{})
}

// cleared reports whether the cache was emptied since arm.
func (p *cache_probe) cleared() bool {
	before := p.fonts.Load()
	fyne.MeasureText(probe_text, 13, fyne.TextStyle{})
	return p.fonts.Load() != before
}

// tap_header expands or collapses row as a click on its header does.
func tap_header(t *testing.T, row *w.ExpandableRow) {
	t.Helper()
	header, ok := test.WidgetRenderer(row).Objects()[0].(fyne.Tappable)
	if !ok {
		t.Fatal("the row's header is not tappable")
	}
	header.Tapped(nil)
}

// Expanding a row makes its editor once and refreshes nothing else. Opening
// it again applies no theme and leaves Fyne's caches alone (#202).
func TestRowExpand_RefreshesOnlyThatRow(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	probe := new_cache_probe(s)
	probe.check(t, s)
	walks := w.ThemeWalks()
	root := shown(t, s, pane_calendars)
	if got := w.ThemeWalks() - walks; got > 2 {
		t.Errorf("building a pane of collapsed rows applied %d theme overrides; their editors must wait for an expand", got)
	}
	rows := of_type[*w.ExpandableRow](root)
	if len(rows) != 2 || rows[0].Body != nil || rows[1].Body != nil {
		t.Fatal("collapsed rows must not have made their editors")
	}

	walks = w.ThemeWalks()
	tap_header(t, rows[0])
	first := w.ThemeWalks() - walks
	if rows[0].Body == nil || !rows[0].Body.Visible() || !s.open_cals[0] {
		t.Fatal("the row did not open")
	}
	if rows[1].Body != nil {
		t.Error("expanding one row made another row's editor")
	}
	// The feed URL, name, bearer, user, password, email and "+ min" inputs.
	if first == 0 || first > 10 {
		t.Errorf("the first expand applied %d theme overrides", first)
	}

	// Collapse and expand again: nothing is made or themed anew.
	body := rows[0].Body
	tap_header(t, rows[0])
	if rows[0].Body.Visible() || s.open_cals[0] {
		t.Fatal("the row did not close")
	}
	probe.arm()
	walks = w.ThemeWalks()
	tap_header(t, rows[0])
	if rows[0].Body != body {
		t.Error("expanding again made the editor anew")
	}
	if got := w.ThemeWalks() - walks; got != 0 {
		t.Errorf("expanding again applied %d theme overrides", got)
	}
	if probe.cleared() {
		t.Error("expanding a row cleared Fyne's text cache")
	}
}

// Expanding a row does not refresh the widgets in its editor: showing them
// is enough, and a refresh would measure all their text again.
func TestRowExpand_DoesNotRefreshTheEditor(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	counter := new_refresh_counter()
	s.builders["probe"] = func() fyne.CanvasObject {
		return w.NewListGroup(w.NewExpandableRow("Row", "", nil, w.NewVStack(0, counter)))
	}
	root := shown(t, s, "probe")
	row := of_type[*w.ExpandableRow](root)[0]
	tap_header(t, row)
	tap_header(t, row)
	n := counter.n
	tap_header(t, row)
	if counter.n != n {
		t.Errorf("expanding the row refreshed its editor %d times", counter.n-n)
	}
	if !row.Body.Visible() {
		t.Error("the editor is not shown")
	}
}

// Typing in a field applies no theme and leaves Fyne's caches alone.
func TestKeystroke_DoesNotClearCaches(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	probe := new_cache_probe(s)
	s.open_cals[0] = true
	root := shown(t, s, pane_calendars)
	url := entry_placeholder(root, "https://… or webcal://…")
	if url == nil {
		t.Fatal("no feed URL box")
	}
	probe.arm()
	walks := w.ThemeWalks()
	for _, r := range "/x" {
		test.Type(url, string(r))
	}
	if got := w.ThemeWalks() - walks; got != 0 {
		t.Errorf("typing applied %d theme overrides", got)
	}
	if probe.cleared() {
		t.Error("typing cleared Fyne's text cache")
	}
}

// Typing in the Apprise raw URL box keeps the form while the service stays
// the same, and so applies no theme and leaves Fyne's caches alone.
func TestAppriseRawKeystroke_DoesNotClearCaches(t *testing.T) {
	use_fake_catalog(t, fake_services())
	sync_seams(t)
	cfg := sample_settings()
	cfg.Webhooks = []config.WebhookConfig{{URL: "chat://tok", Format: config.FormatApprise}}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	probe := new_cache_probe(s)
	s.open_hooks[0] = true
	root := shown(t, s, pane_webhooks)
	raw := entry_placeholder(root, "tgram://bot_token/chat_id")
	if raw == nil {
		t.Fatal("no raw box")
	}
	probe.arm()
	walks := w.ThemeWalks()
	raw.CursorColumn = len([]rune(raw.Text))
	for _, r := range "xyz" {
		test.Type(raw, string(r))
	}
	if got := s.cfg.Webhooks[0].URL; got != "chat://tokxyz" {
		t.Fatalf("URL = %q", got)
	}
	if got := w.ThemeWalks() - walks; got != 0 {
		t.Errorf("typing in the raw box applied %d theme overrides", got)
	}
	if probe.cleared() {
		t.Error("typing in the raw box cleared Fyne's text cache")
	}
}
