package gui

import (
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo/ui"
)

// The rules page shows the lists the core goes by, in the order it tries
// them, and edits the rules of the nodes that have none of their own.

func (a *App) rulesPage(c *ui.Context, p *palette) {
	s := a.ses
	v := &a.v
	if !v.rulesDirty {
		v.rules = strings.Join(a.st.Settings.Rules, "\n")
	}
	stacked := compact(c) || medium(c)
	lists := func() {
		if len(s.lists) == 0 {
			msg := tr("Connect, and the lists in use show here.")
			if s.phase == running {
				msg = tr("Loading the lists…")
			}
			padY := float32(32)
			if stacked {
				padY = 18
			}
			if mobile {
				ui.Text(c, msg).FontSize(14).TextColor(p.muted).Padding(18, 0)
				return
			}
			slant(ui.Text(c, msg).Font(serif)).FontSize(22).TextColor(p.muted).Padding(padY, 0)
		}
		for i := range s.lists {
			listRow(c.Key(i), p, s, &s.lists[i], stacked || mobile)
		}
	}
	editorBody := func() {
		ui.Text(c, tr("For nodes without rules of their own. One a line, a list's URL or a rule; none, the lists of mainland China.")).
			FontSize(12).LineHeight(1.45).TextColor(p.muted)
		ta := ui.TextArea(c, &v.rules).Font(mono).FontSize(11.5).Placeholder("+.example.com\n_DOMAIN-SUFFIX,github.com\n!DOMAIN-KEYWORD,telemetry").
			Label(tr("Your rules")).Capitalize(ui.CapitalizeNone).Autocorrect(false)
		if stacked {
			ta.Lines(6, 12)
		} else {
			ta.Grow(1)
		}
		if ta.Changed() {
			v.rulesDirty = true
		}
		legend := func() {
			ui.Row(c).Gap(14).Children(func() {
				for _, k := range [...][2]string{{"", tr("direct")}, {"_", tr("proxy")}, {"!", tr("reject")}} {
					ui.Row(c).Gap(5).Children(func() {
						key := k[0]
						if key == "" {
							key = "·"
						}
						ui.Text(c, key).Font(mono).FontSize(11).TextColor(p.accent).NoWrap()
						ui.Text(c, k[1]).FontSize(11).TextColor(p.muted).NoWrap()
					})
				}
			})
		}
		actions := func() {
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, tr("Revert")).Disabled(!v.rulesDirty).Clicked() {
					v.rulesDirty = false
				}
				if ui.PrimaryButton(c, tr("Apply")).Disabled(!v.rulesDirty).Clicked() {
					a.st.Settings.Rules = lines(v.rules)
					v.rulesDirty = false
					a.save()
					a.restart()
				}
			})
		}
		if stacked {
			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Grow(1).Children(legend)
				actions()
			})
		} else {
			legend()
			actions()
		}
	}
	pt, px, pb := pagePad(c)
	if mobile {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(0, edge, 28).Children(func() {
				caption(c, p, tr("Your rules")).Padding(4, 4, 8)
				card(c, p).Padding(16).Gap(12).Children(editorBody)
				caption(c, p, tr("Rule lists")).Padding(22, 4, 8)
				card(c, p).Padding(0, 16).Dividers(1, p.faint).Children(lists)
			})
		})
		return
	}
	if stacked {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(pt, px, max(pb, 28)).Children(func() {
				pageHead(c, p, pageRules, nil)
				section(c, p, "01", tr("Your rules"))
				ui.Column(c).Padding(12, 0, 16).Gap(12).Children(editorBody)
				section(c, p, "02", tr("Rule lists"))
				ui.Column(c).Children(lists)
			})
		})
		return
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Padding(pt, 40, pb, px).Children(func() {
			pageHead(c, p, pageRules, nil)
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Children(lists)
			})
		})
		ui.Column(c).Width(320).Padding(pt, 32, pb).Gap(14).BorderWidth(0, 0, 0, 1).BorderColor(p.rule).Children(func() {
			label(c, tr("Your rules")).TextColor(p.muted)
			editorBody()
		})
	})
}

func listRow(c *ui.Context, p *palette, s *session, l *ctl.List, showAction bool) {
	row := ui.Row(c).Padding(14, 4).Gap(16).AlignItems(ui.Center)
	if mobile { // on a card, between lines of its own
		row.Padding(14, 0)
	} else {
		row.BorderWidth(0, 0, 1, 0).BorderColor(p.rule)
	}
	if !l.Heeded {
		row.Opacity(0.45)
	}
	op := b2f(row.Hovered())
	if showAction {
		op = max(0.7, op)
	}
	btnW := float32(30)
	if mobile {
		btnW = 36
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
			ui.Text(c, l.Name).FontSize(13).FontWeight(500).SingleLine()
			meta := tr("inline")
			if l.URL != "" {
				meta = thousands(l.Size) + " " + tr("rules") + " · " + ago(l.Updated)
			}
			if !l.Heeded {
				meta += " · " + tr("not in this mode")
			}
			ui.Text(c, meta).Font(mono).FontSize(10).TextColor(p.muted).SingleLine()
		})
		ui.Box(c).Width(72).Children(func() { routeChip(c, p, l.Route) })
		ui.Box(c).Width(btnW).Opacity(row.AnimateTo("r", op*b2f(l.URL != ""), ui.Snappy)).Children(func() {
			if l.URL != "" && iconButton(c, p, "refresh-cw", tr("Download again")) {
				s.send(ctl.Command{Refresh: l.Name})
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
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
