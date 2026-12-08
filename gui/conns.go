package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The connections are asked for each second while their page shows, and
// set as a table, the newest first.

// connsShown is the connections to show, the newest first, those the
// search finds.
func (a *App) connsShown() []ctl.Connection {
	a.t.conns.Get()
	q := strings.ToLower(strings.TrimSpace(a.query.Get()))
	conns := a.ses.conns
	out := make([]ctl.Connection, 0, len(conns))
	for i := len(conns) - 1; i >= 0; i-- {
		if q == "" || matches(&conns[i], q) {
			out = append(out, conns[i])
		}
	}
	return out
}

// connsCount is how many show, of how many open.
func (a *App) connsCount(shown *ui.Memo[[]ctl.Connection]) string {
	n := strconv.Itoa(len(shown.Get()))
	if strings.TrimSpace(a.query.Get()) != "" {
		a.t.conns.Get()
		n += " / " + strconv.Itoa(len(a.ses.conns))
	}
	return n + " " + tr("open")
}

func connKey(c ctl.Connection) string { return c.ID }

func (a *App) connsPage(p *palette) {
	shown := ui.NewMemoFunc(a.connsShown, nil)
	pt, px, pb := a.pagePad()
	stacked := a.v.cls.medium
	closeW := float32(30)
	if mobile {
		closeW = 40
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pt, px, pb)).Children(func() {
		a.pageHead(p, pageConns, func() {
			sf := ui.SearchField(a.query).Placeholder(tr("Host, IP or rule")).Capitalize(ui.CapitalizeNone).Autocorrect(false)
			sf.Style(s.Width(220))
			button(tr("Close all")).Disabled(func() bool { a.t.conns.Get(); return len(a.ses.conns) == 0 }).
				OnClick(func() { a.ses.send(ctl.Command{Close: "*"}) })
		})
		ui.Row().Style(s.Height(36), s.Padding(0, 4), s.Gap(16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule), s.NoShrink(true)).Children(func() {
			labelFn(func() string { return a.connsCount(shown) }, p.muted).Style(s.Grow(1))
			if !stacked {
				label(tr("Route"), p.muted).Style(s.Width(72))
				label(tr("Time"), p.muted).Style(s.Width(56), s.TextAlign(s.End))
				label("↓", p.muted).Style(s.Width(72), s.TextAlign(s.End))
				label("↑", p.muted).Style(s.Width(72), s.TextAlign(s.End))
				ui.Box().Style(s.Width(closeW))
			}
		})
		h := float32(52)
		if stacked {
			h = 60
		}
		ui.List(shown, connKey, func(cn ctl.Connection, _ ui.ListRow) {
			a.connRow(p, cn, stacked, closeW)
		}).RowHeight(h).Style(s.Grow(1)).Children(func() {
			empty(p, a.noConns)
		})
	})
}

// noConns is the note of no connections.
func (a *App) noConns() string {
	switch {
	case a.phase() != running:
		return tr("Connect, and what goes through shows here.")
	case strings.TrimSpace(a.query.Get()) != "":
		return tr("Nothing matches.")
	}
	return tr("Nothing open.")
}

func matches(cn *ctl.Connection, q string) bool {
	return strings.Contains(strings.ToLower(cn.Host), q) || strings.Contains(cn.IP, q) ||
		strings.Contains(strings.ToLower(cn.Rule), q) || strings.Contains(cn.Route, q)
}

// hostOf is where a connection goes, as host:port.
func hostOf(cn *ctl.Connection) string {
	host := cn.Host
	if host == "" {
		host = cn.IP
	}
	return host + ":" + strconv.Itoa(int(cn.Port))
}

// age is how long a connection has been open, on the polls' second.
func (a *App) age(start time.Time) func() string {
	return func() string {
		a.t.conns.Get()
		return clock(time.Since(start))
	}
}

func (a *App) connRow(p *palette, cn ctl.Connection, stacked bool, closeW float32) {
	closeIt := func() { a.ses.send(ctl.Command{Close: cn.ID}) }
	if stacked {
		ui.Row().Style(s.Height(60), s.Padding(0, 4), s.Gap(10), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(hostOf(&cn)).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true), s.Grow(1), s.Shrink(1))
					routeChip(p, cn.Route)
				})
				dn, du := size(cn.Down)
				un, uu := size(cn.Up)
				meta := cn.Network + " · ↓" + dn + du + " ↑" + un + uu
				ui.Text(func() string {
					m := meta + " · " + a.age(cn.Start)()
					if cn.Rule != "" {
						m += " · " + cn.Rule
					}
					return m
				}).Style(monoStyle(10, p.muted), s.SingleLine(true))
			})
			iconButton(p, "x", tr("Close"), closeIt)
		})
		return
	}
	ui.Row().Group().Style(s.Height(52), s.Padding(0, 4), s.Gap(16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint),
		s.Background(p.ink.Alpha(0)), s.Hover(s.Background(p.ink.Alpha(0.03))), colorsTo).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3), s.MinWidth(0)).Children(func() {
			ui.Text(hostOf(&cn)).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
			meta := cn.Network + " · " + cn.Inbound
			if cn.Rule != "" {
				meta += " · " + cn.Rule
			}
			ui.Text(meta).Style(monoStyle(10, p.muted), s.SingleLine(true))
		})
		ui.Box().Style(s.Width(72)).Children(func() { routeChip(p, cn.Route) })
		ui.Text(a.age(cn.Start)).Style(monoStyle(11, p.muted), s.Width(56), s.TextAlign(s.End))
		for _, b := range [2]uint64{cn.Down, cn.Up} {
			n, u := size(b)
			ui.Text(n+" "+u).Style(monoStyle(11, p.ink), s.Width(72), s.TextAlign(s.End))
		}
		x := ui.Box().Style(s.Width(closeW), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), colorsTo)
		if mobile {
			x.Style(s.Opacity(0.6))
		}
		x.Children(func() { iconButton(p, "x", tr("Close"), closeIt) })
	})
}

// routeColor is the color of where traffic goes.
func routeColor(p *palette, route string) s.Color {
	switch route {
	case "proxy":
		return p.hot
	case "reject":
		return p.danger
	}
	return p.muted
}

// routeChip is where a connection, or a list, sends traffic.
func routeChip(p *palette, route string) {
	col := routeColor(p, route)
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(5), s.Height(5), s.Radius(pill(5, 0)), s.Background(col))
		label(tr(route), col)
	})
}
