package gui

import (
	"fmt"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type page int

const (
	pageOverview page = iota
	pageNodes
	pageConns
	pageRules
	pageLogs
	pageUsage
	pageSettings
)

var pages = [...]struct{ name, short, icon string }{
	{"Overview", "Home", "gauge"},
	{"Nodes", "Nodes", "server"},
	{"Connections", "Conns", "activity"},
	{"Rules", "Rules", "list-tree"},
	{"Logs", "Logs", "scroll-text"},
	{"Usage", "Usage", "chart-column"},
	{"Settings", "Prefs", "settings-2"},
}

// view is what the window shows, beyond the session.
type view struct {
	page page
	sudo sudoState
	pw   string // the password as typed; emptied as it is given

	edit       *editor       // the node being edited, or nil
	qr         string        // the ID of the node shared, or ""
	apps       *appPicker    // Android per-app proxy sheet, or nil
	cachedApps []vpn.AppInfo // installed Android apps, cached across opens
	query      string        // the connections'
	conns      ui.ListState
	nodeList   ui.ListState
	logs       ui.ListState
	level      int // the logs shown: all, info and up, warnings and up, errors
	usage      int // the usage page's span: 0 the last day, 1 the last month

	usagePinned bool // a bar of the usage chart held by tap
	usageBar    int

	connIdx    []int // the rows shown, reused
	connAt     *ctl.Connection
	connN      int
	connQ      string
	logIdx     []uint64 // the numbers of the logs shown
	logSeq     uint64
	logLevel   int
	rules      string // the rules as edited
	rulesDirty bool
	prefs      *prefs // the settings as typed; nil, as saved
	showSecret bool
	lanIP      string
	tests      map[string]*ctl.Delay // by node ID; nil while testing
	puzzle     puzzle
}

const (
	railWidth       = 212
	railMediumWidth = 188
	mastheadHeight  = 50
	bottomNavHeight = 58
)

// compact reports whether a mobile screen is narrow, as a phone held upright,
// where the rail moves to a bar at the foot and pages stack into one column.
// Desktop windows have a minimum width of 880 and always keep the desktop layout.
func compact(c *ui.Context) bool {
	if !mobile {
		return false
	}
	w, _ := c.Size()
	return w > 0 && w < 640
}

// medium reports whether a mobile screen is between a phone and a wide tablet,
// as a tablet held upright, an unfolded foldable, or a phone on its side.
func medium(c *ui.Context) bool {
	if !mobile {
		return false
	}
	w, _ := c.Size()
	return w >= 640 && w < 960
}

// short reports whether vertical room on a mobile screen is tight, as on a
// phone on its side or in split-screen.
func short(c *ui.Context) bool {
	if !mobile {
		return false
	}
	_, h := c.Size()
	return h > 0 && h < 500
}

func (a *App) view(c *ui.Context) {
	p := look(c)
	for _, m := range a.toasts {
		c.Toast(m)
	}
	a.toasts = a.toasts[:0]
	c.Root().Background(p.paper)
	if a.resuming {
		a.resuming = false
		mygo.RunOnMain(vpn.FrameShown)
	}
	if mobile && a.v.page != pageOverview && a.v.edit == nil && a.v.qr == "" && a.v.apps == nil && !a.v.sudo.open {
		c.OnWindowShortcut(0, ui.KeyBack, func() {
			mygo.Haptics.Selection()
			a.goTo(pageOverview)
		})
	}

	if compact(c) {
		ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
			a.masthead(c, p)
			ui.Box(c).Grow(1).Clip().Children(func() {
				ui.Column(c.Key(a.v.page)).Absolute().Fill().Transition(pageMotion).Children(func() {
					a.pageView(c, p)
				})
			})
			a.bottomNav(c, p)
		})
		a.sudoDialog(c, p)
		return
	}

	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.rail(c, p)
		ui.Box(c).Grow(1).Clip().Children(func() {
			if !mobile {
				bar := c.TitleBar()
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(max(bar.Height, 40)).DragWindow().ZIndex(1)
			}
			ui.Column(c.Key(a.v.page)).Absolute().Fill().Transition(pageMotion).Children(func() {
				a.pageView(c, p)
			})
		})
	})
	a.sudoDialog(c, p)
}

func (a *App) pageView(c *ui.Context, p *palette) {
	switch a.v.page {
	case pageOverview:
		a.overview(c, p)
	case pageNodes:
		a.nodes(c, p)
	case pageConns:
		a.connsPage(c, p)
	case pageRules:
		a.rulesPage(c, p)
	case pageLogs:
		a.logsPage(c, p)
	case pageUsage:
		a.usagePage(c, p)
	case pageSettings:
		a.settingsPage(c, p)
	}
}

// masthead is the header on a phone: the wordmark and the session's state.
func (a *App) masthead(c *ui.Context, p *palette) {
	s := a.ses
	w, _ := c.Size()
	px := float32(20)
	if w > 0 && w < 375 {
		px = 16
	}
	ui.Row(c).Height(mastheadHeight).Padding(0, px).Gap(10).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
		brand := ui.Row(c).Gap(6).AlignItems(ui.Baseline).Cursor(ui.CursorPointer)
		brand.Children(func() {
			display(c, "tsudoku", 25).LetterSpacing(-0.5)
			ui.Box(c).Size(6, 6).Background(p.accent)
		})
		if brand.Clicked() && a.v.page != pageOverview {
			mygo.Haptics.Selection()
			a.goTo(pageOverview)
		}
		ui.Spacer(c)

		status := ui.Row(c).Height(30).Padding(0, 10).Gap(7).Radius(15).AlignItems(ui.Center).
			Border(1, p.rule).Cursor(ui.CursorPointer).Focusable().Shrink(1)
		if status.Pressed() || status.Hovered() {
			status.Background(p.ink.Alpha(0.05))
		}
		status.Children(func() {
			dot := ui.Box(c).Size(6, 6)
			col := p.muted.Alpha(0.55)
			switch s.phase {
			case running:
				col = p.accent
			case starting:
				col = p.accent.Alpha(0.3 + 0.7*pulse(dot, "pulse", 1200*time.Millisecond))
			}
			dot.Background(col)
			label(c, tr(phaseName[s.phase])).TextColor(p.ink)
			if n := a.st.Node(a.st.Current); n != nil && a.v.page != pageOverview {
				ui.Box(c).Size(3, 3).Radius(1.5).Background(p.muted.Alpha(0.55))
				ui.Text(c, n.Name).FontSize(11.5).TextColor(p.muted).SingleLine().Shrink(1).MaxWidth(116)
			}
		})
		if status.Clicked() {
			mygo.Haptics.Selection()
			if a.v.page == pageOverview || a.st.Node(a.st.Current) == nil {
				a.goTo(pageNodes)
			} else {
				a.goTo(pageOverview)
			}
		}
	})
}

// bottomNav is the bar of pages at the foot of a phone's screen, hidden
// while the keyboard is up.
func (a *App) bottomNav(c *ui.Context, p *palette) {
	_, _, bottom, _ := c.SafeArea()
	if bottom > 120 {
		return
	}
	ui.Row(c).FillWidth().Padding(0, 2, bottom, 2).Margin(0, 0, -bottom, 0).
		Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Role(ui.RoleTabList).Children(func() {
		for i, pg := range pages {
			on := a.v.page == page(i)
			it := ui.Column(c.Key(i)).Grow(1).Basis(0).Height(bottomNavHeight).AlignItems(ui.Center).Justify(ui.Center).Gap(4).
				Cursor(ui.CursorPointer).Focusable().Role(ui.RoleTab).Label(tr(pg.name)).Checked(on)
			bg := ui.Transparent
			if it.Pressed() {
				bg = p.ink.Alpha(0.045)
			}
			it.Background(it.AnimateColor("bg", bg, ui.Snappy))
			ink := p.muted
			if on || it.Hovered() || it.Pressed() {
				ink = p.ink
			}
			ink = it.AnimateColor("ink", ink, ui.Snappy)
			weight := 400
			if on {
				weight = 600
			}
			it.Children(func() {
				if on {
					ui.Box(c.Key("mark")).Absolute().Top(0).Left(8).Right(8).Height(2).Background(p.accent).
						Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{"nav"}})
				}
				ui.Icon(c, icon[pg.icon]).FontSize(17.5).TextColor(ink)
				ui.Text(c, tr(pg.short)).FontSize(10).FontWeight(weight).TextColor(ink).SingleLine().NoWrap()
			})
			if it.Clicked() && !on {
				mygo.Haptics.Selection()
				a.goTo(page(i))
			}
		}
	})
}

var pageMotion = ui.ElementTransition{
	Animation: &ui.Smooth,
	Enter:     &ui.Motion{Y: 10},
	Exit:      &ui.Motion{},
}

// goTo shows pg, asking the core for what it shows.
func (a *App) goTo(pg page) {
	a.v.page = pg
	a.poll()
}

// poll asks the core for what the page shown lists.
func (a *App) poll() {
	switch a.v.page {
	case pageConns:
		a.ses.send(ctl.Command{Conns: true})
	case pageRules:
		a.ses.send(ctl.Command{Lists: true})
	case pageSettings:
		a.v.lanIP = lanIP()
	}
}

// rail is the column of the wordmark, the pages and the state.
func (a *App) rail(c *ui.Context, p *palette) {
	rw := float32(railWidth)
	if medium(c) {
		rw = railMediumWidth
	}
	sh := short(c)
	ui.Column(c).Width(rw).BorderWidth(0, 1, 0, 0).BorderColor(p.rule).Children(func() {
		if !mobile {
			bar := c.TitleBar()
			ui.Box(c).Height(max(bar.Height, 40)).DragWindow()
		} else if sh {
			ui.Box(c).Height(10)
		} else {
			ui.Box(c).Height(22)
		}
		pt, px, pb := float32(14), float32(24), float32(36)
		if medium(c) {
			px, pb = 20, 28
		}
		if sh {
			pt, pb = 6, 14
		}
		brand := ui.Row(c).Padding(pt, px, pb).Gap(8).AlignItems(ui.Baseline)
		if !mobile {
			brand.DragWindow()
		}
		brand.Children(func() {
			sz := float32(30)
			if sh {
				sz = 26
			}
			display(c, "tsudoku", sz).LetterSpacing(-0.6)
			ui.Box(c).Size(7, 7).Background(p.accent)
		})
		navList := func() {
			ui.Column(c).Padding(0, 12).Gap(2).Children(func() {
				for i, pg := range pages {
					if a.navItem(c, p, i, pg.name, pg.icon) {
						if a.v.page != page(i) {
							mygo.Haptics.Selection()
						}
						a.goTo(page(i))
					}
				}
			})
		}
		if sh {
			ui.Scroll(c).Grow(1).Children(navList)
		} else {
			navList()
			ui.Spacer(c)
		}
		a.railStatus(c, p)
	})
}

func (a *App) navItem(c *ui.Context, p *palette, i int, name, ic string) bool {
	c = c.Key(i)
	on := a.v.page == page(i)
	h := float32(34)
	if mobile && !short(c) {
		h = 40
	} else if short(c) {
		h = 32
	}
	row := ui.Row(c).Height(h).Padding(0, 12).Gap(12).Radius(5).Cursor(ui.CursorPointer).Focusable().Label(tr(name))
	hot := row.Hovered() || row.Pressed()
	bg := ui.Transparent
	switch {
	case on:
		bg = p.ink.Alpha(0.06)
	case hot:
		bg = p.ink.Alpha(0.035)
	}
	row.Background(row.AnimateColor("bg", bg, ui.Snappy))
	ink := p.muted
	if on || hot {
		ink = p.ink
	}
	ink = row.AnimateColor("ink", ink, ui.Snappy)
	mark := float32(0)
	if on {
		mark = 1
	}
	mark = row.AnimateTo("mark", mark, ui.Snappy)
	row.Children(func() {
		if on {
			ui.Box(c.Key("mark")).Absolute().Left(0).Top((h-14)/2).Size(2, 14).Background(p.accent).
				Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{"nav"}})
		}
		ui.Text(c, fmt.Sprintf("%02d", i+1)).Font(mono).FontSize(10).TextColor(p.muted).Opacity(0.8)
		ui.Text(c, tr(name)).FontSize(13).FontWeight(500).TextColor(ink).Grow(1).SingleLine()
		ui.Icon(c, icon[ic]).FontSize(14).TextColor(ink).Opacity(0.4 + 0.6*mark)
	})
	return row.Clicked()
}

// railStatus is the state at the foot of the rail: a mark, what the
// session does, and through which node.
func (a *App) railStatus(c *ui.Context, p *palette) {
	s := a.ses
	px, py := float32(24), float32(16)
	if medium(c) {
		px = 20
	}
	if short(c) {
		py = 10
	}
	ui.Column(c).Padding(py, px, py+4).Gap(6).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			dot := ui.Box(c).Size(6, 6)
			col := p.muted.Alpha(0.55)
			switch s.phase {
			case running:
				col = p.accent
			case starting:
				col = p.accent.Alpha(0.3 + 0.7*pulse(dot, "pulse", 1200*time.Millisecond))
			}
			dot.Background(col)
			label(c, tr(phaseName[s.phase])).TextColor(p.ink)
		})
		name := tr("No node")
		if n := a.st.Node(a.st.Current); n != nil {
			name = n.Name
		}
		ui.Text(c, name).FontSize(12).TextColor(p.muted).SingleLine()
	})
}

var phaseName = [...]string{idle: "Offline", starting: "Connecting", running: "Connected"}
