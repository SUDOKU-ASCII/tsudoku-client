package gui

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo/ui"
)

// The connections are asked for each second while their page shows, and
// set as a table, the newest first.

// connsShown chooses the connections to show, the newest first, again only
// as the list or the search changes, and returns them as indexes of the
// session's.
func (a *App) connsShown() []int {
	s := a.ses
	q := strings.ToLower(strings.TrimSpace(a.v.query))
	var at *ctl.Connection
	if len(s.conns) > 0 {
		at = &s.conns[0]
	}
	if at != a.v.connAt || len(s.conns) != a.v.connN || q != a.v.connQ || a.v.connIdx == nil {
		idx := a.v.connIdx[:0]
		for i := len(s.conns) - 1; i >= 0; i-- {
			if q == "" || matches(&s.conns[i], q) {
				idx = append(idx, i)
			}
		}
		a.v.connIdx, a.v.connAt, a.v.connN, a.v.connQ = idx, at, len(s.conns), q
		a.v.connTxt = slices.Grow(a.v.connTxt[:0], len(idx))[:len(idx)]
		clear(a.v.connTxt)
	}
	return a.v.connIdx
}

func (a *App) connsPage(c *ui.Context, p *palette) {
	s := a.ses
	idx := a.connsShown()
	q := a.v.connQ

	pt, px, pb := pagePad(c)
	stacked := medium(c)
	closeW := float32(30)
	if mobile {
		closeW = 36
	}
	ui.Column(c).Fill().Padding(pt, px, pb).Children(func() {
		pageHead(c, p, pageConns, func() {
			ui.SearchField(c, &a.v.query).Placeholder(tr("Host, IP or rule")).
				Capitalize(ui.CapitalizeNone).Autocorrect(false).Width(220)
			if ui.Button(c, tr("Close all")).Disabled(len(s.conns) == 0).Clicked() {
				s.send(ctl.Command{Close: "*"})
			}
		})
		ui.Row(c).Height(36).Padding(0, 4).Gap(16).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
			n := strconv.Itoa(len(idx))
			if q != "" {
				n += " / " + strconv.Itoa(len(s.conns))
			}
			label(c, n+" "+tr("open")).TextColor(p.muted).Grow(1)
			if !stacked {
				label(c, tr("Route")).TextColor(p.muted).Width(72)
				label(c, tr("Time")).TextColor(p.muted).Width(56).TextAlign(ui.End)
				label(c, "↓").TextColor(p.muted).Width(72).TextAlign(ui.End)
				label(c, "↑").TextColor(p.muted).Width(72).TextAlign(ui.End)
				ui.Box(c).Width(closeW)
			}
		})
		a.v.conns.Key = func(i int) any { return s.conns[idx[i]].ID }
		a.v.conns.KeepOffset = true
		now := time.Now()
		ui.List(c, &a.v.conns, len(idx), func(i int) {
			connRow(c, p, s, &s.conns[idx[i]], now, stacked, closeW)
		}).Grow(1).Children(func() {
			if len(idx) == 0 {
				empty(c, p, emptyConns(s.phase, q != ""))
			}
		})
	})
}

func emptyConns(ph phase, searching bool) string {
	switch {
	case ph != running:
		return tr("Connect, and what goes through shows here.")
	case searching:
		return tr("Nothing matches.")
	}
	return tr("Nothing open.")
}

func matches(cn *ctl.Connection, q string) bool {
	return strings.Contains(strings.ToLower(cn.Host), q) || strings.Contains(cn.IP, q) ||
		strings.Contains(strings.ToLower(cn.Rule), q) || strings.Contains(cn.Route, q)
}

func connRow(c *ui.Context, p *palette, s *session, cn *ctl.Connection, now time.Time, stacked bool, closeW float32) {
	if stacked {
		ui.Row(c).Height(60).Padding(0, 4).Gap(10).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					host := cn.Host
					if host == "" {
						host = cn.IP
					}
					ui.Text(c, host+":"+strconv.Itoa(int(cn.Port))).FontSize(13).FontWeight(500).SingleLine().Grow(1).Shrink(1)
					routeChip(c, p, cn.Route)
				})
				dn, du := size(cn.Down)
				un, uu := size(cn.Up)
				meta := cn.Network + " · ↓" + dn + du + " ↑" + un + uu + " · " + clock(now.Sub(cn.Start))
				if cn.Rule != "" {
					meta += " · " + cn.Rule
				}
				ui.Text(c, meta).Font(mono).FontSize(10).TextColor(p.muted).SingleLine()
			})
			if iconButton(c, p, "x", tr("Close")) {
				s.send(ctl.Command{Close: cn.ID})
			}
		})
		return
	}
	row := ui.Row(c).Height(52).Padding(0, 4).Gap(16).BorderWidth(0, 0, 1, 0).BorderColor(p.faint)
	hot := row.Hovered()
	row.Background(row.AnimateColor("bg", p.ink.Alpha(0.03*b2f(hot)), ui.Snappy))
	closeOp := b2f(hot)
	if mobile {
		closeOp = max(0.55, closeOp)
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
			host := cn.Host
			if host == "" {
				host = cn.IP
			}
			ui.Text(c, host+":"+strconv.Itoa(int(cn.Port))).FontSize(13).FontWeight(500).SingleLine()
			meta := cn.Network + " · " + cn.Inbound
			if cn.Rule != "" {
				meta += " · " + cn.Rule
			}
			ui.Text(c, meta).Font(mono).FontSize(10).TextColor(p.muted).SingleLine()
		})
		ui.Box(c).Width(72).Children(func() { routeChip(c, p, cn.Route) })
		ui.Text(c, clock(now.Sub(cn.Start))).Font(mono).FontSize(11).TextColor(p.muted).Width(56).TextAlign(ui.End)
		for _, b := range [2]uint64{cn.Down, cn.Up} {
			n, u := size(b)
			ui.Text(c, n+" "+u).Font(mono).FontSize(11).Width(72).TextAlign(ui.End)
		}
		ui.Box(c).Width(closeW).Opacity(row.AnimateTo("x", closeOp, ui.Snappy)).Children(func() {
			if iconButton(c, p, "x", tr("Close")) {
				s.send(ctl.Command{Close: cn.ID})
			}
		})
	})
}

// routeChip is where a connection, or a list, sends traffic.
func routeChip(c *ui.Context, p *palette, route string) {
	col := p.muted
	switch route {
	case "proxy":
		col = p.accent
	case "reject":
		col = p.danger
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(5, 5).Background(col)
		label(c, tr(route)).TextColor(col)
	})
}

// empty is the note of a list with nothing in it.
func empty(c *ui.Context, p *palette, s string) {
	ui.Column(c).Fill().Center().Padding(48).Children(func() {
		slant(ui.Text(c, s).Font(serif)).FontSize(22).TextColor(p.muted)
	})
}
