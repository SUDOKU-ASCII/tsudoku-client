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
	touch "github.com/egoist/mygo/ui/mobile"
)

// The phone's interface is four tabs, each a page under a bar of its own:
// Home, the nodes, the activity (logs and connections) and the settings,
// which hold the rules and the usage as pages that push over them.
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

func (a *App) phone(c *ui.Context, p *palette) {
	ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
		ui.Column(c.Key(a.v.page)).Grow(1).Basis(0).AlignItems(ui.Stretch).Clip().Children(func() {
			switch a.v.page {
			case pageOverview:
				a.home(c, p)
			case pageNodes:
				a.phoneNodes(c, p)
			case pageConns, pageLogs:
				a.activity(c, p)
			case pageRules:
				a.bar(c, p, true, a.heading(c, p, tr("Rules"), false), nil)
				body(c, func() { a.rulesPage(c, p) })
			case pageUsage:
				a.bar(c, p, true, a.heading(c, p, tr("Usage"), false), nil)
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

// tabBar is the bar of tabs at the foot of the screen, hidden while the
// keyboard is up.
func (a *App) tabBar(c *ui.Context, p *palette) {
	_, _, bottom, _ := c.SafeArea()
	if bottom > 120 {
		return
	}
	cur := tabOf(a.v.page)
	ui.Row(c).FillWidth().Shrink(0).Padding(0, 2, bottom, 2).Margin(0, 0, -bottom, 0).
		Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Role(ui.RoleTabList).Children(func() {
		for i, t := range tabs {
			on := i == cur
			it := ui.Column(c.Key(i)).Grow(1).Basis(0).Height(56).AlignItems(ui.Center).Justify(ui.Center).Gap(4).
				Focusable().Role(ui.RoleTab).Label(tr(t.name)).Checked(on)
			if it.Pressed() {
				it.Background(p.ink.Alpha(0.045))
			}
			ink, weight := p.muted, 400
			if on {
				ink, weight = p.ink, 600
			}
			it.Children(func() {
				if on {
					ui.Box(c.Key("mark")).Absolute().Top(0).Left(18).Right(18).Height(2).Background(p.accent)
				}
				ui.Icon(c, icon[t.icon]).FontSize(20).TextColor(ink)
				ui.Text(c, tr(t.name)).FontSize(10.5).FontWeight(weight).TextColor(ink).SingleLine().NoWrap()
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

// bar is the bar over a page: its head, and its actions at the end. A page
// that pushes over another has a way back.
func (a *App) bar(c *ui.Context, p *palette, back bool, head, actions func()) {
	left := float32(16)
	if back {
		left = 4
	}
	ui.Row(c).FillWidth().Height(56).Shrink(0).Padding(0, 4, 0, left).Gap(2).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
		if back && tap(c, p, "chevron-left", tr("Back"), true) {
			mygo.Haptics.Selection()
			a.goTo(pageSettings)
		}
		head()
		ui.Spacer(c)
		if actions != nil {
			actions()
		}
	})
}

// heading is a page's name in the bar, with the accent's square after it
// for a tab's.
func (a *App) heading(c *ui.Context, p *palette, s string, mark bool) func() {
	return func() {
		ui.Row(c).Gap(6).AlignItems(ui.Baseline).Shrink(1).Children(func() {
			display(c, s, 28).SingleLine()
			if mark {
				ui.Box(c).Size(6, 6).Background(p.accent)
			}
		})
	}
}

// tap is an icon in the bar or a row that acts, as big as a finger; off,
// it is faint and does nothing.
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

// segments is a row of options in one track, the chosen one filled in ink.
// It returns the option chosen and whether it changed.
func segments(c *ui.Context, p *palette, key any, sel int, labels ...string) (int, bool) {
	changed := false
	c = c.Key(key)
	ui.Row(c).FillWidth().Height(38).Padding(3).Gap(2).Background(p.faint).Radius(9).Role(ui.RoleTabList).Children(func() {
		for i, l := range labels {
			on := i == sel
			it := ui.Row(c.Key(i)).Grow(1).Basis(0).AlignItems(ui.Center).Justify(ui.Center).Radius(7).
				Focusable().Role(ui.RoleTab).Label(l).Checked(on)
			ink := p.muted
			switch {
			case on:
				it.Background(p.ink)
				ink = p.paper
			case it.Pressed():
				it.Background(p.ink.Alpha(0.08))
			}
			it.Children(func() {
				ui.Text(c, l).FontSize(13).FontWeight(500).TextColor(ink).SingleLine()
			})
			if it.Clicked() && !on {
				sel, changed = i, true
				mygo.Haptics.Selection()
			}
		}
	})
	return sel, changed
}

// Home.

// home is the switch, the node and how it goes: the mode, the TUN, the
// speeds of the last minute.
func (a *App) home(c *ui.Context, p *palette) {
	s := a.ses
	set := &a.st.Settings
	a.bar(c, p, false, a.heading(c, p, "tsudoku", true), nil)
	body(c, func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(12, 20, 20).Gap(12).Children(func() {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(8).Margin(0, 0, 6).Children(func() {
					if power(c, p, s.phase) {
						mygo.Haptics.Medium()
						a.toggle()
					}
					a.headlineSize(c, p, 38)
					ui.Row(c).Height(18).Children(func() {
						switch {
						case s.err != "":
							ui.Text(c, tr(s.err)).FontSize(13).TextColor(p.danger).SingleLine()
						case s.phase == running:
							ui.Text(c, clock(time.Since(s.since))).Font(mono).FontSize(13).TextColor(p.muted)
						case s.phase == idle:
							ui.Text(c, tr("Tap to connect")).FontSize(13).TextColor(p.muted)
						}
					})
				})

				a.nodeCard(c, p)

				ui.Column(c).FillWidth().Padding(12, 16, 14).Gap(10).Border(1, p.rule).Radius(10).Children(func() {
					label(c, tr("Mode")).TextColor(p.muted)
					mode := 0
					for i, m := range modeNames {
						if m.mode == set.Mode {
							mode = i
						}
					}
					if m, ok := segments(c, p, "mode", mode, tr("Rule"), tr("Global"), tr("Direct")); ok {
						a.setMode(modeNames[m].mode)
					}
				})

				ui.Row(c).FillWidth().Padding(12, 16).Gap(12).AlignItems(ui.Center).Border(1, p.rule).Radius(10).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
						ui.Text(c, tr("TUN")).FontSize(15).FontWeight(500)
						ui.Text(c, tr("Capture all traffic")).FontSize(12.5).TextColor(p.muted)
					})
					tun := set.TUN
					if ui.Switch(c, &tun).Label(tr("TUN")).Changed() {
						mygo.Haptics.Light()
						set.TUN = tun
						a.save()
						a.restart()
					}
				})

				a.traffic60(c, p)
			})
		})
	})
}

// power is the switch of the session: a round button in a ring, filled with
// the accent once on.
func power(c *ui.Context, p *palette, ph phase) bool {
	ring := p.faint
	switch ph {
	case running:
		ring = p.accent.Alpha(0.28)
	case starting:
		ring = p.accent.Alpha(0.16)
	}
	var b ui.Element
	ui.Box(c).Size(148, 148).Radius(74).Center().Border(1, ring).Children(func() {
		b = ui.Box(c).Size(120, 120).Radius(60).Center().Focusable().Label(tr("Connect"))
		fill, edge, ink := p.sheet, p.rule, p.ink
		switch ph {
		case running:
			fill, edge, ink = p.accent, p.accent, ui.Hex("#121211")
		case starting:
			fill, edge, ink = p.accent.Alpha(0.16), p.accent.Alpha(0.5), p.accent
		}
		if b.Pressed() {
			fill = fill.Mix(p.ink, 0.1)
		}
		b.Background(b.AnimateColor("fill", fill, ui.Smooth)).Border(1, b.AnimateColor("edge", edge, ui.Smooth))
		b.Children(func() {
			ui.Icon(c, icon["power"]).FontSize(40).TextColor(ink)
		})
	})
	return b.Clicked()
}

// nodeCard is the node in use and its latency, which a tap changes.
func (a *App) nodeCard(c *ui.Context, p *palette) {
	s := a.ses
	n := a.st.Node(a.st.Current)
	card := ui.Row(c).FillWidth().Padding(14, 16).Gap(12).AlignItems(ui.Center).Border(1, p.rule).Radius(10).
		Focusable().Role(ui.RoleButton).Label(tr("Nodes"))
	if card.Pressed() {
		card.Background(p.ink.Alpha(0.05))
	}
	card.Children(func() {
		if n == nil {
			ui.Text(c, tr("Add a node to begin →")).FontSize(14).TextColor(p.accent).Grow(1)
			return
		}
		ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
			label(c, tr("Node")).TextColor(p.muted)
			ui.Text(c, n.Name).FontSize(16).FontWeight(500).SingleLine()
			ui.Text(c, n.Config.Server).Font(mono).FontSize(11.5).TextColor(p.muted).SingleLine()
		})
		if s.phase == running {
			switch {
			case s.delaying || s.delay == nil:
				ui.Text(c, "— ms").Font(mono).FontSize(12.5).TextColor(p.muted)
			case s.delay.Error != "":
				ui.Text(c, tr("timed out")).Font(mono).FontSize(12.5).TextColor(p.danger)
			default:
				ui.Text(c, strconv.Itoa(s.delay.MS)+" ms").Font(mono).FontSize(12.5).TextColor(p.accent)
			}
		}
		ui.Icon(c, icon["chevron-right"]).FontSize(16).TextColor(p.muted)
	})
	if card.Clicked() {
		mygo.Haptics.Selection()
		a.goTo(pageNodes)
	}
}

// traffic60 is the speeds now over the last minute's lines.
func (a *App) traffic60(c *ui.Context, p *palette) {
	s := a.ses
	cur := s.rate.last(0)
	ui.Column(c).FillWidth().Padding(14, 16).Gap(10).Border(1, p.rule).Radius(10).Children(func() {
		ui.Row(c).Gap(18).AlignItems(ui.Baseline).Children(func() {
			label(c, tr("Traffic")).TextColor(p.muted).Grow(1)
			speed(c, p, "arrow-down", float64(cur.down), p.ink)
			speed(c, p, "arrow-up", float64(cur.up), p.accent)
		})
		box := ui.Box(c).FillWidth().Height(52)
		peak := float32(0)
		for i := range sparkSpan {
			v := s.rate.last(i)
			peak = max(peak, v.up, v.down)
		}
		top := max(peak*1.15, 4<<10)
		box.Draw(func(pt *ui.Painter, r ui.Rect) { a.drawSpark(pt, r, p, top) })
	})
}

// Nodes.

func (a *App) phoneNodes(c *ui.Context, p *palette) {
	nodes := a.st.Nodes
	a.bar(c, p, false, a.heading(c, p, tr("Nodes"), true), func() {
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
				slant(display(c, tr("No nodes yet."), 40)).TextColor(p.muted)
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
		ui.List(c, &a.v.nodeList, len(nodes), func(i int) { a.phoneNode(c, p, i) }).Grow(1)
	})
	a.sheet(c, p)
	a.share(c, p)
	a.nodeMenu(c)
}

// phoneNode is a row of the nodes: a tap chooses it, a long press or the
// dots open what else it does.
func (a *App) phoneNode(c *ui.Context, p *palette, i int) {
	n := &a.st.Nodes[i]
	c = c.Key(n.ID)
	on := n.ID == a.st.Current
	row := ui.Row(c).FillWidth().Height(64).Padding(0, 4, 0, 0).Gap(13).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Focusable().Label(n.Name)
	switch {
	case row.Pressed():
		row.Background(p.ink.Alpha(0.05))
	case on:
		row.Background(p.accent.Alpha(0.07))
	}
	row.Children(func() {
		bar := ui.Box(c).Size(3, 30)
		weight := 500
		if on {
			bar.Background(p.accent)
			weight = 600
		}
		ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
			ui.Text(c, n.Name).FontSize(15).FontWeight(weight).SingleLine()
			sub := n.Config.Server
			if t := traits(&n.Config); len(t) > 0 {
				sub += " · " + strings.Join(t, " · ")
			}
			ui.Text(c, sub).Font(mono).FontSize(11).TextColor(p.muted).SingleLine()
		})
		d, tested := a.v.tests[n.ID]
		switch {
		case !tested:
		case d == nil:
			ui.Text(c, "…").Font(mono).FontSize(12).TextColor(p.muted)
		case d.Error == "timeout":
			ui.Text(c, tr("timed out")).Font(mono).FontSize(12).TextColor(p.danger).NoWrap()
		case d.Error != "":
			ui.Text(c, tr("failed")).Font(mono).FontSize(12).TextColor(p.danger).NoWrap()
		default:
			col := p.ink
			if d.MS >= 800 {
				col = p.danger
			} else if d.MS >= 300 {
				col = p.accent
			}
			ui.Text(c, strconv.Itoa(d.MS)+" ms").Font(mono).FontSize(12).TextColor(col).NoWrap()
		}
		if tap(c, p, "ellipsis", tr("More"), true) {
			a.v.menuID, a.v.menuOpen = n.ID, true
		}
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

// nodeMenu is what else a node does, in a sheet from the foot.
func (a *App) nodeMenu(c *ui.Context) {
	n := a.st.Node(a.v.menuID)
	if n == nil {
		a.v.menuOpen = false
		return
	}
	touch.ActionSheet(c, &a.v.menuOpen, touch.ActionSheetOptions{Title: n.Name, Cancel: tr("Cancel")},
		touch.Action{Label: tr("Test the latency"), OnTap: func() { a.test(n.ID) }},
		touch.Action{Label: tr("Share"), OnTap: func() { a.v.qr = n.ID }},
		touch.Action{Label: tr("Edit"), OnTap: func() { a.v.edit = newEditor(n) }},
		touch.Action{Label: tr("Delete"), Destructive: true, OnTap: func() {
			e := newEditor(n)
			e.deleting = true // the editor asks once more
			a.v.edit = e
		}},
	)
}

// Activity.

// activity is the logs and the connections, which the bar's two heads choose
// between.
func (a *App) activity(c *ui.Context, p *palette) {
	v := &a.v
	conns := v.page == pageConns
	head := func() {
		for i, name := range [...]string{"Logs", "Connections"} {
			on := (i == 1) == conns
			it := ui.Column(c.Key(i)).Gap(3).Padding(9, 0, 8).Margin(0, 14, 0, 0).Focusable().Role(ui.RoleTab).Label(tr(name)).Checked(on)
			ink, bar := p.muted, ui.Transparent
			if on || it.Pressed() {
				ink = p.ink
			}
			if on {
				bar = p.accent
			}
			it.Children(func() {
				display(c, tr(name), 26).TextColor(ink).SingleLine()
				ui.Box(c).Height(2).Background(bar)
			})
			if it.Clicked() && !on {
				mygo.Haptics.Selection()
				v.actConns = i == 1
				a.goTo(a.tabPage(2))
			}
		}
	}
	if conns {
		a.bar(c, p, false, head, func() {
			if tap(c, p, "x", tr("Close all"), len(a.ses.conns) > 0) {
				a.ses.send(ctl.Command{Close: "*"})
			}
		})
		body(c, func() { a.phoneConns(c, p) })
		return
	}
	idx, first := a.logsShown()
	a.bar(c, p, false, head, func() {
		if tap(c, p, "copy", tr("Copy"), len(idx) > 0) {
			a.copyLogs(idx, first)
		}
		if tap(c, p, "trash", tr("Clear"), a.ses.logs.n > 0) {
			a.clearLogs()
		}
	})
	body(c, func() { a.phoneLogs(c, p, idx, first) })
}

func (a *App) phoneLogs(c *ui.Context, p *palette, idx []uint64, first uint64) {
	v := &a.v
	r := &a.ses.logs
	ui.Column(c).FillWidth().Padding(10, 16, 6).Children(func() {
		v.level, _ = segments(c, p, "level", v.level, tr("All"), tr("Info"), tr("Warnings"), tr("Errors"))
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

// phoneLog is a log: its time, and its message in the color of its level.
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
	ui.Row(c).Padding(4, 16).Gap(10).AlignItems(ui.Start).Children(func() {
		ui.Text(c, l.Time.Format("15:04:05")).Font(mono).FontSize(10.5).TextColor(p.muted).NoWrap().Margin(1, 0, 0, 0)
		ui.Text(c, l.Message).Font(mono).FontSize(11.5).LineHeight(1.4).TextColor(col).Grow(1).Shrink(1)
	})
}

func (a *App) phoneConns(c *ui.Context, p *palette) {
	s := a.ses
	v := &a.v
	idx := a.connsShown()
	ui.Column(c).FillWidth().Padding(10, 16, 6).Gap(8).Children(func() {
		ui.SearchField(c, &v.query).Placeholder(tr("Host, IP or rule")).
			Capitalize(ui.CapitalizeNone).Autocorrect(false).FillWidth()
		n := strconv.Itoa(len(idx))
		if v.connQ != "" {
			n += " / " + strconv.Itoa(len(s.conns))
		}
		label(c, n+" "+tr("open")).TextColor(p.muted)
	})
	v.conns.Key = func(i int) any { return s.conns[idx[i]].ID }
	v.conns.KeepOffset = true
	now := time.Now()
	ui.List(c, &v.conns, len(idx), func(i int) {
		a.phoneConn(c, p, &s.conns[idx[i]], i, now)
	}).Grow(1).Children(func() {
		if len(idx) == 0 {
			empty(c, p, emptyConns(s.phase, v.connQ != ""))
		}
	})
}

// phoneConn is a connection: where it goes and how, its text made once
// for as long as the list is the same.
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
	ui.Row(c).FillWidth().Height(60).Padding(0, 4, 0, 16).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, t[0]).FontSize(13.5).FontWeight(500).SingleLine().Grow(1).Shrink(1)
				ui.Text(c, tr(cn.Route)).Font(mono).FontSize(10.5).TextColor(col).NoWrap()
			})
			ui.Text(c, t[1]).Font(mono).FontSize(10.5).TextColor(p.muted).SingleLine()
		})
		if tap(c, p, "x", tr("Close"), true) {
			a.ses.send(ctl.Command{Close: cn.ID})
		}
	})
}

// Settings.

// group is rows under a name, ruled above and below, a line between them.
func group(c *ui.Context, p *palette, name string, rows func()) {
	ui.Column(c.Key(name)).FillWidth().Children(func() {
		top := float32(0) // the first group hangs from the bar's rule
		if name != "" {
			label(c, name).TextColor(p.muted).Padding(24, 20, 8)
			top = 1
		}
		ui.Column(c).FillWidth().Dividers(1, p.faint).BorderWidth(top, 0, 1, 0).BorderColor(p.rule).Children(rows)
	})
}

// prow is a row of the settings: its name, a line under it, and what is at
// its end. It reports a tap, if it takes one.
func prow(c *ui.Context, p *palette, name, sub string, takes bool, end func()) bool {
	r := ui.Row(c.Key(name)).FillWidth().MinHeight(56).Padding(10, 20).Gap(12).AlignItems(ui.Center)
	if takes {
		r.Focusable().Role(ui.RoleButton).Label(name)
		if r.Pressed() {
			r.Background(p.ink.Alpha(0.05))
		}
	}
	r.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, name).FontSize(15).FontWeight(500)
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

// crow is a row of the settings that chooses among words, set under its name.
func crow(c *ui.Context, p *palette, name string, key any, sel int, labels ...string) (int, bool) {
	i, ok := sel, false
	ui.Column(c.Key(name)).FillWidth().Padding(12, 20, 14).Gap(10).Children(func() {
		ui.Text(c, name).FontSize(15).FontWeight(500)
		i, ok = segments(c, p, key, sel, labels...)
	})
	return i, ok
}

// irow is a row of the settings that is typed in, under its name.
func irow(c *ui.Context, name string, in func()) {
	ui.Column(c.Key(name)).FillWidth().Padding(12, 20, 10).Gap(4).Children(func() {
		ui.Text(c, name).FontSize(15).FontWeight(500)
		in()
	})
}

func (a *App) phoneSettings(c *ui.Context, p *palette, s *profile.Settings, d *prefs, saved prefs) {
	a.bar(c, p, false, a.heading(c, p, tr("Settings"), true), nil)
	body(c, func() {
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).FillWidth().Padding(0, 0, 32).Children(func() {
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
					version := mygo.App.Version()
					if version == "" {
						version = "dev"
					}
					prow(c, p, "tsudoku "+version, "", false, nil)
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
			ui.Column(c.Key("apply")).FillWidth().Padding(12, 20).Gap(10).Background(p.paper).
				BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(7, 7).Background(p.accent)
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
	ui.Row(c).FillWidth().Padding(6, 8, 6, 20).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(7, 7).Background(p.accent)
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
