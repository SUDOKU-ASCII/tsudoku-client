package gui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sudoDialog asks for the password that starts the TUN. The password goes
// to sudo once; the field is emptied as it does, so that none of it stays
// in the view.
func (a *App) sudoDialog(p *palette) {
	open := openOf(a.sudo)
	c := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		k := a.sudo.Peek()
		if k == nil {
			return
		}
		w := ui.Untrack(c.Size().Get).Width
		pw := float32(420)
		if w > 0 && w-32 < pw {
			pw = max(w-32, 280)
		}
		backdrop.Style(dim(0.32))
		panel.Label(tr("Allow the TUN"))
		shake := ui.NewAnimated(0, ui.Snappy)
		ui.Watch(k.shake.Get, func(n, _ int) {
			if n > 0 {
				shake.Play(shakeFrames)
			}
		})
		panel.Style(s.Width(pw), s.Padding(28, 28, 24), s.Gap(14), s.Background(p.paper), s.BorderWidth(1), s.BorderColor(p.rule),
			s.Radius(rad(10)), raised(p, s.BoxShadow{Y: 24, Blur: 64, Color: s.RGBA(0, 0, 0, 0.22)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Enter(s.Scale(0.96), s.Opacity(0)), s.Exit(s.Scale(0.98), s.Opacity(0)),
			ui.LivePose(ui.AnimatedPose{X: shake}))

		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Icon(icon["lock"]).Style(s.FontSize(13), s.TextColor(p.hot))
			label(tr("Administrator access"), p.muted)
		})
		display(tr("Allow the TUN"), 36).Style(s.Margin(2, 0, 0, 0))
		ui.Text(tr("Capturing all traffic needs root. Your password is given to sudo once, and kept nowhere.")).
			Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(p.muted))
		submit := func() {
			if !k.busy.Peek() && k.pw.Peek() != "" {
				a.allow(k)
			}
		}
		in := ui.TextInput(k.pw).Password(true).Placeholder(tr("Your login password")).OnSubmit(submit)
		in.Label(tr("Your login password"))
		in.Disabled(k.busy).AutoFocus()
		in.Style(s.Margin(6, 0, 0, 0))
		ui.Show(k.wrong, func() {
			ui.Text(tr("Sorry, try again.")).Style(s.FontSize(12), s.TextColor(p.danger))
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(8, 0, 0, 0)).Children(func() {
			button(tr("Cancel")).Disabled(k.busy).OnClick(a.deny)
			primaryButton(func() string {
				if k.busy.Get() {
					return tr("Checking…")
				}
				return tr("Allow")
			}).Disabled(func() bool { return k.busy.Get() || k.pw.Get() == "" }).OnClick(submit)
		})
	})
}

var shakeFrames = []ui.Keyframe{
	{Value: 0},
	{At: 60 * time.Millisecond, Value: -10, Ease: ui.EaseOut},
	{At: 140 * time.Millisecond, Value: 8, Ease: ui.EaseInOut},
	{At: 220 * time.Millisecond, Value: -5, Ease: ui.EaseInOut},
	{At: 300 * time.Millisecond, Value: 2, Ease: ui.EaseInOut},
	{At: 380 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
}
