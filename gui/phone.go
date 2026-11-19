package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// The phone's interface is four tabs: Home, the nodes, the activity (logs
// and connections) and the settings, which hold the rules and the usage as
// pages that push over them. It is quieter than the desktop's page: one
// sans, rounded cards on the paper, the accent kept for what is live.
//
// A frame of it is cheap, as a scroll draws one at every step: nothing
// breathes, lists are virtual and their rows few, a tab not shown is not
// built, and what a row says is made once, not at each frame.

var tabs = [...]struct{ name, icon string }{
	{"Home", "gauge"},
	{"Nodes", "server"},
	{"Activity", "activity"},
	{"Settings", "settings-2"},
}

// edge is the room at the sides of a page.
const edge = 16

// tabOf is the tab that shows pg.
func tabOf(pg page) int {
	switch pg {
	case pageOverview:
		return 0
	case pageNodes:
		return 1
	case pageConns, pageLogs:
		return 2
	}
	return 3
}

// tabPage is the page that tab i opens on.
func (a *App) tabPage(i int) page {
	switch i {
	case 0:
		return pageOverview
	case 1:
		return pageNodes
	case 2:
		if a.v.actConns {
			return pageConns
		}
		return pageLogs
	}
	return pageSettings
}

// enter is how a page comes in: it rises a little as it shows. The one
// it replaces goes at once, so that no frame draws two.
var enter = ui.ElementTransition{
	Duration:     220 * time.Millisecond,
	Ease:         ui.EaseOut,
	Enter:        &ui.Motion{Y: 14},
	ExitDuration: -1,
}

func (a *App) phone(c *ui.Context, p *palette) {
	ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
		pg := a.v.page
		if pg == pageLogs {
			pg = pageConns // the two are one tab: their switch is its own
		}
		ui.Column(c.Key(pg)).Grow(1).Basis(0).AlignItems(ui.Stretch).Clip().Transition(enter).Children(func() {
			switch a.v.page {
			case pageOverview:
				a.home(c, p)
			case pageNodes:
				a.phoneNodes(c, p)
			case pageConns, pageLogs:
				a.activity(c, p)
			case pageRules:
				a.appBar(c, p, true, tr("Rules"), "", nil)
				body(c, func() { a.rulesPage(c, p) })
			case pageUsage:
				a.appBar(c, p, true, tr("Usage"), "", nil)
				body(c, func() { a.usagePage(c, p) })
			case pageSettings:
				a.settingsPage(c, p)
			}
		})
		a.tabBar(c, p)
	})
}

// body is what a page holds under its bar, clipped to the room left.
func body(c *ui.Context, f func()) {
	ui.Box(c).Grow(1).Clip().Children(func() {
		ui.Column(c).Absolute().Fill().Children(f)
	})
}

// card is a rounded surface on the paper.
func card(c *ui.Context, p *palette) ui.Element {
	return ui.Column(c).FillWidth().Background(p.card).Radius(20)
}

// tabBar is the tabs at the foot of the screen, the chosen one's icon in
// a pill, hidden while the keyboard is up.
func (a *App) tabBar(c *ui.Context, p *palette) {
	_, _, bottom, _ := c.SafeArea()
	if bottom > 120 {
		return
	}
	cur := tabOf(a.v.page)
	ui.Row(c).FillWidth().Shrink(0).Padding(0, 8, bottom, 8).Margin(0, 0, -bottom, 0).
		Background(p.card).Role(ui.RoleTabList).Children(func() {
		for i, t := range tabs {
			on := i == cur
			it := ui.Column(c.Key(i)).Grow(1).Basis(0).Height(76).AlignItems(ui.Center).Justify(ui.Center).Gap(5).
				Focusable().Role(ui.RoleTab).Label(tr(t.name)).Checked(on)
			pill, ink, weight := ui.Transparent, p.muted, 500
			if on {
				pill, ink, weight = p.accent.Alpha(0.14), p.ink, 600
			} else if it.Pressed() {
				pill = p.ink.Alpha(0.06)
			}
			it.Children(func() {
				ui.Box(c).Size(60, 32).Radius(16).Center().Background(it.AnimateColor("pill", pill, ui.Smooth)).Children(func() {
					ic := ink
					if on {
						ic = p.accent
					}
					ui.Icon(c, icon[t.icon]).FontSize(20).TextColor(ic)
				})
				ui.Text(c, tr(t.name)).FontSize(12).FontWeight(weight).TextColor(ink).SingleLine()
			})
			if it.Clicked() {
				if pg := a.tabPage(i); a.v.page != pg {
					mygo.Haptics.Selection()
					a.goTo(pg)
				}
			}
		}
	})
}

// appBar is the head of a page: the way back or none, its name, a note
// after it, and its actions.
func (a *App) appBar(c *ui.Context, p *palette, back bool, name, note string, actions func()) {
	ui.Row(c).FillWidth().Shrink(0).Height(64).Padding(0, 8, 0, edge+4).Gap(8).AlignItems(ui.Center).Children(func() {
		if back {
			if tap(c, p, "chevron-left", tr("Back"), true) {
				mygo.Haptics.Selection()
				a.goTo(pageSettings)
			}
			ui.Box(c).Margin(0, 0, 0, -edge)
		}
		ui.Text(c, name).FontSize(24).FontWeight(650).LetterSpacing(-0.4).SingleLine().Shrink(1)
		if note != "" {
			ui.Text(c, note).FontSize(13).TextColor(p.muted).SingleLine().Margin(4, 0, 0, 0)
		}
		ui.Spacer(c)
		if actions != nil {
			ui.Row(c).Children(actions)
		}
	})
}

// tap is an icon that acts, as big as a finger; off, it is faint and does
// nothing.
func tap(c *ui.Context, p *palette, ic, name string, on bool) bool {
	b := ui.Box(c.Key(ic)).Size(44, 44).Radius(22).Center().Focusable().Label(name).Disabled(!on)
	if on && b.Pressed() {
		b.Background(p.ink.Alpha(0.08))
	}
	b.Children(func() {
		ui.Icon(c, icon[ic]).FontSize(20).TextColor(p.ink).Opacity(0.3 + 0.7*b2f(on))
	})
	return on && b.Clicked()
}

// seg is a segmented choice: the options in a tray, the chosen one on a
// card. It returns the option chosen and whether it
// changed.
func seg(c *ui.Context, p *palette, key any, sel int, labels ...string) (int, bool) {
	changed := false
	c = c.Key(key)
	ui.Row(c).FillWidth().Height(40).Padding(3).Radius(13).Background(p.ink.Alpha(0.055)).Children(func() {
		for i, l := range labels {
			it := ui.Box(c.Key(i)).Grow(1).Basis(0).AlignSelf(ui.Stretch).Center().Radius(10).Focusable().Role(ui.RoleTab).Label(l).Checked(i == sel)
			bg := p.card.Alpha(0)
			if i == sel {
				bg = p.card
				it.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.08))
			}
			it.Background(it.AnimateColor("bg", bg, ui.Smooth))
			it.Children(func() {
				ink, weight := p.muted, 500
				if i == sel {
					ink, weight = p.ink, 600
				}
				ui.Text(c, l).FontSize(13).FontWeight(weight).TextColor(ink).SingleLine()
			})
			if it.Clicked() && i != sel {
				sel, changed = i, true
				mygo.Haptics.Selection()
			}
		}
	})
	return sel, changed
}

// caption is the name over a card, or a figure.
func caption(c *ui.Context, p *palette, s string) ui.Element {
	return ui.Text(c, s).FontSize(12.5).FontWeight(500).TextColor(p.muted).SingleLine()
}

// Home.

// home is the state and its switch with the node, the traffic, the
// session's figures, and the mode and the TUN, each on a card.
func (a *App) home(c *ui.Context, p *palette) {
	set := &a.st.Settings
	a.clock()
	a.appBar(c, p, false, "tsudoku", "", nil)
	body(c, func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(0, edge, 20).Gap(12).Children(func() {
				a.homeState(c, p)
				card(c, p).Height(196).Padding(16, 18, 14).Children(func() { a.homeTraffic(c, p) })
				a.homeStats(c, p)
				card(c, p).Padding(14, 16, 16).Gap(12).Children(func() {
					caption(c, p, tr("Mode"))
					mode := 0
					for i, m := range modeNames {
						if m.mode == set.Mode {
							mode = i
						}
					}
					if m, ok := seg(c, p, "mode", mode, tr("Rule"), tr("Global"), tr("Direct")); ok {
						a.setMode(modeNames[m].mode)
					}
				})
				card(c, p).Padding(14, 16).Children(func() {
					ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
							ui.Text(c, tr("TUN")).FontSize(15).FontWeight(600)
							ui.Text(c, tr("Capture all traffic")).FontSize(12.5).TextColor(p.muted).SingleLine()
						})
						tun := set.TUN
						if ui.Switch(c, &tun).Label(tr("TUN")).Changed() {
							mygo.Haptics.Light()
							set.TUN = tun
							a.save()
							a.restart()
						}
					})
				})
			})
		})
	})
}

var states = [...]string{idle: "Offline", starting: "Connecting", running: "Connected"}

// homeState is the session's state and its switch over the node in use,
// which a tap opens the nodes from.
func (a *App) homeState(c *ui.Context, p *palette) {
	s := a.ses
	bg := p.card
	if s.phase == running {
		bg = p.card.Mix(p.accent, 0.07)
	}
	card(c, p).Background(bg).Children(func() {
		ui.Row(c).FillWidth().Padding(18, 18, 16, 20).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
				ui.Text(c, tr(states[s.phase])).FontSize(26).FontWeight(650).LetterSpacing(-0.5).SingleLine()
				sub := tr("Tap to connect")
				switch {
				case s.phase == running && !s.since.IsZero():
					sub = clock(time.Since(s.since).Truncate(time.Second))
				case s.phase == starting:
					sub = "…"
				}
				ui.Text(c, sub).FontSize(13).FontFeatures("tnum").TextColor(p.muted).SingleLine()
			})
			if bigSwitchSize(c, p, s.phase, 68, 40) {
				mygo.Haptics.Medium()
				a.toggle()
			}
		})
		ui.Box(c).Height(1).Margin(0, 20).Background(p.faint)
		a.homeNode(c, p)
	})
}

// homeNode is the node in use, its server and its latency, or why the
// session failed; a tap goes to the nodes.
func (a *App) homeNode(c *ui.Context, p *palette) {
	s := a.ses
	n := a.st.Node(a.st.Current)
	pick := ui.Row(c).FillWidth().Padding(14, 16, 16, 20).Gap(12).AlignItems(ui.Center).Radius(0, 0, 20, 20).
		Focusable().Role(ui.RoleButton).Label(tr("Nodes"))
	if pick.Pressed() {
		pick.Background(p.ink.Alpha(0.04))
	}
	pick.Children(func() {
		ui.Box(c).Size(36, 36).Radius(12).Center().Background(p.ink.Alpha(0.05)).Children(func() {
			ui.Icon(c, icon["server"]).FontSize(17).TextColor(p.ink)
		})
		ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
			if n == nil {
				ui.Text(c, tr("Add a node to begin →")).FontSize(15).FontWeight(600).TextColor(p.accent)
				return
			}
			ui.Text(c, n.Name).FontSize(15).FontWeight(600).SingleLine()
			if s.err != "" {
				ui.Text(c, tr(s.err)).FontSize(12.5).TextColor(p.danger).SingleLine()
				return
			}
			ui.Text(c, n.Config.Server).FontSize(12.5).TextColor(p.muted).SingleLine()
		})
		if n != nil && s.phase == running {
			switch {
			case s.delaying || s.delay == nil:
				latency(c, p, "—", p.muted)
			case s.delay.Error != "":
				latency(c, p, tr("timed out"), p.danger)
			default:
				latency(c, p, strconv.Itoa(s.delay.MS)+" ms", msColor(p, s.delay.MS))
			}
		}
		ui.Icon(c, icon["chevron-right"]).FontSize(16).TextColor(p.muted)
	})
	if pick.Clicked() {
		mygo.Haptics.Selection()
		a.goTo(pageNodes)
	}
}

// latency is a delay in a chip of its color.
func latency(c *ui.Context, p *palette, s string, col ui.Color) {
	ui.Text(c, s).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(col).NoWrap().
		Padding(4, 9).Radius(9).Background(col.Alpha(0.1))
}

// msColor is a delay's color: good, slow, or bad.
func msColor(p *palette, ms int) ui.Color {
	switch {
	case ms >= 800:
		return p.danger
	case ms >= 300:
		return p.accent
	}
	return ui.Hex("#2E9E5B")
}

// homeTraffic is the speeds now over the last minute of them.
func (a *App) homeTraffic(c *ui.Context, p *palette) {
	s := a.ses
	cur := s.rate.last(0)
	ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Baseline).Children(func() {
		caption(c, p, tr("Traffic")).Grow(1)
		phoneSpeed(c, p, "arrow-down", float64(cur.down), p.ink)
		phoneSpeed(c, p, "arrow-up", float64(cur.up), p.accent)
	})
	box := ui.Box(c).Grow(1).Margin(12, 0, 0, 0).Cache()
	peak := float32(0)
	for i := range chartSpan {
		v := s.rate.last(i)
		peak = max(peak, v.up, v.down)
	}
	top := 1.15 * max(peak, 4<<10)
	box.Draw(func(pt *ui.Painter, r ui.Rect) { a.drawArea(pt, r, p, top) })
}

func phoneSpeed(c *ui.Context, p *palette, ic string, v float64, col ui.Color) {
	n, u := rate(v)
	ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
		ui.Icon(c, icon[ic]).FontSize(12).TextColor(col).Margin(0, 0, -1, 0)
		ui.Text(c, n).FontSize(17).FontWeight(600).FontFeatures("tnum").NoWrap()
		ui.Text(c, u).FontSize(11).TextColor(p.muted).NoWrap()
	})
}

// chartSpan is the seconds the home's chart shows.
const chartSpan = 60

// drawArea draws the last minute's speeds as two soft areas, download in
// ink and upload in the accent over it.
func (a *App) drawArea(pt *ui.Painter, r ui.Rect, p *palette, top float32) {
	pt.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, p.faint)
	n := min(a.ses.rate.n, chartSpan)
	if n < 2 {
		return
	}
	dx := r.W / (chartSpan - 1)
	y := func(v float32) float32 { return r.Y + r.H - min(v/top, 1)*r.H }
	for _, up := range [...]bool{false, true} {
		col := p.ink
		if up {
			col = p.accent
		}
		line, fill := &ui.Path{}, &ui.Path{}
		x0 := r.X + r.W - float32(n-1)*dx
		fill.MoveTo(x0, r.Y+r.H)
		for i := n - 1; i >= 0; i-- {
			v := a.ses.rate.last(i)
			val := v.down
			if up {
				val = v.up
			}
			x, yy := r.X+r.W-float32(i)*dx, y(val)
			if i == n-1 {
				line.MoveTo(x, yy)
			} else {
				line.LineTo(x, yy)
			}
			fill.LineTo(x, yy)
		}
		fill.LineTo(r.X+r.W, r.Y+r.H).Close()
		pt.FillPathGradient(fill, ui.LinearGradient{From: col.Alpha(0.16), To: col.Alpha(0), Angle: 180})
		pt.StrokePath(line.Join(ui.RoundJoin), 1.6, col)
	}
}

// homeStats are the session's figures, four tiles.
func (a *App) homeStats(c *ui.Context, p *palette) {
	cells := a.statCells()
	for row := range 2 {
		ui.Row(c.Key(row)).FillWidth().Gap(12).Children(func() {
			for i := row * 2; i < row*2+2; i++ {
				x := cells[i]
				tile(c.Key(i), p, tr(x.name), x.n, x.u)
			}
		})
	}
}

// tile is a figure on a card, its name above.
func tile(c *ui.Context, p *palette, name, n, u string) {
	card(c, p).Grow(1).Basis(0).Padding(14, 16).Gap(6).Children(func() {
		caption(c, p, name)
		ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, n).FontSize(20).FontWeight(650).FontFeatures("tnum").LetterSpacing(-0.3).NoWrap()
			ui.Text(c, u).FontSize(11).TextColor(p.muted).NoWrap()
		})
	})
}

// clock redraws the home on each second of the session, as its clock
// turns: the traffic, a second apart but not on the second, would let a
// slow frame show 32 and then 34.
func (a *App) clock() {
	s := a.ses
	if a.ticking || s.since.IsZero() || s.phase != running {
		return
	}
	a.ticking = true
	d := time.Second - time.Since(s.since)%time.Second + 15*time.Millisecond
	time.AfterFunc(d, func() {
		mygo.RunOnMain(func() {
			a.ticking = false
			if !a.suspended && a.v.page == pageOverview && a.win != nil && a.win.IsVisible() {
				a.win.Invalidate()
			}
		})
	})
}

// Nodes.

func (a *App) phoneNodes(c *ui.Context, p *palette) {
	nodes := a.st.Nodes
	note := ""
	if len(nodes) > 0 {
		note = strconv.Itoa(len(nodes))
	}
	a.appBar(c, p, false, tr("Nodes"), note, func() {
		if tap(c, p, "zap", tr("Test all"), len(nodes) > 0) {
			a.testAll()
		}
		if tap(c, p, "clipboard-paste", tr("Paste link"), true) {
			a.paste(mygo.Clipboard.ReadText())
		}
		if tap(c, p, "plus", tr("Add node"), true) {
			a.v.edit = newEditor(nil)
		}
	})
	body(c, func() {
		if len(nodes) == 0 {
			ui.Column(c).Grow(1).Center().Gap(10).Padding(32).Children(func() {
				ui.Text(c, tr("No nodes yet.")).FontSize(20).FontWeight(650)
				ui.Text(c, tr("Paste a tsudoku:// link, or add one by hand.")).FontSize(13).TextColor(p.muted).TextAlign(ui.Center)
				ui.Row(c).Gap(8).Margin(10, 0, 0, 0).Children(func() {
					if ui.Button(c, tr("Paste link")).Clicked() {
						a.paste(mygo.Clipboard.ReadText())
					}
					if ui.PrimaryButton(c, tr("Add node")).Clicked() {
						a.v.edit = newEditor(nil)
					}
				})
			})
			return
		}
		a.v.nodeList.Key = func(i int) any { return nodes[i].ID }
		ui.List(c, &a.v.nodeList, len(nodes), func(i int) { a.phoneNode(c, p, i) }).Grow(1).Padding(0, 0, 12)
	})
	a.sheet(c, p)
	a.share(c, p)
	a.nodeMenu(c, p)
}

// phoneNode is a node on a card: its name and server, its latency. A tap
// chooses it, a long press or the dots open what else it does.
func (a *App) phoneNode(c *ui.Context, p *palette, i int) {
	n := &a.st.Nodes[i]
	c = c.Key(n.ID)
	on := n.ID == a.st.Current
	var row ui.Element
	ui.Column(c).FillWidth().Padding(0, edge, 10).Children(func() {
		row = a.phoneNodeRow(c, p, n, on)
	})
	switch {
	case row.LongPressed():
		mygo.Haptics.Medium()
		a.v.menuID, a.v.menuOpen = n.ID, true
	case row.Clicked():
		if !on {
			mygo.Haptics.Selection()
		}
		a.use(n.ID)
	}
}

func (a *App) phoneNodeRow(c *ui.Context, p *palette, n *profile.Node, on bool) ui.Element {
	bg := p.card
	if on {
		bg = p.card.Mix(p.accent, 0.08)
	}
	row := ui.Row(c).FillWidth().Height(68).Padding(0, 6, 0, 16).Gap(12).AlignItems(ui.Center).Radius(18).
		Background(bg).Focusable().Label(n.Name)
	if on {
		row.Border(1.5, p.accent.Alpha(0.55))
	} else if row.Pressed() {
		row.Background(p.card.Mix(p.ink, 0.04))
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
			ui.Text(c, n.Name).FontSize(15).FontWeight(600).SingleLine()
			sub := n.Config.Server
			if t := traits(&n.Config); len(t) > 0 {
				sub += " · " + strings.Join(t, " · ")
			}
			ui.Text(c, sub).FontSize(12).TextColor(p.muted).SingleLine()
		})
		d, tested := a.v.tests[n.ID]
		switch {
		case !tested:
		case d == nil:
			latency(c, p, "…", p.muted)
		case d.Error == "timeout":
			latency(c, p, tr("timed out"), p.danger)
		case d.Error != "":
			latency(c, p, tr("failed"), p.danger)
		default:
			latency(c, p, strconv.Itoa(d.MS)+" ms", msColor(p, d.MS))
		}
		if tap(c, p, "ellipsis", tr("More"), true) {
			a.v.menuID, a.v.menuOpen = n.ID, true
		}
	})
	return row
}

// nodeMenu is what else a node does, in a sheet from the foot. Back, a tap
// outside or Cancel closes it.
func (a *App) nodeMenu(c *ui.Context, p *palette) {
	n := a.st.Node(a.v.menuID)
	if n == nil {
		a.v.menuOpen = false
		return
	}
	_, _, bottom, _ := c.SafeArea()
	open := a.v.menuOpen
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		if panel.OverlayShortcut(0, ui.KeyBack) {
			open = false
		}
		backdrop.Background(ui.RGBA(10, 10, 9, 0.32)).AlignItems(ui.Stretch).Justify(ui.End)
		panel.FillWidth().Padding(8, 12, bottom+12).Background(p.card).Radius(28, 28, 0, 0).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: 280}, Exit: &ui.Motion{Y: 280}})
		ui.Box(c).Size(36, 4).Radius(2).Background(p.rule).AlignSelf(ui.Center).Margin(0, 0, 16, 0)
		ui.Text(c, n.Name).FontSize(20).FontWeight(650).SingleLine().Margin(0, 12, 12)
		item := func(name, ic string, col ui.Color, do func()) {
			r := ui.Row(c.Key(name)).FillWidth().Height(54).Gap(16).AlignItems(ui.Center).Padding(0, 12).Radius(14).
				Focusable().Role(ui.RoleButton).Label(name)
			if r.Pressed() {
				r.Background(p.ink.Alpha(0.05))
			}
			r.Children(func() {
				ui.Icon(c, icon[ic]).FontSize(19).TextColor(col)
				ui.Text(c, name).FontSize(15.5).TextColor(col)
			})
			if r.Clicked() {
				mygo.Haptics.Selection()
				open = false
				do()
			}
		}
		item(tr("Test the latency"), "zap", p.ink, func() { a.test(n.ID) })
		item(tr("Share"), "qr-code", p.ink, func() { a.v.qr = n.ID })
		item(tr("Edit"), "pencil", p.ink, func() { a.v.edit = newEditor(n) })
		item(tr("Delete"), "trash", p.danger, func() {
			e := newEditor(n)
			e.deleting = true // the editor asks once more
			a.v.edit = e
		})
	})
	a.v.menuOpen = open
}

// Activity.

// activity is the logs and the connections, a switch between them.
func (a *App) activity(c *ui.Context, p *palette) {
	v := &a.v
	conns := v.page == pageConns
	if conns {
		a.appBar(c, p, false, tr("Activity"), "", func() {
			if tap(c, p, "x", tr("Close all"), len(a.ses.conns) > 0) {
				a.ses.send(ctl.Command{Close: "*"})
			}
		})
	}
	idx, first := a.logsShown()
	if !conns {
		a.appBar(c, p, false, tr("Activity"), "", func() {
			if tap(c, p, "copy", tr("Copy"), len(idx) > 0) {
				a.copyLogs(idx, first)
			}
			if tap(c, p, "trash", tr("Clear"), a.ses.logs.n > 0) {
				a.clearLogs()
			}
		})
	}
	ui.Column(c).FillWidth().Shrink(0).Padding(0, edge, 8).Children(func() {
		sel := 0
		if conns {
			sel = 1
		}
		if i, ok := seg(c, p, "act", sel, tr("Logs"), tr("Connections")); ok {
			v.actConns = i == 1
			a.goTo(a.tabPage(2))
		}
	})
	if conns {
		body(c, func() { a.phoneConns(c, p) })
		return
	}
	body(c, func() { a.phoneLogs(c, p, idx, first) })
}

func (a *App) phoneLogs(c *ui.Context, p *palette, idx []uint64, first uint64) {
	v := &a.v
	r := &a.ses.logs
	ui.Row(c).FillWidth().Padding(4, edge, 8).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Grow(1).Children(func() {
			v.level, _ = seg(c, p, "level", v.level, tr("All"), tr("Info"), tr("Warnings"), tr("Errors"))
		})
	})
	v.logs.FollowEnd = true
	v.logs.Key = func(i int) any { return idx[i] }
	ui.List(c, &v.logs, len(idx), func(i int) {
		phoneLog(c, p, r.at(int(idx[i]-first)))
	}).Grow(1).Padding(4, 0).Children(func() {
		if len(idx) == 0 {
			empty(c, p, a.noLogs())
		}
	})
}

// phoneLog is a log: its time, and its message in the color of its level,
// three lines at most, which keeps a row cheap to lay out as it scrolls.
func phoneLog(c *ui.Context, p *palette, l *ctl.Log) {
	col := p.ink
	switch levelRank(l.Level) {
	case 0:
		col = p.muted.Alpha(0.6)
	case 2:
		col = p.accent
	case 3:
		col = p.danger
	}
	ui.Row(c).Padding(5, edge+4).Gap(12).AlignItems(ui.Start).Children(func() {
		ui.Text(c, l.Time.Format("15:04:05")).Font(mono).FontSize(10.5).TextColor(p.muted).NoWrap().Margin(1, 0, 0, 0)
		ui.Text(c, l.Message).Font(mono).FontSize(11.5).LineHeight(1.45).MaxLines(3).TextColor(col).Grow(1).Shrink(1)
	})
}

func (a *App) phoneConns(c *ui.Context, p *palette) {
	s := a.ses
	v := &a.v
	idx := a.connsShown()
	ui.Column(c).FillWidth().Padding(4, edge, 8).Gap(8).Children(func() {
		ui.SearchField(c, &v.query).Placeholder(tr("Host, IP or rule")).
			Capitalize(ui.CapitalizeNone).Autocorrect(false).FillWidth()
		n := strconv.Itoa(len(idx))
		if v.connQ != "" {
			n += " / " + strconv.Itoa(len(s.conns))
		}
		caption(c, p, n+" "+tr("open")).Margin(0, 4)
	})
	v.conns.Key = func(i int) any { return s.conns[idx[i]].ID }
	v.conns.KeepOffset = true
	now := time.Now()
	ui.List(c, &v.conns, len(idx), func(i int) {
		a.phoneConn(c, p, &s.conns[idx[i]], i, now)
	}).Grow(1).Padding(0, 0, 12).Children(func() {
		if len(idx) == 0 {
			empty(c, p, emptyConns(s.phase, v.connQ != ""))
		}
	})
}

// phoneConn is a connection on a card: where it goes and how, its text
// made once for as long as the list is the same.
func (a *App) phoneConn(c *ui.Context, p *palette, cn *ctl.Connection, i int, now time.Time) {
	t := &a.v.connTxt[i]
	if t[0] == "" {
		host := cn.Host
		if host == "" {
			host = cn.IP
		}
		t[0] = host + ":" + strconv.Itoa(int(cn.Port))
		dn, du := size(cn.Down)
		un, uu := size(cn.Up)
		t[1] = cn.Network + " · ↓" + dn + du + " ↑" + un + uu + " · " + clock(now.Sub(cn.Start))
		if cn.Rule != "" {
			t[1] += " · " + cn.Rule
		}
	}
	col := p.muted
	switch cn.Route {
	case "proxy":
		col = p.accent
	case "reject":
		col = p.danger
	}
	ui.Column(c).FillWidth().Padding(0, edge, 8).Children(func() {
		ui.Row(c).FillWidth().Height(64).Padding(0, 4, 0, 16).Gap(8).AlignItems(ui.Center).Radius(16).Background(p.card).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t[0]).FontSize(14).FontWeight(600).SingleLine().Grow(1).Shrink(1)
					ui.Text(c, tr(cn.Route)).FontSize(11).FontWeight(600).TextColor(col).NoWrap()
				})
				ui.Text(c, t[1]).FontSize(11.5).FontFeatures("tnum").TextColor(p.muted).SingleLine()
			})
			if tap(c, p, "x", tr("Close"), true) {
				a.ses.send(ctl.Command{Close: cn.ID})
			}
		})
	})
}

// Settings.

// group is rows on a card under a name, a faint line between them.
func group(c *ui.Context, p *palette, name string, rows func()) {
	ui.Column(c.Key(name)).FillWidth().Padding(0, edge).Children(func() {
		if name != "" {
			caption(c, p, name).Padding(22, 4, 8)
		}
		card(c, p).Padding(0, 16).Dividers(1, p.faint).Children(rows)
	})
}

// prow is a row of the settings: its name, a line under it, and what is at
// its end. It reports a tap, if it takes one.
func prow(c *ui.Context, p *palette, name, sub string, takes bool, end func()) bool {
	r := ui.Row(c.Key(name)).FillWidth().MinHeight(56).Padding(10, 0).Gap(12).AlignItems(ui.Center)
	if takes {
		r.Margin(0, -16).Padding(10, 16).Focusable().Role(ui.RoleButton).Label(name)
		if r.Pressed() {
			r.Background(p.ink.Alpha(0.04))
		}
	}
	r.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
			ui.Text(c, name).FontSize(15)
			if sub != "" {
				ui.Text(c, sub).FontSize(12.5).LineHeight(1.35).TextColor(p.muted)
			}
		})
		if end != nil {
			end()
		}
	})
	return takes && r.Clicked()
}

// crow is a row of the settings that chooses among words, under its name.
func crow(c *ui.Context, p *palette, name string, key any, sel int, labels ...string) (int, bool) {
	i, ok := sel, false
	ui.Column(c.Key(name)).FillWidth().Padding(14, 0).Gap(10).Children(func() {
		ui.Text(c, name).FontSize(15)
		i, ok = seg(c, p, key, sel, labels...)
	})
	return i, ok
}

// irow is a row of the settings that is typed in, under its name.
func irow(c *ui.Context, name string, in func()) {
	ui.Column(c.Key(name)).FillWidth().Padding(14, 0, 10).Gap(4).Children(func() {
		ui.Text(c, name).FontSize(15)
		in()
	})
}

func (a *App) phoneSettings(c *ui.Context, p *palette, s *profile.Settings, d *prefs, saved prefs) {
	version := mygo.App.Version()
	if version == "" {
		version = "dev"
	}
	a.appBar(c, p, false, tr("Settings"), "", nil)
	body(c, func() {
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).FillWidth().Padding(0, 0, 28).Children(func() {
				group(c, p, "", func() {
					if prow(c, p, tr("Rules"), tr("Rule lists and your own"), true, chevron(c, p)) {
						a.goTo(pageRules)
					}
					if prow(c, p, tr("Usage"), tr("Traffic by the hour and the day"), true, chevron(c, p)) {
						a.goTo(pageUsage)
					}
				})
				group(c, p, tr("General"), func() {
					if i, ok := crow(c, p, tr("Language"), "lang", index(langs[:], s.Lang), tr("System"), "English", "中文"); ok {
						s.Lang = langs[i]
						setLang(s.Lang)
						a.save()
						a.syncTray()
					}
					if i, ok := crow(c, p, tr("Appearance"), "theme", index(themes[:], s.Theme), tr("System"), tr("Light"), tr("Dark")); ok {
						s.Theme = themes[i]
						setTheme(s.Theme)
						a.save()
					}
				})
				group(c, p, tr("Proxy"), func() {
					prow(c, p, tr("Port"), "", false, func() {
						underline(c, p, &d.port).Font(mono).Width(96).TextAlign(ui.End).
							Placeholder(strconv.Itoa(profile.DefaultPort)).Label(tr("Port")).
							Keyboard(ui.KeyboardNumber).Autocorrect(false).ReturnKey(ui.ReturnDone)
					})
					at := "" // where other devices reach the proxy
					if s.LAN && a.v.lanIP != "" {
						at = a.v.lanIP + ":" + portOf(s)
					}
					prow(c, p, tr("Local network"), at, false, func() {
						on := s.LAN
						if ui.Switch(c, &on).Label(tr("Local network")).Changed() {
							s.LAN = on
							a.save()
							a.restart()
						}
					})
				})
				group(c, p, tr("TUN & DNS"), func() {
					prow(c, p, tr("TUN"), "", false, func() {
						on := s.TUN
						if ui.Switch(c, &on).Label(tr("TUN")).Changed() {
							s.TUN = on
							a.save()
							a.restart()
						}
					})
					if prow(c, p, tr("Per-app proxy"), appSummary(s), true, chevron(c, p)) {
						a.openApps()
					}
					irow(c, tr("DNS servers"), func() {
						ui.TextArea(c, &d.dns).Lines(2, 6).Font(mono).FontSize(12).
							Placeholder("https://1.1.1.1/dns-query\nhttps://dns.google/dns-query").Label(tr("DNS servers")).
							Capitalize(ui.CapitalizeNone).Autocorrect(false)
					})
				})
				group(c, p, tr("External API"), func() {
					irow(c, tr("Listen"), func() {
						underline(c, p, &d.listen).Font(mono).Placeholder("127.0.0.1:9090").Label(tr("Listen")).
							Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
					})
					irow(c, tr("Secret"), func() {
						ui.Row(c).AlignItems(ui.Center).Children(func() {
							in := underline(c, p, &d.secret).Font(mono).Grow(1).Label(tr("Secret")).
								Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
							if !a.v.showSecret {
								in.Password()
							}
							ic, tip := "eye", tr("Show")
							if a.v.showSecret {
								ic, tip = "eye-off", tr("Hide")
							}
							if tap(c, p, ic, tip, true) {
								a.v.showSecret = !a.v.showSecret
							}
							if tap(c, p, "refresh-cw", tr("Make one"), true) {
								d.secret = secret()
								a.v.showSecret = true
							}
						})
					})
					if at := a.ses.ready.API; at != "" {
						a.serving(c, p, s, "http://"+at)
					}
				})
				group(c, p, tr("Logs"), func() {
					if l, ok := crow(c, p, tr("Level"), "log", logIndex(s.Log), tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")); ok {
						a.setLog(logLevels[l])
					}
				})
				group(c, p, tr("About"), func() {
					prow(c, p, "tsudoku", version, false, nil)
					prow(c, p, tr("Data"), tr("Nodes, rules and settings"), false, func() {
						ui.Row(c).Gap(8).Children(func() {
							if ui.Button(c, tr("Import")).Clicked() {
								a.importBackup()
							}
							if ui.Button(c, tr("Export")).Clicked() {
								a.exportBackup()
							}
						})
					})
				})
			})
		})
		if *d != saved {
			ui.Column(c.Key("apply")).FillWidth().Padding(12, edge).Gap(10).Background(p.card).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(7, 7).Radius(3.5).Background(p.accent)
					ui.Text(c, tr("Changes not applied. Applying starts the connection again.")).FontSize(12.5).TextColor(p.muted).Grow(1).Shrink(1)
				})
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					if ui.Button(c, tr("Revert")).Clicked() {
						*d = saved
					}
					if ui.PrimaryButton(c, tr("Apply")).Clicked() {
						a.apply(*d)
					}
				})
			})
		}
	})
	a.appsSheet(c, p)
}

// chevron is the mark at the end of a row that opens a page.
func chevron(c *ui.Context, p *palette) func() {
	return func() { ui.Icon(c, icon["chevron-right"]).FontSize(16).TextColor(p.muted) }
}

// serving is where the external API answers, and what copies from it.
func (a *App) serving(c *ui.Context, p *palette, s *profile.Settings, url string) {
	ui.Row(c).FillWidth().Padding(6, 0).Margin(0, -12, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(7, 7).Radius(3.5).Background(p.accent)
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, tr("Serving at")).FontSize(12).TextColor(p.muted)
			ui.Text(c, url).Font(mono).FontSize(12.5).SingleLine()
		})
		if tap(c, p, "copy", tr("Copy the address"), true) {
			mygo.Clipboard.WriteText(url)
			a.toast(tr("Copied."))
		}
		if s.API.Secret != "" && tap(c, p, "lock", tr("Copy the secret"), true) {
			mygo.Clipboard.Write(transfer.TextData(s.API.Secret), mygo.ClipboardOptions{Concealed: true})
			a.toast(tr("Copied."))
		}
	})
}
