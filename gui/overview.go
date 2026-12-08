package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The overview reads as a page: the state in a headline, the switch beside
// it, the traffic of the last two minutes, and a sudoku solved a cell a
// second.

const probeURL = "https://www.gstatic.com/generate_204"

func (a *App) overview(p *palette) {
	cls := a.v.cls
	c := ui.Current()
	size, safe := c.Size(), c.SafeArea()
	// A page that scrolls fills the screen at least, the chart taking the
	// room left.
	fill := s.MinHeight(func() s.Length {
		in := safe.Get()
		return s.Px(max(0, size.Get().Height-in.Top-in.Bottom))
	})
	switch {
	case cls.short:
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(12, 24, 10), fill).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
						ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
							label(titled(1, tr("Status")), p.muted)
							dot(p)
							a.subline(p)
						})
						a.headline(p, 40)
					})
					a.bigSwitch(p, 88, 44)
				})
				ui.Box().Style(s.Height(8))
				hairline(p)
				ui.Row().Style(s.Gap(24), s.Padding(10, 0, 6), s.Align(s.Stretch), s.Grow(1), s.MinHeight(9*13+40)).Children(func() {
					a.traffic(p, 92)
					a.grid(p, 9*13, true)
				})
				hairline(p)
				a.statsRow(p, 8, 20, 9.5, true)
				hairline(p)
				a.controls(p, 12)
			})
		})
	case cls.medium:
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(36, 36, 24), fill).Children(func() {
				ui.Row().Style(s.Align(s.End), s.Gap(20)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(12)).Children(func() {
						label(titled(1, tr("Status")), p.muted)
						a.headline(p, 68)
						a.subline(p)
					})
					a.bigSwitch(p, 100, 52)
				})
				ui.Box().Style(s.Height(20))
				hairline(p)
				ui.Box().Style(s.Padding(14, 0)).Children(func() { a.controls(p, 0) })
				hairline(p)
				ui.Column().Style(s.Grow(1), s.MinHeight(220), s.Padding(20, 0, 12)).Children(func() {
					a.traffic(p, 168)
				})
				hairline(p)
				ui.Row().Style(s.Padding(18, 0, 4), s.Align(s.Stretch)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Padding(0, 28, 0, 0)).Children(func() {
						a.statsGrid(p, 28)
					})
					ui.Box().Style(s.Width(1), s.Background(p.rule))
					ui.Column().Style(s.Padding(0, 0, 0, 28)).Children(func() {
						a.grid(p, 9*21, true)
					})
				})
			})
		})
	default:
		topPad, headGap, afterHead, midPad, minChart, statsPad, ctlPad := float32(56), float32(14), float32(24), float32(20), float32(120), float32(16), float32(16)
		if mobile {
			topPad = 36
		} else if cls.low {
			// Keep all sections and bottom controls unclipped down to MinHeight (580).
			topPad, headGap, afterHead, midPad, minChart, statsPad, ctlPad = 40, 10, 16, 14, 96, 12, 12
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(topPad, 48, 24)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Gap(24)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(headGap)).Children(func() {
					label(titled(1, tr("Status")), p.muted)
					a.headline(p, 80)
					a.subline(p)
				})
				a.bigSwitch(p, 100, 52)
			})
			ui.Box().Style(s.Height(afterHead))
			hairline(p)
			ui.Row().Style(s.Gap(40), s.Padding(midPad, 0), s.Align(s.Stretch), s.Grow(1), s.MinHeight(0)).Children(func() {
				a.traffic(p, minChart)
				a.grid(p, 0, false)
			})
			hairline(p)
			a.statsRow(p, statsPad, 26, 10, false)
			hairline(p)
			a.controls(p, ctlPad)
		})
	}
}

// headlines are the state, said; a skin with a heart says it with one.
var headlines = [...]string{idle: "Offline.", starting: "Connecting…", running: "Connected."}

func headlineOf(ph phase) string {
	h := tr(headlines[ph])
	if cur.heart && ph != starting {
		h = strings.TrimSuffix(h, ".")
	}
	return h
}

// swap is how one headline gives way to the next: through a blur, the old
// rising out as the new rises in.
var swap = s.Of(
	ui.Animate(&ui.Transition{Animation: ui.Smooth, AfterExits: false}),
	s.Enter(s.Y(14), s.Opacity(0), s.Blur(6)),
	s.Exit(s.Y(-14), s.Opacity(0), s.Blur(6)),
)

// headline is the state in the display face, sz high.
func (a *App) headline(p *palette, sz float32) {
	h := sz * 78 / 80
	if zh {
		h = sz * 94 / 80 // its glyphs fill the em
	}
	ui.Box().Style(s.Height(h)).Children(func() {
		ui.DynamicOn(a.phase, func(ph phase) {
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Align(s.Center), s.Gap(sz*0.14), swap).Children(func() {
				t := display(headlineOf(ph), sz).Style(s.NoWrap(true))
				if ph == starting {
					t.Style(slant(), s.TextColor(p.muted))
				} else if cur.heart {
					heart(sz * 0.5)
				}
			})
		})
	})
}

// sublineKey is what the subline is made of.
type sublineKey struct {
	node, failed, running bool
}

// subline is the node, its server and its latency, or why it failed.
func (a *App) subline(p *palette) {
	key := func() sublineKey {
		ph := a.phase()
		return sublineKey{node: a.node() != nil, failed: a.ses.err != "", running: ph == running}
	}
	ui.Row().Style(s.Gap(10), s.Height(20), s.Align(s.Center), s.Shrink(1), s.MinWidth(0)).Children(func() {
		ui.DynamicOn(key, func(k sublineKey) {
			if !k.node {
				ui.Text(tr("Add a node to begin →")).Style(s.FontSize(14), s.TextColor(p.hot), s.Cursor(s.CursorPointer),
					s.Hover(s.Underline(true))).OnClick(func() { a.goTo(pageNodes) })
				return
			}
			name := func() string {
				if n := a.node(); n != nil {
					return n.Name
				}
				return ""
			}
			server := func() string {
				if n := a.node(); n != nil {
					return n.Config.Server
				}
				return ""
			}
			pick := ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Shrink(1), s.MinWidth(0))
			if mobile {
				pick.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
					mygo.Haptics.Selection()
					a.goTo(pageNodes)
				})
			}
			pick.Children(func() {
				ui.Text(name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.SingleLine(true))
				dot(p)
				ui.Text(server).Style(monoStyle(12, p.muted), s.SingleLine(true), s.Shrink(1))
			})
			if k.failed {
				dot(p)
				ui.Text(func() string { a.t.state.Get(); return tr(a.ses.err) }).
					Style(s.FontSize(13), s.TextColor(p.danger), s.SingleLine(true), s.Shrink(1))
				return
			}
			if !k.running {
				return
			}
			dot(p)
			a.latencyNow(p).Tooltip(tr("Test the latency again"))
		})
	})
}

// latencyNow is the latency through the node in use, which a click tests
// again.
func (a *App) latencyNow(p *palette) ui.Element {
	type lat struct {
		wait, fail bool
		ms         int
	}
	at := func() lat {
		a.t.state.Get()
		d := a.ses.delay
		switch {
		case a.ses.delaying || d == nil:
			return lat{wait: true}
		case d.Error != "":
			return lat{fail: true}
		}
		return lat{ms: d.MS}
	}
	return ui.Row().Style(s.Gap(4), s.Cursor(s.CursorPointer)).Children(func() {
		ui.DynamicOn(at, func(l lat) {
			switch {
			case l.wait:
				ui.Text("— ms").Style(monoStyle(12, p.muted), breathe(0.4))
			case l.fail:
				ui.Text(tr("timed out")).Style(monoStyle(12, p.danger))
			default:
				ui.Text(strconv.Itoa(l.ms) + " ms").Style(monoStyle(12, p.hot))
			}
		})
	}).OnClick(a.probe)
}

// probe tests the latency through the node.
func (a *App) probe() {
	if a.ses.phase == running && !a.ses.delaying {
		a.ses.delaying = true
		a.ses.send(ctl.Command{Delay: probeURL})
		a.changed()
	}
}

// traffic is the speeds now and the chart of the last two minutes.
func (a *App) traffic(p *palette, minH float32) {
	gap := float32(14)
	if minH < 110 {
		gap = 8
	}
	ui.Column().Style(s.Grow(1), s.Gap(gap), s.MinWidth(0)).Children(func() {
		ui.Row().Style(s.Gap(22), s.Align(s.Baseline)).Children(func() {
			label(tr("Traffic"), p.muted).Style(s.Grow(1))
			speed(p, "arrow-down", func() float32 { return a.sample0().down }, p.ink, true)
			speed(p, "arrow-up", func() float32 { return a.sample0().up }, p.hot, true)
		})
		a.chart(p, minH, true)
	})
}

// speed is a speed, its unit beside it.
func speed(p *palette, ic string, v func() float32, col s.Color, roll bool) {
	ui.Row().Style(s.Gap(5), s.Align(s.Baseline)).Children(func() {
		ui.Icon(icon[ic]).Style(s.FontSize(12), s.TextColor(col), s.Margin(0, 0, -1, 0))
		f := ui.Text(func() string { n, _ := rate(float64(v())); return n }).Style(figureStyle(18))
		if roll && !mobile {
			f.ContentTransition(ui.ContentTransition{Numeric: true})
		}
		ui.Text(func() string { _, u := rate(float64(v())); return u }).Style(monoStyle(10, p.muted))
	})
}

// chart is the matrix of the last seconds, at least minH high, with its
// scale and the seconds ago if axes.
func (a *App) chart(p *palette, minH float32, axes bool) {
	top := ui.AnimateTo(func() float32 {
		a.t.traffic.Get()
		peak := float32(0)
		for i := range span {
			v := a.ses.rate.last(i)
			peak = max(peak, v.up, v.down)
		}
		return 3 * step(peak/3)
	}, ui.Smooth)
	box := ui.Box().Style(s.Grow(1), s.MinHeight(minH)).Draw(func(pt *ui.Painter, r ui.Rect) {
		if axes {
			a.drawTraffic(pt, r, p, top.Peek())
		} else {
			a.dots(pt, r, p, top.Peek())
		}
	})
	ui.Effect(func() {
		a.t.traffic.Get()
		top.Get()
		box.Repaint()
	})
}

// span is the seconds the chart's scale looks back on.
const span = 120

// pitch is the distance between the dots of the chart, both ways.
const pitch = 7

// point is the glyph of the chart, shaped once a skin.
var (
	point  []ui.Glyph
	pointM ui.FontMetrics
)

// dots draws a matrix of dots over r, the newest second in the right
// column: download in ink, upload in the accent over it from the floor,
// the dots above them faint. A dot is lit when the second fills half
// of it, the floor's by any upload. The rows are a multiple of three, for
// the scale's thirds.
func (a *App) dots(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	if point == nil {
		font := ui.Font{Family: mono, Size: 15, Weight: 700}
		point, pointM = ui.Shape("·", font), font.Metrics()
	}
	if len(point) == 0 || top <= 0 {
		return
	}
	g := point[0]
	cols, rows := int(r.W/pitch), int(r.H/pitch)/3*3
	x0 := r.X + r.W - float32(cols)*pitch + (pitch-g.Advance)/2 - g.X
	y0 := r.Y + r.H - (pitch-pointM.Ascent+pointM.Descent)/2 // the bottom row's baseline
	n := min(a.ses.rate.n, cols)
	faint := p.ink.Alpha(0.07)
	for col := range cols {
		var v sample
		if i := cols - 1 - col; i < n {
			v = a.ses.rate.last(i)
		}
		d := v.down / top * float32(rows)
		u := v.up / top * float32(rows)
		h := max(d, u)
		x := x0 + float32(col)*pitch
		for row := range rows {
			k := faint
			switch {
			case float32(row)+0.5 < u, row == 0 && u > 0:
				k = p.hot
			case float32(row)+0.5 < h:
				k = p.down
			}
			pt.Glyphs(point, x, y0-float32(row)*pitch, k)
		}
	}
}

// drawTraffic draws the last seconds as a matrix of dots, the scale's
// thirds at its left, the seconds ago under it every half minute.
func (a *App) drawTraffic(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	small := s.Of(s.Font(mono), s.FontSize(9))
	r.H -= 20 // the seconds
	var scale [3]string
	gutter := float32(0)
	for i := range scale {
		n, u := rate(float64(top) * float64(i+1) / 3)
		scale[i] = n + " " + u
		gutter = max(gutter, pt.ShapeText(scale[i], small, 0).Width+14)
	}
	rows := int(r.H/pitch) / 3 * 3
	for i, t := range scale {
		l := pt.ShapeText(t, small, 0)
		y := r.Y + r.H - (float32(rows*(i+1)/3)-0.5)*pitch // the third's top row
		pt.Text(l, r.X+gutter-14-l.Width, y-l.Height/2, p.muted)
	}
	r.X, r.W = r.X+gutter, r.W-gutter
	a.dots(pt, r, p, top)
	cols := int(r.W / pitch)
	x0 := r.X + r.W - float32(cols)*pitch
	for ago := 30; ago < cols; ago += 30 {
		x := x0 + (float32(cols-1-ago)+0.5)*pitch
		l := pt.ShapeText("−"+strconv.Itoa(ago)+"s", small, 0)
		pt.Text(l, x-l.Width/2, r.Y+r.H+8, p.muted)
	}
}

// step is the least of 1, 2 and 5 times a power of 1024 or of ten in
// between, at least v and 4 KB/s: a step of the chart's scale that labels
// as a round figure.
func step(v float32) float32 {
	unit := float32(1)
	for v > 1000*unit {
		unit *= 1024
	}
	for _, m := range []float32{1, 2, 5, 10, 20, 50, 100, 200, 500, 1000} {
		if s := m * unit; s >= v && s >= 4<<10 {
			return s
		}
	}
	return 1024 * unit
}

// grid is a sudoku solved a cell a second while connected: the clues
// set in ink, the digits found muted, the newest in the accent, a slip in
// red till it is put right. side fixes its size; else the board and its
// key take the height left to them, the cells up to 24 points.
func (a *App) grid(p *palette, side float32, fixed bool) {
	w := float32(9 * 24)
	if fixed {
		w = side
	}
	ui.Column().Style(s.Width(w), s.Gap(14), s.NoShrink(true)).Children(func() {
		label(tr("Puzzle"), p.muted)
		z := &a.v.puzzle
		if z.n == 0 {
			z.next()
		}
		box := ui.Box()
		if fixed {
			box.Style(s.Width(side), s.Height(side))
		} else {
			box.Style(s.Grow(1), s.Shrink(1), s.MinHeight(9*12))
		}
		box.Draw(func(pt *ui.Painter, r ui.Rect) { drawGrid(pt, r, p, z) })
		ui.Effect(func() {
			a.t.traffic.Get()
			box.Repaint()
		})
	})
}

var gridDigits = [10]string{"", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

// gridFace is the digits of the board, shaped once a size and a face.
var gridFace struct {
	size  float32
	face  string
	glyph [10][2][]ui.Glyph // by digit, regular and bold
	w     [10][2]float32
	m     ui.FontMetrics
}

func drawGrid(pt *ui.Painter, r ui.Rect, p *palette, z *puzzle) {
	cell := float32(int(min(r.W, r.H) / 9))
	if cell <= 0 {
		return
	}
	sz := cell * 17 / 24
	g := &gridFace
	if g.size != sz || g.face != serif {
		g.size, g.face = sz, serif
		for d := 1; d <= 9; d++ {
			for b, wt := range [2]int{cur.weight, 600} {
				gl := ui.Shape(gridDigits[d], ui.Font{Family: serif, Size: sz, Weight: wt})
				g.glyph[d][b] = gl
				w := float32(0)
				for _, x := range gl {
					w = max(w, x.X+x.Advance)
				}
				g.w[d][b] = w
			}
		}
		g.m = ui.Font{Family: serif, Size: sz}.Metrics()
	}
	r = ui.Rect{X: r.X, Y: r.Y, W: 9 * cell, H: 9 * cell}
	base := (cell + g.m.Ascent - g.m.Descent) / 2
	for i, d := range z.cells {
		if d == 0 {
			continue
		}
		x, y := r.X+float32(i%9)*cell, r.Y+float32(i/9)*cell
		col, bold := p.muted, 0
		switch {
		case i == z.wrong:
			pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.danger.Alpha(0.12), 0)
			col = p.danger
		case i == z.last:
			pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.accent, 0)
			col = p.onAccent
		case z.clue[i]:
			col, bold = p.ink, 1
		}
		pt.Glyphs(g.glyph[d][bold], x+(cell-g.w[d][bold])/2, y+base, col)
	}
	for i := 1; i < 9; i++ {
		col := p.faint
		if i%3 == 0 {
			col = p.ruleInk
		}
		o := float32(i) * cell
		pt.Line(r.X+o, r.Y, r.X+o, r.Y+r.H, 1, col)
		pt.Line(r.X, r.Y+o, r.X+r.W, r.Y+o, 1, col)
	}
	pt.Border(r, p.ink, 1, 0)
}

// statCell is a figure of the session: its name, and its number and unit.
type statCell struct {
	name string
	of   func() (string, string)
}

func (a *App) statCells() [4]statCell {
	since := func() bool { a.t.state.Get(); return !a.ses.since.IsZero() }
	return [4]statCell{
		{"Downloaded", func() (string, string) {
			a.t.traffic.Get()
			if !since() {
				return "—", ""
			}
			return size(a.ses.down)
		}},
		{"Uploaded", func() (string, string) {
			a.t.traffic.Get()
			if !since() {
				return "—", ""
			}
			return size(a.ses.up)
		}},
		{"Uptime", func() (string, string) {
			if !since() {
				return "—", ""
			}
			return clock(a.uptime()), ""
		}},
		{"Today", func() (string, string) {
			a.t.usage.Get()
			a.t.traffic.Get()
			today := a.usage.days(time.Now(), 1)[0]
			return size(today[0] + today[1])
		}},
	}
}

// figureOf is a figure of the session: its number, rolling as it changes
// on a desktop, and its unit.
func figureOf(p *palette, x statCell, sz, unit float32) {
	ui.Row().Style(s.Gap(4), s.Align(s.Baseline)).Children(func() {
		f := ui.Text(func() string { n, _ := x.of(); return n }).Style(figureStyle(sz))
		if !mobile {
			f.ContentTransition(ui.ContentTransition{Numeric: true})
		}
		ui.Text(func() string { _, u := x.of(); return u }).Style(monoStyle(unit, p.muted))
	})
}

// statsRow is the session's figures in a row of columns.
func (a *App) statsRow(p *palette, py, sz, unit float32, compact bool) {
	cells := a.statCells()
	ui.Row().Style(s.Padding(py, 0), s.Align(s.Stretch)).Dividers(s.Rule{Width: 1, Color: p.rule}).Children(func() {
		for i, x := range cells {
			px := float32(20)
			if compact {
				px = 16
			}
			left := px
			if i == 0 {
				left = 0
			}
			gap := float32(8)
			if compact {
				gap = 4
			}
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(gap), s.Padding(0, px, 0, left)).Children(func() {
				label(tr(x.name), p.muted)
				figureOf(p, x, sz, unit)
			})
		}
	})
}

// statsGrid sets the four session figures in a 2×2 grid, filling the
// height of the puzzle beside it.
func (a *App) statsGrid(p *palette, sz float32) {
	cells := a.statCells()
	cell := func(i int, top, bottom float32) {
		x := cells[i]
		pad := float32(0)
		if i%2 == 1 {
			pad = 22
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(10), s.Padding(top, 0, bottom, pad)).Children(func() {
			label(tr(x.name), p.muted)
			figureOf(p, x, sz, 10)
		})
	}
	ui.Column().Style(s.Grow(1)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Align(s.Start), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule)).
			Dividers(s.Rule{Width: 1, Color: p.rule}).Children(func() {
			cell(0, 0, 18)
			cell(1, 0, 18)
		})
		ui.Row().Style(s.Grow(1), s.Align(s.End)).Dividers(s.Rule{Width: 1, Color: p.rule}).Children(func() {
			cell(2, 18, 0)
			cell(3, 18, 0)
		})
	})
}

// modeIndex is the routing's place among modeNames.
func modeIndex(m string) int {
	for i, x := range modeNames {
		if x.mode == m {
			return i
		}
	}
	return 0
}

// controls are the settings changed most: the routing, the TUN and the
// system proxy.
func (a *App) controls(p *palette, topPad float32) {
	set := &a.st.Settings
	ui.Row().Style(s.Wrap(true), s.Padding(topPad, 0, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			label(tr("Mode"), p.muted)
			choice(p, "mode", []string{tr("Rule"), tr("Global"), tr("Direct")},
				func() int { return modeIndex(a.settings().Mode) },
				func(i int) { a.setMode(modeNames[i].mode) })
		})
		ui.Spacer()
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			label(tr("TUN"), p.muted)
			toggle(tr("TUN"), func() bool { return a.settings().TUN }, a.setTUN)
		})
		if !mobile {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				label(tr("System proxy"), p.muted)
				toggle(tr("System proxy"), func() bool { return a.settings().Proxy }, a.setProxy)
			})
		}
	})
	_ = set
}
