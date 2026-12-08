package gui

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Usage is the traffic of the last day by the hour, or the last month by
// the day: bars of the downloaded with the uploaded atop in the accent,
// rising as the span is chosen. The pointer reads a bar; on a phone a tap
// holds one.

// usageBars is the bars of a span, and the time of each.
type usageBars struct {
	bars [][2]uint64
	from time.Time
	span int
}

func (u usageBars) at(i int) time.Time {
	if u.span == 0 {
		return u.from.Add(time.Duration(i) * time.Hour)
	}
	return u.from.AddDate(0, 0, i)
}

// totals are the span's: up, down, the peak bar and which.
func (u usageBars) totals() (up, down, peak uint64, busiest int) {
	for i, b := range u.bars {
		up += b[0]
		down += b[1]
		if b[0]+b[1] > peak {
			peak, busiest = b[0]+b[1], i
		}
	}
	return
}

func (a *App) usageNow() usageBars {
	a.t.usage.Get()
	span := a.span.Get()
	now := time.Now()
	if span == 0 {
		from := now.Truncate(time.Hour).Add(-23 * time.Hour)
		return usageBars{bars: a.usage.span(from, time.Hour, 24), from: from}
	}
	return usageBars{bars: a.usage.days(now, 30), from: now.AddDate(0, 0, -29), span: 1}
}

func barTime(span int, t time.Time) string {
	if span == 0 {
		return t.Format("15:00")
	}
	return t.Format("Jan 2")
}

func (a *App) usagePage(p *palette) {
	data := ui.NewMemoFunc(a.usageNow, nil)
	pt, upx, pb := a.pagePad()
	phone := a.v.phone
	if phone {
		pt, upx = 0, edge
	}
	figures := [4]statCell{
		{tr("Downloaded"), func() (string, string) { _, d, _, _ := data.Get().totals(); return size(d) }},
		{tr("Uploaded"), func() (string, string) { u, _, _, _ := data.Get().totals(); return size(u) }},
		{"", func() (string, string) {
			b := data.Get()
			u, d, _, _ := b.totals()
			return size((u + d) / uint64(max(1, len(b.bars))))
		}},
		{tr("Busiest"), func() (string, string) {
			b := data.Get()
			_, _, peak, busiest := b.totals()
			if peak == 0 {
				return "—", ""
			}
			return barTime(b.span, b.at(busiest)), ""
		}},
	}
	per := func() string {
		if a.span.Get() == 1 {
			return tr("A day")
		}
		return tr("An hour")
	}
	pick := func(i int) {
		a.span.Set(i)
		a.pin.Set(-1)
	}
	spans := []string{tr("24 hours"), tr("30 days")}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pt, upx, pb)).Children(func() {
		if phone {
			ui.Box().Style(s.Padding(0, 0, 12)).Children(func() { seg(p, "span", spans, a.span.Get, pick) })
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Gap(12)).Children(func() {
					tile(p, figures[0].name, figures[0].of)
					tile(p, figures[1].name, figures[1].of)
				})
				ui.Row().Style(s.Gap(12)).Children(func() {
					tile(p, per, figures[2].of)
					tile(p, figures[3].name, figures[3].of)
				})
			})
		} else {
			a.pageHead(p, pageUsage, func() { choice(p, "span", spans, a.span.Get, pick) })
			ui.Row().Style(s.Padding(16, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule)).
				Dividers(s.Rule{Width: 1, Color: p.rule}).Children(func() {
				for i, f := range figures {
					ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(10), s.PaddingX(20)).Children(func() {
						if i == 2 {
							labelFn(per, p.muted)
						} else {
							label(f.name, p.muted)
						}
						figureOf(p, f, 26, 11)
					})
				}
			})
		}
		a.usageChart(p, data, phone)
	})
}

var riseFrames = []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// usageChart is the bars, rising as they are shown.
func (a *App) usageChart(p *palette, data *ui.Memo[usageBars], phone bool) {
	const gutter = 56
	rise := ui.Keyframes(riseFrames, ui.KeyframeOptions{NonMotion: true})
	ui.Watch(a.span.Get, func(_, _ int) { rise.Play(riseFrames, ui.KeyframeOptions{NonMotion: true}) })
	hover := ui.NewSignal(-1)
	scale := func(u usageBars) float32 {
		_, _, peak, _ := u.totals()
		unit := step(float32(peak) / 4)
		return unit * float32(max(2, math.Ceil(float64(peak)/float64(unit))))
	}
	top := ui.AnimateTo(func() float32 { return scale(data.Get()) }, ui.Smooth)
	// Another span is another scale: it is there at once, and its bars
	// rise into it, rather than the old scale's falling from the sky. The
	// scale glides only as the hours fill.
	ui.Watch(a.span.Get, func(_, _ int) { top.Jump(scale(data.Peek())) })
	var box ui.Element
	barAt := func(x float32) int {
		n := len(data.Peek().bars)
		w := box.Bounds().W - gutter
		if n == 0 || w <= 0 || x < gutter {
			return -1
		}
		return min(n-1, int((x-gutter)/(w/float32(n))))
	}
	box = ui.Box().Style(s.Grow(1), s.MinHeight(160), s.Margin(20, 0, 0, 0)).Draw(func(pt *ui.Painter, r ui.Rect) {
		shown := hover.Peek()
		if shown < 0 {
			shown = a.pin.Peek()
		}
		a.drawUsage(pt, r, p, data.Peek(), top.Peek(), rise.Peek(), shown, phone)
	})
	if mobile {
		box.Style(s.Cursor(s.CursorPointer))
		box.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerRelease {
				return
			}
			i := barAt(ev.X)
			if i < 0 || i == a.pin.Peek() {
				a.pin.Set(-1)
			} else {
				a.pin.Set(i)
			}
			mygo.Haptics.Selection()
		})
	} else {
		box.OnPointerMove(func(x, _ float32) { hover.Set(barAt(x)) })
		box.OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		})
	}
	ui.Effect(func() {
		data.Get()
		top.Get()
		rise.Get()
		hover.Get()
		a.pin.Get()
		box.Repaint()
	})
}

func (a *App) drawUsage(pt *ui.Painter, r ui.Rect, p *palette, u usageBars, top, rise float32, hover int, narrow bool) {
	const foot, head = 22, 28 // the time labels', the reading's
	small := s.Of(s.Font(mono), s.FontSize(9))
	read := s.Of(s.Font(mono), s.FontSize(11))
	chart := ui.Rect{X: r.X + 56, Y: r.Y + head, W: r.W - 56, H: r.H - foot - head}
	n := len(u.bars)
	if n == 0 || chart.W <= 0 || chart.H <= 0 {
		return
	}
	slot := chart.W / float32(n)
	gap := max(2, slot*0.28)
	_, _, peak, _ := u.totals()
	unit := step(float32(peak) / 4)

	// The scale: a rule for each unit, and its size.
	pt.Line(chart.X, chart.Y+chart.H, chart.X+chart.W, chart.Y+chart.H, 1, p.rule)
	for v := unit; top > 0 && v <= top*1.001; v += unit {
		y := chart.Y + chart.H*(1-v/top)
		pt.Line(chart.X, y, chart.X+chart.W, y, 1, p.faint)
		nn, un := size(uint64(v))
		l := pt.ShapeText(strings.TrimSuffix(nn, ".0")+" "+un, small, 0)
		pt.Text(l, r.X, y-6, p.muted)
	}
	radius := float32(0)
	if cur.depth == puffy {
		radius = min(4, (slot-gap)/2)
	}
	for i, b := range u.bars {
		x := chart.X + float32(i)*slot + gap/2
		w := slot - gap
		// The bars rise in turn, the first starting first.
		t := min(1, max(0, rise*1.6-float32(i)/float32(n)*0.6))
		dh := min(chart.H, chart.H*float32(b[1])/max(top, 1)*t)
		uh := min(chart.H-dh, chart.H*float32(b[0])/max(top, 1)*t)
		ink, acc := p.down.Alpha(0.82), p.accent
		if hover >= 0 && hover != i {
			ink, acc = p.down.Alpha(0.22), p.accent.Alpha(0.35)
		}
		base := chart.Y + chart.H
		if dh > 0 {
			pt.Fill(ui.Rect{X: x, Y: base - dh, W: w, H: dh}, ink, min(radius, dh/2))
		}
		if uh > 0 {
			uh = max(uh, 1.5)
			pt.Fill(ui.Rect{X: x, Y: base - dh - uh, W: w, H: uh}, acc, min(radius, uh/2))
		}
		every := 6
		if n == 30 {
			every = 7
		}
		if (n-1-i)%every == 0 {
			l := pt.ShapeText(barTime(u.span, u.at(i)), small, 0)
			pt.Text(l, min(x+w/2-l.Width/2, r.X+r.W-l.Width), base+8, p.muted)
		}
	}
	// The reading: the bar under the pointer, or the span's legend.
	var spans []ui.Span
	if hover >= 0 && hover < n {
		b := u.bars[hover]
		dn, du := size(b[1])
		un, uu := size(b[0])
		spans = []ui.Span{
			{Text: barTime(u.span, u.at(hover)) + "   ", Style: s.Of(read, s.TextColor(p.muted))},
			{Text: "↓ " + dn + " " + du + "   ", Style: s.Of(read, s.TextColor(p.ink))},
			{Text: "↑ " + un + " " + uu, Style: s.Of(read, s.TextColor(p.hot))},
		}
	} else {
		spans = []ui.Span{
			{Text: "■ ", Style: s.Of(read, s.TextColor(p.down.Alpha(0.82)))},
			{Text: tr("downloaded") + "   ", Style: s.Of(read, s.TextColor(p.muted))},
			{Text: "■ ", Style: s.Of(read, s.TextColor(p.accent))},
			{Text: tr("uploaded"), Style: s.Of(read, s.TextColor(p.muted))},
		}
	}
	x := chart.X
	if narrow {
		x = r.X
	}
	pt.RichText(x, r.Y, 0, spans...)
}
