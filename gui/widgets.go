package gui

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The widgets of the views, in the skin.

// marker is the identity of a mark that slides from one choice to the
// next.
type marker struct{ of any }

// choice is a row of options set as words, the chosen one in ink over a
// rule of the accent that slides to it.
func choice(p *palette, key any, labels []string, sel func() int, set func(int)) ui.Element {
	gap := float32(18)
	if mobile {
		gap = 15
	}
	mark := s.Of(s.Height(2), s.Background(p.accent), s.Radius(1))
	if cur.depth == puffy {
		mark = s.Of(s.Height(3), s.Radius(1.5), s.Background(p.accent), ui.GradientFill(flagGradient))
	}
	slide := ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: marker{key}})
	return ui.Row().Role(ui.RoleTabList).Style(s.Gap(gap), s.Align(s.Start)).Children(func() {
		for i, l := range labels {
			on := func() bool { return sel() == i }
			it := ui.Column().Focusable().Role(ui.RoleTab).Label(l).Checked(on).Style(
				s.Gap(5), s.Cursor(s.CursorPointer), s.TextColor(p.muted),
				s.Hover(s.TextColor(p.ink)), s.Checked(s.TextColor(p.ink)), colorsTo,
			)
			if mobile {
				it.Style(s.Padding(3, 2))
			}
			it.Children(func() {
				ui.Text(l).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Margin(5, 0, 0, 0), s.NoWrap(true))
				ui.Show(on, func() {
					ui.Box().Style(mark, slide)
				}, func() {
					ui.Box().Style(s.Height(2 + b2f(cur.depth == puffy)))
				})
			})
			it.OnClick(func() {
				if sel() != i {
					mygo.Haptics.Selection()
					set(i)
				}
			})
		}
	})
}

// seg is a segmented choice: the options in a tray, the chosen one on a
// card that slides to it.
func seg(p *palette, key any, labels []string, sel func() int, set func(int)) ui.Element {
	slide := ui.Animate(&ui.Transition{Animation: ui.Snappy, Match: marker{key}})
	knob := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		s.Radius(pill(34, 10)), s.Background(p.card), slide)
	switch cur.depth {
	case soft:
		knob = s.Of(knob, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.08)}))
	case puffy:
		knob = s.Of(knob, s.BorderWidth(cur.stroke), s.BorderColor(p.accent.Alpha(0.7)),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: p.hot.Alpha(0.2)}))
	}
	return ui.Row().Role(ui.RoleTabList).Style(s.Width(s.Fill), s.Height(40), s.Padding(3), s.Radius(pill(40, 13)),
		s.Background(p.ink.Alpha(0.055)), framed(p)).Children(func() {
		for i, l := range labels {
			on := func() bool { return sel() == i }
			it := ui.Box().Focusable().Role(ui.RoleTab).Label(l).Checked(on).Style(
				s.Grow(1), s.Basis(0), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(p.muted), s.FontWeight(s.Medium),
				s.Checked(s.TextColor(p.ink), s.FontWeight(s.Semibold)), colorsTo,
			)
			it.Children(func() {
				ui.Show(on, func() { ui.Box().Style(knob) })
				ui.Text(l).Style(s.FontSize(13), s.SingleLine(true))
			})
			it.OnClick(func() {
				if sel() != i {
					mygo.Haptics.Selection()
					set(i)
				}
			})
		}
	})
}

// bigSwitch is the switch of the session: a pill whose knob springs
// across, stretching as it is pressed, and fills with the accent once on.
func (a *App) bigSwitch(p *palette, w, h float32) ui.Element {
	const pad = float32(5)
	size := h - 2*pad - 2*cur.stroke
	travel := w - 2*pad - 2*cur.stroke - size
	on := func() bool { return a.phase() != idle }
	run := func() bool { return a.phase() == running }
	wait := func() bool { return a.phase() == starting }
	edge := p.rule
	b := ui.Box().Focusable().Role(ui.RoleSwitch).Label(tr("Connect")).Checked(on).Group().Style(
		s.Width(w), s.Height(h), s.Radius(rad(h/2)), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.BorderWidth(cur.stroke), s.BorderColor(edge), s.Background(s.Transparent),
		s.When(wait, s.Background(p.accent.Alpha(0.2)), s.BorderColor(p.accent.Alpha(0.5))),
		s.When(run, onFill(p), s.BorderColor(p.accent)),
		smooth,
	)
	if cur.depth == puffy {
		b.Style(s.BorderColor(p.accent.Alpha(0.6)),
			s.When(run, s.BorderColor(p.hot.Alpha(0.35)), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: p.hot.Alpha(0.3)})))
	}
	b.Children(func() {
		kn := ui.Box().Style(
			s.Position(s.Absolute), s.Top(pad), s.Left(pad), s.Width(size), s.Height(size), s.Radius(rad(size/2)),
			s.Background(p.ink), s.Origin(0, 0.5),
			s.When(run, s.Background(p.onAccent)),
			s.When(on, s.X(travel)),
			s.GroupPressed(s.ScaleX(1.18)),
			ui.Animate(&ui.Transition{Animation: ui.Bouncy}),
		)
		switch cur.depth {
		case soft:
			kn.Style(s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.18)}))
		case puffy:
			kn.Style(s.Background(p.hot), s.When(run, s.Background(s.RGB(255, 255, 255))),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: p.hot.Alpha(0.35)}))
		}
	})
	return b.OnClick(func() {
		mygo.Haptics.Medium()
		a.toggle()
	})
}

// toggle is a switch of a setting kept outside signals: it shows get, and
// tells set what the user turns it to.
func toggle(name string, get func() bool, set func(bool)) ui.Element {
	on := ui.NewSignal(ui.Untrack(get))
	ui.Watch(get, func(v, _ bool) { on.Set(v) })
	sw := ui.Switch(on, "")
	sw.Label(name)
	return sw.OnChange(func() {
		if v := on.Peek(); v != ui.Untrack(get) {
			set(v)
		}
	})
}

// iconButton is an icon that acts, its name in a tooltip.
func iconButton(p *palette, ic, name string, fn func()) ui.Element {
	sz := float32(30)
	if mobile {
		sz = 40
	}
	return ui.Box().Focusable().Role(ui.RoleButton).Label(name).Tooltip(name).Style(
		s.Width(sz), s.Height(sz), s.Radius(pill(sz, 5)), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(p.ink.Alpha(0)),
		s.Hover(s.Background(p.ink.Alpha(0.07))), s.Pressed(s.Background(p.ink.Alpha(0.12))), colorsTo,
	).Children(func() {
		ui.Icon(icon[ic]).Style(s.FontSize(15), s.TextColor(p.ink))
	}).OnClick(fn)
}

// tap is an icon that acts, as big as a finger; off, it is faint and does
// nothing.
func tap(p *palette, ic, name string, on func() bool, fn func()) ui.Element {
	b := ui.Box().Focusable().Role(ui.RoleButton).Label(name).Style(
		s.Width(44), s.Height(44), s.Radius(22), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Pressed(s.Background(p.ink.Alpha(0.08))), colorsTo,
	).Children(func() {
		ui.Icon(icon[ic]).Style(s.FontSize(20), s.TextColor(p.ink))
	}).OnClick(func() {
		if on == nil || on() {
			fn()
		}
	})
	if on != nil {
		b.Disabled(func() bool { return !on() })
		b.Style(s.Disabled(s.Opacity(0.3)))
	}
	return b
}

// underline is an input with a rule under it that inks as it takes the
// focus.
func underline(p *palette, v *ui.Signal[string]) *ui.TextInputElement {
	in := ui.TextInputBase(v)
	in.Style(
		s.FontSize(14), s.Padding(6, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule),
		s.Hover(s.BorderColor(p.ink.Alpha(0.4))), s.Focused(s.BorderColor(p.hot)), colorsTo,
	)
	return in
}

// field is a labelled input, ruled under.
func field(p *palette, name string, v *ui.Signal[string], opts func(*ui.TextInputElement)) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		label(name, p.muted)
		in := underline(p, v)
		in.Label(name)
		if opts != nil {
			opts(in)
		}
	})
}

// area is a labelled input of several lines.
func area(p *palette, name string, v *ui.Signal[string], hint string) {
	ui.Column().Style(s.Gap(6)).Children(func() {
		label(name, p.muted)
		ta := ui.TextArea(v).Lines(2, 8).Placeholder(hint).Capitalize(ui.CapitalizeNone).Autocorrect(false)
		ta.Label(name)
		ta.Style(s.Font(mono), s.FontSize(12))
		if cur.depth == puffy {
			ta.Style(s.Radius(12))
		}
	})
}

// dot is a small round mark between the parts of a line.
func dot(p *palette) {
	ui.Box().Style(s.Width(3), s.Height(3), s.Radius(1.5), s.Background(p.muted.Alpha(0.6)), s.NoShrink(true))
}

// empty is the note of a list with nothing in it.
func empty[V ui.StringValue](p *palette, v V) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(48)).Children(func() {
		ui.Text(v).Style(shownStyle(), slant(), s.FontSize(22), s.TextColor(p.muted), s.TextAlign(s.Center))
	})
}

// section heads a part of a form: a number and a name over a rule.
func section(p *palette, n int, name string) {
	ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(p.rule), s.Align(s.Baseline)).Children(func() {
		num(n, p.hot)
		ui.Text(name).Style(shownStyle(), s.FontSize(20), s.LineHeight(1))
	})
}

// breathe is a fade in and out, for what waits. It breathes only while
// it shows, and holds on a phone, where a breath would draw the screen at
// every frame as it scrolls.
func breathe(lo float32) s.Attr {
	if mobile {
		return s.Opacity(0.6)
	}
	b := ui.Keyframes([]ui.Keyframe{{Value: 1}, {At: 600e6, Value: lo, Ease: ui.EaseInOut}, {At: 1200e6, Value: 1, Ease: ui.EaseInOut}},
		ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
	return ui.LiveOpacity(b)
}
