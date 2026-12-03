package theme

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
)

// IconName identifies one of the app's 16 px line icons (design language
// section 5).
type IconName string

const (
	IconRefresh  IconName = "refresh"
	IconGear     IconName = "gear"
	IconChevron  IconName = "chevron"
	IconChevDown IconName = "chevron-down"
	IconCalendar IconName = "calendar"
	IconBell     IconName = "bell"
	IconSliders  IconName = "sliders"
	IconWebhook  IconName = "webhook"
	IconVideo    IconName = "video"
	IconPlus     IconName = "plus"
	IconCheck    IconName = "check"
)

// icon_bodies are SVG bodies on a 16×16 grid drawn with stroke "{c}".
// Fyne's own recoloring only touches fills, so the stroke color is filled in
// per theme by Icon.
var icon_bodies = map[IconName]string{
	IconRefresh:  `<path d="M13.5 8a5.5 5.5 0 1 1-1.6-3.9M13.5 2.5v3h-3" fill="none" stroke="{c}" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`,
	IconGear:     gear_body(),
	IconChevron:  `<path d="M6 3.5 10.5 8 6 12.5" fill="none" stroke="{c}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`,
	IconChevDown: `<path d="M3.5 6 8 10.5 12.5 6" fill="none" stroke="{c}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>`,
	IconCalendar: `<rect x="2" y="3" width="12" height="11" rx="2" fill="none" stroke="{c}" stroke-width="1.5"/><path d="M2 6.5h12M5.5 1.5v3M10.5 1.5v3" fill="none" stroke="{c}" stroke-width="1.5" stroke-linecap="round"/>`,
	IconBell:     `<path d="M4 11V7a4 4 0 0 1 8 0v4l1 1.5H3L4 11ZM6.5 14h3" fill="none" stroke="{c}" stroke-width="1.5" stroke-linejoin="round" stroke-linecap="round"/>`,
	IconSliders:  `<path d="M2 4h7M12 4h2M2 12h2M7 12h7M10.5 2.5v3M5.5 10.5v3" fill="none" stroke="{c}" stroke-width="1.5" stroke-linecap="round"/>`,
	IconWebhook:  `<path d="M5 3.5a2.5 2.5 0 1 1 2 4.1L5.5 11M11 8.5a2.5 2.5 0 1 1-1.5 4.5H5M3 12.5a2.5 2.5 0 0 1 1-4.8" fill="none" stroke="{c}" stroke-width="1.5" stroke-linecap="round"/>`,
	IconVideo:    `<rect x="1.5" y="4" width="9" height="8" rx="1.5" fill="none" stroke="{c}" stroke-width="1.5"/><path d="m10.5 7 4-2v6l-4-2" fill="none" stroke="{c}" stroke-width="1.5" stroke-linejoin="round"/>`,
	IconPlus:     `<path d="M8 3v10M3 8h10" fill="none" stroke="{c}" stroke-width="1.6" stroke-linecap="round"/>`,
	IconCheck:    `<path d="m3.5 8.5 3 3 6-7" fill="none" stroke="{c}" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`,
}

var (
	icon_cache_mu sync.Mutex
	icon_cache    = map[string]fyne.Resource{}
)

func color_hex(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

// Icon returns the named icon drawn in the given token's current color.
// Call it again after a theme change (from a widget's Refresh) to pick up the
// other variant.
func Icon(name IconName, token fyne.ThemeColorName) fyne.Resource {
	hex_color := color_hex(Color(token))
	key := string(name) + hex_color
	icon_cache_mu.Lock()
	defer icon_cache_mu.Unlock()
	if res, ok := icon_cache[key]; ok {
		return res
	}
	body := strings.ReplaceAll(icon_bodies[name], "{c}", hex_color)
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16">` + body + `</svg>`
	res := fyne.NewStaticResource(fmt.Sprintf("ymm-%s-%s.svg", name, hex_color[1:]), []byte(svg))
	icon_cache[key] = res
	return res
}

// gear_body draws an eight-tooth cog outline with a round hole.
func gear_body() string {
	const teeth = 8
	const outer, root = 6.6, 4.9
	var b strings.Builder
	step := 2 * math.Pi / teeth
	for i := 0; i < teeth; i++ {
		a := float64(i) * step
		// Each tooth: rise, flat top, fall, flat root.
		pts := [][2]float64{
			{root, a - step*0.32},
			{outer, a - step*0.18},
			{outer, a + step*0.18},
			{root, a + step*0.32},
		}
		for j, p := range pts {
			x := 8 + p[0]*math.Cos(p[1])
			y := 8 + p[0]*math.Sin(p[1])
			cmd := "L"
			if i == 0 && j == 0 {
				cmd = "M"
			}
			fmt.Fprintf(&b, "%s%.2f %.2f", cmd, x, y)
		}
	}
	b.WriteString("Z")
	return `<path d="` + b.String() + `" fill="none" stroke="{c}" stroke-width="1.4" stroke-linejoin="round"/>` +
		`<circle cx="8" cy="8" r="2" fill="none" stroke="{c}" stroke-width="1.4"/>`
}
