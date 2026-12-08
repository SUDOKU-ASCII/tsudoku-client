package gui

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mobile reports whether the interface runs on a touch device (Android),
// where controls size for fingers and never hide behind pointer hover.
var mobile = runtime.GOOS == "android"

// The look is a printed page: ink on paper, set in a sans for what is read
// and a display face for what is shown, and one color for what is live.
// The skin (skin.go) chooses the paper, the ink, the faces and how much
// anything stands off the page; the layout is the same in each.
//
// A view is made once and then follows signals; a change of skin or of
// language makes it anew (view.go), so what is made of the skin here is
// set once, as constants of the view.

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

// tone is a palette of a skin in one appearance, light or dark.
type tone struct {
	paper, sheet, card, ink, muted, faint, rule, accent, danger s.Color
	hot                                                         s.Color // the accent as text or an icon, where the accent is too pale to read
	onAccent                                                    s.Color // text and marks on the accent
	good                                                        s.Color // a latency that is good
	down                                                        s.Color // the chart's download, under the upload in the accent
	accent2                                                     s.Color // a second accent, where the skin has one; else the accent
}

// palette is a skin's colors, each a pair of its light and dark tones that
// the window shows as its appearance is: what is drawn with them follows
// the system's light or dark without being made again.
type palette struct {
	paper, sheet, card, ink, muted, faint, rule, accent, danger s.Color
	hot, onAccent, good, down, accent2                          s.Color

	// Mixes, made once: the card tinted by the accent, as what is live
	// is; the rule toward the ink, the board's boxes.
	tint, tintNode, ruleInk, cardPress s.Color
}

func pair(l, d s.Color) s.Color { return s.LightDark(l, d) }

func paletteOf(sk *skin) *palette {
	l, d := &sk.light, &sk.dark
	p := &palette{
		paper: pair(l.paper, d.paper), sheet: pair(l.sheet, d.sheet), card: pair(l.card, d.card),
		ink: pair(l.ink, d.ink), muted: pair(l.muted, d.muted), faint: pair(l.faint, d.faint),
		rule: pair(l.rule, d.rule), accent: pair(l.accent, d.accent), danger: pair(l.danger, d.danger),
		hot: pair(l.hot, d.hot), onAccent: pair(l.onAccent, d.onAccent), good: pair(l.good, d.good),
		down: pair(l.down, d.down), accent2: pair(l.accent2, d.accent2),
	}
	p.tint = pair(l.card.Mix(l.accent, 0.07), d.card.Mix(d.accent, 0.07))
	p.tintNode = pair(l.card.Mix(l.accent, 0.09), d.card.Mix(d.accent, 0.09))
	p.ruleInk = pair(l.rule.Mix(l.ink, 0.25), d.rule.Mix(d.ink, 0.25))
	p.cardPress = pair(l.card.Mix(l.ink, 0.04), d.card.Mix(d.ink, 0.04))
	return p
}

// themeOf is the window's theme in sk, light or dark: its controls in the
// skin's paper, ink and accent, and its faces.
func themeOf(sk *skin, dark bool) *ui.Theme {
	base, t := ui.LightTheme(), &sk.light
	if dark {
		base, t = ui.DarkTheme(), &sk.dark
	}
	th := *base.WithAccent(t.accent)
	th.Background, th.Surface = t.paper, t.sheet
	th.SurfaceHover, th.SurfacePressed = t.sheet.Mix(t.ink, 0.05), t.sheet.Mix(t.ink, 0.1)
	th.Border = t.rule
	if sk.depth == puffy { // controls framed in lilac, soft, the accent kept for what is on
		th.Border = s.Hex("#E4D3EA")
		if dark {
			th.Border = s.Hex("#4D3F60")
		}
	}
	th.Text, th.TextMuted = t.ink, t.muted
	th.AccentText = t.onAccent
	th.Danger = t.danger
	th.Success = t.good
	th.Warning = t.hot
	th.Selection = t.accent.Alpha(0.24)
	th.Focus = t.hot
	th.InactiveAccent = t.accent
	th.Inverse, th.InverseText = t.ink, t.paper
	th.Font = sk.sans + ", system-ui"
	th.FontSize = 13
	th.Radius = 6 * sk.round
	th.Scrollbar = t.ink.Alpha(0.22)
	return &th
}

// The type scale.

// display is a headline of the skin's display face.
func display[V ui.StringValue](v V, size float32) ui.Element {
	return ui.Text(v).Style(displayStyle(size))
}

func displayStyle(size float32) s.Attr {
	lh := float32(1)
	if zh {
		lh = 1.15 // its glyphs fill the em
	}
	return s.Of(shownStyle(), s.FontSize(size), s.LineHeight(lh), s.LetterSpacing(size*cur.track))
}

// shownStyle sets text in the display face, at the skin's weight.
func shownStyle() s.Attr { return s.Of(s.Font(serif), s.FontWeight(s.Weight(cur.weight))) }

// slant is italics, where the skin's face has them, but for Chinese,
// which has none.
func slant() s.Attr {
	if zh || !cur.italic {
		return s.Of()
	}
	return s.Italic(true)
}

// label is the small capitals over a figure or a section.
func label(t string, col s.Color) ui.Element {
	return ui.Text(caps(t)).Style(labelStyle(col))
}

// labelFn is a label that follows fn.
func labelFn(fn func() string, col s.Color) ui.Element {
	return ui.Text(func() string { return caps(fn()) }).Style(labelStyle(col))
}

func labelStyle(col s.Color) s.Attr {
	if cur.serifLabels {
		return s.Of(s.Font(serif), s.FontWeight(s.Weight(cur.weight)), s.FontSize(12), s.LetterSpacing(1.2), s.NoWrap(true), s.TextColor(col))
	}
	return s.Of(s.Font(mono), s.FontSize(10), s.LetterSpacing(0.8), s.NoWrap(true), s.TextColor(col))
}

// caps is a label's text: in capitals, but where the skin sets labels in
// its display face.
func caps(t string) string {
	if cur.serifLabels {
		return t
	}
	return strings.ToUpper(t)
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
func num(n int, col s.Color) ui.Element {
	if cur.numerals {
		return ui.Text(ord(n)).Style(s.Font(serif), s.FontSize(13), s.TextColor(col), s.NoWrap(true))
	}
	return ui.Text(ord(n)).Style(s.Font(mono), s.FontSize(10), s.TextColor(col), s.NoWrap(true))
}

// numIn is a number as num, in the color of the text around it.
func numIn(n int) ui.Element {
	if cur.numerals {
		return ui.Text(ord(n)).Style(s.Font(serif), s.FontSize(13), s.NoWrap(true))
	}
	return ui.Text(ord(n)).Style(s.Font(mono), s.FontSize(10), s.NoWrap(true))
}

// figureStyle is a number that changes, its digits of one width.
func figureStyle(size float32) s.Attr {
	return s.Of(s.FontSize(size), s.FontWeight(s.Medium), s.FontFeatures("tnum, ss01"),
		s.LetterSpacing(-size*0.02), s.NoWrap(true))
}

// monoStyle is figures and code, small.
func monoStyle(size float32, col s.Color) s.Attr {
	return s.Of(s.Font(mono), s.FontSize(size), s.TextColor(col))
}

// hairline is a rule across its parent.
func hairline(p *palette) {
	if cur.double { // thick over thin, as a block-printed book's
		ui.Column().Style(s.Gap(2.5), s.NoShrink(true)).Children(func() {
			ui.Box().Style(s.Height(1.6), s.Background(p.rule))
			ui.Box().Style(s.Height(0.6), s.Background(p.rule))
		})
		return
	}
	ui.Box().Style(s.Height(cur.line), s.Background(p.rule), s.NoShrink(true))
}

// rad is a radius of the paper's, in the skin.
func rad(r float32) float32 { return r * cur.round }

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// Motion shared by the views.
var (
	snappy   = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	smooth   = ui.Animate(&ui.Transition{Animation: ui.Smooth})
	colorsTo = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true, Opacity: true})
)
