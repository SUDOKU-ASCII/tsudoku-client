package gui

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Usage is the traffic of the last day by the hour, or the last month by
// the day: bars of the downloaded with the uploaded atop in the accent,
// rising as the span is chosen. The pointer reads a bar.

func (a *App) usagePage(c *ui.Context, p *palette) {
	v := &a.v
	now := time.Now()
	var bars [][2]uint64
	var at func(i int) time.Time
	if v.usage == 0 {
		from := now.Truncate(time.Hour).Add(-23 * time.Hour)
		bars = a.usage.span(from, time.Hour, 24)
		at = func(i int) time.Time { return from.Add(time.Duration(i) * time.Hour) }
	} else {
		bars = a.usage.days(now, 30)
		at = func(i int) time.Time { return now.AddDate(0, 0, i-29) }
	}
	var up, down, peak uint64
	busiest := 0
	for i, b := range bars {
		up += b[0]
		down += b[1]
		if b[0]+b[1] > peak {
			peak, busiest = b[0]+b[1], i
		}
	}

	pt, upx, pb := pagePad(c)
	narrow := compact(c)
	if mobile && narrow {
		pt, upx = 0, edge
	}
	ui.Column(c).Fill().Padding(pt, upx, pb).Children(func() {
		pick := func(u int, ok bool) {
			if ok {
				v.usage = u
				v.usagePinned = false
			}
		}
		if mobile {
			ui.Box(c).Padding(0, 0, 12).Children(func() { pick(seg(c, p, "span", v.usage, tr("24 hours"), tr("30 days"))) })
		} else {
			pageHead(c, p, pageUsage, func() { pick(choice(c, p, "span", v.usage, tr("24 hours"), tr("30 days"))) })
		}
		dn, du := size(down)
		un, uu := size(up)
		an, au := size((up + down) / uint64(len(bars)))
		per := tr("An hour")
		if v.usage == 1 {
			per = tr("A day")
		}
		when := "—"
		if peak > 0 {
			when = a.barTime(at(busiest))
		}
		if mobile {
			ui.Column(c).Gap(12).Children(func() {
				ui.Row(c).Gap(12).Children(func() {
					tile(c, p, tr("Downloaded"), dn, du)
					tile(c, p, tr("Uploaded"), un, uu)
				})
				ui.Row(c).Gap(12).Children(func() {
					tile(c, p, per, an, au)
					tile(c, p, tr("Busiest"), when, "")
				})
			})
		} else if narrow {
			cell := func(name, n, u string, pad float32) {
				ui.Column(c).Grow(1).Basis(0).Gap(6).Padding(12, 0, 12, pad).Children(func() {
					label(c, name).TextColor(p.muted)
					ui.Row(c).Gap(4).AlignItems(ui.Baseline).Children(func() {
						liveFigure(c, n, 22)
						ui.Text(c, u).Font(mono).FontSize(10).TextColor(p.muted)
					})
				})
			}
			ui.Column(c).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
				ui.Row(c).Dividers(1, p.rule).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
					cell(tr("Downloaded"), dn, du, 0)
					cell(tr("Uploaded"), un, uu, 16)
				})
				ui.Row(c).Dividers(1, p.rule).Children(func() {
					cell(per, an, au, 0)
					cell(tr("Busiest"), when, "", 16)
				})
			})
		} else {
			ui.Row(c).Padding(16, 0).Dividers(1, p.rule).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
				cell := func(name, n, u string) {
					ui.Column(c).Grow(1).Basis(0).Gap(10).PaddingX(20).Children(func() {
						label(c, name).TextColor(p.muted)
						ui.Row(c).Gap(5).AlignItems(ui.Baseline).Children(func() {
							liveFigure(c, n, 26)
							ui.Text(c, u).Font(mono).FontSize(11).TextColor(p.muted)
						})
					})
				}
				cell(tr("Downloaded"), dn, du)
				cell(tr("Uploaded"), un, uu)
				cell(per, an, au)
				cell(tr("Busiest"), when, "")
			})
		}
		box := ui.Box(c.Key(v.usage)).Grow(1).MinHeight(160).Margin(20, 0, 0, 0)
		if mobile {
			box.Cursor(ui.CursorPointer)
		}
		rise := box.Keyframes("rise", riseFrames, ui.KeyframeOptions{})
		px, _, over := box.PointerPosition()
		if box.Clicked() && len(bars) > 0 {
			w, _ := c.Size()
			chartW := max(float32(1), w-2*upx-56)
			if !compact(c) {
				rw := float32(railWidth)
				if medium(c) {
					rw = railMediumWidth
				}
				chartW = max(float32(1), w-rw-2*upx-56)
			}
			if px >= 56 {
				idx := min(len(bars)-1, int((px-56)/(chartW/float32(len(bars)))))
				if v.usagePinned && v.usageBar == idx {
					v.usagePinned = false
				} else {
					v.usagePinned, v.usageBar = true, idx
				}
				mygo.Haptics.Selection()
			} else if v.usagePinned {
				v.usagePinned = false
			}
		}
		// The scale rules a nice unit, up to the first above the peak.
		unit := step(float32(peak) / 4)
		top := box.AnimateTo("top", unit*float32(max(2, math.Ceil(float64(peak)/float64(unit)))), ui.Smooth)
		pinned := -1
		if v.usagePinned && v.usageBar >= 0 && v.usageBar < len(bars) {
			pinned = v.usageBar
		}
		box.Draw(func(pt *ui.Painter, r ui.Rect) {
			a.drawUsage(pt, r, p, bars, at, unit, top, rise, px, over, pinned, narrow)
		})
	})
}

var riseFrames = []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

func (a *App) barTime(t time.Time) string {
	if a.v.usage == 0 {
		return t.Format("15:00")
	}
	return t.Format("Jan 2")
}

func (a *App) drawUsage(pt *ui.Painter, r ui.Rect, p *palette, bars [][2]uint64, at func(int) time.Time, unit, top, rise, px float32, over bool, pinned int, narrow bool) {
	const foot, head = 22, 28 // the time labels', the reading's
	chart := ui.Rect{X: r.X + 56, Y: r.Y + head, W: r.W - 56, H: r.H - foot - head}
	n := len(bars)
	slot := chart.W / float32(n)
	gap := max(2, slot*0.28)
	hover := pinned
	if over && px >= chart.X-r.X {
		hover = min(n-1, int((px-(chart.X-r.X))/slot))
	}

	// The scale: a rule for each unit, and its size.
	pt.Line(chart.X, chart.Y+chart.H, chart.X+chart.W, chart.Y+chart.H, 1, p.rule)
	for v := unit; top > 0 && v <= top*1.001; v += unit {
		y := chart.Y + chart.H*(1-v/top)
		pt.Line(chart.X, y, chart.X+chart.W, y, 1, p.faint)
		nn, u := size(uint64(v))
		pt.RichText(r.X, y-6, 0, ui.Span{Text: strings.TrimSuffix(nn, ".0") + " " + u, Font: mono, Size: 9, Color: p.muted})
	}
	for i, b := range bars {
		x := chart.X + float32(i)*slot + gap/2
		w := slot - gap
		// The bars rise in turn, the first starting first.
		t := min(1, max(0, rise*1.6-float32(i)/float32(n)*0.6))
		dh := chart.H * float32(b[1]) / max(top, 1) * t
		uh := chart.H * float32(b[0]) / max(top, 1) * t
		ink, acc := p.ink.Alpha(0.82), p.accent
		if hover >= 0 && hover != i {
			ink, acc = p.ink.Alpha(0.22), p.accent.Alpha(0.35)
		}
		base := chart.Y + chart.H
		if dh > 0 {
			pt.Fill(ui.Rect{X: x, Y: base - dh, W: w, H: dh}, ink, 0)
		}
		if uh > 0 {
			uh = max(uh, 1.5)
			pt.Fill(ui.Rect{X: x, Y: base - dh - uh, W: w, H: uh}, acc, 0)
		}
		every := 6
		if n == 30 {
			every = 7
		}
		if (n-1-i)%every == 0 {
			s := ui.Span{Text: a.barTime(at(i)), Font: mono, Size: 9, Color: p.muted}
			tw, _ := pt.MeasureText(0, s)
			pt.RichText(min(x+w/2-tw/2, r.X+r.W-tw), base+8, 0, s)
		}
	}
	// The reading: the bar under the pointer, or the span's legend.
	var spans []ui.Span
	if hover >= 0 {
		b := bars[hover]
		dn, du := size(b[1])
		un, uu := size(b[0])
		spans = []ui.Span{
			{Text: a.barTime(at(hover)) + "   ", Font: mono, Size: 11, Color: p.muted},
			{Text: "↓ " + dn + " " + du + "   ", Font: mono, Size: 11, Color: p.ink},
			{Text: "↑ " + un + " " + uu, Font: mono, Size: 11, Color: p.accent},
		}
	} else {
		spans = []ui.Span{
			{Text: "■ ", Font: mono, Size: 11, Color: p.ink.Alpha(0.82)},
			{Text: tr("downloaded") + "   ", Font: mono, Size: 11, Color: p.muted},
			{Text: "■ ", Font: mono, Size: 11, Color: p.accent},
			{Text: tr("uploaded"), Font: mono, Size: 11, Color: p.muted},
		}
	}
	headX := chart.X
	if narrow {
		headX = r.X
	}
	pt.RichText(headX, r.Y, 0, spans...)
}
