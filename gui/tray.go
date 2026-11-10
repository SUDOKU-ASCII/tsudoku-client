package gui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"strings"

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

func (a *App) togglePanel() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:       a.tray,
		Placement:  mygo.PlacementBottom,
		Gap:        6,
		Width:      312,
		Height:     420,
		FitContent: true,
		Focusable:  true,
		Shadow:     true,
		Popover:    true,
		Content:    ui.View(a.panelView),
	})
	a.panel.OnClosed(func() { a.panel = nil })
}

// syncTray shows the session's state on the icon.
func (a *App) syncTray() {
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

// trayIcon is the menu bar's glyph, off and on: a 3×3 grid, its cells
// outlined while offline and filled once connected. A template, so the
// system inks it.
var trayIcon = [2][]byte{gridIcon(false), gridIcon(true)}

func gridIcon(on bool) []byte {
	const size, cell, gap, stroke = 36, 8, 2, 2
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	ink := color.NRGBA{A: 255}
	o := (size - 3*cell - 2*gap) / 2
	for r := range 3 {
		for c := range 3 {
			x0, y0 := o+c*(cell+gap), o+r*(cell+gap)
			for y := y0; y < y0+cell; y++ {
				for x := x0; x < x0+cell; x++ {
					edge := x < x0+stroke || x >= x0+cell-stroke || y < y0+stroke || y >= y0+cell-stroke
					if on || edge {
						img.SetNRGBA(x, y, ink)
					}
				}
			}
		}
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
