package gui

import (
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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

// view is what the window keeps beyond the session and the signals.
type view struct {
	phone bool // the view made last is the phone's, not the desktop's
	cls   class

	cachedApps []vpn.AppInfo         // installed Android apps, cached across opens
	tests      map[string]*ctl.Delay // by node ID; nil while testing
	puzzle     puzzle                //
	prefs      *prefs                // the settings as typed
	rules      *ui.Signal[string]    // the rules as edited
	showSecret *ui.Signal[bool]      //
	lanIP      *ui.Signal[string]    // this computer's address on its network
	settingsY  float32               // how far the settings were scrolled, kept as the view is made anew
	logIdx     []uint64              // the numbers of the logs shown
	logSeq     uint64                //
	logLevel   int                   //
}

const (
	railWidth       = 212
	railMediumWidth = 188
)

// view is the window's: made once, and anew as the skin, the language or
// the size class of the screen changes, around what is open over the page
// and the pages, which follow their signals.
func (a *App) view() {
	c := ui.Current()
	a.toast = c.Toast
	for _, m := range a.early {
		c.Toast(m)
	}
	a.early = nil
	themes := func() {
		k := a.look.Get()
		sk := skinOf(k.skin)
		c.SetThemes(themeOf(sk, false), themeOf(sk, true))
	}
	ui.Effect(themes)
	root := c.Root()
	root.Draw(drawBackdrop)
	ui.Watch(a.look.Get, func(lookKey, lookKey) { root.Repaint() })

	size := c.Size()
	a.toasts(c)
	key := ui.NewMemo(func() viewKey {
		k := a.look.Get()
		sz := size.Get()
		return viewKey{skin: k.skin, zh: k.zh, class: classOf(sz.Width, sz.Height)}
	})
	ui.DynamicOn(key.Get, func(k viewKey) {
		a.v.cls = k.class
		a.v.phone = k.class.phone
		p := pal
		a.backKey()
		if k.class.phone {
			a.phone(p)
		} else {
			a.desktop(p)
		}
		a.sudoDialog(p)
	})
}

// toasts are the window's messages: at its foot, above a phone's tabs
// and the system's bars, a pill under a puffy skin.
func (a *App) toasts(c *ui.Context) {
	safe := c.SafeArea()
	size := c.Size()
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Left(16), s.Right(16), s.Align(s.Center), s.Gap(8), s.Bottom(func() s.Length {
			in := safe.Get()
			b := in.Bottom + 24
			if mobile && size.Get().Width < 640 && in.Bottom <= keyboardUp {
				b += 76 // the tabs
			}
			return s.Px(b)
		}))
	}, func(t ui.ToastParts) {
		t.Root.Style(s.Padding(10, 18), s.MaxWidth(460), s.Background(s.Palette.Inverse), s.TextColor(s.Palette.InverseText),
			s.Radius(func() float32 {
				if skinOf(a.look.Get().skin).depth == puffy {
					return 999
				}
				return 10 * skinOf(a.look.Get().skin).round
			}),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.18)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Enter(s.Y(16), s.Opacity(0)), s.Exit(s.Y(8), s.Opacity(0)))
		if t.Type == "error" {
			t.Root.Style(s.Background(s.Palette.Danger))
		}
		ui.Text(t.Title).Style(s.FontSize(13), s.FontWeight(s.Medium))
	})
}

// backKey is Android's back: it goes back to the overview; only from
// there does it leave. What is open over a page takes it first, and
// closes. Android's back comes as Escape, then as the Back key if the
// window left Escape; the window takes every Escape, so the page's back
// is both, and only off the overview: with nothing to take it, the
// system's back leaves the app, as its predictive back shows beforehand.
func (a *App) backKey() {
	if !mobile {
		return
	}
	ui.Show(func() bool { return a.page.Get() != pageOverview }, func() {
		backKeys(a.back)
	})
}

// backKeys has Android's back run fn, for as long as the component
// calling it lasts.
func backKeys(fn func()) {
	ui.Shortcut(0, ui.KeyEscape, fn)
	ui.Shortcut(0, ui.KeyBack, fn)
}

// back goes back a page: from a page of the settings to them, else to
// the overview.
func (a *App) back() {
	pg := a.page.Peek()
	if pg == pageOverview {
		return
	}
	mygo.Haptics.Selection()
	if a.v.phone && (pg == pageRules || pg == pageUsage) {
		a.goTo(pageSettings)
		return
	}
	a.goTo(pageOverview)
}

// desktop is the rail of the pages beside the page shown.
func (a *App) desktop(p *palette) {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		a.rail(p)
		ui.Box().Style(s.Grow(1), s.Overflow(s.Clip)).Children(func() {
			if !mobile {
				bar := c.TitleBar()
				ui.Box().DragWindow().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.ZIndex(1),
					s.Height(func() s.Length { return s.Px(max(bar.Get().Height, 40)) }))
			}
			ui.DynamicOn(a.page.Get, func(pg page) {
				ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), pageIn).Children(func() {
					a.pageView(p, pg)
				})
			})
		})
	})
	a.editSheet(p)
	a.shareDialog(p)
	if mobile {
		a.appsSheet(p)
	}
}

// pageIn is how a page comes in: it rises a little as it shows; the one
// it replaces goes at once, so that no frame draws two.
var pageIn = s.Of(
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}, ExitDuration: -1}),
	s.Enter(s.Y(12), s.Opacity(0)),
)

func (a *App) pageView(p *palette, pg page) {
	switch pg {
	case pageOverview:
		a.overview(p)
	case pageNodes:
		a.nodes(p)
	case pageConns:
		a.connsPage(p)
	case pageRules:
		a.rulesPage(p)
	case pageLogs:
		a.logsPage(p)
	case pageUsage:
		a.usagePage(p)
	case pageSettings:
		a.settingsPage(p)
	}
}

// goTo shows pg, asking the core for what it shows.
func (a *App) goTo(pg page) {
	a.page.Set(pg)
	a.poll()
}

// poll asks the core for what the page shown lists.
func (a *App) poll() {
	switch a.page.Peek() {
	case pageConns:
		a.ses.send(ctl.Command{Conns: true})
	case pageRules:
		a.ses.send(ctl.Command{Lists: true})
	case pageSettings:
		if a.v.lanIP != nil {
			a.v.lanIP.Set(lanIP())
		}
	}
}

// rail is the column of the wordmark, the pages and the state.
func (a *App) rail(p *palette) {
	c := ui.Current()
	cls := a.v.cls
	rw := float32(railWidth)
	if cls.medium {
		rw = railMediumWidth
	}
	ui.Column().Style(s.Width(rw), s.NoShrink(true), s.BorderWidth(0, 1, 0, 0), s.BorderColor(p.rule)).Children(func() {
		switch {
		case !mobile:
			bar := c.TitleBar()
			ui.Box().DragWindow().Style(s.Height(func() s.Length { return s.Px(max(bar.Get().Height, 40)) }))
		case cls.short:
			ui.Box().Style(s.Height(10))
		default:
			ui.Box().Style(s.Height(22))
		}
		pt, px, pb := float32(14), float32(24), float32(36)
		if cls.medium {
			px, pb = 20, 28
		}
		if cls.short {
			pt, pb = 6, 14
		}
		brand := ui.Row().Style(s.Padding(pt, px, pb), s.Gap(8), s.Align(s.Baseline))
		if !mobile {
			brand.DragWindow()
		}
		brand.Children(func() {
			sz := float32(30)
			if cls.short {
				sz = 26
			}
			display("tsudoku", sz).Style(s.LetterSpacing(-0.6))
			brandMark(p, sz)
		})
		nav := func() {
			ui.Column().Style(s.Padding(0, 12), s.Gap(2)).Children(func() {
				for i, pg := range pages {
					a.navItem(p, page(i), pg.name, pg.icon)
				}
			})
		}
		if cls.short {
			ui.ScrollView().Style(s.Grow(1)).Children(nav)
		} else {
			nav()
			ui.Spacer()
		}
		a.railStatus(p)
	})
}

func (a *App) navItem(p *palette, pg page, name, ic string) {
	cls := a.v.cls
	h := float32(34)
	if mobile && !cls.short {
		h = 40
	} else if cls.short {
		h = 32
	}
	on := func() bool { return a.page.Get() == pg }
	row := ui.Row().Focusable().Role(ui.RoleTab).Label(tr(name)).Checked(on).Group().Style(
		s.Height(h), s.Padding(0, 12), s.Gap(12), s.Radius(pill(h, 5)), s.Cursor(s.CursorPointer),
		s.TextColor(p.muted), s.Background(p.ink.Alpha(0)),
		s.Hover(s.Background(p.ink.Alpha(0.035)), s.TextColor(p.ink)),
		s.Pressed(s.Background(p.ink.Alpha(0.06))),
		s.Checked(s.Background(p.ink.Alpha(0.06)), s.TextColor(p.ink)),
		colorsTo,
	)
	puff := cur.depth == puffy
	if puff { // the page shown on a pill of the flag
		row.Style(s.Checked(s.Background(p.accent), ui.GradientFill(flagGradient), s.TextColor(p.onAccent),
			s.Shadow(s.BoxShadow{Y: 3, Blur: 10, Color: p.hot.Alpha(0.22)})))
	}
	row.Children(func() {
		if !puff {
			ui.Show(on, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top((h-14)/2), s.Width(2), s.Height(14), s.Background(p.accent),
					ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: marker{"nav"}}))
			})
		}
		numIn(int(pg) + 1).Style(s.Opacity(0.7))
		ui.Text(tr(name)).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.SingleLine(true))
		ui.Icon(icon[ic]).Style(s.FontSize(14), s.Opacity(0.4), s.When(on, s.Opacity(1)), colorsTo)
	})
	row.OnClick(func() {
		if a.page.Peek() != pg {
			mygo.Haptics.Selection()
		}
		a.goTo(pg)
	})
}

// railStatus is the state at the foot of the rail: a mark, what the
// session does, and through which node.
func (a *App) railStatus(p *palette) {
	cls := a.v.cls
	px, py := float32(24), float32(16)
	if cls.medium {
		px = 20
	}
	if cls.short {
		py = 10
	}
	ui.Column().Style(s.Padding(py, px, py+4), s.Gap(6), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.rule)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			a.stateDot(p, 6)
			labelFn(func() string { return tr(phaseName[a.phase()]) }, p.ink)
		})
		ui.Text(func() string {
			if n := a.node(); n != nil {
				return n.Name
			}
			return tr("No node")
		}).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
	})
}

// stateDot is a mark of the session's state: faint offline, the accent
// connected, breathing as it connects.
func (a *App) stateDot(p *palette, d float32) {
	st := s.Of(s.Width(d), s.Height(d), s.NoShrink(true), s.Background(p.muted.Alpha(0.55)),
		s.When(func() bool { return a.phase() == running }, s.Background(p.accent)), colorsTo)
	if cur.depth == puffy {
		st = s.Of(st, s.Radius(d/2))
	}
	ui.Show(func() bool { return a.phase() == starting }, func() {
		ui.Box().Style(st, s.Background(p.accent), breathe(0.3))
	}, func() {
		ui.Box().Style(st)
	})
}

var phaseName = [...]string{idle: "Offline", starting: "Connecting", running: "Connected"}
