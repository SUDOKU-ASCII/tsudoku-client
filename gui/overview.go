package gui

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
	"github.com/egoist/mygo/ui"
)

// The overview reads as a page: the state in a headline, the switch beside
// it, the traffic of the last two minutes, and a sudoku solved a cell a
// second.

const probeURL = "https://www.gstatic.com/generate_204"

func (a *App) overview(c *ui.Context, p *palette) {
	s := a.ses
	ui.Column(c).Fill().Padding(56, 48, 24).Children(func() {
		ui.Row(c).AlignItems(ui.End).Gap(24).Children(func() {
			ui.Column(c).Grow(1).Gap(14).Children(func() {
				label(c, "01 — "+tr("Status")).TextColor(p.muted)
				a.headline(c, p)
				a.subline(c, p)
			})
			if bigSwitch(c, p, s.phase) {
				a.toggle()
			}
		})
		ui.Box(c).Height(24)
		hairline(c, p)
		ui.Row(c).Gap(40).Padding(20, 0).AlignItems(ui.Stretch).Grow(1).Children(func() {
			a.traffic(c, p)
			a.grid(c, p)
		})
		hairline(c, p)
		a.stats(c, p)
		hairline(c, p)
		a.controls(c, p)
	})
}

var headlines = [...]string{idle: "Offline.", starting: "Connecting…", running: "Connected."}

var swap = ui.ElementTransition{
	Animation: &ui.Smooth,
	Enter:     &ui.Motion{Y: 14, Blur: 6},
	Exit:      &ui.Motion{Y: -14, Blur: 6},
}

func (a *App) headline(c *ui.Context, p *palette) {
	ph := a.ses.phase
	h := float32(78)
	if zh {
		h = 94 // its glyphs fill the em
	}
	ui.Box(c).Height(h).Children(func() {
		t := display(c.Key(ph), tr(headlines[ph]), 80).Transition(swap).NoWrap()
		if ph == starting {
			slant(t).TextColor(p.muted)
		}
	})
}

// subline is the node, its server and its latency, or why it failed.
func (a *App) subline(c *ui.Context, p *palette) {
	s := a.ses
	n := a.st.Node(a.st.Current)
	ui.Row(c).Gap(10).Height(20).Children(func() {
		if n == nil {
			l := ui.Text(c, tr("Add a node to begin →")).FontSize(14).TextColor(p.accent).Cursor(ui.CursorPointer)
			if l.Clicked() {
				a.v.page = pageNodes
			}
			return
		}
		ui.Text(c, n.Name).FontSize(14).FontWeight(500).SingleLine()
		dot(c, p)
		ui.Text(c, n.Config.Server).Font(mono).FontSize(12).TextColor(p.muted).SingleLine()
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
	const w, h, pad = 100, 52, 5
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
		size := float32(h - 2*pad - 2)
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
	s := a.ses
	cur := s.rate.last(0)
	ui.Column(c).Grow(1).Gap(14).Children(func() {
		ui.Row(c).Gap(22).AlignItems(ui.Baseline).Children(func() {
			label(c, tr("Traffic")).TextColor(p.muted).Grow(1)
			speed(c, p, "arrow-down", float64(cur.down), p.ink)
			speed(c, p, "arrow-up", float64(cur.up), p.accent)
		})
		box := ui.Box(c).Grow(1).MinHeight(120)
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

// The chart is set in Geist Mono, a character to a cell, the newest
// second in the right column.
const (
	glyphSize = 10
	glyphSet  = ".:_/\\^|"
)

// glyphs are those of glyphSet, shaped once.
var glyphs []ui.Glyph

func glyph(ch byte) []ui.Glyph {
	if glyphs == nil {
		glyphs = ui.Shape(glyphSet, ui.Font{Family: mono, Size: glyphSize})
	}
	i := strings.IndexByte(glyphSet, ch)
	return glyphs[i : i+1]
}

// The rows of the edges of the chart's columns, -1 for none.
var downEdge, upEdge [400]int

// edges sets the rows of the columns' edges, the newest last.
func (a *App) edges(e []int, rows int, top float32, up bool) {
	for col := range e {
		e[col] = -1
		v := a.ses.rate.last(len(e) - 1 - col)
		x := v.down
		if up {
			x = v.up
		}
		if h := x / top * float32(rows); h > 0 {
			e[col] = min(int(math.Ceil(float64(h)))-1, rows-1)
		}
	}
}

// slope is the character of a column's edge: a rise, a fall, a peak or
// a floor, by the edges of the columns on either side.
func slope(e []int, col int) byte {
	l, r := e[max(col-1, 0)], e[min(col+1, len(e)-1)]
	switch h := e[col]; {
	case l < h && r < h:
		return '^'
	case l < h:
		return '/'
	case r < h:
		return '\\'
	}
	return '_'
}

// drawTraffic sets the last seconds in characters, on a lattice of dots:
// download in ink, its edge a line of slopes over a column of colons
// that fade toward the floor, upload in the accent from the floor up.
// Under it, the seconds ago every half minute.
func (a *App) drawTraffic(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	s := a.ses
	r.H -= 20 // the seconds
	cw := glyph('.')[0].Advance
	rows := max(3, 3*int(r.H/12/3+0.5))
	ch := r.H / float32(rows)
	cols := min(int(r.W/cw), len(downEdge))
	x0 := r.X + r.W - float32(cols)*cw
	m := ui.Font{Family: mono, Size: glyphSize}.Metrics()
	lift := (ch-m.Ascent-m.Descent)/2 + m.Descent // from a cell's bottom to the baseline
	put := func(col, row int, c byte, k ui.Color) {
		g := glyph(c)
		x := x0 + float32(col)*cw + (cw-g[0].Advance)/2 - g[0].X
		pt.Glyphs(g, x, r.Y+r.H-float32(row)*ch-lift, k)
	}
	down, up := downEdge[:cols], upEdge[:cols]
	a.edges(down, rows, top, false)
	a.edges(up, rows, top, true)
	for col := range cols {
		e, u := down[col], up[col]
		h := max(e, u)
		l, rt := down[max(col-1, 0)], down[min(col+1, cols-1)]
		for row := range rows {
			k := p.ink.Alpha(0.75 - 0.5*float32(h-row)/float32(rows))
			if row <= u {
				k = p.accent
			}
			switch {
			case row > h:
				put(col, row, '.', p.faint)
			case row == h && u > e:
				put(col, row, slope(up, col), p.accent)
			case row == h:
				put(col, row, slope(down, col), p.ink)
			case row > u && row > l && row > rt:
				put(col, row, '|', p.ink) // a wall over both neighbours
			case row > u && row > l:
				put(col, row, '/', p.ink)
			case row > u && row > rt:
				put(col, row, '\\', p.ink)
			default:
				put(col, row, ':', k)
			}
		}
	}
	y := r.Y + r.H + 0.5
	pt.Line(r.X, y, r.X+r.W, y, 1, p.rule)
	for ago := 30; ago < cols; ago += 30 {
		x := x0 + float32(cols-1-ago)*cw + cw/2
		pt.Line(x, y, x, y+4, 1, p.rule)
		sp := ui.Span{Text: "−" + strconv.Itoa(ago) + "s", Font: mono, Size: 9, Color: p.muted}
		w, _ := pt.MeasureText(0, sp)
		pt.RichText(x-w/2, y+7, 0, sp)
	}
	if s.rate.n == 0 {
		return
	}
	for i := 1; i <= 3; i++ {
		y := r.Y + r.H*float32(i-1)/3
		pt.Line(r.X, y, r.X+r.W, y, 1, p.faint)
		n, u := rate(float64(top) * float64(4-i) / 3)
		sp := ui.Span{Text: n + " " + u, Font: mono, Size: 9, Color: p.muted}
		w, h := pt.MeasureText(0, sp)
		pt.Fill(ui.Rect{X: r.X, Y: y + 1, W: w + 8, H: h + 6}, p.paper, 0)
		pt.RichText(r.X, y+4, 0, sp)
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
	z := &a.v.puzzle
	if z.n == 0 {
		z.next()
	}
	ui.Column(c).Width(9 * 24).Gap(14).Children(func() {
		label(c, tr("Puzzle")).TextColor(p.muted)
		ui.Box(c).Grow(1).Shrink(1).MinHeight(9 * 12).Draw(func(pt *ui.Painter, r ui.Rect) {
			cell := float32(int(min(r.W, r.H) / 9))
			r = ui.Rect{X: r.X, Y: r.Y, W: 9 * cell, H: 9 * cell}
			for i, d := range z.cells {
				if d == 0 {
					continue
				}
				x, y := r.X+float32(i%9)*cell, r.Y+float32(i/9)*cell
				sp := ui.Span{Text: string(rune('0' + d)), Font: serif, Size: cell * 17 / 24, Color: p.muted}
				switch {
				case i == z.wrong:
					pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.danger.Alpha(0.12), 0)
					sp.Color = p.danger
				case i == z.last:
					pt.Fill(ui.Rect{X: x, Y: y, W: cell, H: cell}, p.accent, 0)
					sp.Color = ui.Hex("#121211")
				case z.clue[i]:
					sp.Weight, sp.Color = 600, p.ink
				}
				w, h := pt.MeasureText(0, sp)
				pt.RichText(x+(cell-w)/2, y+(cell-h)/2, 0, sp)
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
	})
}

// stats are the session's figures, in a row of columns.
func (a *App) stats(c *ui.Context, p *palette) {
	s := a.ses
	up := time.Duration(0)
	if !s.since.IsZero() {
		up = time.Since(s.since)
	}
	today := a.usage.days(time.Now(), 1)[0]
	cells := []struct {
		name string
		n, u string
	}{
		{name: "Downloaded"}, {name: "Uploaded"}, {name: "Uptime", n: clock(up)}, {name: "Today"},
	}
	cells[0].n, cells[0].u = size(s.down)
	cells[1].n, cells[1].u = size(s.up)
	if s.since.IsZero() {
		cells[0].n, cells[0].u, cells[1].n, cells[1].u, cells[2].n = "—", "", "—", "", "—"
	}
	cells[3].n, cells[3].u = size(today[0] + today[1])
	ui.Row(c).Padding(16, 0).Dividers(1, p.rule).Gap(0).Children(func() {
		for i, x := range cells {
			ui.Column(c.Key(i)).Grow(1).Basis(0).Gap(8).PaddingX(func() float32 {
				if i == 0 {
					return 0
				}
				return 20
			}()).Children(func() {
				label(c, tr(x.name)).TextColor(p.muted)
				ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
					figure(c, x.n, 26).ContentTransition(ui.ContentTransition{Numeric: true})
					ui.Text(c, x.u).Font(mono).FontSize(10).TextColor(p.muted)
				})
			})
		}
	})
}

// controls are the settings changed most: the routing, the TUN and the
// system proxy.
func (a *App) controls(c *ui.Context, p *palette) {
	set := &a.st.Settings
	ui.Row(c).Padding(16, 0, 0).Gap(28).Children(func() {
		ui.Row(c).Gap(12).Children(func() {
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
		ui.Row(c).Gap(10).Children(func() {
			label(c, tr("TUN")).TextColor(p.muted)
			tun := set.TUN
			if ui.Switch(c, &tun).Label(tr("TUN")).Changed() {
				set.TUN = tun
				a.save()
				a.restart()
			}
		})
		ui.Row(c).Gap(10).Children(func() {
			label(c, tr("System proxy")).TextColor(p.muted)
			on := set.Proxy
			if ui.Switch(c, &on).Label(tr("System proxy")).Changed() {
				a.setProxy(on)
			}
		})
	})
}
