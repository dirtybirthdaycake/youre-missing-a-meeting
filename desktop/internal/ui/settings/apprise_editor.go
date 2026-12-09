package settings

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/apprise_catalog"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// apprise_editor is the URL area of an Apprise webhook: a searchable service
// picker, a form generated from the chosen service's fields, a masked live
// preview, and a raw URL box that always works. It reads the catalog only
// through apprise_catalog.Catalog, and writes only the final URL string to the
// webhook.
type apprise_editor struct {
	wh      *config.WebhookConfig
	changed func()
	// relayout asks the pane to measure itself again after the editor's
	// content changed size; it may be nil.
	relayout func()

	// scope collects the theme overrides of the forms render makes after
	// the pane was built, so they are released with it.
	scope *w.ThemeScope

	cat     apprise_catalog.Catalog // nil when the catalog could not load
	svc_id  string                  // selected service, "" when none
	in      apprise_catalog.Input
	filter  string
	syncing bool // the raw entry is being set from the form
	// form_syncing is set while the form's inputs are being set from the raw
	// entry, so their change handlers do not write the URL back.
	form_syncing bool
	// setters set each form input by field name without rebuilding the form.
	setters map[string]func(string)

	root      *fyne.Container
	picker    *fyne.Container
	form      *fyne.Container
	raw_entry *widget.Entry
	raw_field *field
	preview   *w.Text
	status    *w.Text
	notes     map[string]*w.Text // per-field message captions
}

// new_apprise_editor builds the editor for wh. changed runs after every edit
// that changes wh.URL, and relayout after the editor changes size.
func new_apprise_editor(wh *config.WebhookConfig, changed, relayout func()) *apprise_editor {
	e := &apprise_editor{wh: wh, changed: changed, relayout: relayout, scope: w.CurrentThemeScope()}
	cat, err := apprise_catalog_or_err()
	if err == nil {
		e.cat = cat
	}
	e.picker = w.NewVStack(6)
	e.form = w.NewVStack(10)

	e.raw_entry = new_entry(wh.URL, "tgram://bot_token/chat_id", true, nil)
	e.raw_field = new_field("Apprise URL", mono(e.raw_entry))
	e.raw_entry.OnChanged = e.raw_changed
	if wh.URL != "" {
		e.raw_field.set_error(apprise_url_message(wh.URL))
	}

	if e.cat == nil {
		notice := w.NewCaption(theme.ColorFg3)
		notice.SetText(apprise_catalog_notice)
		e.root = w.NewVStack(10, notice, e.raw_field.box)
		return e
	}

	e.select_from_url(wh.URL)
	advanced_open := wh.URL != "" && e.svc_id == ""
	raw_box := w.Inset(e.raw_field.box, 4, 0, 0, 0)
	if !advanced_open {
		raw_box.Hide()
	}
	toggle := w.NewSectionToggle("Advanced: paste a raw Apprise URL", advanced_open, func(open bool) {
		if open {
			raw_box.Show()
		} else {
			raw_box.Hide()
		}
		raw_box.Refresh()
		e.resized()
	})
	e.root = w.NewVStack(12, e.picker, e.form, w.NewVStack(0, toggle, raw_box))
	e.render()
	return e
}

// object is what the webhook editor places in its layout.
func (e *apprise_editor) object() fyne.CanvasObject { return e.root }

// select_from_url points the form at the service wh.URL belongs to, or at no
// service when the URL is empty or fits none.
func (e *apprise_editor) select_from_url(raw string) {
	e.svc_id, e.in = "", apprise_catalog.Input{}
	if e.cat == nil || strings.TrimSpace(raw) == "" {
		return
	}
	if p, ok := e.cat.Parse_url(raw); ok {
		e.svc_id, e.in = p.Service_id, p.Input
	}
}

func (e *apprise_editor) service() (apprise_catalog.Service, bool) {
	if e.cat == nil || e.svc_id == "" {
		return apprise_catalog.Service{}, false
	}
	return e.cat.Service(e.svc_id)
}

// raw_changed handles typing in the raw URL box: the URL is stored as typed
// and the form follows it when it can.
func (e *apprise_editor) raw_changed(v string) {
	if e.syncing {
		return
	}
	e.wh.URL = strings.TrimSpace(v)
	e.raw_field.set_error(apprise_url_message(e.wh.URL))
	before := e.svc_id
	e.select_from_url(e.wh.URL)
	if e.svc_id == before && e.svc_id != "" && e.cat != nil {
		// Same service: set the inputs in place. Rebuilding the picker and
		// form on every keystroke made Fyne measure and draw them all
		// again (#202).
		e.sync_form()
	} else {
		e.render()
	}
	e.changed()
}

// sync_form sets the form's inputs from e.in without rebuilding them.
func (e *apprise_editor) sync_form() {
	svc, ok := e.service()
	if !ok {
		e.render()
		return
	}
	e.form_syncing = true
	for _, row := range build_form_rows(svc, e.in.Values) {
		if set := e.setters[row.Field.Name]; set != nil {
			set(row.Value)
		}
	}
	e.form_syncing = false
	e.show_result(svc, false)
}

// render redraws the picker and the form for the current selection.
func (e *apprise_editor) render() {
	if e.cat == nil {
		return
	}
	svc, selected := e.service()
	w.BuildIn(e.scope, func() {
		if selected {
			e.picker.Objects = nil
		} else {
			e.picker.Objects = e.picker_objects()
		}
		if selected {
			e.form.Objects = e.form_objects(svc)
		} else {
			e.form.Objects = nil
			e.preview, e.status, e.notes = nil, nil, nil
		}
	})
	e.picker.Refresh()
	e.form.Refresh()
	if selected {
		e.show_result(svc, false)
	}
	e.resized()
}

func (e *apprise_editor) resized() {
	if e.relayout != nil {
		e.relayout()
	}
}

// picker_objects is the filter box and the matching services.
func (e *apprise_editor) picker_objects() []fyne.CanvasObject {
	filter := new_entry(e.filter, "Search services, e.g. telegram or pushover", false, nil)
	list := w.NewVStack(2)
	fill := func() {
		matches := filter_services(e.cat.Services(), e.filter)
		var rows []fyne.CanvasObject
		for i, svc := range matches {
			if i == apprise_result_limit {
				break
			}
			svc := svc
			btn := widget.NewButton(svc.Name+"  ·  "+strings.Join(svc.Schemes, ", "), func() { e.choose(svc) })
			btn.Alignment = widget.ButtonAlignLeading
			btn.Importance = widget.LowImportance
			rows = append(rows, btn)
		}
		switch {
		case len(matches) == 0:
			none := w.NewCaption(theme.ColorFg3)
			none.SetText("No service matches. Try another word, or paste a raw URL below.")
			rows = append(rows, none)
		case len(matches) > apprise_result_limit:
			more := w.NewCaption(theme.ColorFg3)
			more.SetText(fmt.Sprintf("%d more. Keep typing to narrow the list.", len(matches)-apprise_result_limit))
			rows = append(rows, more)
		}
		list.Objects = rows
		list.Refresh()
	}
	filter.OnChanged = func(v string) {
		e.filter = v
		fill()
	}
	fill()
	label := w.NewStyledText("Service", theme.TextCaption, theme.ColorFg2)
	label.Bold = true
	return []fyne.CanvasObject{label, filter, list}
}

// choose selects a service from the picker and starts an empty form for it.
func (e *apprise_editor) choose(svc apprise_catalog.Service) {
	e.svc_id = svc.ID
	e.in = apprise_catalog.Input{Values: initial_values(svc)}
	e.render()
	e.show_result(svc, true)
	e.changed()
}

// form_objects is the selected service's header and generated fields.
func (e *apprise_editor) form_objects(svc apprise_catalog.Service) []fyne.CanvasObject {
	title := w.NewStyledText(svc.Name, theme.TextBody, theme.ColorFg)
	title.Bold = true
	title.Ellipsis = true
	change := w.NewButton("Change service", w.ButtonLink, func() {
		e.svc_id = ""
		e.filter = ""
		e.render()
	})
	objs := []fyne.CanvasObject{w.NewHStack(8, w.Grow(title), change)}
	if svc.Doc_url != "" {
		doc := w.NewStyledText(svc.Description+" · "+svc.Doc_url, theme.TextCaption, theme.ColorFg3)
		doc.Ellipsis = true
		objs = append(objs, doc)
	}

	e.notes = map[string]*w.Text{}
	e.setters = map[string]func(string){}
	for _, row := range build_form_rows(svc, e.in.Values) {
		objs = append(objs, e.field_object(row))
	}

	e.preview = w.NewStyledText("", theme.TextSmall, theme.ColorFg2)
	e.preview.Ellipsis = true
	e.status = w.NewCaption(theme.ColorAlert)
	preview_label := w.NewStyledText("URL preview", theme.TextCaption, theme.ColorFg2)
	preview_label.Bold = true
	objs = append(objs, w.NewVStack(4, preview_label, e.preview, e.status))
	return objs
}

// field_object builds the input for one row, whatever the service.
func (e *apprise_editor) field_object(row form_row) fyne.CanvasObject {
	name := row.Field.Name
	set := func(v string) {
		if e.form_syncing {
			return
		}
		if e.in.Values == nil {
			e.in.Values = map[string]string{}
		}
		e.in.Values[name] = v
		if svc, ok := e.service(); ok {
			e.show_result(svc, true)
		}
		e.changed()
	}
	var input fyne.CanvasObject
	switch {
	case len(row.Options) > 0:
		sel := widget.NewSelect(row.Options, nil)
		sel.SetSelected(row.Value)
		sel.OnChanged = set
		input = sel
		e.setters[name] = func(v string) { sel.SetSelected(v) }
	case row.Field.Secret:
		pw := new_password(row.Value, row.Placeholder, set)
		input = pw
		e.setters[name] = func(v string) { pw.SetText(v) }
	default:
		entry := new_entry(row.Value, row.Placeholder, true, set)
		input = mono(entry)
		e.setters[name] = func(v string) { entry.SetText(v) }
	}
	f := new_field(row.Label, input)
	if row.Field.Help != "" {
		help := w.NewStyledText(row.Field.Help, theme.TextCaption, theme.ColorFg3)
		help.Ellipsis = true
		f.box = w.NewVStack(2, f.box, help)
	}
	e.notes[name] = f.error
	return f.box
}

// show_result rebuilds the URL from the form and shows the masked preview and
// any problems. With store, the URL (empty while incomplete) also replaces the
// webhook's: opening a saved webhook only shows it and never rewrites it.
func (e *apprise_editor) show_result(svc apprise_catalog.Service, store bool) {
	res, err := e.cat.Build_url(svc.ID, e.in)
	if err != nil {
		e.status.SetText(err.Error())
		return
	}
	e.preview.SetText(res.Masked)
	for name, note := range e.notes {
		note.SetText(field_message(res, name))
	}
	status := missing_summary(svc, res)
	if status == "" {
		status = res.Errors[""]
	}
	e.status.SetText(status)
	if !store {
		return
	}
	e.wh.URL = res.URL
	e.syncing = true
	e.raw_entry.SetText(res.URL)
	e.syncing = false
	e.raw_field.set_error("")
}
