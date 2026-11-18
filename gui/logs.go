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

func levelRank(l string) int {
	switch l {
	case "debug":
		return 0
	case "warning", "warn":
		return 2
	case "error":
		return 3
	}
	return 1
}

// logsShown chooses the logs to show, the numbers of those at the level
// chosen, and returns them with the number of the oldest kept.
func (a *App) logsShown() (idx []uint64, first uint64) {
	r := &a.ses.logs
	v := &a.v
	first = r.seq - uint64(r.n)
	if v.logLevel != v.level || v.logIdx == nil {
		v.logIdx, v.logSeq, v.logLevel = v.logIdx[:0], first, v.level
	}
	if v.logSeq != r.seq { // only the logs that came since are looked at
		k := 0
		for k < len(v.logIdx) && v.logIdx[k] < first {
			k++
		}
		if k > 0 {
			v.logIdx = append(v.logIdx[:0], v.logIdx[k:]...)
		}
		for s := max(v.logSeq, first); s < r.seq; s++ {
			if levelRank(r.at(int(s-first)).Level) >= v.level {
				v.logIdx = append(v.logIdx, s)
			}
		}
		v.logSeq = r.seq
	}
	return v.logIdx, first
}

// copyLogs puts the logs shown on the clipboard.
func (a *App) copyLogs(idx []uint64, first uint64) {
	var b strings.Builder
	for _, s := range idx {
		l := a.ses.logs.at(int(s - first))
		b.WriteString(l.Time.Format("15:04:05 ") + l.Level + " " + l.Message + "\n")
	}
	mygo.Clipboard.WriteText(b.String())
	a.toast(tr("Copied."))
}

// clearLogs forgets the logs.
func (a *App) clearLogs() {
	a.ses.logs.clear()
	a.v.logIdx = a.v.logIdx[:0]
}

func (a *App) logsPage(c *ui.Context, p *palette) {
	r := &a.ses.logs
	v := &a.v
	idx, first := a.logsShown()

	pt, px, pb := pagePad(c)
	ui.Column(c).Fill().Padding(pt, px, pb).Children(func() {
		pageHead(c, p, pageLogs, func() {
			v.level, _ = choice(c, p, "level", v.level, tr("All"), tr("Info"), tr("Warnings"), tr("Errors"))
			ui.Box(c).Width(12)
			ui.Row(c).Gap(8).Children(func() {
				if ui.Button(c, tr("Copy")).Disabled(len(idx) == 0).Clicked() {
					a.copyLogs(idx, first)
				}
				if ui.Button(c, tr("Clear")).Disabled(r.n == 0).Clicked() {
					a.clearLogs()
				}
			})
		})
		v.logs.FollowEnd = true
		v.logs.Key = func(i int) any { return idx[i] }
		ui.List(c, &v.logs, len(idx), func(i int) {
			logRow(c, p, r.at(int(idx[i]-first)))
		}).Grow(1).Padding(8, 0).Children(func() {
			if len(idx) == 0 {
				empty(c, p, a.noLogs())
			}
		})
	})
}

// noLogs is the note of an empty log.
func (a *App) noLogs() string {
	if a.ses.phase == idle && a.ses.logs.n == 0 {
		return tr("Connect, and the core's log shows here.")
	}
	return tr("Nothing logged.")
}

func logRow(c *ui.Context, p *palette, l *ctl.Log) {
	col := p.muted
	rank := levelRank(l.Level)
	switch rank {
	case 0:
		col = p.muted.Alpha(0.5)
	case 2:
		col = p.accent
	case 3:
		col = p.danger
	}
	ui.Row(c).Padding(5, 4).Gap(14).AlignItems(ui.Start).Children(func() {
		ui.Text(c, l.Time.Format("15:04:05")).Font(mono).FontSize(11).TextColor(p.muted).NoWrap()
		ui.Text(c, levelName[rank]).Font(mono).FontSize(10).
			LetterSpacing(0.6).TextColor(col).Width(40).Margin(1, 0, 0, 0)
		msg := ui.Text(c, l.Message).Font(mono).FontSize(11.5).LineHeight(1.45).Grow(1).Shrink(1)
		if !mobile { // a drag on a touch screen scrolls
			msg.Selectable()
		}
		if rank >= 3 {
			msg.TextColor(p.danger)
		}
	})
}
