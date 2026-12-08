package gui

import (
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The log follows its end, as a terminal does, filtered by level. What
// it shows is chosen again only as logs come or the level changes, and
// then only the logs that came are looked at.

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

// logsShown is the numbers of the logs at the level chosen.
func (a *App) logsShown() []uint64 {
	a.t.logs.Get()
	level := a.level.Get()
	r := &a.ses.logs
	v := &a.v
	first := r.seq - uint64(r.n)
	if v.logLevel != level || v.logIdx == nil {
		v.logIdx, v.logSeq, v.logLevel = v.logIdx[:0], first, level
	}
	k := 0
	for k < len(v.logIdx) && v.logIdx[k] < first {
		k++
	}
	if k > 0 {
		v.logIdx = append(v.logIdx[:0], v.logIdx[k:]...)
	}
	for sq := max(v.logSeq, first); sq < r.seq; sq++ {
		if levelRank(r.at(int(sq-first)).Level) >= level {
			v.logIdx = append(v.logIdx, sq)
		}
	}
	v.logSeq = r.seq
	return append([]uint64(nil), v.logIdx...) // the list's own
}

// logAt is the log numbered sq, if kept.
func (a *App) logAt(sq uint64) (ctl.Log, bool) {
	r := &a.ses.logs
	first := r.seq - uint64(r.n)
	if sq < first || sq >= r.seq {
		return ctl.Log{}, false
	}
	return *r.at(int(sq - first)), true
}

// copyLogs puts the logs shown on the clipboard.
func (a *App) copyLogs() {
	var b strings.Builder
	for _, sq := range ui.Untrack(a.logsShown) {
		if l, ok := a.logAt(sq); ok {
			b.WriteString(l.Time.Format("15:04:05 ") + l.Level + " " + l.Message + "\n")
		}
	}
	mygo.Clipboard.WriteText(b.String())
	a.toast(tr("Copied."))
}

// clearLogs forgets the logs.
func (a *App) clearLogs() {
	a.ses.logs.clear()
	a.v.logIdx = a.v.logIdx[:0]
	bump(a.t.logs)
}

// hasLogs reports whether any log is kept.
func (a *App) hasLogs() bool {
	a.t.logs.Get()
	return a.ses.logs.n > 0
}

func (a *App) logsPage(p *palette) {
	shown := ui.NewMemoFunc(a.logsShown, nil)
	pt, px, pb := a.pagePad()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pt, px, pb)).Children(func() {
		a.pageHead(p, pageLogs, func() {
			choice(p, "level", []string{tr("All"), tr("Info"), tr("Warnings"), tr("Errors")}, a.level.Get, a.level.Set)
			ui.Box().Style(s.Width(12))
			ui.Row().Style(s.Gap(8)).Children(func() {
				button(tr("Copy")).Disabled(func() bool { return len(shown.Get()) == 0 }).OnClick(a.copyLogs)
				button(tr("Clear")).Disabled(func() bool { return !a.hasLogs() }).OnClick(a.clearLogs)
			})
		})
		ui.List(shown, func(sq uint64) uint64 { return sq }, func(sq uint64, _ ui.ListRow) {
			if l, ok := a.logAt(sq); ok {
				logRow(p, &l)
			}
		}).FollowEnd().EstimatedRowHeight(26).Style(s.Grow(1), s.Padding(8, 0)).Children(func() {
			empty(p, a.noLogs)
		})
	})
}

// noLogs is the note of an empty log.
func (a *App) noLogs() string {
	if a.phase() == idle && !a.hasLogs() {
		return tr("Connect, and the core's log shows here.")
	}
	return tr("Nothing logged.")
}

// levelColor is the color of a log's level.
func levelColor(p *palette, rank int) s.Color {
	switch rank {
	case 0:
		return p.muted.Alpha(0.5)
	case 2:
		return p.hot
	case 3:
		return p.danger
	}
	return p.muted
}

func logRow(p *palette, l *ctl.Log) {
	rank := levelRank(l.Level)
	ui.Row().Style(s.Padding(5, 4), s.Gap(14), s.Align(s.Start)).Children(func() {
		ui.Text(l.Time.Format("15:04:05")).Style(monoStyle(11, p.muted), s.NoWrap(true))
		ui.Text(levelName[rank]).Style(monoStyle(10, levelColor(p, rank)), s.LetterSpacing(0.6), s.Width(40), s.Margin(1, 0, 0, 0))
		msg := ui.Text(l.Message).Style(s.Font(mono), s.FontSize(11.5), s.LineHeight(1.45), s.Grow(1), s.Shrink(1), s.MinWidth(0))
		if !mobile { // a drag on a touch screen scrolls
			msg.Selectable()
		}
		if rank >= 3 {
			msg.Style(s.TextColor(p.danger))
		}
	})
}
