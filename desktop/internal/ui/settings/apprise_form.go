package settings

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/apprise_catalog"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/apprise_catalog/apprise_go"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// This file is the display-free half of the Apprise webhook editor: loading
// the catalog, filtering its services, turning a service into form rows and
// describing a URL for lists and captions. It only knows the
// apprise_catalog interface, never a service by name.

// load_apprise_catalog makes the catalog; tests swap it for a fake.
var load_apprise_catalog = apprise_go.New

var apprise_cache struct {
	mu   sync.Mutex
	done bool
	cat  apprise_catalog.Catalog
	err  error
}

// apprise_catalog_or_err loads the catalog once and remembers the outcome.
func apprise_catalog_or_err() (apprise_catalog.Catalog, error) {
	apprise_cache.mu.Lock()
	defer apprise_cache.mu.Unlock()
	if !apprise_cache.done {
		apprise_cache.cat, apprise_cache.err = load_apprise_catalog()
		apprise_cache.done = true
	}
	return apprise_cache.cat, apprise_cache.err
}

const (
	// apprise_result_limit caps the service list so a long catalog does not
	// push the form off screen; the filter narrows it.
	apprise_result_limit = 8

	apprise_catalog_notice = "The service list could not be loaded. Paste an Apprise URL instead."
)

// filter_services returns the services matching query, best first. Every word of the query must match the service's name,
// id or schemes. A name that starts with a word ranks above one that merely
// contains it.
func filter_services(all []apprise_catalog.Service, query string) []apprise_catalog.Service {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return append([]apprise_catalog.Service(nil), all...)
	}
	type scored struct {
		svc   apprise_catalog.Service
		score int
	}
	var hits []scored
	for _, svc := range all {
		total, ok := 0, true
		for _, word := range words {
			s := word_score(svc, word)
			if s < 0 {
				ok = false
				break
			}
			total += s
		}
		if ok {
			hits = append(hits, scored{svc, total})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score < hits[j].score })
	out := make([]apprise_catalog.Service, len(hits))
	for i, h := range hits {
		out[i] = h.svc
	}
	return out
}

// word_score ranks how well one lower-case word matches svc: lower is
// better, -1 is no match.
func word_score(svc apprise_catalog.Service, word string) int {
	name := strings.ToLower(svc.Name)
	switch {
	case name == word:
		return 0
	case strings.HasPrefix(name, word):
		return 1
	}
	for _, sch := range svc.Schemes {
		if strings.ToLower(sch) == word {
			return 1
		}
	}
	switch {
	case strings.Contains(name, " "+word):
		return 2
	case strings.Contains(name, word):
		return 3
	}
	for _, sch := range svc.Schemes {
		if strings.Contains(strings.ToLower(sch), word) {
			return 4
		}
	}
	return -1
}

// form_row is what the editor shows for one field of the selected service.
type form_row struct {
	Field       apprise_catalog.Field
	Label       string
	Placeholder string
	Value       string
	// Options is set for a choice, which the editor shows as a select.
	Options []string
}

// build_form_rows lists the fields to show for svc with the values entered
// so far. A choice with a single option (a service with one scheme) has
// nothing to choose and is left out.
func build_form_rows(svc apprise_catalog.Service, values map[string]string) []form_row {
	var rows []form_row
	for _, f := range svc.Fields {
		if f.Type == apprise_catalog.Type_choice && len(f.Choices) < 2 {
			continue
		}
		label := f.Label
		if f.Required {
			label += " *"
		}
		row := form_row{Field: f, Label: label, Placeholder: field_placeholder(f), Value: values[f.Name]}
		if f.Type == apprise_catalog.Type_choice {
			row.Options = f.Choices
			if row.Value == "" {
				row.Value = f.Default
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func field_placeholder(f apprise_catalog.Field) string {
	switch {
	case f.Help != "" && f.Type == apprise_catalog.Type_list:
		return "one, two, …"
	case f.Type == apprise_catalog.Type_int && f.Bounded:
		return fmt.Sprintf("%d to %d", f.Min, f.Max)
	case f.Default != "":
		return f.Default
	}
	return ""
}

// initial_values is the starting form of a service: its first scheme.
func initial_values(svc apprise_catalog.Service) map[string]string {
	values := map[string]string{}
	if f, ok := svc.Field_named(apprise_catalog.Scheme_field); ok {
		values[apprise_catalog.Scheme_field] = f.Default
	}
	return values
}

// missing_summary is the line under the preview while the URL is incomplete,
// or "" when it is complete.
func missing_summary(svc apprise_catalog.Service, res apprise_catalog.Result) string {
	if len(res.Missing) == 0 {
		return ""
	}
	labels := make([]string, 0, len(res.Missing))
	for _, name := range res.Missing {
		if f, ok := svc.Field_named(name); ok {
			labels = append(labels, f.Label)
		}
	}
	return "Still needed: " + strings.Join(labels, ", ")
}

// field_message is what to show under a field: its error, else its warning.
func field_message(res apprise_catalog.Result, name string) string {
	if msg := res.Errors[name]; msg != "" {
		return msg
	}
	return res.Warnings[name]
}

// apprise_subtitle describes an Apprise webhook's URL for its row without
// showing a secret.
func apprise_subtitle(raw string) string {
	if raw == "" {
		return "Pick a service to finish"
	}
	if cat, err := apprise_catalog_or_err(); err == nil {
		return cat.Mask_url(raw)
	}
	scheme, _, found := strings.Cut(raw, "://")
	if !found {
		return "…"
	}
	return scheme + "://…"
}

// apprise_url_message is the caption under an Apprise webhook's raw URL: why
// it cannot be used, or "".
func apprise_url_message(raw string) string {
	var err error
	if cat, cat_err := apprise_catalog_or_err(); cat_err == nil {
		err = cat.Validate_url(raw)
	} else {
		err = config.ValidateAppriseURL(raw)
	}
	if err != nil {
		return err.Error()
	}
	return ""
}
