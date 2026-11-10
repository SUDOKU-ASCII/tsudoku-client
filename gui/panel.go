package gui

import (
	"runtime"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// The panel is the tray's: the session at a glance and the few things
// done from the menu bar. On macOS it sits in the system's popover, on
// its material; elsewhere it draws a sheet of its own.

const panelWidth = 312

func (a *App) panelView(c *ui.Context) {
	p := look(c)
	root := c.Root()
	if !c.Vibrancy() {
		root.Background(p.paper)
	}
	acted := false
	ui.Column(c).Width(panelWidth).Padding(14, 0, 8).Children(func() {
		acted = a.panelHead(c, p)
		if a.ses.phase != idle || a.ses.rate.n > 0 {
			a.panelTraffic(c, p)
		}
		panelRule(c, p)
		ui.Row(c).Padding(10, 16).AlignItems(ui.Center).Children(func() {
			label(c, tr("Mode")).TextColor(p.muted).Grow(1)
			mode := 0
			for i, m := range modeNames {
				if m.mode == a.st.Settings.Mode {
					mode = i
				}
			}
			if m, ok := choice(c, p, "mode", mode, tr("Rule"), tr("Global"), tr("Direct")); ok {
				a.setMode(modeNames[m].mode)
				acted = true
			}
		})
		panelRule(c, p)
		if a.panelNodes(c, p) {
			acted = true
		}
		panelRule(c, p)
		ui.Row(c).Padding(4, 8, 0).Children(func() {
			if panelItem(c, p, tr("Open tsudoku"), keyHint("O")) {
				a.panel.Close()
				a.show()
			}
		})
		ui.Row(c).Padding(0, 8).Children(func() {
			if panelItem(c, p, tr("Quit"), keyHint("Q")) {
				mygo.App.Quit()
			}
		})
	})
	if c.Shortcut(ui.Cmd, ui.KeyO) {
		a.panel.Close()
		a.show()
	}
	if c.Shortcut(ui.Cmd, ui.KeyQ) {
		mygo.App.Quit()
	}
	if acted {
		a.win.Invalidate() // the window shows the same state
	}
}

// panelHead is the wordmark, the state and the node, and the switch.
func (a *App) panelHead(c *ui.Context, p *palette) bool {
	s := a.ses
	clicked := false
	ui.Row(c).Padding(2, 16, 14).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(5).Children(func() {
			state := tr(phaseName[s.phase])
			if s.phase == running {
				state += " · " + clock(time.Since(s.since))
			}
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				col := p.muted.Alpha(0.5)
				if s.phase != idle {
					col = p.accent
				}
				d := ui.Box(c).Size(6, 6)
				d.Background(d.AnimateColor("dot", col, ui.Smooth))
				label(c, state).TextColor(p.muted)
			})
			name := tr("No node")
			if n := a.st.Node(a.st.Current); n != nil {
				name = n.Name
			}
			display(c, name, 24).SingleLine()
		})
		on := s.phase != idle
		if ui.Switch(c, &on).Label(tr("Connect")).Changed() {
			a.toggle()
			clicked = true
		}
	})
	return clicked
}

// panelTraffic is the speeds now, over the last minute's lines.
func (a *App) panelTraffic(c *ui.Context, p *palette) {
	s := a.ses
	cur := s.rate.last(0)
	ui.Column(c).Padding(0, 16, 12).Gap(8).Children(func() {
		ui.Row(c).Gap(18).AlignItems(ui.Baseline).Children(func() {
			speed(c, p, "arrow-down", float64(cur.down), p.ink)
			speed(c, p, "arrow-up", float64(cur.up), p.accent)
			ui.Spacer(c)
			if s.phase == running && s.delay != nil {
				ms := tr("timed out")
				if s.delay.Error == "" {
					ms = strconv.Itoa(s.delay.MS) + " ms"
				}
				ui.Text(c, ms).Font(mono).FontSize(11).TextColor(p.muted)
			}
		})
		box := ui.Box(c).Height(44)
		peak := float32(0)
		for i := range sparkSpan {
			v := s.rate.last(i)
			peak = max(peak, v.up, v.down)
		}
		top := box.AnimateTo("top", max(peak*1.15, 4<<10), ui.Smooth)
		box.Draw(func(pt *ui.Painter, r ui.Rect) { a.drawSpark(pt, r, p, top) })
	})
}

// sparkSpan is the seconds the panel's lines show.
const sparkSpan = 60

var (
	sparkX, sparkUp, sparkDown            [sparkSpan]float32
	sparkUpPath, sparkDownPath, sparkArea ui.Path
)

func (a *App) drawSpark(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	s := a.ses
	n := min(s.rate.n, sparkSpan)
	if n < 2 {
		return
	}
	for j := range n {
		v := s.rate.last(n - 1 - j)
		sparkX[j] = float32(sparkSpan-n+j) / (sparkSpan - 1)
		sparkUp[j], sparkDown[j] = v.up/top, v.down/top
	}
	chart.LineInto(&sparkDownPath, r, sparkX[:n], sparkDown[:n], chart.CurveMonotone)
	chart.LineInto(&sparkArea, r, sparkX[:n], sparkDown[:n], chart.CurveMonotone)
	sparkArea.LineTo(chart.X(r, sparkX[n-1]), r.Y+r.H).LineTo(chart.X(r, sparkX[0]), r.Y+r.H).Close()
	pt.FillPath(&sparkArea, p.ink.Alpha(0.06))
	chart.LineInto(&sparkUpPath, r, sparkX[:n], sparkUp[:n], chart.CurveMonotone)
	pt.StrokePath(&sparkDownPath, 1.25, p.ink)
	pt.StrokePath(&sparkUpPath, 1.25, p.accent)
}

// panelNodes lists the nodes to choose from, the current one marked.
func (a *App) panelNodes(c *ui.Context, p *palette) bool {
	chose := false
	ui.Column(c).Padding(8, 8).Children(func() {
		ui.Row(c).Padding(2, 8, 6).Children(func() {
			label(c, tr("Nodes")).TextColor(p.muted)
		})
		if len(a.st.Nodes) == 0 {
			if panelItem(c, p, tr("Add a node…"), "") {
				a.panel.Close()
				a.v.page = pageNodes
				a.show()
			}
			return
		}
		ui.Scroll(c).MaxHeight(6 * 34).Children(func() {
			ui.Column(c).Children(func() {
				for i := range a.st.Nodes {
					n := &a.st.Nodes[i]
					on := n.ID == a.st.Current
					it := ui.Row(c.Key(n.ID)).Height(34).Padding(0, 8).Gap(10).Radius(6).AlignItems(ui.Center).
						Cursor(ui.CursorPointer).Focusable().Label(n.Name)
					it.Background(it.AnimateColor("bg", p.ink.Alpha(0.07*b2f(it.Hovered() || it.FocusVisible())), ui.Snappy))
					it.Children(func() {
						ui.Box(c).Size(6, 6).Background(p.accent).Opacity(it.AnimateTo("on", b2f(on), ui.Snappy))
						ui.Text(c, n.Name).FontSize(13).FontWeight(500).SingleLine().Grow(1).Shrink(1)
						ui.Text(c, n.Config.Server).Font(mono).FontSize(10).TextColor(p.muted).SingleLine().Shrink(2)
					})
					if it.Clicked() && !on {
						a.use(n.ID)
						chose = true
					}
				}
			})
		})
	})
	return chose
}

// panelItem is a line of the panel that acts, as a menu's item.
func panelItem(c *ui.Context, p *palette, title, key string) bool {
	it := ui.Row(c.Key(title)).Grow(1).Height(30).Padding(0, 8).Radius(6).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Focusable().Label(title)
	it.Background(it.AnimateColor("bg", p.ink.Alpha(0.07*b2f(it.Hovered() || it.FocusVisible())), ui.Snappy))
	it.Children(func() {
		ui.Text(c, title).FontSize(13).Grow(1)
		if key != "" {
			ui.Text(c, key).FontSize(12).TextColor(p.muted)
		}
	})
	return it.Clicked()
}

// keyHint is a shortcut as the system writes it.
func keyHint(k string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + k
	}
	return "Ctrl+" + k
}

func panelRule(c *ui.Context, p *palette) {
	ui.Box(c).Height(1).Margin(0, 16).Background(p.rule)
}
