package gui

import (
	"fmt"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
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

var pages = [...]struct{ name, icon string }{
	{"Overview", "gauge"},
	{"Nodes", "server"},
	{"Connections", "activity"},
	{"Rules", "list-tree"},
	{"Logs", "scroll-text"},
	{"Usage", "chart-column"},
	{"Settings", "settings-2"},
}

// view is what the window shows, beyond the session.
type view struct {
	page page
	sudo sudoState
	pw   string // the password as typed; emptied as it is given

	edit  *editor // the node being edited, or nil
	qr    string  // the ID of the node shared, or ""
	query string  // the connections'
	conns ui.ListState
	logs  ui.ListState
	level int // the logs shown: all, info and up, warnings and up, errors
	usage int // the usage page's span: 0 the last day, 1 the last month

	connIdx, logIdx []int // the rows shown, reused
	logSeq          uint64
	logLevel        int
	rules           string // the rules as edited
	rulesDirty      bool
	prefs           *prefs // the settings as typed; nil, as saved
	showSecret      bool
	lanIP           string
	tests           map[string]*ctl.Delay // by node ID; nil while testing
	puzzle          puzzle
}

const railWidth = 212

// compact reports whether the window is narrow, as on a phone, where the
// rail moves to a bar at the foot and pages stack into one column.
func compact(c *ui.Context) bool {
	w, _ := c.Size()
	return w > 0 && w < 720
}

func (a *App) view(c *ui.Context) {
	p := look(c)
	for _, m := range a.toasts {
		c.Toast(m)
	}
	a.toasts = a.toasts[:0]
	c.Root().Background(p.paper)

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
			bar := c.TitleBar()
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(max(bar.Height, 40)).DragWindow().ZIndex(1)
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
	ui.Row(c).Height(48).Padding(0, 20).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Baseline).Children(func() {
			display(c, "tsudoku", 24).LetterSpacing(-0.5)
			ui.Box(c).Size(6, 6).Background(p.accent)
		})
		ui.Spacer(c)
		dot := ui.Box(c).Size(6, 6).Radius(3)
		col := p.muted
		switch s.phase {
		case running:
			col = p.accent
		case starting:
			col = p.accent.Alpha(0.3 + 0.7*dot.Loop("pulse", 1200*time.Millisecond, ui.Bounce(ui.EaseInOut)))
		}
		dot.Background(col)
		label(c, tr(phaseName[s.phase])).TextColor(p.ink)
		if n := a.st.Node(a.st.Current); n != nil {
			ui.Box(c).Size(3, 3).Radius(1.5).Background(p.muted.Alpha(0.6))
			ui.Text(c, n.Name).FontSize(12).TextColor(p.muted).SingleLine().MaxWidth(120)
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
	ui.Row(c).FillWidth().Padding(0, 4, bottom, 4).Margin(0, 0, -bottom, 0).
		Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Role(ui.RoleTabList).Children(func() {
		for i, pg := range pages {
			on := a.v.page == page(i)
			it := ui.Column(c.Key(i)).Grow(1).Basis(0).Height(54).AlignItems(ui.Center).Justify(ui.Center).Gap(4).
				Cursor(ui.CursorPointer).Focusable().Role(ui.RoleTab).Label(tr(pg.name)).Checked(on)
			ink := p.muted
			if on || it.Hovered() || it.Pressed() {
				ink = p.ink
			}
			ink = it.AnimateColor("ink", ink, ui.Snappy)
			mark := it.AnimateTo("mark", b2f(on), ui.Snappy)
			it.Children(func() {
				if on {
					ui.Box(c.Key("mark")).Absolute().Top(0).Left(10).Right(10).Height(2).Background(p.accent).
						Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{"nav"}})
				}
				ui.Icon(c, icon[pg.icon]).FontSize(17).TextColor(ink)
				ui.Text(c, fmt.Sprintf("%02d", i+1)).Font(mono).FontSize(9).TextColor(ink).Opacity(0.55 + 0.45*mark)
			})
			if it.Clicked() {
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
	bar := c.TitleBar()
	ui.Column(c).Width(railWidth).BorderWidth(0, 1, 0, 0).BorderColor(p.rule).Children(func() {
		ui.Box(c).Height(max(bar.Height, 40)).DragWindow()
		ui.Row(c).Padding(14, 24, 36).Gap(8).AlignItems(ui.Baseline).DragWindow().Children(func() {
			display(c, "tsudoku", 30).LetterSpacing(-0.6)
			ui.Box(c).Size(7, 7).Background(p.accent)
		})
		ui.Column(c).Padding(0, 12).Gap(2).Children(func() {
			for i, pg := range pages {
				if a.navItem(c, p, i, pg.name, pg.icon) {
					a.goTo(page(i))
				}
			}
		})
		ui.Spacer(c)
		a.railStatus(c, p)
	})
}

func (a *App) navItem(c *ui.Context, p *palette, i int, name, ic string) bool {
	c = c.Key(i)
	on := a.v.page == page(i)
	row := ui.Row(c).Height(34).Padding(0, 12).Gap(12).Radius(4).Cursor(ui.CursorPointer).Focusable().Label(tr(name))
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
			ui.Box(c.Key("mark")).Absolute().Left(0).Top(11).Size(2, 12).Background(p.accent).
				Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: marker{"nav"}})
		}
		ui.Text(c, fmt.Sprintf("%02d", i+1)).Font(mono).FontSize(10).TextColor(p.muted).Opacity(0.8)
		ui.Text(c, tr(name)).FontSize(13).FontWeight(500).TextColor(ink).Grow(1)
		ui.Icon(c, icon[ic]).FontSize(14).TextColor(ink).Opacity(0.4 + 0.6*mark)
	})
	return row.Clicked()
}

// railStatus is the state at the foot of the rail: a mark, what the
// session does, and through which node.
func (a *App) railStatus(c *ui.Context, p *palette) {
	s := a.ses
	ui.Column(c).Padding(16, 24, 22).Gap(6).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			dot := ui.Box(c).Size(6, 6).Radius(3)
			col := p.muted
			switch s.phase {
			case running:
				col = p.accent
			case starting:
				col = p.accent.Alpha(0.3 + 0.7*dot.Loop("pulse", 1200*time.Millisecond, ui.Bounce(ui.EaseInOut)))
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
