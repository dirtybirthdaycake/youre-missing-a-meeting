package settings

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/webhook"
)

var format_options = []string{"Slack", "Discord", "ntfy", "Apprise", "JSON"}

func (s *state) build_webhooks_pane() fyne.CanvasObject {
	add := w.NewButton("+ Add", w.ButtonSecondary, func() {
		s.cfg.Webhooks = append(s.cfg.Webhooks, config.WebhookConfig{Format: config.FormatJSON})
		s.open_hooks[len(s.cfg.Webhooks)-1] = true
		s.rebuild_pane()
	})
	note := w.NewParagraph("Also post each reminder to Slack, Discord, ntfy, any of 100+ Apprise services or any JSON endpoint.")
	parts := []fyne.CanvasObject{pane_header("Webhooks", add), note}
	if bar := s.undo_bar(); bar != nil {
		parts = append(parts, bar)
	}
	if len(s.cfg.Webhooks) == 0 {
		return w.NewVStack(14, parts...)
	}
	var rows []fyne.CanvasObject
	for i := range s.cfg.Webhooks {
		rows = append(rows, s.webhook_row(i))
	}
	parts = append(parts, w.NewListGroup(rows...))
	return w.NewVStack(14, parts...)
}

func (s *state) webhook_subtitle(i int) string {
	wh := s.cfg.Webhooks[i]
	if wh.Format == config.FormatApprise && wh.URL == "" {
		return apprise_subtitle("")
	}
	if wh.URL == "" {
		return "Paste the webhook URL to finish"
	}
	where := short_url(wh.URL)
	if wh.Format == config.FormatApprise {
		where = apprise_subtitle(wh.URL)
	}
	return where + " · " + webhook_scope_summary(wh.Calendars, s.cfg.Calendars)
}

func (s *state) webhook_row(i int) fyne.CanvasObject {
	// The editor is made when the row first opens (#202).
	row := w.NewLazyExpandableRow(format_display_name(s.cfg.Webhooks[i].Format), s.webhook_subtitle(i), nil, func() fyne.CanvasObject {
		return s.build_in_pane(func() fyne.CanvasObject { return s.webhook_editor(i) })
	})
	row.Open = s.open_hooks[i]
	row.OnToggle = func(open bool) { s.open_hooks[i] = open }
	if s.hook_hooks == nil {
		s.hook_hooks = map[int]func(){}
	}
	s.hook_hooks[i] = func() {
		row.Title.SetText(format_display_name(s.cfg.Webhooks[i].Format))
		row.Subtitle.SetText(s.webhook_subtitle(i))
	}
	return row
}

func (s *state) hook_changed(i int) {
	if f := s.hook_hooks[i]; f != nil {
		f()
	}
	s.changed()
}

func (s *state) webhook_editor(i int) fyne.CanvasObject {
	wh := &s.cfg.Webhooks[i]

	url_entry := new_entry(wh.URL, "https://hooks.slack.com/…", true, nil)
	url_field := new_field("URL", mono(url_entry))
	check_url := func() { url_field.set_error(webhook_url_message(*wh)) }
	url_entry.OnChanged = func(v string) {
		wh.URL = strings.TrimSpace(v)
		check_url()
		s.hook_changed(i)
	}
	if wh.URL != "" {
		check_url()
	}

	// An Apprise webhook swaps the plain URL box for the service picker and
	// generated form; the other formats keep the box.
	url_area := w.NewVStack(0)
	show_url_area := func() {
		if wh.Format == config.FormatApprise {
			editor := s.build_in_pane(func() fyne.CanvasObject {
				return new_apprise_editor(wh, func() { s.hook_changed(i) }, s.relayout).object()
			})
			url_area.Objects = []fyne.CanvasObject{editor}
		} else {
			if url_entry.Text != wh.URL {
				url_entry.SetText(wh.URL)
			}
			if wh.URL != "" {
				check_url()
			}
			url_area.Objects = []fyne.CanvasObject{url_field.box}
		}
	}
	show_url_area()

	// Format is a single choice from four, so chips beat a dropdown: one
	// click instead of two.
	format_flow := w.NewFlow(6, 290)
	var format_chips []*w.Chip
	for _, name := range format_options {
		name := name
		chip := w.NewChip(name, nil)
		chip.Selected = format_display_name(wh.Format) == name
		chip.OnTapped = func() {
			was_apprise := wh.Format == config.FormatApprise
			wh.Format = display_name_to_format(name)
			for _, c := range format_chips {
				c.SetSelected(c == chip)
			}
			if was_apprise != (wh.Format == config.FormatApprise) {
				show_url_area()
				url_area.Refresh()
				s.relayout()
			}
			s.hook_changed(i)
		}
		format_chips = append(format_chips, chip)
		format_flow.Add(chip)
	}
	format_field := new_field("Format", format_flow)

	scope := w.NewFlow(6, 290)
	for c := range s.cfg.Calendars {
		idx := c + 1
		name := s.cfg.Calendars[c].Name
		if name == "" {
			name = fmt.Sprintf("Calendar %d", idx)
		}
		scope.Add(w.NewToggleChip(name, contains(wh.Calendars, idx), func(on bool) {
			if on {
				wh.Calendars = append(wh.Calendars, idx)
			} else {
				wh.Calendars = without(wh.Calendars, idx)
			}
			s.hook_changed(i)
		}))
	}
	scope_field := new_field("Calendars (none means all)", scope)

	headers := widget.NewMultiLineEntry()
	headers.TextStyle = fyne.TextStyle{Monospace: true}
	headers.SetPlaceHolder("X-Team: platform")
	headers.SetText(format_headers_text(wh.Headers))
	headers.SetMinRowsVisible(3)
	headers.OnChanged = func(v string) {
		wh.Headers = parse_headers_text(v)
		check_url()
		s.changed()
	}
	headers_box := w.Inset(mono(headers), 4, 0, 0, 0)
	if len(wh.Headers) == 0 {
		headers_box.Hide()
	}
	disclosure := w.NewSectionToggle("Custom headers", len(wh.Headers) > 0, func(open bool) {
		if open {
			headers_box.Show()
		} else {
			headers_box.Hide()
		}
		s.relayout()
	})

	result := w.NewStyledText("", theme.TextCaption, theme.ColorOk)
	result.Ellipsis = true
	send := w.NewButton("Send test", w.ButtonSecondary, func() { test_webhook(*wh, result) })
	remove := w.NewButton("Remove", w.ButtonDanger, func() { s.remove_webhook(i) })
	footer := w.NewHStack(8, send, w.Grow(result), remove)

	return w.Inset(w.NewVStack(12, url_area, format_field.box, scope_field.box, w.NewVStack(0, disclosure, headers_box), footer), 4, 12, 14, 12)
}

func (s *state) remove_webhook(i int) {
	removed := s.cfg.Webhooks[i]
	s.cfg.Webhooks = append(s.cfg.Webhooks[:i:i], s.cfg.Webhooks[i+1:]...)
	s.open_hooks = map[int]bool{}
	s.offer_undo(format_display_name(removed.Format)+" webhook", func() {
		hooks := append([]config.WebhookConfig(nil), s.cfg.Webhooks[:i]...)
		hooks = append(hooks, removed)
		s.cfg.Webhooks = append(hooks, s.cfg.Webhooks[i:]...)
	})
	s.changed()
	s.rebuild_pane()
}

func webhook_url_problem(raw string) string {
	if raw == "" {
		return "Paste the URL the service gave you."
	}
	// Schemes ignore case, as in config.Validate.
	lower := strings.ToLower(raw)
	if !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "http://") {
		return "Webhook URLs start with https://."
	}
	if u, err := url.Parse(raw); err != nil || u.Host == "" {
		return "This URL has no host. Paste the full link the service gave you."
	}
	return ""
}

// insecure_webhook_warning is shown under the webhook URL when auth headers
// would go over plain http. It does not stop the settings saving: local
// test servers often have no TLS.
const insecure_webhook_warning = "Auth headers are sent unencrypted over http://. Prefer https://."

// webhook_url_message is the caption under a webhook's URL: a problem with
// the URL or a custom header that stops it working, else a warning when its auth headers would be sent in
// clear, else "".
func webhook_url_message(wh config.WebhookConfig) string {
	if wh.Format == config.FormatApprise {
		return apprise_url_message(wh.URL)
	}
	if msg := webhook_url_problem(wh.URL); msg != "" {
		return msg
	}
	if msg := config.WebhookHeaderProblem(wh.Headers); msg != "" {
		return msg
	}
	if config.WebhookSendsCredentialsInClear(wh) {
		return insecure_webhook_warning
	}
	return ""
}

func test_webhook(wh config.WebhookConfig, out *w.Text) {
	out.SetToken(theme.ColorFg3)
	out.SetText("Sending…")
	on_ui := run_on_ui // read on the UI goroutine, not from the send goroutine
	run_async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := webhook.SendTest(ctx, wh)
		on_ui(func() {
			if err != nil {
				out.SetToken(theme.ColorAlert)
				out.SetText("Couldn't send: " + err.Error())
				return
			}
			out.SetToken(theme.ColorOk)
			out.SetText("Delivered")
		})
	})
}
