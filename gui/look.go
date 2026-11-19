package gui

import (
	"embed"
	"io/fs"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// mobile reports whether the interface runs on a touch device (Android),
// where controls size for fingers and never hide behind pointer hover.
var mobile = runtime.GOOS == "android"

// The look is a printed page: ink on paper, set in a sans for what is read
// and a serif for what is shown, and one color, vermilion, for what is
// live. Hairlines divide; nothing glows.

const (
	sans  = "Geist"
	mono  = "Geist Mono"
	serif = "Instrument Serif, Noto Serif SC, Noto Serif CJK SC, Songti SC, SimSun"
)

//go:embed fonts/*.ttf
var fonts embed.FS

//go:embed icons/*.svg
var icons embed.FS

func registerFonts() error {
	for file, family := range map[string]string{
		"Geist.ttf":                  "Geist",
		"GeistMono.ttf":              "Geist Mono",
		"InstrumentSerif.ttf":        "Instrument Serif",
		"InstrumentSerif-Italic.ttf": "Instrument Serif",
	} {
		b, err := fonts.ReadFile("fonts/" + file)
		if err == nil {
			err = ui.RegisterFont(b, family)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// icon is the icons of the set, by name.
var icon = func() map[string]*ui.SVG {
	m := map[string]*ui.SVG{}
	l, _ := fs.Glob(icons, "icons/*.svg")
	for _, f := range l {
		b, _ := icons.ReadFile(f)
		m[strings.TrimSuffix(path.Base(f), ".svg")] = ui.MustParseSVG(b)
	}
	return m
}()

// palette is the colors beyond the theme's.
type palette struct {
	paper, sheet, card, ink, muted, faint, rule, accent, danger ui.Color
}

var (
	lightPalette = palette{
		paper:  ui.Hex("#F4F2EC"),
		sheet:  ui.Hex("#EAE7DF"),
		card:   ui.Hex("#FCFBF8"),
		ink:    ui.Hex("#121211"),
		muted:  ui.Hex("#74726B"),
		faint:  ui.RGBA(18, 18, 17, 0.08),
		rule:   ui.RGBA(18, 18, 17, 0.16),
		accent: ui.Hex("#FF4D00"),
		danger: ui.Hex("#C8281E"),
	}
	darkPalette = palette{
		paper:  ui.Hex("#22211E"),
		sheet:  ui.Hex("#2C2B27"),
		card:   ui.Hex("#2B2A26"),
		ink:    ui.Hex("#EDEBE5"),
		muted:  ui.Hex("#9B998F"),
		faint:  ui.RGBA(237, 235, 229, 0.07),
		rule:   ui.RGBA(237, 235, 229, 0.15),
		accent: ui.Hex("#FF5A14"),
		danger: ui.Hex("#FF6B5E"),
	}
)

// look sets the theme of the frame, from the system's light or dark, and
// returns the palette.
func look(c *ui.Context) *palette {
	base := c.Theme()
	p := &lightPalette
	if base.Dark {
		p = &darkPalette
	}
	t := *base.WithAccent(p.accent)
	t.Background, t.Surface = p.paper, p.sheet
	t.SurfaceHover, t.SurfacePressed = p.sheet.Mix(p.ink, 0.05), p.sheet.Mix(p.ink, 0.1)
	t.Border = p.rule
	t.Text, t.TextMuted = p.ink, p.muted
	t.AccentText = ui.Hex("#121211")
	t.Danger = p.danger
	t.Selection = p.accent.Alpha(0.22)
	t.Focus = p.accent
	t.InactiveAccent = p.accent
	t.Inverse, t.InverseText = p.ink, p.paper
	t.Font = sans + ", system-ui"
	t.FontSize = 13
	t.Radius = 6
	t.Scrollbar = p.ink.Alpha(0.22)
	c.SetTheme(&t)
	return p
}

// The type scale.

// display is a headline of the serif.
func display(c *ui.Context, s string, size float32) ui.Element {
	lh := float32(1)
	if zh {
		lh = 1.15 // its glyphs fill the em
	}
	return ui.Text(c, s).Font(serif).FontSize(size).LineHeight(lh).LetterSpacing(-size * 0.01)
}

// slant sets e in italics, but for Chinese, which has none.
func slant(e ui.Element) ui.Element {
	if zh {
		return e
	}
	return e.Italic()
}

// label is the small capitals over a figure or a section.
func label(c *ui.Context, s string) ui.Element {
	return ui.Text(c, strings.ToUpper(s)).Font(mono).FontSize(10).LetterSpacing(0.8).NoWrap()
}

// figure is a number that changes, its digits of one width.
func figure(c *ui.Context, s string, size float32) ui.Element {
	return ui.Text(c, s).FontSize(size).FontWeight(500).FontFeatures("tnum", "ss01").
		LetterSpacing(-size * 0.02).NoWrap()
}

// hairline is a rule across its parent.
func hairline(c *ui.Context, p *palette) ui.Element {
	return ui.Box(c).Height(1).Background(p.rule)
}

// marker is the identity of a mark that slides from one choice to the
// next.
type marker struct{ of any }

// choice is a row of options set as words, the chosen one in ink over a
// rule of the accent that slides to it. It returns the option chosen and
// whether it changed.
func choice(c *ui.Context, p *palette, key any, sel int, labels ...string) (int, bool) {
	changed := false
	c = c.Key(key)
	gap := float32(18)
	if compact(c) {
		gap = 15
	}
	ui.Row(c).Gap(gap).Children(func() {
		for i, l := range labels {
			it := ui.Column(c.Key(i)).Gap(5).Cursor(ui.CursorPointer).Focusable().Label(l)
			if mobile {
				it.Padding(3, 2)
			}
			ink := p.muted
			if i == sel || it.Hovered() || it.Pressed() {
				ink = p.ink
			}
			ink = it.AnimateColor("ink", ink, ui.Snappy)
			it.Children(func() {
				ui.Text(c, l).FontSize(13).FontWeight(500).TextColor(ink).Margin(5, 0, 0, 0)
				if i == sel {
					ui.Box(c.Key("mark")).Height(2).Background(p.accent).
						Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{key}})
				} else {
					ui.Box(c).Height(2)
				}
			})
			if it.Clicked() && i != sel {
				sel, changed = i, true
				mygo.Haptics.Selection()
			}
		}
	})
	return sel, changed
}

// pulse is a breath of el between 0 and 1. A breath draws the whole window
// at every frame, which a phone cannot spare while it scrolls: there, it holds.
func pulse(el interface {
	Loop(any, time.Duration, ui.Easing) float32
}, key string, period time.Duration) float32 {
	if mobile {
		return 0.6
	}
	return el.Loop(key, period, ui.Bounce(ui.EaseInOut))
}
