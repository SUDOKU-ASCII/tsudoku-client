package gui

import (
	"strconv"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The overview reads as a page: the state in a headline, the switch beside
// it, the traffic of the last two minutes, and a sudoku solved a cell a
// second.

const probeURL = "https://www.gstatic.com/generate_204"

func (a *App) overview(c *ui.Context, p *palette) {
	s := a.ses
	w, h := c.Size()
	if compact(c) {
		top, _, bottom, _ := c.SafeArea()
		navH := float32(bottomNavHeight)
		if bottom > 120 {
			navH = 0
		}
		minH := max(0, h-top-bottom-mastheadHeight-navH)
		px := float32(20)
		headSz := float32(46)
		cellSz := float32(16)
		if w > 0 && w < 375 {
			px, headSz, cellSz = 16, 40, 15
		}
		boardW := 9 * cellSz
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).MinHeight(minH).Padding(16, px, 12).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).Gap(6).Children(func() {
						label(c, "01 — "+tr("Status")).TextColor(p.muted)
						a.headlineSize(c, p, headSz)
					})
					if bigSwitchSize(c, p, s.phase, 92, 48) {
						mygo.Haptics.Medium()
						a.toggle()
					}
				})
				ui.Box(c).Height(6)
				a.subline(c, p)
				ui.Box(c).Height(12)
				hairline(c, p)
				ui.Box(c).Padding(10, 0).Children(func() {
					a.controlsAt(c, p, 0)
				})
				hairline(c, p)
				ui.Column(c).Grow(1).MinHeight(120).Padding(12, 0, 6).Children(func() {
					a.trafficMin(c, p, 96)
				})
				hairline(c, p)
				ui.Row(c).Padding(12, 0, 2).AlignItems(ui.Stretch).Children(func() {
					a.statsLedger(c, p)
					ui.Box(c).Width(1).Background(p.rule)
					ui.Column(c).Padding(4, 0, 0, 16).Gap(8).Children(func() {
						label(c, tr("Puzzle")).TextColor(p.muted)
						a.gridDraw(c, p, boardW, boardW)
					})
				})
			})
		})
		return
	}

	if short(c) {
		top, _, bottom, _ := c.SafeArea()
		minH := max(0, h-top-bottom)
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).MinHeight(minH).Padding(12, 24, 10).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(16).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
						ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
							label(c, "01 — "+tr("Status")).TextColor(p.muted)
							dot(c, p)
							a.subline(c, p)
						})
						a.headlineSize(c, p, 40)
					})
					if bigSwitchSize(c, p, s.phase, 88, 44) {
						mygo.Haptics.Medium()
						a.toggle()
					}
				})
				ui.Box(c).Height(8)
				hairline(c, p)
				ui.Row(c).Grow(1).Gap(24).Padding(10, 0, 6).AlignItems(ui.Stretch).Children(func() {
					a.trafficMin(c, p, 92)
					a.gridFixed(c, p, 9*13)
				})
				hairline(c, p)
				a.statsCompactRow(c, p)
				hairline(c, p)
				a.controls(c, p)
			})
		})
		return
	}

	if medium(c) {
		top, _, bottom, _ := c.SafeArea()
		minH := max(0, h-top-bottom)
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).MinHeight(minH).Padding(36, 36, 24).Children(func() {
				ui.Row(c).AlignItems(ui.End).Gap(20).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).Gap(12).Children(func() {
						label(c, "01 — "+tr("Status")).TextColor(p.muted)
						a.headlineSize(c, p, 68)
						a.subline(c, p)
					})
					if bigSwitch(c, p, s.phase) {
						mygo.Haptics.Medium()
						a.toggle()
					}
				})
				ui.Box(c).Height(20)
				hairline(c, p)
				ui.Box(c).Padding(14, 0).Children(func() {
					a.controlsAt(c, p, 0)
				})
				hairline(c, p)
				ui.Column(c).Grow(1).MinHeight(168).Padding(20, 0, 12).Children(func() {
					a.traffic(c, p)
				})
				hairline(c, p)
				ui.Row(c).Padding(18, 0, 4).AlignItems(ui.Stretch).Children(func() {
					ui.Column(c).Grow(1).Basis(0).Padding(0, 28, 0, 0).Children(func() {
						a.statsGrid(c, p, 28)
					})
					ui.Box(c).Width(1).Background(p.rule)
					ui.Column(c).Padding(0, 0, 0, 28).Children(func() {
						a.gridFixed(c, p, 9*21)
					})
				})
			})
		})
		return
	}

	topPad := float32(56)
	headGap := float32(14)
	afterHead := float32(24)
	midPad := float32(20)
	minChart := float32(120)
	statsPad := float32(16)
	ctlPad := float32(16)
	if mobile {
		topPad = 36
	} else if h > 0 && h < 640 {
		// Keep all sections and bottom controls unclipped down to MinHeight (580).
		topPad, headGap, afterHead, midPad, minChart, statsPad, ctlPad = 40, 10, 16, 14, 96, 12, 12
	}
	ui.Column(c).Fill().Padding(topPad, 48, 24).Children(func() {
		ui.Row(c).AlignItems(ui.End).Gap(24).Children(func() {
			ui.Column(c).Grow(1).Gap(headGap).Children(func() {
				label(c, "01 — "+tr("Status")).TextColor(p.muted)
				a.headline(c, p)
				a.subline(c, p)
			})
			if bigSwitch(c, p, s.phase) {
				mygo.Haptics.Medium()
				a.toggle()
			}
		})
		ui.Box(c).Height(afterHead)
		hairline(c, p)
		ui.Row(c).Gap(40).Padding(midPad, 0).AlignItems(ui.Stretch).Grow(1).Children(func() {
			a.trafficMin(c, p, minChart)
			a.grid(c, p)
		})
		hairline(c, p)
		a.statsPad(c, p, statsPad)
		hairline(c, p)
		a.controlsAt(c, p, ctlPad)
	})
}

var headlines = [...]string{idle: "Offline.", starting: "Connecting…", running: "Connected."}

var swap = ui.ElementTransition{
	Animation: &ui.Smooth,
	Enter:     &ui.Motion{Y: 14, Blur: 6},
	Exit:      &ui.Motion{Y: -14, Blur: 6},
}

func (a *App) headline(c *ui.Context, p *palette) {
	a.headlineSize(c, p, 80)
}

func (a *App) headlineSize(c *ui.Context, p *palette, sz float32) {
	ph := a.ses.phase
	h := sz * 78 / 80
	if zh {
		h = sz * 94 / 80 // its glyphs fill the em
	}
	ui.Box(c).Height(h).Children(func() {
		t := display(c.Key(ph), tr(headlines[ph]), sz).Transition(swap).NoWrap()
		if ph == starting {
			slant(t).TextColor(p.muted)
		}
	})
}

// subline is the node, its server and its latency, or why it failed.
func (a *App) subline(c *ui.Context, p *palette) {
	s := a.ses
	n := a.st.Node(a.st.Current)
	ui.Row(c).Gap(10).Height(20).AlignItems(ui.Center).Children(func() {
		if n == nil {
			l := ui.Text(c, tr("Add a node to begin →")).FontSize(14).TextColor(p.accent).Cursor(ui.CursorPointer)
			if l.Clicked() {
				a.v.page = pageNodes
			}
			return
		}
		if mobile {
			pick := ui.Row(c).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer).Shrink(1)
			pick.Children(func() {
				ui.Text(c, n.Name).FontSize(14).FontWeight(500).SingleLine()
				dot(c, p)
				ui.Text(c, n.Config.Server).Font(mono).FontSize(12).TextColor(p.muted).SingleLine().Shrink(1)
			})
			if pick.Clicked() {
				mygo.Haptics.Selection()
				a.goTo(pageNodes)
			}
		} else {
			ui.Text(c, n.Name).FontSize(14).FontWeight(500).SingleLine()
			dot(c, p)
			ui.Text(c, n.Config.Server).Font(mono).FontSize(12).TextColor(p.muted).SingleLine().Shrink(1)
		}
		if s.err != "" {
			dot(c, p)
			ui.Text(c, tr(s.err)).FontSize(13).TextColor(p.danger).SingleLine().Shrink(1)
			return
		}
		if s.phase != running {
			return
		}
		dot(c, p)
		d := ui.Row(c).Gap(4).Cursor(ui.CursorPointer).Tooltip(tr("Test the latency again"))
		d.Children(func() {
			switch {
			case s.delaying || s.delay == nil:
				ui.Text(c, "— ms").Font(mono).FontSize(12).TextColor(p.muted).
					Opacity(0.4 + 0.6*d.Loop("wait", time.Second, ui.Bounce(ui.EaseInOut)))
			case s.delay.Error != "":
				ui.Text(c, tr("timed out")).Font(mono).FontSize(12).TextColor(p.danger)
			default:
				ui.Text(c, strconv.Itoa(s.delay.MS)+" ms").Font(mono).FontSize(12).TextColor(p.accent).
					ContentTransition(ui.ContentTransition{Numeric: true})
			}
		})
		if d.Clicked() {
			a.probe()
		}
	})
}

// probe tests the latency through the node.
func (a *App) probe() {
	if a.ses.phase == running && !a.ses.delaying {
		a.ses.delaying = true
		a.ses.send(ctl.Command{Delay: probeURL})
	}
}

func dot(c *ui.Context, p *palette) {
	ui.Box(c).Size(3, 3).Radius(1.5).Background(p.muted.Alpha(0.6))
}

// bigSwitch is the switch of the session: a pill whose knob springs
// across, stretching as it is pressed, and fills with the accent once on.
func bigSwitch(c *ui.Context, p *palette, ph phase) bool {
	return bigSwitchSize(c, p, ph, 100, 52)
}

func bigSwitchSize(c *ui.Context, p *palette, ph phase, w, h float32) bool {
	const pad = float32(5)
	b := ui.Box(c).Size(w, h).Radius(h / 2).Cursor(ui.CursorPointer).Focusable().Label(tr("Connect"))
	on := float32(0)
	if ph != idle {
		on = 1
	}
	pressed := float32(0)
	if b.Pressed() {
		pressed = 1
	}
	k := b.AnimateTo("knob", on, ui.Bouncy)
	sq := b.AnimateTo("press", pressed, ui.Snappy)
	fill := ui.Transparent
	edge := p.rule
	if ph == running {
		fill, edge = p.accent, p.accent
	} else if ph == starting {
		pulse := b.Loop("pulse", 1400*time.Millisecond, ui.Bounce(ui.EaseInOut))
		fill, edge = p.accent.Alpha(0.12+0.18*pulse), p.accent.Alpha(0.5)
	}
	b.Background(b.AnimateColor("fill", fill, ui.Smooth)).Border(1, b.AnimateColor("edge", edge, ui.Smooth))
	knob := ui.Hex("#121211")
	if ph == idle {
		knob = p.ink
	}
	b.Children(func() {
		size := h - 2*pad - 2
		kw := size + 10*sq
		x := pad + k*(w-2*pad-2-kw)
		ui.Box(c).Absolute().Top(pad).Left(x).Size(kw, size).Radius(size/2).
			Background(b.AnimateColor("knobc", knob, ui.Smooth)).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.18))
	})
	return b.Clicked()
}

// traffic is the speeds now and the chart of the last two minutes.
func (a *App) traffic(c *ui.Context, p *palette) {
	a.trafficMin(c, p, 120)
}

func (a *App) trafficMin(c *ui.Context, p *palette, minH float32) {
	s := a.ses
	cur := s.rate.last(0)
	gap := float32(14)
	if minH < 110 {
		gap = 8
	}
	ui.Column(c).Grow(1).Gap(gap).Children(func() {
		ui.Row(c).Gap(22).AlignItems(ui.Baseline).Children(func() {
			label(c, tr("Traffic")).TextColor(p.muted).Grow(1)
			speed(c, p, "arrow-down", float64(cur.down), p.ink)
			speed(c, p, "arrow-up", float64(cur.up), p.accent)
		})
		box := ui.Box(c).Grow(1).MinHeight(minH).Background(p.paper).Cache()
		peak := float32(0)
		for i := range span {
			v := s.rate.last(i)
			peak = max(peak, v.up, v.down)
		}
		top := box.AnimateTo("top", 3*step(peak/3), ui.Smooth)
		box.Draw(func(pt *ui.Painter, r ui.Rect) { a.drawTraffic(pt, r, p, top) })
	})
}

func speed(c *ui.Context, p *palette, ic string, v float64, col ui.Color) {
	n, u := rate(v)
	ui.Row(c).Gap(5).AlignItems(ui.Baseline).Children(func() {
		ui.Icon(c, icon[ic]).FontSize(12).TextColor(col).Margin(0, 0, -1, 0)
		figure(c, n, 18)
		ui.Text(c, u).Font(mono).FontSize(10).TextColor(p.muted)
	})
}

// span is the seconds the chart's scale looks back on.
const span = 120

// pitch is the distance between the dots of the chart, both ways.
const pitch = 7

// point is the glyph of the chart, shaped once.
var point []ui.Glyph

// dots draws a matrix of dots over r, the newest second in the right
// column: download in ink, upload in the accent over it from the floor,
// the dots above them faint. A dot is lit when the second fills half
// of it, the floor's by any upload. The rows are a multiple of three, for
// the scale's thirds.
func (a *App) dots(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	font := ui.Font{Family: mono, Size: 15, Weight: 700}
	if point == nil {
		point = ui.Shape("·", font)
	}
	g := point[0]
	m := font.Metrics()
	cols, rows := int(r.W/pitch), int(r.H/pitch)/3*3
	x0 := r.X + r.W - float32(cols)*pitch + (pitch-g.Advance)/2 - g.X
	y0 := r.Y + r.H - (pitch-m.Ascent+m.Descent)/2 // the bottom row's baseline
	n := min(a.ses.rate.n, cols)
	faint := p.ink.Alpha(0.06)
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
				k = p.accent
			case float32(row)+0.5 < h:
				k = p.ink
			}
			pt.Glyphs(point, x, y0-float32(row)*pitch, k)
		}
	}
}

// drawTraffic draws the last seconds as a matrix of dots, the scale's
// thirds at its left, the seconds ago under it every half minute.
func (a *App) drawTraffic(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	r.H -= 20 // the seconds
	var scale [3]ui.Span
	gutter := float32(0)
	for i := range scale {
		n, u := rate(float64(top) * float64(i+1) / 3)
		scale[i] = ui.Span{Text: n + " " + u, Font: mono, Size: 9, Color: p.muted}
		w, _ := pt.MeasureText(0, scale[i])
		gutter = max(gutter, w+14)
	}
	rows := int(r.H/pitch) / 3 * 3
	for i, sp := range scale {
		w, h := pt.MeasureText(0, sp)
		y := r.Y + r.H - (float32(rows*(i+1)/3)-0.5)*pitch // the third's top row
		pt.RichText(r.X+gutter-14-w, y-h/2, 0, sp)
	}
	r.X, r.W = r.X+gutter, r.W-gutter
	a.dots(pt, r, p, top)
	cols := int(r.W / pitch)
	x0 := r.X + r.W - float32(cols)*pitch
	for ago := 30; ago < cols; ago += 30 {
		x := x0 + (float32(cols-1-ago)+0.5)*pitch
		sp := ui.Span{Text: "−" + strconv.Itoa(ago) + "s", Font: mono, Size: 9, Color: p.muted}
		w, _ := pt.MeasureText(0, sp)
		pt.RichText(x-w/2, r.Y+r.H+8, 0, sp)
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
// red till it is put right. The board and its key take the height left
// to them, the cells up to 24 points.
func (a *App) grid(c *ui.Context, p *palette) {
	ui.Column(c).Width(9 * 24).Gap(14).Children(func() {
		label(c, tr("Puzzle")).TextColor(p.muted)
		a.gridDraw(c, p, 0, 9*12)
	})
}

func (a *App) gridFixed(c *ui.Context, p *palette, side float32) {
	ui.Column(c).Width(side).Gap(12).Children(func() {
		label(c, tr("Puzzle")).TextColor(p.muted)
		a.gridDraw(c, p, side, side)
	})
}

type gridMetrics struct {
	cell float32
	zh   bool
	wh   [10][2][2]float32
}

var gridDigits = [10]string{"", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

func (a *App) gridDraw(c *ui.Context, p *palette, fixed, minH float32) {
	z := &a.v.puzzle
	if z.n == 0 {
		z.next()
	}
	box := ui.Box(c).Background(p.paper).Cache()
	if fixed > 0 {
		box.Size(fixed, fixed)
	} else {
		box.Grow(1).Shrink(1).MinHeight(minH)
	}
	gm := ui.Local(box, "gm", func() gridMetrics { return gridMetrics{} })
	box.Draw(func(pt *ui.Painter, r ui.Rect) {
		cell := float32(int(min(r.W, r.H) / 9))
		sz := cell * 17 / 24
		if gm.cell != cell || gm.zh != zh {
			gm.cell, gm.zh = cell, zh
			for d := 1; d <= 9; d++ {
				w0, h0 := pt.MeasureText(0, ui.Span{Text: gridDigits[d], Font: serif, Size: sz})
				w1, h1 := pt.MeasureText(0, ui.Span{Text: gridDigits[d], Font: serif, Size: sz, Weight: 600})
				gm.wh[d][0] = [2]float32{w0, h0}
				gm.wh[d][1] = [2]float32{w1, h1}
			}
		}
		r = ui.Rect{X: r.X, Y: r.Y, W: 9 * cell, H: 9 * cell}
		for i, d := range z.cells {
			if d == 0 {
				continue
			}
			x, y := r.X+float32(i%9)*cell, r.Y+float32(i/9)*cell
			sp := ui.Span{Text: gridDigits[d], Font: serif, Size: sz, Color: p.muted}
			bold := 0
			switch {
			case i == z.wrong:
				pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.danger.Alpha(0.12), 0)
				sp.Color = p.danger
			case i == z.last:
				pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.accent, 0)
				sp.Color = ui.Hex("#121211")
			case z.clue[i]:
				sp.Weight, sp.Color, bold = 600, p.ink, 1
			}
			wh := gm.wh[d][bold]
			pt.RichText(x+(cell-wh[0])/2, y+(cell-wh[1])/2, 0, sp)
		}
		for i := 1; i < 9; i++ {
			col := p.faint
			if i%3 == 0 {
				col = p.rule.Mix(p.ink, 0.25)
			}
			o := float32(i) * cell
			pt.Line(r.X+o, r.Y, r.X+o, r.Y+r.H, 1, col)
			pt.Line(r.X, r.Y+o, r.X+r.W, r.Y+o, 1, col)
		}
		pt.Stroke(r, p.ink, 0, 1)
	})
}

type statCell struct {
	name string
	n, u string
}

func (a *App) statCells() [4]statCell {
	s := a.ses
	up := time.Duration(0)
	if !s.since.IsZero() {
		up = time.Since(s.since)
	}
	today := a.usage.days(time.Now(), 1)[0]
	cells := [4]statCell{
		{name: "Downloaded"}, {name: "Uploaded"}, {name: "Uptime", n: clock(up)}, {name: "Today"},
	}
	cells[0].n, cells[0].u = size(s.down)
	cells[1].n, cells[1].u = size(s.up)
	if s.since.IsZero() {
		cells[0].n, cells[0].u, cells[1].n, cells[1].u, cells[2].n = "—", "", "—", "", "—"
	}
	cells[3].n, cells[3].u = size(today[0] + today[1])
	return cells
}

// liveFigure draws a 1-Hz session counter; on mobile, skipping continuous
// numeric roll animations avoids ~65 full-surface redraws every second.
func liveFigure(c *ui.Context, s string, size float32) ui.Element {
	e := figure(c, s, size)
	if !mobile {
		e.ContentTransition(ui.ContentTransition{Numeric: true})
	}
	return e
}

// statsLedger stacks the four session figures beside the sudoku on a phone.
func (a *App) statsLedger(c *ui.Context, p *palette) {
	cells := a.statCells()
	ui.Column(c).Grow(1).Shrink(1).Padding(0, 16, 0, 0).Justify(ui.SpaceBetween).Children(func() {
		for i, x := range cells {
			pt, pb := float32(8), float32(8)
			switch i {
			case 0:
				pt = 2
			case len(cells) - 1:
				pb = 0
			}
			row := ui.Row(c.Key(i)).Padding(pt, 0, pb, 0).Gap(8).AlignItems(ui.Baseline)
			if i < len(cells)-1 {
				row.BorderWidth(0, 0, 1, 0).BorderColor(p.faint)
			}
			row.Children(func() {
				label(c, tr(x.name)).TextColor(p.muted).Grow(1)
				ui.Row(c).Gap(3).AlignItems(ui.Baseline).Children(func() {
					liveFigure(c, x.n, 19)
					if x.u != "" {
						ui.Text(c, x.u).Font(mono).FontSize(9.5).TextColor(p.muted)
					}
				})
			})
		}
	})
}

// statsGrid sets the four session figures in a 2×2 architectural grid,
// filling the height of the puzzle beside it.
func (a *App) statsGrid(c *ui.Context, p *palette, sz float32) {
	cells := a.statCells()
	cellView := func(i int, topPad, botPad float32) {
		x := cells[i]
		pad := float32(0)
		if i%2 == 1 {
			pad = 22
		}
		ui.Column(c.Key(i)).Grow(1).Basis(0).Gap(10).Padding(topPad, 0, botPad, pad).Children(func() {
			label(c, tr(x.name)).TextColor(p.muted)
			ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
				liveFigure(c, x.n, sz)
				ui.Text(c, x.u).Font(mono).FontSize(10).TextColor(p.muted)
			})
		})
	}
	ui.Column(c).Grow(1).Children(func() {
		ui.Row(c).Grow(1).Dividers(1, p.rule).AlignItems(ui.Start).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
			cellView(0, 0, 18)
			cellView(1, 0, 18)
		})
		ui.Row(c).Grow(1).Dividers(1, p.rule).AlignItems(ui.End).Children(func() {
			cellView(2, 18, 0)
			cellView(3, 18, 0)
		})
	})
}

func (a *App) statsCompactRow(c *ui.Context, p *palette) {
	cells := a.statCells()
	ui.Row(c).Padding(8, 0).Dividers(1, p.rule).Gap(0).Children(func() {
		for i, x := range cells {
			px := float32(16)
			if i == 0 {
				px = 0
			}
			ui.Column(c.Key(i)).Grow(1).Basis(0).Gap(4).Padding(0, px, 0, px).Children(func() {
				label(c, tr(x.name)).TextColor(p.muted)
				ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
					liveFigure(c, x.n, 20)
					ui.Text(c, x.u).Font(mono).FontSize(9.5).TextColor(p.muted)
				})
			})
		}
	})
}

// stats are the session's figures, in a row of columns.
func (a *App) stats(c *ui.Context, p *palette) {
	a.statsPad(c, p, 16)
}

func (a *App) statsPad(c *ui.Context, p *palette, py float32) {
	cells := a.statCells()
	ui.Row(c).Padding(py, 0).Dividers(1, p.rule).Gap(0).Children(func() {
		for i, x := range cells {
			ui.Column(c.Key(i)).Grow(1).Basis(0).Gap(8).PaddingX(func() float32 {
				if i == 0 {
					return 0
				}
				return 20
			}()).Children(func() {
				label(c, tr(x.name)).TextColor(p.muted)
				ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
					liveFigure(c, x.n, 26)
					ui.Text(c, x.u).Font(mono).FontSize(10).TextColor(p.muted)
				})
			})
		}
	})
}

// controls are the settings changed most: the routing, the TUN and the
// system proxy.
func (a *App) controls(c *ui.Context, p *palette) {
	topPad := float32(16)
	if compact(c) || short(c) {
		topPad = 12
	}
	a.controlsAt(c, p, topPad)
}

func (a *App) controlsAt(c *ui.Context, p *palette, topPad float32) {
	set := &a.st.Settings
	ui.Row(c).Wrap().Padding(topPad, 0, 0).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			label(c, tr("Mode")).TextColor(p.muted)
			mode := 0
			for i, m := range modeNames {
				if m.mode == set.Mode {
					mode = i
				}
			}
			if m, ok := choice(c, p, "mode", mode, tr("Rule"), tr("Global"), tr("Direct")); ok {
				a.setMode(modeNames[m].mode)
			}
		})
		ui.Spacer(c)
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			label(c, tr("TUN")).TextColor(p.muted)
			tun := set.TUN
			if ui.Switch(c, &tun).Label(tr("TUN")).Changed() {
				mygo.Haptics.Light()
				set.TUN = tun
				a.save()
				a.restart()
			}
		})
		if !mobile {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				label(c, tr("System proxy")).TextColor(p.muted)
				on := set.Proxy
				if ui.Switch(c, &on).Label(tr("System proxy")).Changed() {
					a.setProxy(on)
				}
			})
		}
	})
}
