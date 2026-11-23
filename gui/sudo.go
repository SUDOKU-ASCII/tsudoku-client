package gui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// sudoDialog asks for the password that starts the TUN. The password goes
// to sudo once; the field is emptied and made anew as it does, so that
// none of it stays in the view.
func (a *App) sudoDialog(c *ui.Context, p *palette) {
	s := &a.v.sudo
	open := s.open
	w, _ := c.Size()
	pw := float32(420)
	if w > 0 && w-32 < pw {
		pw = max(w-32, 280)
	}
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(10, 10, 9, 0.32))
		raised(panel.Width(pw).Padding(28, 28, 24).Gap(14).Background(p.paper).Border(1, p.rule).Radius(rad(10)),
			p, 6, 0, 24, 64, ui.RGBA(0, 0, 0, 0.22))
		x := panel.Keyframes("shake", shake, ui.KeyframeOptions{Run: uint64(s.shake.UnixNano())})
		panel.Translate(x, 0)

		ui.Row(c).Gap(8).Children(func() {
			ui.Icon(c, icon["lock"]).FontSize(13).TextColor(p.hot)
			label(c, tr("Administrator access")).TextColor(p.muted)
		})
		display(c, tr("Allow the TUN"), 36).Margin(2, 0, 0, 0)
		ui.Text(c, tr("Capturing all traffic needs root. Your password is given to sudo once, and kept nowhere.")).
			FontSize(13).LineHeight(1.45).TextColor(p.muted)
		in := ui.TextInput(c.Key(s.key), &a.v.pw).Password().AutoFocus().Placeholder(tr("Your login password")).
			Disabled(s.busy).Margin(6, 0, 0, 0)
		if s.wrong {
			ui.Text(c, tr("Sorry, try again.")).FontSize(12).TextColor(p.danger)
		}
		submit := in.Submitted()
		ui.Row(c).Gap(8).Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
			if ui.Button(c, tr("Cancel")).Disabled(s.busy).Clicked() {
				a.v.pw = ""
				a.deny()
			}
			allow := tr("Allow")
			if s.busy {
				allow = tr("Checking…")
			}
			if primaryButton(c, allow).Disabled(s.busy || a.v.pw == "").Clicked() {
				submit = true
			}
		})
		if submit && !s.busy && a.v.pw != "" {
			b := []byte(a.v.pw)
			a.v.pw = ""
			a.allow(b)
		}
	})
	if !open && s.open && !s.busy {
		a.v.pw = ""
		a.deny()
	}
}

var shake = []ui.Keyframe{
	{Value: 0},
	{At: 60 * time.Millisecond, Value: -10, Ease: ui.EaseOut},
	{At: 140 * time.Millisecond, Value: 8, Ease: ui.EaseInOut},
	{At: 220 * time.Millisecond, Value: -5, Ease: ui.EaseInOut},
	{At: 300 * time.Millisecond, Value: 2, Ease: ui.EaseInOut},
	{At: 380 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
}
