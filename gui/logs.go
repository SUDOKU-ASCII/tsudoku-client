package gui

import (
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The log follows its end, as a terminal does, filtered by level. What
// it shows is chosen again only as logs come or the level changes.

var levelName = [...]string{"DEBUG", "INFO", "WARN", "ERROR"}

var levelRank = map[string]int{"debug": 0, "info": 1, "warning": 2, "warn": 2, "error": 3}

func (a *App) logsPage(c *ui.Context, p *palette) {
	r := &a.ses.logs
	v := &a.v
	if v.logSeq != r.seq || v.logLevel != v.level || v.logIdx == nil {
		v.logIdx = v.logIdx[:0]
		for i := range r.n {
			if levelRank[r.at(i).Level] >= v.level {
				v.logIdx = append(v.logIdx, i)
			}
		}
		v.logSeq, v.logLevel = r.seq, v.level
	}
	idx := v.logIdx
	first := r.seq - uint64(r.n) // the number of the oldest log kept

	pt, px, pb := pagePad(c)
	ui.Column(c).Fill().Padding(pt, px, pb).Children(func() {
		pageHead(c, p, pageLogs, func() {
			v.level, _ = choice(c, p, "level", v.level, tr("All"), tr("Info"), tr("Warnings"), tr("Errors"))
			if compact(c) {
				ui.Spacer(c)
			} else {
				ui.Box(c).Width(12)
			}
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, tr("Copy")).Disabled(len(idx) == 0).Clicked() {
					var b strings.Builder
					for _, i := range idx {
						l := r.at(i)
						b.WriteString(l.Time.Format("15:04:05 ") + l.Level + " " + l.Message + "\n")
					}
					mygo.Clipboard.WriteText(b.String())
					a.toast(tr("Copied."))
				}
				if ui.Button(c, tr("Clear")).Disabled(r.n == 0).Clicked() {
					r.clear()
					v.logIdx = v.logIdx[:0]
				}
			})
		})
		v.logs.FollowEnd = true
		v.logs.Key = func(i int) any { return first + uint64(idx[i]) }
		ui.List(c, &v.logs, len(idx), func(i int) {
			logRow(c, p, r.at(idx[i]))
		}).Grow(1).Padding(8, 0).Children(func() {
			if len(idx) == 0 {
				msg := tr("Nothing logged.")
				if a.ses.phase == idle && r.n == 0 {
					msg = tr("Connect, and the core's log shows here.")
				}
				empty(c, p, msg)
			}
		})
	})
}

func logRow(c *ui.Context, p *palette, l *ctl.Log) {
	col := p.muted
	switch levelRank[l.Level] {
	case 0:
		col = p.muted.Alpha(0.5)
	case 2:
		col = p.accent
	case 3:
		col = p.danger
	}
	gap := float32(14)
	lvlW := float32(40)
	if compact(c) {
		gap, lvlW = 8, 36
	}
	ui.Row(c).Padding(5, 4).Gap(gap).AlignItems(ui.Start).Children(func() {
		ui.Text(c, l.Time.Format("15:04:05")).Font(mono).FontSize(11).TextColor(p.muted).NoWrap()
		ui.Text(c, levelName[levelRank[l.Level]]).Font(mono).FontSize(10).
			LetterSpacing(0.6).TextColor(col).Width(lvlW).Margin(1, 0, 0, 0)
		msg := ui.Text(c, l.Message).Font(mono).FontSize(11.5).LineHeight(1.45).Grow(1).Shrink(1).Selectable()
		if levelRank[l.Level] >= 3 {
			msg.TextColor(p.danger)
		}
	})
}
