package gui

import (
	"embed"
	"fmt"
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
// and a display face for what is shown, and one color for what is live.
// The skin (skin.go) chooses the paper, the ink, the faces and how much
// anything stands off the page; the layout is the same in each.

// The families of the skin set (setSkin): what is read, figures and code,
// and what is shown.
var sans, mono, serif string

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

// palette is the colors beyond the theme's, of a skin, light or dark.
type palette struct {
	paper, sheet, card, ink, muted, faint, rule, accent, danger ui.Color
	hot                                                         ui.Color // the accent as text or an icon, where the accent is too pale to read
	onAccent                                                    ui.Color // text and marks on the accent
	good                                                        ui.Color // a latency that is good
	down                                                        ui.Color // the chart's download, under the upload in the accent
	dark                                                        bool
}

// look sets the theme of the frame, in the skin, from the system's light
// or dark, and returns the palette.
func look(c *ui.Context) *palette {
	base := c.Theme()
	p := &cur.light
	if base.Dark {
		p = &cur.dark
	}
	t := *base.WithAccent(p.accent)
	t.Background, t.Surface = p.paper, p.sheet
	t.SurfaceHover, t.SurfacePressed = p.sheet.Mix(p.ink, 0.05), p.sheet.Mix(p.ink, 0.1)
	t.Border = p.rule
	if cur.depth == hard { // controls framed in ink
		t.Border = p.ink
	}
	t.Text, t.TextMuted = p.ink, p.muted
	t.AccentText = p.onAccent
	t.Danger = p.danger
	t.Selection = p.accent.Alpha(0.22)
	t.Focus = p.accent
	t.InactiveAccent = p.accent
	t.Inverse, t.InverseText = p.ink, p.paper
	t.Font = sans + ", system-ui"
	t.FontSize = 13
	t.Radius = rad(6)
	t.Scrollbar = p.ink.Alpha(0.22)
	c.SetTheme(&t)
	return p
}

// The type scale.

// display is a headline of the skin's display face.
func display(c *ui.Context, s string, size float32) ui.Element {
	lh := float32(1)
	if zh {
		lh = 1.15 // its glyphs fill the em
	}
	return shown(ui.Text(c, s)).FontSize(size).LineHeight(lh).LetterSpacing(size * cur.track)
}

// shown sets e in the display face, at the skin's weight.
func shown(e ui.Element) ui.Element {
	return e.Font(serif).FontWeight(cur.weight)
}

// slant sets e in italics, where the skin's face has them, but for
// Chinese, which has none.
func slant(e ui.Element) ui.Element {
	if zh || !cur.italic {
		return e
	}
	return e.Italic()
}

// label is the small capitals over a figure or a section.
func label(c *ui.Context, s string) ui.Element {
	if cur.serifLabels {
		return ui.Text(c, s).Font(serif).FontWeight(cur.weight).FontSize(12).LetterSpacing(1.2).NoWrap()
	}
	return ui.Text(c, strings.ToUpper(s)).Font(mono).FontSize(10).LetterSpacing(0.8).NoWrap()
}

// numerals are the Chinese capitals a skin may number in.
var numerals = [...]string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}

// ord is n as a page or a section is numbered: 01, or in the skin's
// numerals.
func ord(n int) string {
	if cur.numerals && n >= 0 && n < len(numerals) {
		return numerals[n]
	}
	return fmt.Sprintf("%02d", n)
}

// titled is a label of a numbered page or section: its number and name.
func titled(n int, name string) string {
	if cur.numerals {
		return ord(n) + "　" + name
	}
	return ord(n) + " — " + name
}

// num is a section's number, small, in the color given.
func num(c *ui.Context, n int, col ui.Color) ui.Element {
	if cur.numerals {
		return ui.Text(c, ord(n)).Font(serif).FontSize(13).TextColor(col).NoWrap()
	}
	return ui.Text(c, ord(n)).Font(mono).FontSize(10).TextColor(col).NoWrap()
}

// figure is a number that changes, its digits of one width.
func figure(c *ui.Context, s string, size float32) ui.Element {
	return ui.Text(c, s).FontSize(size).FontWeight(500).FontFeatures("tnum", "ss01").
		LetterSpacing(-size * 0.02).NoWrap()
}

// hairline is a rule across its parent.
func hairline(c *ui.Context, p *palette) ui.Element {
	if cur.double { // thick over thin, as a block-printed book's
		return ui.Column(c).Gap(2.5).Children(func() {
			ui.Box(c).Height(1.6).Background(p.rule)
			ui.Box(c).Height(0.6).Background(p.rule)
		})
	}
	return ui.Box(c).Height(cur.line).Background(p.rule)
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
					mark, h := p.accent, float32(2)
					if cur.depth == hard {
						mark, h = p.ink, 3
					}
					ui.Box(c.Key("mark")).Height(h).Background(mark).
						Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{key}})
				} else {
					ui.Box(c).Height(2 + b2f(cur.depth == hard))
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
