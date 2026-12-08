package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The phone's interface is four tabs: Home, the nodes, the activity (logs
// and connections) and the settings, which hold the rules and the usage as
// pages that push over them. It is quieter than the desktop's page: one
// sans, rounded cards on the paper, the accent kept for what is live.
//
// It is made once and follows the state: a second of traffic runs the
// texts that show it and repaints the chart, nothing else; lists are
// virtual, their rows made as they scroll into view; a tab not shown is
// not made; and nothing breathes while it scrolls.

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
		if a.actC.Peek() {
			return pageConns
		}
		return pageLogs
	}
	return pageSettings
}

// phoneIn is how a page comes in: it rises a little as it shows; the one
// it replaces goes at once.
var phoneIn = s.Of(
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, ExitDuration: -1}),
	s.Enter(s.Y(14), s.Opacity(0)),
)

func (a *App) phone(p *palette) {
	shown := func() page {
		if pg := a.page.Get(); pg != pageLogs {
			return pg
		}
		return pageConns // the two are one tab: their switch is its own
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Stretch), s.Overflow(s.Clip)).Children(func() {
			ui.DynamicOn(shown, func(pg page) {
				ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Align(s.Stretch), phoneIn).Children(func() {
					switch pg {
					case pageOverview:
						a.home(p)
					case pageNodes:
						a.phoneNodes(p)
					case pageConns:
						a.activity(p)
					case pageRules:
						a.appBar(p, true, tr("Rules"), nil)
						body(func() { a.rulesPage(p) })
					case pageUsage:
						a.appBar(p, true, tr("Usage"), nil)
						body(func() { a.usagePage(p) })
					case pageSettings:
						a.settingsPage(p)
					}
				})
			})
		})
		a.tabBar(p)
	})
	// What opens over the page, over the bar too.
	a.editSheet(p)
	a.shareDialog(p)
	a.nodeMenu(p)
	a.appsSheet(p)
}

// body is what a page holds under its bar, in the room left.
func body(f func()) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Stretch), s.Overflow(s.Clip)).Children(f)
}

// card is a rounded surface on the paper.
func card(p *palette) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Background(p.card), s.Radius(rad(20)), raised(p, s.BoxShadow{}))
}

// tabBar is the tabs at the foot of the screen, the chosen one's icon in
// a pill, hidden while the keyboard is up.
func (a *App) tabBar(p *palette) {
	safe := ui.Current().SafeArea()
	bar := ui.Row().Role(ui.RoleTabList).Style(s.Width(s.Fill), s.NoShrink(true), s.Background(p.card), s.Dynamic(func() s.Attr {
		b := safe.Get().Bottom
		// Under the system's bar, its room padded.
		return s.Of(s.Padding(0, 8, b, 8), s.Margin(0, 0, -b, 0))
	}))
	bar.Hidden(func() bool { return safe.Get().Bottom > keyboardUp })
	if cur.depth == puffy {
		bar.Style(s.BorderWidth(cur.stroke, 0, 0, 0), s.BorderColor(p.accent.Alpha(0.45)), s.Radius(24, 24, 0, 0),
			s.Shadow(s.BoxShadow{Y: -4, Blur: 20, Color: p.hot.Alpha(0.12)}))
	} else {
		bar.Style(s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(p.faint))
	}
	bar.Children(func() {
		for i, t := range tabs {
			on := func() bool { return tabOf(a.page.Get()) == i }
			it := ui.Column().Focusable().Role(ui.RoleTab).Label(tr(t.name)).Checked(on).Group().Style(
				s.Grow(1), s.Basis(0), s.Height(72), s.Align(s.Center), s.Justify(s.Center), s.Gap(5),
				s.TextColor(p.muted), s.FontWeight(s.Medium), s.Checked(s.TextColor(p.ink), s.FontWeight(s.Semibold)), colorsTo,
			)
			it.Children(func() {
				pb := ui.Box().Style(s.Width(60), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
					s.Background(p.ink.Alpha(0)), s.GroupPressed(s.Background(p.ink.Alpha(0.06)), s.Scale(0.94)),
					s.When(on, s.Background(p.accent.Alpha(0.16))), snappy)
				if cur.depth == puffy {
					pb.Style(s.When(on, s.Background(p.accent), ui.GradientFill(flagGradient)))
				}
				pb.Children(func() {
					ic := ui.Icon(icon[t.icon]).Style(s.FontSize(20), s.When(on, s.TextColor(p.hot)))
					if cur.depth == puffy {
						ic.Style(s.When(on, s.TextColor(p.onAccent)))
					}
				})
				ui.Text(tr(t.name)).Style(s.FontSize(12), s.SingleLine(true))
			})
			it.OnClick(func() {
				if pg := a.tabPage(i); a.page.Peek() != pg {
					mygo.Haptics.Selection()
					a.goTo(pg)
				}
			})
		}
	})
}

// appBar is the head of a page: the way back or none, its name, and its
// actions.
func (a *App) appBar(p *palette, back bool, name any, actions func()) {
	ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(64), s.Padding(0, 8, 0, edge+4), s.Gap(8), s.Align(s.Center)).Children(func() {
		if back {
			ui.Box().Style(s.Margin(0, 0, 0, -edge)).Children(func() {
				tap(p, "chevron-left", tr("Back"), nil, func() {
					mygo.Haptics.Selection()
					a.goTo(pageSettings)
				})
			})
		}
		switch n := name.(type) {
		case string:
			head(n, 24).Style(s.SingleLine(true), s.Shrink(1))
			if !back && n == "tsudoku" {
				brandMark(p, 24)
			}
		case func() string:
			head(n, 24).Style(s.SingleLine(true), s.Shrink(1))
		}
		ui.Spacer()
		if actions != nil {
			ui.Row().Children(actions)
		}
	})
}

// caption is the name over a card, or a figure.
func caption[V ui.StringValue](p *palette, v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(p.muted), s.SingleLine(true))
}

// Home.

// home is the state and its switch with the node, the traffic, the
// session's figures, and the mode and the TUN, each on a card.
func (a *App) home(p *palette) {
	a.appBar(p, false, "tsudoku", nil)
	body(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, edge, 20), s.Gap(12)).Children(func() {
				a.homeState(p)
				card(p).Style(s.Height(196), s.Padding(16, 18, 14)).Children(func() { a.homeTraffic(p) })
				a.homeStats(p)
				card(p).Style(s.Padding(14, 16, 16), s.Gap(12)).Children(func() {
					caption(p, tr("Mode"))
					seg(p, "mode", []string{tr("Rule"), tr("Global"), tr("Direct")},
						func() int { return modeIndex(a.settings().Mode) },
						func(i int) { a.setMode(modeNames[i].mode) })
				})
				card(p).Style(s.Padding(14, 16)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3)).Children(func() {
							ui.Text(tr("TUN")).Style(s.FontSize(15), s.FontWeight(s.Semibold))
							ui.Text(tr("Capture all traffic")).Style(s.FontSize(12.5), s.TextColor(p.muted), s.SingleLine(true))
						})
						toggle(tr("TUN"), func() bool { return a.settings().TUN }, a.setTUN)
					})
				})
			})
		})
	})
}

var states = [...]string{idle: "Offline", starting: "Connecting", running: "Connected"}

// homeState is the session's state and its switch over the node in use,
// which a tap opens the nodes from.
func (a *App) homeState(p *palette) {
	run := func() bool { return a.phase() == running }
	card(p).Style(s.When(run, s.Background(p.tint)), colorsTo).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(18, 18, 16, 20), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					head(func() string { return tr(states[a.phase()]) }, 26).Style(s.SingleLine(true), s.Shrink(1)).
						ContentTransition(ui.ContentTransition{})
					if cur.heart {
						ui.Show(run, func() {
							ui.Box().Style(snappy, s.Enter(s.Scale(0.3), s.Opacity(0)), s.Exit(s.Scale(0.3), s.Opacity(0))).Children(func() { heart(22) })
						})
					}
				})
				ui.Text(func() string {
					switch a.phase() {
					case running:
						if !a.ses.since.IsZero() {
							return clock(a.uptime())
						}
					case starting:
						return "…"
					}
					return tr("Tap to connect")
				}).Style(s.FontSize(13), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true))
			})
			a.bigSwitch(p, 68, 40)
		})
		ui.Box().Style(s.Height(1), s.Margin(0, 20), s.Background(p.faint))
		a.homeNode(p)
	})
}

// homeNode is the node in use, its server and its latency, or why the
// session failed; a tap goes to the nodes.
func (a *App) homeNode(p *palette) {
	type look struct{ node, failed, running bool }
	key := func() look {
		return look{node: a.node() != nil, failed: a.ses.err != "", running: a.phase() == running}
	}
	ui.Row().Focusable().Role(ui.RoleButton).Label(tr("Nodes")).Style(
		s.Width(s.Fill), s.Padding(14, 16, 16, 20), s.Gap(12), s.Align(s.Center), s.Radius(0, 0, rad(20), rad(20)),
		s.Background(p.ink.Alpha(0)), s.Pressed(s.Background(p.ink.Alpha(0.04))), colorsTo,
	).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(pill(36, 12)), s.Align(s.Center), s.Justify(s.Center),
			s.Background(p.ink.Alpha(0.05)), s.NoShrink(true)).Children(func() {
			ui.Icon(icon["server"]).Style(s.FontSize(17), s.TextColor(p.ink))
		})
		ui.DynamicOn(key, func(k look) {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3), s.MinWidth(0)).Children(func() {
				if !k.node {
					ui.Text(tr("Add a node to begin →")).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(p.hot))
					return
				}
				ui.Text(func() string {
					if n := a.node(); n != nil {
						return n.Name
					}
					return ""
				}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
				if k.failed {
					ui.Text(func() string { a.t.state.Get(); return tr(a.ses.err) }).
						Style(s.FontSize(12.5), s.TextColor(p.danger), s.SingleLine(true))
					return
				}
				ui.Text(func() string {
					if n := a.node(); n != nil {
						return n.Config.Server
					}
					return ""
				}).Style(s.FontSize(12.5), s.TextColor(p.muted), s.SingleLine(true))
			})
			if k.node && k.running {
				a.latencyChip(p, func() (string, s.Color) {
					a.t.state.Get()
					d := a.ses.delay
					switch {
					case a.ses.delaying || d == nil:
						return "—", p.muted
					case d.Error != "":
						return tr("timed out"), p.danger
					}
					return strconv.Itoa(d.MS) + " ms", msColor(p, d.MS)
				})
			}
		})
		ui.Icon(icon["chevron-right"]).Style(s.FontSize(16), s.TextColor(p.muted))
	}).OnClick(func() {
		mygo.Haptics.Selection()
		a.goTo(pageNodes)
	})
}

// latencyChip is a delay in a chip of its color.
func (a *App) latencyChip(p *palette, of func() (string, s.Color)) {
	type chip struct {
		text string
		col  s.Color
	}
	ui.DynamicOn(func() chip { t, c := of(); return chip{t, c} }, func(c chip) {
		ui.Text(c.text).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.FontFeatures("tnum"), s.TextColor(c.col), s.NoWrap(true),
			s.Padding(4, 9), s.Radius(pill(22, 9)), s.Background(c.col.Alpha(0.12)), s.NoShrink(true))
	})
}

// homeTraffic is the speeds now over the last minute of them.
func (a *App) homeTraffic(p *palette) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(18), s.Align(s.Baseline)).Children(func() {
		caption(p, tr("Traffic")).Style(s.Grow(1))
		phoneSpeed(p, "arrow-down", func() float32 { return a.sample0().down }, p.ink)
		phoneSpeed(p, "arrow-up", func() float32 { return a.sample0().up }, p.hot)
	})
	ui.Column().Style(s.Grow(1), s.Margin(14, 0, 0, 0)).Children(func() { a.chart(p, 0, false) })
}

func phoneSpeed(p *palette, ic string, v func() float32, col s.Color) {
	ui.Row().Style(s.Gap(4), s.Align(s.Baseline)).Children(func() {
		ui.Icon(icon[ic]).Style(s.FontSize(12), s.TextColor(col), s.Margin(0, 0, -1, 0))
		ui.Text(func() string { n, _ := rate(float64(v())); return n }).
			Style(s.FontSize(17), s.FontWeight(s.Semibold), s.FontFeatures("tnum"), s.NoWrap(true))
		ui.Text(func() string { _, u := rate(float64(v())); return u }).Style(s.FontSize(11), s.TextColor(p.muted), s.NoWrap(true))
	})
}

// homeStats are the session's figures, four tiles.
func (a *App) homeStats(p *palette) {
	cells := a.statCells()
	for row := range 2 {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			for i := row * 2; i < row*2+2; i++ {
				tile(p, tr(cells[i].name), cells[i].of)
			}
		})
	}
}

// tile is a figure on a card, its name above.
func tile[V ui.StringValue](p *palette, name V, of func() (string, string)) {
	card(p).Style(s.Grow(1), s.Basis(0), s.Padding(14, 16), s.Gap(6)).Children(func() {
		caption(p, name)
		ui.Row().Style(s.Gap(4), s.Align(s.Baseline)).Children(func() {
			ui.Text(func() string { n, _ := of(); return n }).
				Style(s.FontSize(20), s.FontWeight(650), s.FontFeatures("tnum"), s.LetterSpacing(-0.3), s.NoWrap(true))
			ui.Text(func() string { _, u := of(); return u }).Style(s.FontSize(11), s.TextColor(p.muted), s.NoWrap(true))
		})
	})
}

// Nodes.

func (a *App) phoneNodes(p *palette) {
	has := func() bool { return len(a.nodeList()) > 0 }
	a.appBar(p, false, func() string {
		if n := len(a.nodeList()); n > 0 {
			return tr("Nodes") + " · " + strconv.Itoa(n)
		}
		return tr("Nodes")
	}, func() {
		tap(p, "zap", tr("Test all"), has, a.testAll)
		tap(p, "clipboard-paste", tr("Paste link"), nil, func() { a.paste(mygo.Clipboard.ReadText()) })
		tap(p, "plus", tr("Add node"), nil, func() { a.edit.Set(newEditor(nil)) })
	})
	body(func() {
		ui.Show(has, func() {
			ui.List(a.nodeList, func(n profile.Node) string { return n.ID }, func(n profile.Node, _ ui.ListRow) {
				a.phoneNode(p, n)
			}).RowHeight(78).MoveAnimation(ui.Snappy).Style(s.Grow(1), s.Padding(0, 0, 12))
		}, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(32)).Children(func() {
				head(tr("No nodes yet."), 20)
				ui.Text(tr("Paste a tsudoku:// link, or add one by hand.")).Style(s.FontSize(13), s.TextColor(p.muted), s.TextAlign(s.Center))
				ui.Row().Style(s.Gap(8), s.Margin(10, 0, 0, 0)).Children(func() {
					button(tr("Paste link")).OnClick(func() { a.paste(mygo.Clipboard.ReadText()) })
					primaryButton(tr("Add node")).OnClick(func() { a.edit.Set(newEditor(nil)) })
				})
			})
		})
	})
}

// swipeTest is how far a node's card goes right before letting it go
// tests the node.
const swipeTest = 76

// phoneNode is a node on a card: its name and server, its latency. A tap
// chooses it, a long press or the dots open what else it does, and a
// swipe to the right tests it, the card springing back.
func (a *App) phoneNode(p *palette, n profile.Node) {
	on := func() bool { nd := a.node(); return nd != nil && nd.ID == n.ID }
	at, shown := ui.NewSignal(ui.Point{}), ui.NewSignal(ui.Point{})
	far := func() bool { return shown.Get().X >= swipeTest }
	ui.Watch(far, func(f, was bool) {
		if f && !was {
			mygo.Haptics.Light()
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, edge, 10)).Children(func() {
		// Behind the card, as it goes: the test, lit once far enough.
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(10), s.Left(edge), s.Right(edge), s.Radius(rad(18)),
			s.Padding(0, 22), s.Gap(8), s.Align(s.Center), s.Background(p.ink.Alpha(0.06)), s.TextColor(p.muted),
			s.When(far, s.Background(p.accent), s.TextColor(p.onAccent)), colorsTo,
			ui.LiveOpacity(func() float32 { return min(1, shown.Get().X/24) }),
		).Children(func() {
			ui.Icon(icon["zap"]).Style(s.FontSize(18))
			ui.Text(tr("Test")).Style(s.FontSize(13), s.FontWeight(s.Semibold))
		})
		r := ui.Row().Focusable().Role(ui.RoleButton).Label(n.Name).Style(
			s.Width(s.Fill), s.Height(68), s.Padding(0, 6, 0, 16), s.Gap(12), s.Align(s.Center), s.Radius(rad(18)),
			s.Background(p.card), s.BorderWidth(1.5), s.BorderColor(p.accent.Alpha(0)), framed(p),
			s.Pressed(s.Background(p.cardPress)),
			s.When(on, s.Background(p.tintNode), s.BorderColor(p.accent.Alpha(0.6))), colorsTo,
		)
		if cur.depth == puffy {
			r.Style(s.When(on, s.BorderColor(p.hot.Alpha(0.5)), s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: p.hot.Alpha(0.2)})))
		}
		r.Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Text(n.Name).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
				sub := n.Config.Server
				if t := traits(&n.Config); len(t) > 0 {
					sub += " · " + strings.Join(t, " · ")
				}
				ui.Text(sub).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
			})
			ui.Show(func() bool { _, ok := a.testOf(n.ID); return ok }, func() {
				a.latencyChip(p, func() (string, s.Color) {
					t, c, _ := a.latencyOf(p, n.ID)
					if d, ok := a.testOf(n.ID); ok && d == nil {
						t = "…"
					}
					return t, c
				})
			})
			tap(p, "ellipsis", tr("More"), nil, func() { a.menu.Set(n.ID) })
		})
		r.Draggable(at, ui.DraggableOptions{
			Axis:      s.Horizontal,
			Bounds:    &ui.Rect{W: swipeTest + 24},
			Snap:      func(ui.Point) ui.Point { return ui.Point{} },
			Animation: ui.Snappy,
			Shown:     shown,
			OnDragEnd: func(ui.Point) {
				if shown.Peek().X >= swipeTest {
					a.test(n.ID)
				}
			},
		})
		r.OnLongPress(func() {
			mygo.Haptics.Medium()
			a.menu.Set(n.ID)
		})
		r.OnClick(func() {
			if a.st.Current != n.ID {
				mygo.Haptics.Selection()
			}
			a.use(n.ID)
		})
	})
}

// nodeMenu is what else a node does, in a sheet from the foot. Back, a tap
// outside or Cancel closes it.
func (a *App) nodeMenu(p *palette) {
	open := openOf(a.menu)
	safe := ui.Current().SafeArea()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		n := a.st.Node(a.menu.Peek())
		if n == nil {
			return
		}
		id := n.ID
		backdrop.Style(s.Align(s.Stretch), s.Justify(s.End), dim(0.32))
		panel.Label(n.Name)
		panel.Style(s.Width(s.Fill), s.Padding(8, 12, 12), s.Background(p.card), s.Radius(rad(28), rad(28), 0, 0), framed(p),
			s.Dynamic(func() s.Attr { return s.PaddingBottom(safe.Get().Bottom + 12) }),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Enter(s.Y(320)), s.Exit(s.Y(320)))
		ui.Box().Style(s.Width(36), s.Height(4), s.Radius(2), s.Background(p.rule), s.AlignSelf(s.Center), s.Margin(0, 0, 16, 0))
		ui.Text(n.Name).Style(s.FontSize(20), s.FontWeight(650), s.SingleLine(true), s.Margin(0, 12, 12))
		item := func(name, ic string, col s.Color, do func()) {
			ui.Row().Focusable().Role(ui.RoleButton).Label(name).Style(
				s.Width(s.Fill), s.Height(54), s.Gap(16), s.Align(s.Center), s.Padding(0, 12), s.Radius(rad(14)),
				s.Background(p.ink.Alpha(0)), s.Pressed(s.Background(p.ink.Alpha(0.05))), colorsTo,
			).Children(func() {
				ui.Icon(icon[ic]).Style(s.FontSize(19), s.TextColor(col))
				ui.Text(name).Style(s.FontSize(15.5), s.TextColor(col))
			}).OnClick(func() {
				mygo.Haptics.Selection()
				a.menu.Set("")
				do()
			})
		}
		item(tr("Test the latency"), "zap", p.ink, func() { a.test(id) })
		item(tr("Share"), "qr-code", p.ink, func() { a.qr.Set(id) })
		item(tr("Edit"), "pencil", p.ink, func() {
			if n := a.st.Node(id); n != nil {
				a.edit.Set(newEditor(n))
			}
		})
		item(tr("Delete"), "trash", p.danger, func() {
			if n := a.st.Node(id); n != nil {
				e := newEditor(n)
				e.deleting.Set(true) // the editor asks once more
				a.edit.Set(e)
			}
		})
	})
}

// Activity.

// activity is the logs and the connections, a switch between them.
func (a *App) activity(p *palette) {
	a.appBar(p, false, tr("Activity"), func() {
		ui.Show(a.actC, func() {
			tap(p, "x", tr("Close all"), func() bool { a.t.conns.Get(); return len(a.ses.conns) > 0 },
				func() { a.ses.send(ctl.Command{Close: "*"}) })
		}, func() {
			tap(p, "copy", tr("Copy"), a.hasLogs, a.copyLogs)
			tap(p, "trash", tr("Clear"), a.hasLogs, a.clearLogs)
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, edge, 8)).Children(func() {
		seg(p, "act", []string{tr("Logs"), tr("Connections")}, func() int { return b2i(a.actC.Get()) }, func(i int) {
			a.actC.Set(i == 1)
			a.goTo(a.tabPage(2))
		})
	})
	body(func() {
		ui.Show(a.actC, func() { a.phoneConns(p) }, func() { a.phoneLogs(p) })
	})
}

func (a *App) phoneLogs(p *palette) {
	shown := ui.NewMemoFunc(a.logsShown, nil)
	ui.Row().Style(s.Width(s.Fill), s.Padding(4, edge, 8), s.NoShrink(true)).Children(func() {
		seg(p, "level", []string{tr("All"), tr("Info"), tr("Warnings"), tr("Errors")}, a.level.Get, a.level.Set)
	})
	ui.List(shown, func(sq uint64) uint64 { return sq }, func(sq uint64, _ ui.ListRow) {
		if l, ok := a.logAt(sq); ok {
			phoneLog(p, &l)
		}
	}).FollowEnd().EstimatedRowHeight(30).Style(s.Grow(1), s.Padding(4, 0)).Children(func() {
		empty(p, a.noLogs)
	})
}

// phoneLog is a log: its time, and its message in the color of its level,
// three lines at most, which keeps a row cheap to lay out as it scrolls.
func phoneLog(p *palette, l *ctl.Log) {
	col := p.ink
	switch levelRank(l.Level) {
	case 0:
		col = p.muted.Alpha(0.6)
	case 2:
		col = p.hot
	case 3:
		col = p.danger
	}
	ui.Row().Style(s.Padding(5, edge+4), s.Gap(12), s.Align(s.Start)).Children(func() {
		ui.Text(l.Time.Format("15:04:05")).Style(monoStyle(10.5, p.muted), s.NoWrap(true), s.Margin(1, 0, 0, 0))
		ui.Text(l.Message).Style(s.Font(mono), s.FontSize(11.5), s.LineHeight(1.45), s.MaxLines(3), s.TextColor(col),
			s.Grow(1), s.Shrink(1), s.MinWidth(0))
	})
}

func (a *App) phoneConns(p *palette) {
	shown := ui.NewMemoFunc(a.connsShown, nil)
	ui.Column().Style(s.Width(s.Fill), s.Padding(4, edge, 8), s.Gap(8), s.NoShrink(true)).Children(func() {
		sf := ui.SearchField(a.query).Placeholder(tr("Host, IP or rule")).Capitalize(ui.CapitalizeNone).Autocorrect(false)
		sf.Style(s.Width(s.Fill))
		if cur.depth == puffy {
			sf.Style(s.Radius(999))
		}
		caption(p, func() string { return a.connsCount(shown) }).Style(s.Margin(0, 4))
	})
	ui.List(shown, connKey, func(cn ctl.Connection, _ ui.ListRow) {
		a.phoneConn(p, cn)
	}).RowHeight(72).Style(s.Grow(1), s.Padding(0, 0, 12)).Children(func() {
		empty(p, a.noConns)
	})
}

// phoneConn is a connection on a card: where it goes and how.
func (a *App) phoneConn(p *palette, cn ctl.Connection) {
	col := routeColor(p, cn.Route)
	dn, du := size(cn.Down)
	un, uu := size(cn.Up)
	meta := cn.Network + " · ↓" + dn + du + " ↑" + un + uu
	age := a.age(cn.Start)
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, edge, 8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(64), s.Padding(0, 4, 0, 16), s.Gap(8), s.Align(s.Center), s.Radius(rad(16)),
			s.Background(p.card), framed(p)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(hostOf(&cn)).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1), s.Shrink(1))
					ui.Text(tr(cn.Route)).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(col), s.NoWrap(true))
				})
				ui.Text(func() string {
					m := meta + " · " + age()
					if cn.Rule != "" {
						m += " · " + cn.Rule
					}
					return m
				}).Style(s.FontSize(11.5), s.FontFeatures("tnum"), s.TextColor(p.muted), s.SingleLine(true))
			})
			tap(p, "x", tr("Close"), nil, func() { a.ses.send(ctl.Command{Close: cn.ID}) })
		})
	})
}

// Settings.

// group is rows on a card under a name, a faint line between them.
func group(p *palette, name string, rows func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, edge)).Children(func() {
		if name != "" {
			caption(p, name).Style(s.Padding(22, 4, 8))
		}
		card(p).Style(s.Padding(0, 16)).Dividers(s.Rule{Width: 1, Color: p.faint}).Children(rows)
	})
}

// prow is a row of the settings: its name, a line under it, and what is at
// its end. A row that takes a tap does fn on it.
func prow(p *palette, name string, sub func() string, fn func(), end func()) {
	r := ui.Row().Style(s.Width(s.Fill), s.MinHeight(56), s.Padding(10, 0), s.Gap(12), s.Align(s.Center))
	if fn != nil {
		r.Focusable().Role(ui.RoleButton).Label(name).Style(s.Margin(0, -16), s.Padding(10, 16),
			s.Background(p.ink.Alpha(0)), s.Pressed(s.Background(p.ink.Alpha(0.04))), colorsTo).OnClick(fn)
	}
	r.Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3), s.MinWidth(0)).Children(func() {
			ui.Text(name).Style(s.FontSize(15))
			if sub != nil {
				ui.Text(sub).Style(s.FontSize(12.5), s.LineHeight(1.35), s.TextColor(p.muted)).Hidden(func() bool { return sub() == "" })
			}
		})
		if end != nil {
			end()
		}
	})
}

// crow is a row of the settings that chooses among words, under its name.
func crow(p *palette, name string, labels []string, sel func() int, set func(int)) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 0), s.Gap(10)).Children(func() {
		ui.Text(name).Style(s.FontSize(15))
		seg(p, name, labels, sel, set)
	})
}

// irow is a row of the settings that is typed in, under its name.
func irow(name string, in func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 0, 10), s.Gap(4)).Children(func() {
		ui.Text(name).Style(s.FontSize(15))
		in()
	})
}

// chevron is the mark at the end of a row that opens a page.
func chevron(p *palette) func() {
	return func() { ui.Icon(icon["chevron-right"]).Style(s.FontSize(16), s.TextColor(p.muted)) }
}

func (a *App) phoneSettings(p *palette) {
	d := a.v.prefs
	a.appBar(p, false, tr("Settings"), nil)
	safe := ui.Current().SafeArea()
	st := ui.NewScrollState()
	st.ScrollTo(0, a.v.settingsY)
	ui.OnCleanup(func() { a.v.settingsY = st.Y() })
	body(func() {
		ui.ScrollView().TrackScroll(st).Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 28)).Children(func() {
				group(p, "", func() {
					prow(p, tr("Rules"), func() string { return tr("Rule lists and your own") }, func() { a.goTo(pageRules) }, chevron(p))
					prow(p, tr("Usage"), func() string { return tr("Traffic by the hour and the day") }, func() { a.goTo(pageUsage) }, chevron(p))
				})
				group(p, tr("General"), func() {
					crow(p, tr("Language"), []string{tr("System"), "English", "中文"},
						func() int { return index(langs[:], a.settings().Lang) },
						func(i int) { a.setLanguage(langs[i]) })
					crow(p, tr("Appearance"), []string{tr("System"), tr("Light"), tr("Dark")},
						func() int { return index(themes[:], a.settings().Theme) },
						func(i int) {
							a.st.Settings.Theme = themes[i]
							setTheme(themes[i])
							a.save()
						})
				})
				group(p, tr("Skin"), func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16, 0)).Children(func() { a.skinPicker(p, 3) })
				})
				group(p, tr("Proxy"), func() {
					prow(p, tr("Port"), nil, nil, func() {
						in := underline(p, d.port).Placeholder(strconv.Itoa(profile.DefaultPort)).Keyboard(ui.KeyboardNumber).
							Autocorrect(false).ReturnKey(ui.ReturnDone)
						in.Label(tr("Port"))
						in.Style(s.Font(mono), s.Width(96), s.TextAlign(s.End))
					})
					prow(p, tr("Local network"), a.lanAt, nil, func() {
						toggle(tr("Local network"), func() bool { return a.settings().LAN }, func(on bool) {
							a.set(func(st *profile.Settings) { st.LAN = on }, true)
						})
					})
				})
				group(p, tr("TUN & DNS"), func() {
					prow(p, tr("TUN"), nil, nil, func() {
						toggle(tr("TUN"), func() bool { return a.settings().TUN }, a.setTUN)
					})
					prow(p, tr("Per-app proxy"), func() string { return appSummary(a.settings()) }, a.openApps, chevron(p))
					irow(tr("DNS servers"), func() { dnsArea(d.dns) })
				})
				group(p, tr("External API"), func() {
					irow(tr("Listen"), func() {
						in := underline(p, d.listen).Placeholder("127.0.0.1:9090").Keyboard(ui.KeyboardURL).
							Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
						in.Label(tr("Listen"))
						in.Style(s.Font(mono))
					})
					irow(tr("Secret"), func() {
						ui.Row().Style(s.Align(s.Center)).Children(func() {
							a.secretInput(p, func(n, ic string, fn func()) { tap(p, ic, n, nil, fn) })
						})
					})
					ui.Show(func() bool { return a.serving() != "" }, func() { a.servingRow(p) })
				})
				group(p, tr("Logs"), func() {
					crow(p, tr("Level"), []string{tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")},
						func() int { return logIndex(a.settings().Log) },
						func(i int) { a.setLog(logLevels[i]) })
				})
				group(p, tr("About"), func() {
					prow(p, "tsudoku", func() string { return version() }, nil, nil)
					prow(p, tr("Data"), func() string { return tr("Nodes, rules and settings") }, nil, func() {
						ui.Row().Style(s.Gap(8)).Children(func() {
							button(tr("Import")).OnClick(a.importBackup)
							button(tr("Export")).OnClick(a.exportBackup)
						})
					})
				})
			})
		})
		ui.Show(d.dirty, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, edge), s.Gap(10), s.Background(p.card), s.NoShrink(true),
				s.BorderWidth(0.5, 0, 0, 0), s.BorderColor(p.faint),
				ui.Animate(&ui.Transition{Animation: ui.Smooth}), s.Enter(s.Y(24), s.Opacity(0)), s.Exit(s.Y(24), s.Opacity(0)),
			).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(3.5), s.Background(p.accent))
					ui.Text(tr("Changes not applied. Applying starts the connection again.")).
						Style(s.FontSize(12.5), s.TextColor(p.muted), s.Grow(1), s.Shrink(1))
				})
				ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
					button(tr("Revert")).OnClick(func() { d.load(&a.st.Settings) })
					primaryButton(tr("Apply")).OnClick(a.apply)
				})
			})
		})
		_ = safe
	})
}

// servingRow is where the external API answers, and what copies from it.
func (a *App) servingRow(p *palette) {
	url := func() string { return "http://" + a.serving() }
	ui.Row().Style(s.Width(s.Fill), s.Padding(6, 0), s.Margin(0, -12, 0, 0), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(3.5), s.Background(p.accent))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(tr("Serving at")).Style(s.FontSize(12), s.TextColor(p.muted))
			ui.Text(url).Style(monoStyle(12.5, p.ink), s.SingleLine(true))
		})
		tap(p, "copy", tr("Copy the address"), nil, func() {
			mygo.Clipboard.WriteText(url())
			a.toast(tr("Copied."))
		})
		tap(p, "lock", tr("Copy the secret"), nil, a.copySecret).Hidden(func() bool { return a.settings().API.Secret == "" })
	})
}
