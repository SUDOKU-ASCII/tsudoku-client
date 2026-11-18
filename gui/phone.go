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

// The phone's interface is four tabs, numbered as the desktop's rail is:
// Home, the nodes, the activity (logs and connections) and the settings,
// which hold the rules and the usage as pages that push over them. It is
// set as the desktop is, a printed page in one column: the names in the
// serif, the small capitals over them, hairlines between, no boxes.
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
				a.masthead(c, p, true, a.title(c, tr("Rules")), "", nil)
				body(c, func() { a.rulesPage(c, p) })
			case pageUsage:
				a.masthead(c, p, true, a.title(c, tr("Usage")), "", nil)
				body(c, func() { a.usagePage(c, p) })
			case pageSettings:
				a.settingsPage(c, p)
			}
		})
		a.tabBar(c, p)
	})
}

// body is what a page holds under its head, clipped to the room left.
func body(c *ui.Context, f func()) {
	ui.Box(c).Grow(1).Clip().Children(func() {
		ui.Column(c).Absolute().Fill().Children(f)
	})
}

// tabBar is the tabs at the foot of the screen, numbered as the desktop's
// rail is, hidden while the keyboard is up.
func (a *App) tabBar(c *ui.Context, p *palette) {
	_, _, bottom, _ := c.SafeArea()
	if bottom > 120 {
		return
	}
	cur := tabOf(a.v.page)
	ui.Row(c).FillWidth().Shrink(0).Padding(0, 8, bottom, 8).Margin(0, 0, -bottom, 0).
		Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Role(ui.RoleTabList).Children(func() {
		for i, t := range tabs {
			on := i == cur
			it := ui.Column(c.Key(i)).Grow(1).Basis(0).Height(60).AlignItems(ui.Center).Justify(ui.Center).Gap(7).
				Focusable().Role(ui.RoleTab).Label(tr(t.name)).Checked(on)
			if it.Pressed() {
				it.Background(p.ink.Alpha(0.045))
			}
			ink := p.muted
			if on {
				ink = p.ink
			}
			it.Children(func() {
				ui.Icon(c, icon[t.icon]).FontSize(20).TextColor(ink)
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					if on {
						ui.Box(c).Size(4, 4).Background(p.accent)
					}
					label(c, "0"+strconv.Itoa(i+1)+" "+tr(t.name)).FontSize(9).TextColor(ink)
				})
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

// masthead is the head of a page: the wordmark, or the way back, and the
// page's actions; under them the page's name set large, a note at its end,
// and a rule.
func (a *App) masthead(c *ui.Context, p *palette, back bool, title func(), note string, actions func()) {
	ui.Column(c).FillWidth().Shrink(0).Padding(0, 24).Children(func() {
		ui.Row(c).FillWidth().Height(52).AlignItems(ui.Center).Children(func() {
			if back {
				b := ui.Row(c).Height(44).Gap(2).AlignItems(ui.Center).Margin(0, 0, 0, -10).Padding(0, 12, 0, 4).
					Radius(22).Focusable().Role(ui.RoleButton).Label(tr("Back"))
				if b.Pressed() {
					b.Background(p.ink.Alpha(0.06))
				}
				b.Children(func() {
					ui.Icon(c, icon["chevron-left"]).FontSize(20).TextColor(p.ink)
					ui.Text(c, tr("Settings")).FontSize(14).TextColor(p.muted).SingleLine()
				})
				if b.Clicked() {
					mygo.Haptics.Selection()
					a.goTo(pageSettings)
				}
			} else {
				ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
					display(c, "tsudoku", 24).SingleLine()
					ui.Box(c).Size(5, 5).Background(p.accent)
				})
			}
			ui.Spacer(c)
			if actions != nil {
				ui.Row(c).Margin(0, -12, 0, 0).Children(actions)
			}
		})
		if title != nil {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Baseline).Padding(10, 0, 16).Children(func() {
				title()
				ui.Spacer(c)
				if note != "" {
					label(c, note).TextColor(p.muted)
				}
			})
			hairline(c, p)
		}
	})
}

// title is a page's name, in the serif.
func (a *App) title(c *ui.Context, s string) func() {
	return func() { display(c, s, 44).SingleLine() }
}

// tap is an icon that acts, as big as a finger; off, it is faint and does
// nothing.
func tap(c *ui.Context, p *palette, ic, name string, on bool) bool {
	b := ui.Box(c.Key(ic)).Size(44, 44).Radius(22).Center().Focusable().Label(name).Disabled(!on)
	if on && b.Pressed() {
		b.Background(p.ink.Alpha(0.08))
	}
	b.Children(func() {
		ui.Icon(c, icon[ic]).FontSize(19).TextColor(p.ink).Opacity(0.3 + 0.7*b2f(on))
	})
	return on && b.Clicked()
}

// Home.

// home is the desktop's overview in one column: the state in a headline
// and the switch, the traffic, the session's figures beside the puzzle,
// and the mode and the TUN.
func (a *App) home(c *ui.Context, p *palette) {
	s := a.ses
	set := &a.st.Settings
	a.masthead(c, p, false, nil, "", nil)
	body(c, func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(10, 24, 20).Children(func() {
				label(c, "01 — "+tr("Status")).TextColor(p.muted)
				ui.Box(c).Height(10)
				a.headlineSize(c, p, 64)
				ui.Box(c).Height(12)
				ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
					a.homeNode(c, p)
					if bigSwitchSize(c, p, s.phase, 84, 46) {
						mygo.Haptics.Medium()
						a.toggle()
					}
				})
				ui.Box(c).Height(20)
				hairline(c, p)
				ui.Column(c).FillWidth().Height(170).Padding(16, 0, 12).Children(func() {
					a.trafficMin(c, p, 96)
				})
				hairline(c, p)
				ui.Row(c).FillWidth().Padding(14, 0).AlignItems(ui.Stretch).Children(func() {
					ui.Column(c).Grow(1).Basis(0).Padding(0, 18, 0, 0).Children(func() {
						a.statsGrid(c, p, 22)
					})
					ui.Box(c).Width(1).Background(p.rule)
					ui.Column(c).Padding(0, 0, 0, 18).Children(func() {
						a.gridFixed(c, p, 9*13)
					})
				})
				hairline(c, p)
				ui.Row(c).FillWidth().Height(56).Gap(12).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
					label(c, tr("Mode")).TextColor(p.muted)
					ui.Spacer(c)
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
				ui.Row(c).FillWidth().Height(56).Gap(12).AlignItems(ui.Center).Children(func() {
					label(c, tr("TUN")).TextColor(p.muted)
					ui.Text(c, tr("Capture all traffic")).FontSize(13).TextColor(p.muted).SingleLine().Shrink(1)
					ui.Spacer(c)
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
}

// homeNode is the node in use, its server and its latency, or why the
// session failed; a tap goes to the nodes.
func (a *App) homeNode(c *ui.Context, p *palette) {
	s := a.ses
	n := a.st.Node(a.st.Current)
	pick := ui.Column(c).Grow(1).Shrink(1).Gap(6).Focusable().Role(ui.RoleButton).Label(tr("Nodes"))
	if pick.Pressed() {
		pick.Opacity(0.6)
	}
	pick.Children(func() {
		if n == nil {
			ui.Text(c, tr("Add a node to begin →")).FontSize(15).TextColor(p.accent)
			return
		}
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, n.Name).FontSize(17).FontWeight(500).SingleLine().Shrink(1)
			ui.Icon(c, icon["chevron-right"]).FontSize(15).TextColor(p.muted)
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if s.err != "" {
				ui.Text(c, tr(s.err)).FontSize(12.5).TextColor(p.danger).SingleLine().Shrink(1)
				return
			}
			ui.Text(c, n.Config.Server).Font(mono).FontSize(11.5).TextColor(p.muted).SingleLine().Shrink(1)
			if s.phase != running {
				return
			}
			dot(c, p)
			switch {
			case s.delaying || s.delay == nil:
				ui.Text(c, "— ms").Font(mono).FontSize(11.5).TextColor(p.muted).NoWrap()
			case s.delay.Error != "":
				ui.Text(c, tr("timed out")).Font(mono).FontSize(11.5).TextColor(p.danger).NoWrap()
			default:
				ui.Text(c, strconv.Itoa(s.delay.MS)+" ms").Font(mono).FontSize(11.5).TextColor(p.accent).NoWrap()
			}
		})
	})
	if pick.Clicked() {
		mygo.Haptics.Selection()
		a.goTo(pageNodes)
	}
}

// Nodes.

func (a *App) phoneNodes(c *ui.Context, p *palette) {
	nodes := a.st.Nodes
	a.masthead(c, p, false, a.title(c, tr("Nodes")), count(len(nodes)), func() {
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
	a.nodeMenu(c, p)
}

// count is n as a note: two digits at least.
func count(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// phoneNode is a row of the nodes, set as a table of contents: its number,
// its name and server, its latency. A tap chooses it, a long press or the
// dots open what else it does.
func (a *App) phoneNode(c *ui.Context, p *palette, i int) {
	n := &a.st.Nodes[i]
	c = c.Key(n.ID)
	on := n.ID == a.st.Current
	var row ui.Element
	ui.Column(c).FillWidth().Children(func() {
		row = a.phoneNodeRow(c, p, n, i, on)
		ui.Box(c).Height(1).Margin(0, 24).Background(p.faint)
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

func (a *App) phoneNodeRow(c *ui.Context, p *palette, n *profile.Node, i int, on bool) ui.Element {
	row := ui.Row(c).FillWidth().Height(72).Padding(0, 12, 0, 24).Gap(14).AlignItems(ui.Center).Focusable().Label(n.Name)
	if row.Pressed() {
		row.Background(p.ink.Alpha(0.05))
	}
	row.Children(func() {
		num := ui.Text(c, count(i+1)).Font(mono).FontSize(11).Width(18).NoWrap()
		weight, ink := 400, p.muted
		if on {
			num.TextColor(p.accent)
			weight, ink = 600, p.ink
		} else {
			num.TextColor(p.muted)
		}
		ui.Column(c).Grow(1).Shrink(1).Gap(5).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, n.Name).FontSize(16).FontWeight(weight).TextColor(p.ink).SingleLine().Shrink(1)
				if on {
					ui.Box(c).Size(5, 5).Background(p.accent)
				}
			})
			sub := n.Config.Server
			if t := traits(&n.Config); len(t) > 0 {
				sub += " · " + strings.Join(t, " · ")
			}
			ui.Text(c, sub).Font(mono).FontSize(11).TextColor(ink).SingleLine()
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
	return row
}

// nodeMenu is what else a node does, in a sheet from the foot: the node's
// name over the actions, a rule between them. Back, a tap outside or Cancel
// closes it.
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
		panel.FillWidth().Padding(8, 24, bottom+8).Background(p.paper).Radius(18, 18, 0, 0).
			Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: 280}, Exit: &ui.Motion{Y: 280}})
		ui.Box(c).Size(36, 4).Radius(2).Background(p.rule).AlignSelf(ui.Center).Margin(0, 0, 18, 0)
		label(c, tr("Node")).TextColor(p.muted)
		display(c, n.Name, 34).SingleLine().Margin(8, 0, 16, 0)
		ui.Column(c).FillWidth().Dividers(1, p.faint).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Children(func() {
			item := func(name, ic string, col ui.Color, do func()) {
				r := ui.Row(c.Key(name)).FillWidth().Height(56).Gap(14).AlignItems(ui.Center).Margin(0, -24).Padding(0, 24).
					Focusable().Role(ui.RoleButton).Label(name)
				if r.Pressed() {
					r.Background(p.ink.Alpha(0.05))
				}
				r.Children(func() {
					ui.Icon(c, icon[ic]).FontSize(18).TextColor(col)
					ui.Text(c, name).FontSize(16).TextColor(col)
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
			item(tr("Cancel"), "x", p.muted, func() {})
		})
	})
	a.v.menuOpen = open
}

// Activity.

// activity is the logs and the connections, whose two names, set large,
// choose between them.
func (a *App) activity(c *ui.Context, p *palette) {
	v := &a.v
	conns := v.page == pageConns
	head := func() {
		ui.Row(c).Gap(14).AlignItems(ui.Baseline).Shrink(1).Children(func() {
			for i, name := range [...]string{"Logs", "Connections"} {
				on := (i == 1) == conns
				it := ui.Box(c.Key(i)).Focusable().Role(ui.RoleTab).Label(tr(name)).Checked(on)
				ink := p.muted.Alpha(0.55)
				if on || it.Pressed() {
					ink = p.ink
				}
				it.Children(func() {
					display(c, tr(name), 40).TextColor(ink).SingleLine()
				})
				if it.Clicked() && !on {
					mygo.Haptics.Selection()
					v.actConns = i == 1
					a.goTo(a.tabPage(2))
				}
			}
		})
	}
	if conns {
		a.masthead(c, p, false, head, "", func() {
			if tap(c, p, "x", tr("Close all"), len(a.ses.conns) > 0) {
				a.ses.send(ctl.Command{Close: "*"})
			}
		})
		body(c, func() { a.phoneConns(c, p) })
		return
	}
	idx, first := a.logsShown()
	a.masthead(c, p, false, head, "", func() {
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
	ui.Row(c).FillWidth().Padding(8, 24, 8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
		v.level, _ = choice(c, p, "level", v.level, tr("All"), tr("Info"), tr("Warnings"), tr("Errors"))
		ui.Spacer(c)
		label(c, strconv.Itoa(len(idx))).TextColor(p.muted)
	})
	v.logs.FollowEnd = true
	v.logs.Key = func(i int) any { return idx[i] }
	ui.List(c, &v.logs, len(idx), func(i int) {
		phoneLog(c, p, r.at(int(idx[i]-first)))
	}).Grow(1).Padding(6, 0).Children(func() {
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
	ui.Row(c).Padding(5, 24).Gap(12).AlignItems(ui.Start).Children(func() {
		ui.Text(c, l.Time.Format("15:04:05")).Font(mono).FontSize(10.5).TextColor(p.muted).NoWrap().Margin(1, 0, 0, 0)
		ui.Text(c, l.Message).Font(mono).FontSize(11.5).LineHeight(1.45).MaxLines(3).TextColor(col).Grow(1).Shrink(1)
	})
}

func (a *App) phoneConns(c *ui.Context, p *palette) {
	s := a.ses
	v := &a.v
	idx := a.connsShown()
	ui.Column(c).FillWidth().Padding(12, 24, 10).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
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
	ui.Column(c).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Height(64).Padding(0, 12, 0, 24).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(5).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t[0]).FontSize(14).FontWeight(500).SingleLine().Grow(1).Shrink(1)
					label(c, tr(cn.Route)).TextColor(col)
				})
				ui.Text(c, t[1]).Font(mono).FontSize(10.5).TextColor(p.muted).SingleLine()
			})
			if tap(c, p, "x", tr("Close"), true) {
				a.ses.send(ctl.Command{Close: cn.ID})
			}
		})
		ui.Box(c).Height(1).Margin(0, 24).Background(p.faint)
	})
}

// Settings.

// group is rows under a numbered name, ruled above and below, a fainter
// line between them.
func group(c *ui.Context, p *palette, name string, rows func()) {
	ui.Column(c.Key(name)).FillWidth().Padding(0, 24).Children(func() {
		top := float32(0) // the first group hangs from the head's rule
		if name != "" {
			label(c, name).TextColor(p.muted).Padding(30, 0, 10)
			top = 1
		}
		ui.Column(c).FillWidth().Dividers(1, p.faint).BorderWidth(top, 0, 1, 0).BorderColor(p.rule).Children(rows)
	})
}

// prow is a row of the settings: its name, a line under it, and what is at
// its end. It reports a tap, if it takes one.
func prow(c *ui.Context, p *palette, name, sub string, takes bool, end func()) bool {
	r := ui.Row(c.Key(name)).FillWidth().MinHeight(58).Padding(10, 0).Gap(12).AlignItems(ui.Center)
	if takes {
		r.Margin(0, -24).Padding(10, 24).Focusable().Role(ui.RoleButton).Label(name)
		if r.Pressed() {
			r.Background(p.ink.Alpha(0.05))
		}
	}
	r.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
			ui.Text(c, name).FontSize(15.5)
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

// crow is a row of the settings that chooses among words, set after its name.
func crow(c *ui.Context, p *palette, name string, key any, sel int, labels ...string) (int, bool) {
	i, ok := sel, false
	ui.Row(c.Key(name)).FillWidth().MinHeight(58).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(15.5).Shrink(1)
		ui.Spacer(c)
		i, ok = choice(c, p, key, sel, labels...)
	})
	return i, ok
}

// irow is a row of the settings that is typed in, under its name.
func irow(c *ui.Context, name string, in func()) {
	ui.Column(c.Key(name)).FillWidth().Padding(14, 0, 10).Gap(4).Children(func() {
		ui.Text(c, name).FontSize(15.5)
		in()
	})
}

func (a *App) phoneSettings(c *ui.Context, p *palette, s *profile.Settings, d *prefs, saved prefs) {
	version := mygo.App.Version()
	if version == "" {
		version = "dev"
	}
	a.masthead(c, p, false, a.title(c, tr("Settings")), version, nil)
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
				group(c, p, "01 — "+tr("General"), func() {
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
				group(c, p, "02 — "+tr("Proxy"), func() {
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
				group(c, p, "03 — "+tr("TUN & DNS"), func() {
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
				group(c, p, "04 — "+tr("External API"), func() {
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
				group(c, p, "05 — "+tr("Logs"), func() {
					if l, ok := crow(c, p, tr("Level"), "log", logIndex(s.Log), tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")); ok {
						a.setLog(logLevels[l])
					}
				})
				group(c, p, "06 — "+tr("About"), func() {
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
			ui.Column(c.Key("apply")).FillWidth().Padding(12, 24).Gap(10).Background(p.paper).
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
	ui.Row(c).FillWidth().Padding(6, 0).Margin(0, -12, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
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
