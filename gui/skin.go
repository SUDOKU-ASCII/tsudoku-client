package gui

import (
	"fmt"
	"image"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// A skin is a school of design the interface is set in: its palettes, light
// and dark, its type, and how its surfaces stand off the page. The layout
// is the same in each; what it is drawn with is not.

type skin struct {
	id, name, zhName string
	light, dark      palette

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

	round  float32 // the radii, as many times the paper's
	stroke float32 // the border of what is framed: a card, a dialog, the switch
	line   float32 // a rule's thickness
	depth  depth   // how surfaces stand off the page
}

type depth int

const (
	soft depth = iota // a blurred shadow, faint
	flat              // none: rules and tones divide
	hard              // a shadow of ink, set off and unblurred, under a frame
)

// skins are those the settings offer, the first the default.
var skins = []*skin{
	{
		id: "paper", name: "Paper", zhName: "纸本",
		light: palette{
			paper: ui.Hex("#F4F2EC"), sheet: ui.Hex("#EAE7DF"), card: ui.Hex("#FCFBF8"),
			ink: ui.Hex("#121211"), muted: ui.Hex("#74726B"),
			faint: ui.RGBA(18, 18, 17, 0.08), rule: ui.RGBA(18, 18, 17, 0.16),
			accent: ui.Hex("#FF4D00"), onAccent: ui.Hex("#121211"), danger: ui.Hex("#C8281E"), good: ui.Hex("#2E9E5B"),
		},
		dark: palette{
			paper: ui.Hex("#22211E"), sheet: ui.Hex("#2C2B27"), card: ui.Hex("#2B2A26"),
			ink: ui.Hex("#EDEBE5"), muted: ui.Hex("#9B998F"),
			faint: ui.RGBA(237, 235, 229, 0.07), rule: ui.RGBA(237, 235, 229, 0.15),
			accent: ui.Hex("#FF5A14"), onAccent: ui.Hex("#121211"), danger: ui.Hex("#FF6B5E"), good: ui.Hex("#3DBE73"),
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
		light: palette{
			paper: ui.Hex("#FAFAFA"), sheet: ui.Hex("#EFEFEF"), card: ui.Hex("#FFFFFF"),
			ink: ui.Hex("#0A0A0A"), muted: ui.Hex("#6E6E6E"),
			faint: ui.RGBA(10, 10, 10, 0.07), rule: ui.RGBA(10, 10, 10, 0.14),
			accent: ui.Hex("#0A0A0A"), onAccent: ui.Hex("#FAFAFA"), danger: ui.Hex("#9E2B25"), good: ui.Hex("#0A0A0A"),
			down: ui.Hex("#8A8A8A"),
		},
		dark: palette{
			paper: ui.Hex("#0B0B0B"), sheet: ui.Hex("#171717"), card: ui.Hex("#151515"),
			ink: ui.Hex("#F2F2F2"), muted: ui.Hex("#8E8E8E"),
			faint: ui.RGBA(242, 242, 242, 0.07), rule: ui.RGBA(242, 242, 242, 0.14),
			accent: ui.Hex("#F2F2F2"), onAccent: ui.Hex("#0B0B0B"), danger: ui.Hex("#E58C84"), good: ui.Hex("#F2F2F2"),
			down: ui.Hex("#5C5C5C"),
		},
		sans: "Geist", mono: "Geist Mono", display: "Geist",
		weight: 600, track: -0.04,
		round: 0.6, stroke: 1, line: 1, depth: flat,
	},
	{
		// Quiet: the contrast lowered, a sage for what is live, corners
		// rounder, nothing raised.
		id: "quiet", phoneHead: true, name: "Quiet", zhName: "安静",
		light: palette{
			paper: ui.Hex("#EEF0EA"), sheet: ui.Hex("#E3E7DF"), card: ui.Hex("#F7F8F4"),
			ink: ui.Hex("#2B302C"), muted: ui.Hex("#7D857E"),
			faint: ui.RGBA(43, 48, 44, 0.06), rule: ui.RGBA(43, 48, 44, 0.11),
			accent: ui.Hex("#5F8A72"), hot: ui.Hex("#4D7560"), onAccent: ui.Hex("#F7F8F4"), danger: ui.Hex("#B5524A"), good: ui.Hex("#5F8A72"),
		},
		dark: palette{
			paper: ui.Hex("#1B1E1C"), sheet: ui.Hex("#242826"), card: ui.Hex("#222624"),
			ink: ui.Hex("#DCE1DB"), muted: ui.Hex("#8A938C"),
			faint: ui.RGBA(220, 225, 219, 0.06), rule: ui.RGBA(220, 225, 219, 0.11),
			accent: ui.Hex("#8DB59C"), onAccent: ui.Hex("#16201A"), danger: ui.Hex("#E08A80"), good: ui.Hex("#8DB59C"),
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
		light: palette{
			paper: ui.Hex("#EEE5D1"), sheet: ui.Hex("#E4D9C1"), card: ui.Hex("#F6F0E2"),
			ink: ui.Hex("#2B2420"), muted: ui.Hex("#8A7B67"),
			faint: ui.RGBA(43, 36, 32, 0.07), rule: ui.RGBA(43, 36, 32, 0.32),
			accent: ui.Hex("#A8322D"), onAccent: ui.Hex("#F6EEDC"), danger: ui.Hex("#9D2933"), good: ui.Hex("#3F7F6B"),
			down: ui.Hex("#3D5263"),
		},
		dark: palette{
			paper: ui.Hex("#151A20"), sheet: ui.Hex("#1D232B"), card: ui.Hex("#1B2129"),
			ink: ui.Hex("#E9E0CC"), muted: ui.Hex("#8F98A0"),
			faint: ui.RGBA(233, 224, 204, 0.07), rule: ui.RGBA(233, 224, 204, 0.26),
			accent: ui.Hex("#C8473C"), onAccent: ui.Hex("#F6EEDC"), danger: ui.Hex("#E8857A"), good: ui.Hex("#73B3A0"),
			down: ui.Hex("#8FA9BA"),
		},
		sans:    "Songti SC, STSong, Noto Serif CJK SC, Noto Serif SC, Source Han Serif SC, Geist",
		mono:    "Geist Mono",
		display: "Songti SC, STSong, Noto Serif CJK SC, Noto Serif SC, Source Han Serif SC, SimSun, Instrument Serif",
		weight:  400, track: 0.02, grain: true,
		round: 0.12, stroke: 1, line: 1, depth: flat,
	},
	{
		// Neobrutalism: the page left calm, a neutral paper and soft rules;
		// what acts framed in black over a shadow of ink set off and
		// unblurred, filled with one loud pink that black is set on; a
		// grotesque at its heaviest. Pink too pale to be read as text is
		// a magenta there.
		id: "neo", phoneHead: true, name: "Neobrutalism", zhName: "新粗野",
		light: palette{
			paper: ui.Hex("#F4F4F0"), sheet: ui.Hex("#FFFFFF"), card: ui.Hex("#FFFFFF"),
			ink: ui.Hex("#000000"), muted: ui.Hex("#5C5C57"),
			faint: ui.RGBA(0, 0, 0, 0.1), rule: ui.RGBA(0, 0, 0, 0.22),
			accent: ui.Hex("#FF90E8"), hot: ui.Hex("#C4199C"), onAccent: ui.Hex("#000000"),
			danger: ui.Hex("#E0201E"), good: ui.Hex("#13866F"),
		},
		dark: palette{
			paper: ui.Hex("#121212"), sheet: ui.Hex("#1F1F1F"), card: ui.Hex("#1C1C1C"),
			ink: ui.Hex("#F4F4F0"), muted: ui.Hex("#A3A39C"),
			faint: ui.RGBA(244, 244, 240, 0.1), rule: ui.RGBA(244, 244, 240, 0.22),
			accent: ui.Hex("#FF90E8"), onAccent: ui.Hex("#000000"),
			danger: ui.Hex("#FF6B5E"), good: ui.Hex("#3DDCB0"),
		},
		sans: "Geist", mono: "Geist Mono", display: "Geist",
		weight: 800, track: -0.045,
		round: 0.5, stroke: 2, line: 1, depth: hard,
	},
	{
		// Swiss: the International Typographic Style, a grotesque set bold
		// and tight, black rules on white, one red, no corners.
		id: "swiss", phoneHead: true, name: "Swiss", zhName: "瑞士",
		light: palette{
			paper: ui.Hex("#F6F6F4"), sheet: ui.Hex("#EBEBE8"), card: ui.Hex("#FFFFFF"),
			ink: ui.Hex("#111111"), muted: ui.Hex("#6F6F6F"),
			faint: ui.RGBA(17, 17, 17, 0.1), rule: ui.RGBA(17, 17, 17, 0.85),
			accent: ui.Hex("#E30613"), onAccent: ui.Hex("#FFFFFF"), danger: ui.Hex("#A8000E"), good: ui.Hex("#00875A"),
		},
		dark: palette{
			paper: ui.Hex("#0F0F0F"), sheet: ui.Hex("#1B1B1B"), card: ui.Hex("#161616"),
			ink: ui.Hex("#F5F5F5"), muted: ui.Hex("#9A9A9A"),
			faint: ui.RGBA(245, 245, 245, 0.1), rule: ui.RGBA(245, 245, 245, 0.8),
			accent: ui.Hex("#FF3B30"), onAccent: ui.Hex("#FFFFFF"), danger: ui.Hex("#FF8A80"), good: ui.Hex("#34C77B"),
		},
		sans: "Helvetica Neue, Helvetica, Arial, Geist", mono: "Geist Mono",
		display: "Helvetica Neue, Helvetica, Arial, Geist",
		weight:  700, track: -0.045,
		round: 0, stroke: 1, line: 1, depth: flat,
	},
}

// cur is the skin the interface is set in now.
var cur = skins[0]

// skinOf is the skin of id, or the default.
func skinOf(id string) *skin {
	for _, s := range skins {
		if s.id == id {
			return s
		}
	}
	return skins[0]
}

// setSkin sets the interface in the skin of id, at the next frame.
func setSkin(id string) {
	cur = skinOf(id)
	sans, mono, serif = cur.sans, cur.mono, cur.display
	point = nil // the chart's dot, shaped in the mono
}

func init() {
	for _, s := range skins {
		for _, p := range []*palette{&s.light, &s.dark} {
			if p.down.A == 0 {
				p.down = p.ink
			}
			if p.hot.A == 0 {
				p.hot = p.accent
			}
		}
		s.dark.dark = true
	}
	setSkin("")
}

// background is the window's, before its first frame and at its edges as
// it resizes, in the skin.
func (s *skin) background() string {
	return "light-dark(" + hex(s.light.paper) + ", " + hex(s.dark.paper) + ")"
}

func hex(c ui.Color) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// rad is a radius of the paper's, in the skin.
func rad(r float32) float32 { return r * cur.round }

// name is the skin's, in the language shown.
func (s *skin) label() string {
	if zh {
		return s.zhName
	}
	return s.name
}

// brandMark is the mark by the app's name: the accent's square, or the
// skin's seal, its character cut out of the accent.
func brandMark(c *ui.Context, p *palette, size float32) {
	if cur.seal == "" {
		d := size * 7 / 30
		b := ui.Box(c).Size(d, d).Background(p.accent)
		if cur.depth == hard { // a block of it, framed, over its shadow
			d = size * 0.36
			b.Size(d, d).Border(cur.stroke, p.ink).Shadow(2, 2, 0, 0, p.ink).Margin(0, 0, 0, 2)
		}
		return
	}
	// A seal's: its character in a line cut inside its edge.
	d := max(20, size*0.8)
	ui.Box(c).Size(d, d).Radius(1.5).Padding(d*0.09).Background(p.accent).Margin(0, 0, size*0.05, 3).Children(func() {
		ui.Box(c).Fill().Center().Border(max(0.8, d/28), p.onAccent.Alpha(0.9)).Radius(0.5).Children(func() {
			shown(ui.Text(c, cur.seal)).FontWeight(600).FontSize(d * 0.56).LineHeight(1).TextColor(p.onAccent).NoWrap()
		})
	})
}

// head is a heading of the phone: its sans, or the skin's display face.
func head(c *ui.Context, s string, size float32) ui.Element {
	if cur.phoneHead {
		return shown(ui.Text(c, s)).FontSize(size * 1.06).LetterSpacing(size * cur.track)
	}
	return ui.Text(c, s).FontSize(size).FontWeight(650).LetterSpacing(-size / 60)
}

// framed gives el the skin's frame, if it has one: neobrutalism's border
// of ink.
func framed(el ui.Element, p *palette) ui.Element {
	if cur.depth == hard {
		el.Border(cur.stroke, p.ink)
	}
	return el
}

// raised sets el off the page by its shadow: as given, blurred, on the
// paper; none on a flat skin; under neobrutalism, its frame and a shadow
// of ink set off by off points.
func raised(el ui.Element, p *palette, off float32, sx, sy, blur float32, col ui.Color) ui.Element {
	switch cur.depth {
	case soft:
		el.Shadow(sx, sy, blur, 0, col)
	case hard:
		el.Border(cur.stroke, p.ink).Shadow(off, off, 0, 0, p.ink)
	}
	return el
}

// skinPicker is the skins, each a swatch of itself in the mode shown: its
// paper, a card on it with its display face and its accent, its corners,
// frame and shadow. A tap sets the interface in it at once. On a phone
// they are cols across; elsewhere they wrap.
func (a *App) skinPicker(c *ui.Context, p *palette, cols int) {
	tile := func(s *skin) {
		on := s == cur
		sp := &s.light
		if p.dark {
			sp = &s.dark
		}
		it := ui.Column(c.Key(s.id)).Gap(8).Cursor(ui.CursorPointer).Focusable().
			Role(ui.RoleRadio).Label(s.label()).Checked(on)
		if cols > 0 {
			it.Grow(1).Basis(0)
		} else {
			it.Width(112)
		}
		ring := p.muted.Alpha(0.3) // not the rule, which some skins set in ink
		if on {
			ring = p.hot
		} else if it.Hovered() || it.Pressed() {
			ring = p.muted
		}
		it.Children(func() {
			sw := ui.Box(c).FillWidth().Height(76).Padding(10).Radius(rad(8)).Background(sp.paper).
				Border(1+b2f(on), it.AnimateColor("ring", ring, ui.Snappy))
			sw.Children(func() {
				in := ui.Column(c).Fill().Padding(7, 9).Gap(4).Radius(6 * s.round).Background(sp.card)
				switch s.depth {
				case soft:
					in.Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.12))
				case hard:
					in.Border(s.stroke, sp.ink).Shadow(3, 3, 0, 0, sp.ink)
				default:
					in.Border(1, sp.rule)
				}
				in.Children(func() {
					aa := ui.Text(c, "Aa").Font(s.display).FontWeight(s.weight).FontSize(22).LineHeight(1).
						LetterSpacing(22 * s.track).TextColor(sp.ink).NoWrap()
					if s.italic && !zh {
						aa.Italic()
					}
					ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(14, 6).Radius(3 * s.round).Background(sp.accent)
						ui.Box(c).Height(s.line).Grow(1).Background(sp.rule)
					})
				})
			})
			ink := p.muted
			if on {
				ink = p.ink
			}
			ui.Text(c, s.label()).FontSize(12.5).FontWeight(500).TextColor(ink).SingleLine()
		})
		if it.Clicked() && !on {
			mygo.Haptics.Selection()
			a.setSkin(s.id)
		}
	}
	if cols <= 0 {
		ui.Row(c.Key("skins")).Role(ui.RoleRadioGroup).Label(tr("Skin")).Wrap().Gap(14).Children(func() {
			for _, s := range skins {
				tile(s)
			}
		})
		return
	}
	ui.Column(c.Key("skins")).Role(ui.RoleRadioGroup).Label(tr("Skin")).FillWidth().Gap(14).Children(func() {
		for i := 0; i < len(skins); i += cols {
			ui.Row(c.Key(i)).FillWidth().Gap(12).Children(func() {
				for j := i; j < i+cols; j++ {
					if j < len(skins) {
						tile(skins[j])
					} else {
						ui.Box(c.Key(j)).Grow(1).Basis(0)
					}
				}
			})
		}
	})
}

// The grain is the fibers of a paper, faint: short strokes laid at
// random, drawn once into a tile of a bitmap that wraps at its edges, so
// that tiles side by side show no seam. The window's root paints the tiles
// as part of its background: no element over or under the page that could
// take the pointer, and a frame draws a few dozen copies of one image,
// not the strokes.

const (
	grainPx = 256 // the tile, in pixels
	grainDp = 128 // and as it shows, sharp at twice
)

var grainTiles = map[ui.Color]*ui.Bitmap{}

// grainTile is the tile of fibers in ink, made once a color.
func grainTile(ink ui.Color, dark bool) *ui.Bitmap {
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

// paperGrain paints the skin's grain, if it has one, as part of the
// root's background.
func paperGrain(c *ui.Context, p *palette) {
	if !cur.grain {
		return
	}
	tile := grainTile(p.ink, p.dark)
	c.Root().Draw(func(pt *ui.Painter, r ui.Rect) {
		for y := r.Y; y < r.Y+r.H; y += grainDp {
			for x := r.X; x < r.X+r.W; x += grainDp {
				pt.Image(tile, ui.Rect{X: x, Y: y, W: grainDp, H: grainDp}, ui.FillBox)
			}
		}
	})
}

// primaryButton is the button of the act a view is for, in the accent;
// under neobrutalism framed in ink over its shadow, as what acts is.
func primaryButton(c *ui.Context, label string) ui.Element {
	b := ui.PrimaryButton(c, label)
	if cur.depth == hard {
		ink := look(c).ink
		b.Border(cur.stroke, ink).Shadow(2, 2, 0, 0, ink)
	}
	return b
}
