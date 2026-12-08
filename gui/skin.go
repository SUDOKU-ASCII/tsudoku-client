package gui

import (
	"fmt"
	"image"
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A skin is a school of design the interface is set in: its palettes, light
// and dark, its type, and how its surfaces stand off the page. The layout
// is the same in each; what it is drawn with is not.

type skin struct {
	id, name, zhName string
	light, dark      tone

	sans, mono, display string  // the families of what is read, of figures and code, and of what is shown
	weight              int     // the display's
	track               float32 // the display's letter spacing, per point of its size
	italic              bool    // the display has italics, for what waits

	phoneHead   bool   // the phone's headings in the display face, not its one sans
	serifLabels bool   // the small labels in the display face, not the mono's capitals
	seal        string // the mark by the name, a seal's character; "": the square of the accent
	numerals    bool   // pages and sections numbered in Chinese capitals, 壹 贰 叁
	double      bool   // the rules doubled, thick over thin, as in a block-printed book
	grain       bool   // the paper's fibers, faint, under everything
	blush       bool   // soft glows of the flag's pink and blue under everything
	heart       bool   // a heart of the flag's stripes by the name, and the state said with one

	round  float32 // the radii, as many times the paper's
	stroke float32 // the border of what is framed: a card, a dialog, the switch
	line   float32 // a rule's thickness
	depth  depth   // how surfaces stand off the page
}

type depth int

const (
	soft  depth = iota // a blurred shadow, faint
	flat               // none: rules and tones divide
	puffy              // a glow of the accent under a soft frame of it, as candy
)

// The trans flag: light blue, pink, white, pink, light blue.
var (
	flagBlue  = s.Hex("#5BCEFA")
	flagPink  = s.Hex("#F5A9B8")
	flagWhite = s.Hex("#FFFFFF")
)

// skins are those the settings offer, the first the default.
var skins = []*skin{
	{
		id: "paper", name: "Paper", zhName: "纸本",
		light: tone{
			paper: s.Hex("#F4F2EC"), sheet: s.Hex("#EAE7DF"), card: s.Hex("#FCFBF8"),
			ink: s.Hex("#121211"), muted: s.Hex("#74726B"),
			faint: s.RGBA(18, 18, 17, 0.08), rule: s.RGBA(18, 18, 17, 0.16),
			accent: s.Hex("#FF4D00"), onAccent: s.Hex("#121211"), danger: s.Hex("#C8281E"), good: s.Hex("#2E9E5B"),
		},
		dark: tone{
			paper: s.Hex("#22211E"), sheet: s.Hex("#2C2B27"), card: s.Hex("#2B2A26"),
			ink: s.Hex("#EDEBE5"), muted: s.Hex("#9B998F"),
			faint: s.RGBA(237, 235, 229, 0.07), rule: s.RGBA(237, 235, 229, 0.15),
			accent: s.Hex("#FF5A14"), onAccent: s.Hex("#121211"), danger: s.Hex("#FF6B5E"), good: s.Hex("#3DBE73"),
		},
		sans: "Geist", mono: "Geist Mono",
		display: "Instrument Serif, Noto Serif SC, Noto Serif CJK SC, Songti SC, SimSun",
		weight:  400, track: -0.01, italic: true,
		round: 1, stroke: 1, line: 1, depth: soft,
	},
	{
		// Monochrome: no color but grey, and the ink the accent; the
		// download drawn grey under the upload in ink.
		id: "mono", phoneHead: true, name: "Monochrome", zhName: "单色",
		light: tone{
			paper: s.Hex("#FAFAFA"), sheet: s.Hex("#EFEFEF"), card: s.Hex("#FFFFFF"),
			ink: s.Hex("#0A0A0A"), muted: s.Hex("#6E6E6E"),
			faint: s.RGBA(10, 10, 10, 0.07), rule: s.RGBA(10, 10, 10, 0.14),
			accent: s.Hex("#0A0A0A"), onAccent: s.Hex("#FAFAFA"), danger: s.Hex("#9E2B25"), good: s.Hex("#0A0A0A"),
			down: s.Hex("#8A8A8A"),
		},
		dark: tone{
			paper: s.Hex("#0B0B0B"), sheet: s.Hex("#171717"), card: s.Hex("#151515"),
			ink: s.Hex("#F2F2F2"), muted: s.Hex("#8E8E8E"),
			faint: s.RGBA(242, 242, 242, 0.07), rule: s.RGBA(242, 242, 242, 0.14),
			accent: s.Hex("#F2F2F2"), onAccent: s.Hex("#0B0B0B"), danger: s.Hex("#E58C84"), good: s.Hex("#F2F2F2"),
			down: s.Hex("#5C5C5C"),
		},
		sans: "Geist", mono: "Geist Mono", display: "Geist",
		weight: 600, track: -0.04,
		round: 0.6, stroke: 1, line: 1, depth: flat,
	},
	{
		// Quiet: the contrast lowered, a sage for what is live, corners
		// rounder, nothing raised.
		id: "quiet", phoneHead: true, name: "Quiet", zhName: "安静",
		light: tone{
			paper: s.Hex("#EEF0EA"), sheet: s.Hex("#E3E7DF"), card: s.Hex("#F7F8F4"),
			ink: s.Hex("#2B302C"), muted: s.Hex("#7D857E"),
			faint: s.RGBA(43, 48, 44, 0.06), rule: s.RGBA(43, 48, 44, 0.11),
			accent: s.Hex("#5F8A72"), hot: s.Hex("#4D7560"), onAccent: s.Hex("#F7F8F4"), danger: s.Hex("#B5524A"), good: s.Hex("#5F8A72"),
		},
		dark: tone{
			paper: s.Hex("#1B1E1C"), sheet: s.Hex("#242826"), card: s.Hex("#222624"),
			ink: s.Hex("#DCE1DB"), muted: s.Hex("#8A938C"),
			faint: s.RGBA(220, 225, 219, 0.06), rule: s.RGBA(220, 225, 219, 0.11),
			accent: s.Hex("#8DB59C"), onAccent: s.Hex("#16201A"), danger: s.Hex("#E08A80"), good: s.Hex("#8DB59C"),
		},
		sans: "Geist", mono: "Geist Mono",
		display: "Instrument Serif, Noto Serif SC, Noto Serif CJK SC, Songti SC, SimSun",
		weight:  400, track: -0.005, italic: true,
		round: 1.35, stroke: 1, line: 1, depth: flat,
	},
	{
		// 国风: ink on aged xuan paper, the headlines in a Song face, the
		// numbers in its capitals, the rules doubled as a block-printed
		// book's, a cinnabar seal by the name; the download in indigo
		// under the cinnabar upload, as blue-and-white under a seal. By
		// night the paper turns to an indigo ink.
		id: "guofeng", phoneHead: true, serifLabels: true, seal: "数", numerals: true, double: true,
		name: "Guofeng", zhName: "国风",
		light: tone{
			paper: s.Hex("#EEE5D1"), sheet: s.Hex("#E4D9C1"), card: s.Hex("#F6F0E2"),
			ink: s.Hex("#2B2420"), muted: s.Hex("#8A7B67"),
			faint: s.RGBA(43, 36, 32, 0.07), rule: s.RGBA(43, 36, 32, 0.32),
			accent: s.Hex("#A8322D"), onAccent: s.Hex("#F6EEDC"), danger: s.Hex("#9D2933"), good: s.Hex("#3F7F6B"),
			down: s.Hex("#3D5263"),
		},
		dark: tone{
			paper: s.Hex("#151A20"), sheet: s.Hex("#1D232B"), card: s.Hex("#1B2129"),
			ink: s.Hex("#E9E0CC"), muted: s.Hex("#8F98A0"),
			faint: s.RGBA(233, 224, 204, 0.07), rule: s.RGBA(233, 224, 204, 0.26),
			accent: s.Hex("#C8473C"), onAccent: s.Hex("#F6EEDC"), danger: s.Hex("#E8857A"), good: s.Hex("#73B3A0"),
			down: s.Hex("#8FA9BA"),
		},
		sans:    "Songti SC, STSong, Noto Serif CJK SC, Noto Serif SC, Source Han Serif SC, Geist",
		mono:    "Geist Mono",
		display: "Songti SC, STSong, Noto Serif CJK SC, Noto Serif SC, Source Han Serif SC, SimSun, Instrument Serif",
		weight:  400, track: 0.02, grain: true,
		round: 0.12, stroke: 1, line: 1, depth: flat,
	},
	{
		// Kawaii: the colors of the trans flag, as a girl's stationery.
		// Candy-pink paper by day and a violet night by night; what acts
		// is a pill of the flag's pink, raised on a glow of it; the
		// download drawn in its blue under the pink upload; glows of the
		// two under the page, a heart of its stripes by the name, and
		// the state said with a heart. A rounded face where the system
		// has one.
		id: "trans", phoneHead: true, blush: true, heart: true,
		name: "Kawaii", zhName: "Kawaii",
		light: tone{
			paper: s.Hex("#FFF5F9"), sheet: s.Hex("#FBE6EF"), card: s.Hex("#FFFFFF"),
			ink: s.Hex("#3D2C4E"), muted: s.Hex("#8E7A9E"),
			faint: s.RGBA(61, 44, 78, 0.07), rule: s.RGBA(61, 44, 78, 0.12),
			accent: flagPink, hot: s.Hex("#D6438A"), onAccent: s.Hex("#3D2C4E"),
			danger: s.Hex("#E0475B"), good: s.Hex("#23A58A"),
			down: s.Hex("#3DB8EC"), accent2: flagBlue,
		},
		dark: tone{
			paper: s.Hex("#1D1828"), sheet: s.Hex("#282036"), card: s.Hex("#261E34"),
			ink: s.Hex("#FBEFF6"), muted: s.Hex("#B2A2C4"),
			faint: s.RGBA(251, 239, 246, 0.07), rule: s.RGBA(251, 239, 246, 0.13),
			accent: s.Hex("#F7A6C3"), hot: s.Hex("#FF8DBF"), onAccent: s.Hex("#2A1F36"),
			danger: s.Hex("#FF7A85"), good: s.Hex("#5FD6B8"),
			down: s.Hex("#6FD3FB"), accent2: s.Hex("#6FD3FB"),
		},
		sans:    "Geist",
		mono:    "Geist Mono",
		display: "SF Pro Rounded, Nunito, Quicksand, Varela Round, M PLUS Rounded 1c, Geist",
		weight:  700, track: -0.025,
		round: 1.7, stroke: 1.5, line: 1, depth: puffy,
	},
	{
		// Swiss: the International Typographic Style, a grotesque set bold
		// and tight, black rules on white, one red, no corners.
		id: "swiss", phoneHead: true, name: "Swiss", zhName: "瑞士",
		light: tone{
			paper: s.Hex("#F6F6F4"), sheet: s.Hex("#EBEBE8"), card: s.Hex("#FFFFFF"),
			ink: s.Hex("#111111"), muted: s.Hex("#6F6F6F"),
			faint: s.RGBA(17, 17, 17, 0.1), rule: s.RGBA(17, 17, 17, 0.85),
			accent: s.Hex("#E30613"), onAccent: s.Hex("#FFFFFF"), danger: s.Hex("#A8000E"), good: s.Hex("#00875A"),
		},
		dark: tone{
			paper: s.Hex("#0F0F0F"), sheet: s.Hex("#1B1B1B"), card: s.Hex("#161616"),
			ink: s.Hex("#F5F5F5"), muted: s.Hex("#9A9A9A"),
			faint: s.RGBA(245, 245, 245, 0.1), rule: s.RGBA(245, 245, 245, 0.8),
			accent: s.Hex("#FF3B30"), onAccent: s.Hex("#FFFFFF"), danger: s.Hex("#FF8A80"), good: s.Hex("#34C77B"),
		},
		sans: "Helvetica Neue, Helvetica, Arial, Geist", mono: "Geist Mono",
		display: "Helvetica Neue, Helvetica, Arial, Geist",
		weight:  700, track: -0.045,
		round: 0, stroke: 1, line: 1, depth: flat,
	},
}

// cur is the skin the interface is set in now, and pal its colors.
var (
	cur *skin
	pal *palette
)

// palettes are each skin's, made once: a pair of colors is the window's
// to follow, and a skin's are the same each time.
var palettes = map[*skin]*palette{}

func paletteFor(sk *skin) *palette {
	if p := palettes[sk]; p != nil {
		return p
	}
	p := paletteOf(sk)
	palettes[sk] = p
	return p
}

// skinOf is the skin of id, or the default. Neobrutalism, which the trans
// skin took the place of, is it.
func skinOf(id string) *skin {
	if id == "neo" {
		id = "trans"
	}
	for _, sk := range skins {
		if sk.id == id {
			return sk
		}
	}
	return skins[0]
}

// setSkin sets the interface in the skin of id, for the view made next.
func setSkin(id string) {
	cur = skinOf(id)
	pal = paletteFor(cur)
	sans, mono, serif = cur.sans, cur.mono, cur.display
	point = nil // the chart's dot, shaped in the mono
}

func init() {
	for _, sk := range skins {
		for _, t := range []*tone{&sk.light, &sk.dark} {
			if !t.down.IsSet() {
				t.down = t.ink
			}
			if !t.hot.IsSet() {
				t.hot = t.accent
			}
			if !t.accent2.IsSet() {
				t.accent2 = t.accent
			}
		}
	}
	setSkin("")
}

// background is the window's, before its first frame and at its edges as
// it resizes, in the skin.
func (sk *skin) background() string {
	return "light-dark(" + hex(sk.light.paper) + ", " + hex(sk.dark.paper) + ")"
}

func hex(c s.Color) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// label is the skin's name, in the language shown.
func (sk *skin) label() string {
	if zh {
		return sk.zhName
	}
	return sk.name
}

// pill is the radius of a control of height h: round ends under a puffy
// skin, else the paper's r.
func pill(h, r float32) float32 {
	if cur.depth == puffy {
		return h / 2
	}
	return rad(r)
}

// flagGradient is the flag's pink into its blue, what a puffy skin fills
// what is on with.
var flagGradient = &ui.LinearGradient{Angle: 100, Oklab: true, Stops: []ui.GradientStop{
	{Color: s.LightDark(s.Hex("#F7B3C6"), s.Hex("#F59DC0")), At: 0},
	{Color: s.LightDark(s.Hex("#FFE3EC"), s.Hex("#E9C7F0")), At: 0.5},
	{Color: s.LightDark(s.Hex("#9EDDFB"), s.Hex("#7FD2F8")), At: 1},
}}

// onFill is what is on, in the skin: the accent, or the flag's gradient.
func onFill(p *palette) s.Attr {
	if cur.depth == puffy {
		return s.Of(s.Background(p.accent), ui.GradientFill(flagGradient))
	}
	return s.Background(p.accent)
}

// framed is the skin's frame, if it has one: a puffy skin's soft one of
// the accent.
func framed(p *palette) s.Attr {
	if cur.depth == puffy {
		return s.Of(s.BorderWidth(cur.stroke), s.BorderColor(p.accent.Alpha(0.45)))
	}
	return s.Of()
}

// raised sets an element off the page: by the shadow given, blurred, on
// the paper; by none on a flat skin; by a glow of the accent and a frame
// of it on a puffy one.
func raised(p *palette, sh s.BoxShadow) s.Attr {
	switch cur.depth {
	case soft:
		return s.Shadow(sh)
	case puffy:
		return s.Of(framed(p), s.Shadow(s.BoxShadow{Y: 6, Blur: 22, Color: p.hot.Alpha(0.16)}))
	}
	return s.Of()
}

// brandMark is the mark by the app's name: the accent's square, the
// skin's seal, its character cut out of the accent, or a heart of the
// trans flag.
func brandMark(p *palette, size float32) {
	switch {
	case cur.heart:
		d := size * 0.62
		ui.Box().Style(s.Width(d), s.Height(d), s.Margin(0, 0, 0, 2), s.AlignSelf(s.Center)).Draw(func(pt *ui.Painter, r ui.Rect) {
			drawHeart(pt, r)
		}).Label("♡")
	case cur.seal == "":
		d := size * 7 / 30
		ui.Box().Style(s.Width(d), s.Height(d), s.Background(p.accent))
	default:
		// A seal's: its character in a line cut inside its edge.
		d := max(20, size*0.8)
		ui.Box().Style(s.Width(d), s.Height(d), s.Radius(1.5), s.Padding(d*0.09), s.Background(p.accent),
			s.Margin(0, 0, size*0.05, 3)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(max(0.8, d/28)), s.BorderColor(p.onAccent.Alpha(0.9)), s.Radius(0.5)).Children(func() {
				ui.Text(cur.seal).Style(shownStyle(), s.FontWeight(s.Semibold), s.FontSize(d*0.56), s.LineHeight(1),
					s.TextColor(p.onAccent), s.NoWrap(true))
			})
		})
	}
}

// heart is a heart of the flag, d wide, after a heading.
func heart(d float32) {
	ui.Box().Style(s.Width(d), s.Height(d), s.NoShrink(true), s.Margin(d*0.12, 0, 0, 0)).Draw(func(pt *ui.Painter, r ui.Rect) {
		drawHeart(pt, r)
	}).Label("♡")
}

var heartPath ui.Path

// drawHeart draws a heart filling r, striped as the trans flag is, its
// edge in the flag's deeper pink.
func drawHeart(pt *ui.Painter, r ui.Rect) {
	w, h := r.W, r.H
	x, y := r.X, r.Y
	hp := &heartPath
	*hp = ui.Path{}
	hp.MoveTo(x+w/2, y+h*0.95)
	hp.CubeTo(x+w*0.1, y+h*0.68, x-w*0.02, y+h*0.38, x+w*0.12, y+h*0.17)
	hp.CubeTo(x+w*0.24, y-h*0.01, x+w*0.45, y+h*0.03, x+w/2, y+h*0.2)
	hp.CubeTo(x+w*0.55, y+h*0.03, x+w*0.76, y-h*0.01, x+w*0.88, y+h*0.17)
	hp.CubeTo(x+w*1.02, y+h*0.38, x+w*0.9, y+h*0.68, x+w/2, y+h*0.95)
	hp.Close()
	stripes := [5]s.Color{flagBlue, flagPink, flagWhite, flagPink, flagBlue}
	pt.ClipPath(hp, func() {
		band := h / 5
		for i, c := range stripes {
			pt.Fill(ui.Rect{X: x, Y: y + float32(i)*band - 0.3, W: w, H: band + 0.6}, c, 0)
		}
	})
	pt.StrokePath(hp, max(1, w/14), s.Hex("#E88AA6"))
}

// head is a heading of the phone: its sans, or the skin's display face.
func head[V ui.StringValue](v V, size float32) ui.Element {
	if cur.phoneHead {
		return ui.Text(v).Style(shownStyle(), s.FontSize(size*1.06), s.LetterSpacing(size*cur.track), s.LineHeight(1.15))
	}
	return ui.Text(v).Style(s.FontSize(size), s.FontWeight(650), s.LetterSpacing(-size/60))
}

// skinPicker is the skins, each a swatch of itself in the mode shown: its
// paper, a card on it with its display face and its accent, its corners,
// frame and shadow. A tap sets the interface in it at once. On a phone
// they are cols across; elsewhere they wrap.
func (a *App) skinPicker(p *palette, cols int) {
	tile := func(sk *skin) {
		on := sk == cur
		sp := paletteFor(sk)
		it := ui.Column().Focusable().Role(ui.RoleRadio).Label(sk.label()).Checked(on).Style(
			s.Gap(8), s.Cursor(s.CursorPointer),
		)
		if cols > 0 {
			it.Style(s.Grow(1), s.Basis(0))
		} else {
			it.Style(s.Width(112))
		}
		ring := p.muted.Alpha(0.3) // not the rule, which some skins set in ink
		if on {
			ring = p.hot
		}
		it.Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(76), s.Padding(10), s.Radius(8*max(sk.round, 0.5)),
				s.Background(sp.paper), s.BorderWidth(1+b2f(on)), s.BorderColor(ring),
				s.GroupHover(s.BorderColor(p.muted)), colorsTo).Children(func() {
				in := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(7, 9), s.Gap(4), s.Radius(6*sk.round), s.Background(sp.card))
				switch sk.depth {
				case soft:
					in.Style(s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.12)}))
				case puffy:
					in.Style(s.BorderWidth(sk.stroke), s.BorderColor(sp.accent.Alpha(0.5)),
						s.Shadow(s.BoxShadow{Y: 3, Blur: 8, Color: sp.hot.Alpha(0.22)}))
				default:
					in.Style(s.BorderWidth(1), s.BorderColor(sp.rule))
				}
				in.Children(func() {
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						aa := ui.Text("Aa").Style(s.Font(sk.display), s.FontWeight(s.Weight(sk.weight)), s.FontSize(22), s.LineHeight(1),
							s.LetterSpacing(22*sk.track), s.TextColor(sp.ink), s.NoWrap(true))
						if sk.italic && !zh {
							aa.Style(s.Italic(true))
						}
						if sk.heart {
							ui.Box().Style(s.Width(13), s.Height(13)).Draw(func(pt *ui.Painter, r ui.Rect) { drawHeart(pt, r) })
						}
					})
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						bar := ui.Box().Style(s.Width(14), s.Height(6), s.Radius(3*max(sk.round, 0.3)), s.Background(sp.accent))
						if sk.depth == puffy {
							bar.Style(ui.GradientFill(flagGradient))
						}
						ui.Box().Style(s.Height(sk.line), s.Grow(1), s.Background(sp.rule))
					})
				})
			})
			ink := p.muted
			if on {
				ink = p.ink
			}
			ui.Text(sk.label()).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(ink), s.SingleLine(true))
		})
		it.Group().OnClick(func() {
			if !on {
				mygo.Haptics.Selection()
				a.setSkin(sk.id)
			}
		})
	}
	if cols <= 0 {
		ui.Row().Role(ui.RoleRadioGroup).Label(tr("Skin")).Style(s.Wrap(true), s.Gap(14)).Children(func() {
			for _, sk := range skins {
				tile(sk)
			}
		})
		return
	}
	ui.Column().Role(ui.RoleRadioGroup).Label(tr("Skin")).Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		for i := 0; i < len(skins); i += cols {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
				for j := i; j < i+cols; j++ {
					if j < len(skins) {
						tile(skins[j])
					} else {
						ui.Box().Style(s.Grow(1), s.Basis(0))
					}
				}
			})
		}
	})
}

// The backdrop is what a skin lays on its paper, under everything, as
// part of the root's background: no element over or under the page that
// could take the pointer.
//
// The grain is the fibers of a paper, faint: short strokes laid at
// random, drawn once into a tile of a bitmap that wraps at its edges, so
// that tiles side by side show no seam; a frame draws a few dozen copies
// of one image, not the strokes. The blush is two soft glows, the flag's
// pink and blue, from opposite corners.

const (
	grainPx = 256 // the tile, in pixels
	grainDp = 128 // and as it shows, sharp at twice
)

var grainTiles = map[s.Color]*ui.Bitmap{}

// grainTile is the tile of fibers in ink, made once a color.
func grainTile(ink s.Color, dark bool) *ui.Bitmap {
	if b := grainTiles[ink]; b != nil {
		return b
	}
	img := image.NewNRGBA(image.Rect(0, 0, grainPx, grainPx))
	alpha := make([]float32, grainPx*grainPx)
	plot := func(x, y, a float32) { // a dab, its coverage shared among four pixels
		x0, y0 := float32(math.Floor(float64(x))), float32(math.Floor(float64(y)))
		fx, fy := x-x0, y-y0
		for _, d := range [4]struct {
			dx, dy int
			w      float32
		}{
			{0, 0, (1 - fx) * (1 - fy)}, {1, 0, fx * (1 - fy)}, {0, 1, (1 - fx) * fy}, {1, 1, fx * fy},
		} {
			px := (int(x0) + d.dx + grainPx) % grainPx
			py := (int(y0) + d.dy + grainPx) % grainPx
			k := py*grainPx + px
			alpha[k] = min(1, alpha[k]+a*d.w)
		}
	}
	seed := uint32(0x9E3779B9)
	rnd := func() float32 { // xorshift: the same fibers each time
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return float32(seed%10000) / 10000
	}
	scale := float32(grainPx) / grainDp
	fiber, fleck := float32(0.036), float32(0.06)
	if dark {
		fiber, fleck = 0.024, 0.04
	}
	n := grainDp * grainDp / 260
	for range n {
		x, y := rnd()*grainPx, rnd()*grainPx
		l := (2 + rnd()*7) * scale
		a := rnd()*1.2 - 0.6 // the fibers lie mostly one way, as a sheet's
		w := 0.6 + rnd()*0.5
		dx, dy := float32(math.Cos(float64(a))), float32(math.Sin(float64(a)))
		for t := float32(0); t < l; t += 0.5 {
			plot(x+dx*t, y+dy*t, fiber*w)
		}
	}
	for range n / 14 {
		x, y := rnd()*grainPx, rnd()*grainPx
		d := (0.8 + rnd()*1.4) * scale
		for yy := float32(0); yy < d; yy += 0.5 {
			for xx := float32(0); xx < d; xx += 0.5 {
				if (xx-d/2)*(xx-d/2)+(yy-d/2)*(yy-d/2) <= d*d/4 {
					plot(x+xx, y+yy, fleck/4)
				}
			}
		}
	}
	for k, a := range alpha {
		img.Pix[k*4], img.Pix[k*4+1], img.Pix[k*4+2], img.Pix[k*4+3] = ink.R, ink.G, ink.B, uint8(a*255+0.5)
	}
	b := ui.NewBitmap(img)
	grainTiles[ink] = b
	return b
}

// drawBackdrop paints the skin's backdrop over r, the root's box.
func drawBackdrop(pt *ui.Painter, r ui.Rect) {
	sk := cur
	dark := pt.Theme().Dark
	switch {
	case sk.grain:
		ink := sk.light.ink
		if dark {
			ink = sk.dark.ink
		}
		tile := grainTile(ink, dark)
		for y := r.Y; y < r.Y+r.H; y += grainDp {
			for x := r.X; x < r.X+r.W; x += grainDp {
				pt.Image(tile, ui.Rect{X: x, Y: y, W: grainDp, H: grainDp}, ui.FillBox)
			}
		}
	case sk.blush:
		pink, blue := s.RGBA(247, 168, 196, 0.30), s.RGBA(91, 206, 250, 0.22)
		if dark {
			pink, blue = s.RGBA(247, 120, 180, 0.16), s.RGBA(91, 190, 250, 0.12)
		}
		rr := max(r.W, r.H) * 0.75
		pt.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.95, Y: 0.02}, Radius: rr,
			Stops: []ui.GradientStop{{Color: pink, At: 0}, {Color: pink.Alpha(0), At: 1}}}, 0)
		pt.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: 0.02, Y: 1}, Radius: rr,
			Stops: []ui.GradientStop{{Color: blue, At: 0}, {Color: blue.Alpha(0), At: 1}}}, 0)
	}
}

// primaryButton is the button of the act a view is for, in the accent;
// under a puffy skin a pill of the flag's colors.
func primaryButton[V ui.StringValue](label V) ui.Element {
	b := ui.PrimaryButton(label)
	if cur.depth == puffy {
		p := pal
		b.Style(ui.GradientFill(flagGradient), s.TextColor(p.onAccent), s.Radius(999), s.Padding(0, 16),
			s.BorderWidth(cur.stroke), s.BorderColor(p.hot.Alpha(0.35)),
			s.Shadow(s.BoxShadow{Y: 3, Blur: 10, Color: p.hot.Alpha(0.25)}),
			s.Hover(s.Shadow(s.BoxShadow{Y: 5, Blur: 14, Color: p.hot.Alpha(0.32)}), s.Y(-1)),
			s.Pressed(s.Scale(0.97)), snappy)
	}
	return b
}

// button is a plain button, a pill under a puffy skin.
func button[V ui.StringValue](label V) ui.Element {
	b := ui.Button(label)
	if cur.depth == puffy {
		b.Style(s.Radius(999), s.Padding(0, 14), s.BorderColor(pal.accent.Alpha(0.6)), s.Pressed(s.Scale(0.97)), snappy)
	}
	return b
}
