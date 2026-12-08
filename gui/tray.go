package gui

import (
	"bytes"
	_ "embed"
	"image/color"
	"image/png"
	"runtime"
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The tray icon opens the panel on a click, and a menu on a right click;
// on Linux, whose icons tell no clicks, it has the menu alone.

func (a *App) makeTray() {
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "tsudoku", Icon: trayIcon[0], IconIsTemplate: true, ToolTip: "tsudoku"})
	if err != nil {
		return // no tray here: closing the window quits
	}
	a.tray = t
	if runtime.GOOS == "linux" {
		t.SetMenu(a.trayMenu())
		t.OnClick(a.show)
		return
	}
	t.OnClick(a.togglePanel)
	t.OnRightClick(func() {
		if a.panel != nil {
			a.panel.Close()
		}
		t.SetMenu(a.trayMenu())
		t.PopUpMenu()
		t.SetMenu(nil)
	})
}

// The panel is a flyout with the popover's material rather than an
// NSPopover: one from a tray activates the app, which brings its window
// over the others the user was in.
func (a *App) togglePanel() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:         a.tray,
		Placement:    mygo.PlacementBottom,
		Gap:          6,
		Width:        312,
		Height:       420,
		FitContent:   true,
		Focusable:    true,
		Shadow:       true,
		Vibrancy:     mygo.VibrancyPopover,
		CornerRadius: 10,
		Content:      ui.View(a.panelView),
	})
	a.panel.OnClosed(func() { a.panel = nil; a.syncQuiet() })
	a.syncQuiet()
	a.armClock()
}

// syncTray shows the session's state on the icon (and on Android's
// notification and Quick Settings tile).
func (a *App) syncTray() {
	if runtime.GOOS == "android" && a.st != nil && a.ses != nil {
		node := ""
		if n := a.st.Node(a.st.Current); n != nil {
			node = n.Name
		}
		ph := [...]string{idle: "idle", starting: "starting", running: "running"}[a.ses.phase]
		vpn.SyncUIState(vpn.UIState{
			Phase:   ph,
			Node:    node,
			HasNode: len(a.st.Nodes) > 0,
			Zh:      zh,
		})
	}
	if a.tray == nil {
		return
	}
	on := a.ses.phase == running
	i := 0
	if on {
		i = 1
	}
	a.tray.SetIcon(trayIcon[i], true)
	if !on || !a.st.Settings.Speed {
		a.tray.SetTitle("")
	}
	if runtime.GOOS == "linux" {
		a.tray.SetMenu(a.trayMenu())
	}
	a.syncQuiet()
}

func (a *App) trayMenu() *mygo.Menu {
	item := func(label string, f func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { f() }}
	}
	status, act := tr("Offline"), tr("Connect")
	switch a.ses.phase {
	case starting:
		status, act = tr("Connecting…"), tr("Disconnect")
	case running:
		status, act = tr("Connected"), tr("Disconnect")
	}
	if n := a.st.Node(a.st.Current); n != nil {
		status += " · " + n.Name
	}
	nodes := make([]*mygo.MenuItem, 0, len(a.st.Nodes))
	for _, n := range a.st.Nodes {
		id := n.ID
		it := item(n.Name, func() { a.use(id) })
		it.Type, it.Checked = mygo.MenuItemRadio, id == a.st.Current
		nodes = append(nodes, it)
	}
	var modes []*mygo.MenuItem
	for _, m := range modeNames {
		it := item(tr(m.label), func() { a.setMode(m.mode) })
		it.Type, it.Checked = mygo.MenuItemRadio, m.mode == a.st.Settings.Mode
		modes = append(modes, it)
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: status, Disabled: true},
		item(act, a.toggle),
		mygo.Separator(),
		{Label: tr("Node"), Submenu: nodes, Disabled: len(nodes) == 0},
		{Label: tr("Mode"), Submenu: modes},
		mygo.Separator(),
		item(tr("Open tsudoku"), a.show),
		{Label: tr("Quit"), Role: mygo.RoleQuit},
	})
}

// modeNames are the routing modes, as the settings name them.
var modeNames = []struct{ mode, label string }{{"", "Rule"}, {"global", "Global"}, {"direct", "Direct"}}

// trayIcon is the menu bar's glyph, off and on: the logo, faint while
// offline. A template, so the system inks it by its alpha alone, and the
// logo's white eyes are holes in it.
var trayIcon = [2][]byte{logoIcon(0.4), logoIcon(1)}

//go:embed logo.svg
var logoSVG []byte

func logoIcon(alpha float64) []byte {
	const size = 36
	img := ui.MustParseSVG(logoSVG).Image(size, size, color.Black)
	for i := 0; i < len(img.Pix); i += 4 {
		p := img.Pix[i : i+4]
		a := float64(p[3]) * (1 - float64(p[0])/255) * alpha // white is none
		p[0], p[1], p[2], p[3] = 0, 0, 0, uint8(a)
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

// speedTitle is the download speed for the menu bar, as wide whatever the
// figure: padded with figure spaces, which are as wide as digits.
func speedTitle(s sample) string {
	n, u := rate(float64(s.down))
	return strings.Repeat(" ", max(0, 4-len(n))) + n + " " + u
}
