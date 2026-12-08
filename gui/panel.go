package gui

import (
	"runtime"
	"strconv"

	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// The panel is the tray's: the session at a glance and the few things
// done from the menu bar. On macOS it sits in the system's popover, on
// its material; elsewhere it draws a sheet of its own.

const panelWidth = 312

func (a *App) panelView() {
	c := ui.Current()
	ui.Effect(func() {
		sk := skinOf(a.look.Get().skin)
		c.SetThemes(themeOf(sk, false), themeOf(sk, true))
	})
	vib := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vib.Get() {
			return s.Background(s.Transparent)
		}
		return s.Of()
	}))
	ui.Shortcut(ui.Cmd, ui.KeyO, a.openFromPanel)
	ui.Shortcut(ui.Cmd, ui.KeyQ, mygo.App.Quit)
	ui.DynamicOn(a.look.Get, func(lookKey) {
		p := pal
		ui.Column().Style(s.Width(panelWidth), s.Padding(14, 0, 8)).Children(func() {
			a.panelHead(p)
			ui.Show(func() bool { a.t.traffic.Get(); return a.phase() != idle || a.ses.rate.n > 0 }, func() {
				a.panelTraffic(p)
			})
			panelRule(p)
			ui.Row().Style(s.Padding(10, 16), s.Align(s.Center)).Children(func() {
				label(tr("Mode"), p.muted).Style(s.Grow(1))
				choice(p, "mode", []string{tr("Rule"), tr("Global"), tr("Direct")},
					func() int { return modeIndex(a.settings().Mode) },
					func(i int) { a.setMode(modeNames[i].mode) })
			})
			panelRule(p)
			a.panelNodes(p)
			panelRule(p)
			ui.Row().Style(s.Padding(4, 8, 0)).Children(func() {
				panelItem(p, tr("Open tsudoku"), "", a.openFromPanel)
			})
			ui.Row().Style(s.Padding(0, 8)).Children(func() {
				panelItem(p, tr("Quit"), keyHint("Q"), mygo.App.Quit)
			})
		})
	})
}

func (a *App) openFromPanel() {
	if a.panel != nil {
		a.panel.Close()
	}
	a.show()
}

// panelHead is the state and the node, and the switch.
func (a *App) panelHead(p *palette) {
	ui.Row().Style(s.Padding(2, 16, 14), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(5), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
				a.stateDot(p, 6)
				labelFn(func() string {
					st := tr(phaseName[a.phase()])
					if a.phase() == running {
						st += " · " + clock(a.uptime())
					}
					return st
				}, p.muted)
			})
			display(func() string {
				if n := a.node(); n != nil {
					return n.Name
				}
				return tr("No node")
			}, 24).Style(s.SingleLine(true))
		})
		toggle(tr("Connect"), func() bool { return a.phase() != idle }, func(bool) { a.toggle() })
	})
}

// panelTraffic is the speeds now, over the last minute's lines.
func (a *App) panelTraffic(p *palette) {
	ui.Column().Style(s.Padding(0, 16, 12), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Gap(18), s.Align(s.Baseline)).Children(func() {
			speed(p, "arrow-down", func() float32 { return a.sample0().down }, p.ink, false)
			speed(p, "arrow-up", func() float32 { return a.sample0().up }, p.hot, false)
			ui.Spacer()
			ui.Text(func() string {
				a.t.state.Get()
				d := a.ses.delay
				switch {
				case a.ses.phase != running || d == nil:
					return ""
				case d.Error != "":
					return tr("timed out")
				}
				return strconv.Itoa(d.MS) + " ms"
			}).Style(monoStyle(11, p.muted))
		})
		top := ui.AnimateTo(func() float32 {
			a.t.traffic.Get()
			peak := float32(0)
			for i := range sparkSpan {
				v := a.ses.rate.last(i)
				peak = max(peak, v.up, v.down)
			}
			return max(peak*1.15, 4<<10)
		}, ui.Smooth)
		box := ui.Box().Style(s.Height(44)).Draw(func(pt *ui.Painter, r ui.Rect) { a.drawSpark(pt, r, p, top.Peek()) })
		ui.Effect(func() {
			a.t.traffic.Get()
			top.Get()
			box.Repaint()
		})
	})
}

// sparkSpan is the seconds the panel's lines show.
const sparkSpan = 60

var (
	sparkX, sparkUp, sparkDown            [sparkSpan]float32
	sparkUpPath, sparkDownPath, sparkArea ui.Path
)

func (a *App) drawSpark(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	rt := &a.ses.rate
	n := min(rt.n, sparkSpan)
	if n < 2 {
		return
	}
	for j := range n {
		v := rt.last(n - 1 - j)
		sparkX[j] = float32(sparkSpan-n+j) / (sparkSpan - 1)
		sparkUp[j], sparkDown[j] = v.up/top, v.down/top
	}
	chart.LineInto(&sparkDownPath, r, sparkX[:n], sparkDown[:n], chart.CurveMonotone)
	chart.LineInto(&sparkArea, r, sparkX[:n], sparkDown[:n], chart.CurveMonotone)
	sparkArea.LineTo(chart.X(r, sparkX[n-1]), r.Y+r.H).LineTo(chart.X(r, sparkX[0]), r.Y+r.H).Close()
	pt.FillPath(&sparkArea, p.down.Alpha(0.08))
	chart.LineInto(&sparkUpPath, r, sparkX[:n], sparkUp[:n], chart.CurveMonotone)
	pt.StrokePath(&sparkDownPath, 1.25, p.down)
	pt.StrokePath(&sparkUpPath, 1.25, p.hot)
}

// panelNodes lists the nodes to choose from, the current one marked.
func (a *App) panelNodes(p *palette) {
	ui.Column().Style(s.Padding(8, 8)).Children(func() {
		ui.Row().Style(s.Padding(2, 8, 6)).Children(func() {
			label(tr("Nodes"), p.muted)
		})
		ui.Show(func() bool { return len(a.nodeList()) == 0 }, func() {
			panelItem(p, tr("Add a node…"), "", func() {
				if a.panel != nil {
					a.panel.Close()
				}
				a.goTo(pageNodes)
				a.show()
			})
		}, func() {
			ui.ScrollView().Style(s.MaxHeight(6 * 34)).Children(func() {
				ui.For(a.nodeList, func(n profile.Node) string { return n.ID }, func(n profile.Node) {
					on := func() bool { nd := a.node(); return nd != nil && nd.ID == n.ID }
					ui.Row().Focusable().Role(ui.RoleRadio).Label(n.Name).Checked(on).Style(
						s.Height(34), s.Padding(0, 8), s.Gap(10), s.Radius(pill(34, 6)), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Background(p.ink.Alpha(0)), s.Hover(s.Background(p.ink.Alpha(0.07))), s.FocusVisible(s.Background(p.ink.Alpha(0.07))), colorsTo,
					).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(pill(6, 0)), s.Background(p.accent), s.Opacity(0), s.When(on, s.Opacity(1)), snappy)
						ui.Text(n.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true), s.Grow(1), s.Shrink(1))
						ui.Text(n.Config.Server).Style(monoStyle(10, p.muted), s.SingleLine(true), s.Shrink(2))
					}).OnClick(func() { a.use(n.ID) })
				})
			})
		})
	})
}

// panelItem is a line of the panel that acts, as a menu's item.
func panelItem(p *palette, title, key string, fn func()) {
	ui.Row().Focusable().Role(ui.RoleMenuItem).Label(title).Style(
		s.Grow(1), s.Height(30), s.Padding(0, 8), s.Radius(pill(30, 6)), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Background(p.ink.Alpha(0)), s.Hover(s.Background(p.ink.Alpha(0.07))), s.FocusVisible(s.Background(p.ink.Alpha(0.07))), colorsTo,
	).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.Grow(1))
		if key != "" {
			ui.Text(key).Style(s.FontSize(12), s.TextColor(p.muted))
		}
	}).OnClick(fn)
}

// keyHint is a shortcut as the system writes it.
func keyHint(k string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + k
	}
	return "Ctrl+" + k
}

func panelRule(p *palette) {
	ui.Box().Style(s.Height(1), s.Margin(0, 16), s.Background(p.rule))
}
