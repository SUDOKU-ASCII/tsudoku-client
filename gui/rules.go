package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The rules page shows the lists the core goes by, in the order it tries
// them, and edits the rules of the nodes that have none of their own.

// rulesSaved is the rules as the settings keep them, a line each.
func (a *App) rulesSaved() string { return strings.Join(a.settings().Rules, "\n") }

// rulesDirty reports whether the rules as edited differ from the saved.
func (a *App) rulesDirty() bool { return a.v.rules.Get() != a.rulesSaved() }

// listsOf is the rule lists, copied.
func (a *App) listsOf() []ctl.List {
	a.t.lists.Get()
	return append([]ctl.List(nil), a.ses.lists...)
}

func (a *App) rulesPage(p *palette) {
	cls := a.v.cls
	stacked := a.v.phone || cls.medium
	lists := func() {
		ui.Show(func() bool { return len(a.listsOf()) == 0 }, func() {
			msg := func() string {
				if a.phase() == running {
					return tr("Loading the lists…")
				}
				return tr("Connect, and the lists in use show here.")
			}
			if mobile {
				ui.Text(msg).Style(s.FontSize(14), s.TextColor(p.muted), s.Padding(18, 0))
				return
			}
			pad := float32(32)
			if stacked {
				pad = 18
			}
			ui.Text(msg).Style(shownStyle(), slant(), s.FontSize(22), s.TextColor(p.muted), s.Padding(pad, 0))
		})
		ui.For(a.listsOf, func(l ctl.List) string { return l.Name + "\x00" + l.Route }, func(l ctl.List) {
			a.listRow(p, l, stacked || mobile)
		})
	}
	editor := func() {
		ui.Text(tr("For nodes without rules of their own. One a line, a list's URL or a rule; none, the lists of mainland China.")).
			Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(p.muted))
		ta := ui.TextArea(a.v.rules).Placeholder("+.example.com\n_DOMAIN-SUFFIX,github.com\n!DOMAIN-KEYWORD,telemetry").
			Capitalize(ui.CapitalizeNone).Autocorrect(false)
		if stacked {
			ta.Lines(6, 12)
		}
		ta.Label(tr("Your rules"))
		ta.Style(s.Font(mono), s.FontSize(11.5))
		if !stacked {
			ta.Style(s.Grow(1))
		}
		if cur.depth == puffy {
			ta.Style(s.Radius(14))
		}
		legend := func() {
			ui.Row().Style(s.Gap(14)).Children(func() {
				for _, k := range [...][2]string{{"·", tr("direct")}, {"_", tr("proxy")}, {"!", tr("reject")}} {
					ui.Row().Style(s.Gap(5)).Children(func() {
						ui.Text(k[0]).Style(monoStyle(11, p.hot), s.NoWrap(true))
						ui.Text(k[1]).Style(s.FontSize(11), s.TextColor(p.muted), s.NoWrap(true))
					})
				}
			})
		}
		actions := func() {
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				button(tr("Revert")).Disabled(func() bool { return !a.rulesDirty() }).
					OnClick(func() { a.v.rules.Set(strings.Join(a.st.Settings.Rules, "\n")) })
				primaryButton(tr("Apply")).Disabled(func() bool { return !a.rulesDirty() }).OnClick(func() {
					a.st.Settings.Rules = lines(a.v.rules.Peek())
					a.v.rules.Set(strings.Join(a.st.Settings.Rules, "\n"))
					a.save()
					a.restart()
				})
			})
		}
		if stacked {
			ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1)).Children(legend)
				actions()
			})
		} else {
			legend()
			actions()
		}
	}
	pt, px, pb := a.pagePad()
	switch {
	case mobile && a.v.phone:
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(0, edge, 28)).Children(func() {
				caption(p, tr("Your rules")).Style(s.Padding(4, 4, 8))
				card(p).Style(s.Padding(16), s.Gap(12)).Children(editor)
				caption(p, tr("Rule lists")).Style(s.Padding(22, 4, 8))
				card(p).Style(s.Padding(0, 16)).Dividers(s.Rule{Width: 1, Color: p.faint}).Children(lists)
			})
		})
	case stacked:
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(pt, px, max(pb, 28))).Children(func() {
				a.pageHead(p, pageRules, nil)
				section(p, 1, tr("Your rules"))
				ui.Column().Style(s.Padding(12, 0, 16), s.Gap(12)).Children(editor)
				section(p, 2, tr("Rule lists"))
				ui.Column().Children(lists)
			})
		})
	default:
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Padding(pt, 40, pb, px), s.MinWidth(0)).Children(func() {
				a.pageHead(p, pageRules, nil)
				ui.ScrollView().Style(s.Grow(1)).Children(func() {
					ui.Column().Children(lists)
				})
			})
			ui.Column().Style(s.Width(320), s.Padding(pt, 32, pb), s.Gap(14), s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.rule)).Children(func() {
				label(tr("Your rules"), p.muted)
				editor()
			})
		})
	}
}

func (a *App) listRow(p *palette, l ctl.List, showAction bool) {
	row := ui.Row().Group().Style(s.Padding(14, 4), s.Gap(16), s.Align(s.Center))
	if mobile { // on a card, between lines of its own
		row.Style(s.Padding(14, 0))
	} else {
		row.Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule))
	}
	if !l.Heeded {
		row.Style(s.Opacity(0.45))
	}
	btnW := float32(30)
	if mobile {
		btnW = 40
	}
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4), s.MinWidth(0)).Children(func() {
			ui.Text(l.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
			meta := tr("inline")
			if l.URL != "" {
				meta = thousands(l.Size) + " " + tr("rules") + " · " + ago(l.Updated)
			}
			if !l.Heeded {
				meta += " · " + tr("not in this mode")
			}
			ui.Text(meta).Style(monoStyle(10, p.muted), s.SingleLine(true))
		})
		ui.Box().Style(s.Width(72)).Children(func() { routeChip(p, l.Route) })
		act := ui.Box().Style(s.Width(btnW), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), colorsTo)
		if showAction {
			act.Style(s.Opacity(0.7))
		}
		act.Children(func() {
			if l.URL != "" {
				iconButton(p, "refresh-cw", tr("Download again"), func() { a.ses.send(ctl.Command{Refresh: l.Name}) })
			}
		})
	})
}

// ago is how long ago t was, roughly.
func ago(t time.Time) string {
	if t.IsZero() {
		return tr("not loaded")
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return tr("just now")
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + tr(" min ago")
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + tr(" h ago")
	}
	return strconv.Itoa(int(d.Hours()/24)) + tr(" d ago")
}

// thousands is n with its thousands set apart.
func thousands(n int) string {
	str := strconv.Itoa(n)
	for i := len(str) - 3; i > 0; i -= 3 {
		str = str[:i] + "," + str[i:]
	}
	return str
}
