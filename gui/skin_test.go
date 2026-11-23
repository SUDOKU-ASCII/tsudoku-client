package gui

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo/ui"
)

// Each skin draws the overview, the settings and an open dialog on the
// desktop, and the home, the settings and the nodes on a phone, light and
// dark, settling once drawn.
func TestSkins(t *testing.T) {
	defer setSkin("")
	render := func(name string, view func(*ui.Context), w, h int, dark bool, insets bool) *ui.Tester {
		t.Helper()
		tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: dark, Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetScale(2)
		if insets {
			tt.SetInsets(44, 0, 24, 0)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if dir := os.Getenv("SNAP"); dir != "" {
			f, err := os.Create(dir + "/skin-" + name + ".png")
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
		if tt.FramePending() {
			t.Errorf("%s: asks for frames idle", name)
		}
		return tt
	}
	app := func(pg page) *App {
		a := fakeApp(running)
		a.v.page = pg
		a.st.Settings.TUN = true
		a.v.tests = map[string]*ctl.Delay{a.st.Nodes[0].ID: {MS: 48}, a.st.Nodes[1].ID: {MS: 412}, a.st.Nodes[2].ID: {Error: "timeout"}}
		return a
	}
	for _, s := range skins {
		setSkin(s.id)
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			n := s.id + "-" + mode
			render(n+"-overview", app(pageOverview).view, 1040, 680, dark, false)
			tt := render(n+"-settings", app(pageSettings).view, 1040, 900, dark, false)
			if _, ok := tt.Access(s.label()); !ok {
				t.Errorf("%s: the settings show no swatch of the skin", n)
			}
			ed := app(pageNodes)
			ed.v.edit = newEditor(&ed.st.Nodes[0])
			render(n+"-edit", ed.view, 1040, 680, dark, false)

			func() {
				old := mobile
				mobile = true
				defer func() { mobile = old }()
				render(n+"-phone-home", app(pageOverview).view, 390, 844, dark, true)
				render(n+"-phone-settings", app(pageSettings).view, 390, 1400, dark, true)
				render(n+"-phone-nodes", app(pageNodes).view, 390, 844, dark, true)
				render(n+"-tablet", app(pageOverview).view, 1180, 820, dark, true)
			}()
		}
	}
}

// A skin unknown, as one of a later version, is the default.
func TestSkinOf(t *testing.T) {
	if skinOf("") != skins[0] || skinOf("nope") != skins[0] {
		t.Error("an unknown skin is not the default")
	}
	for _, s := range skins {
		if skinOf(s.id) != s {
			t.Errorf("%s: not found", s.id)
		}
	}
}

// In each skin the page takes the pointer: nothing a skin lays over the
// paper, as 国风's grain, comes between it and what is clicked, on the
// desktop's rail or the phone's tabs.
func TestSkinsClick(t *testing.T) {
	defer setSkin("")
	for _, s := range skins {
		setSkin(s.id)
		for _, phone := range []bool{false, true} {
			func() {
				old := mobile
				mobile = phone
				defer func() { mobile = old }()
				a := fakeApp(running)
				w, h := 1040, 680
				if phone {
					w, h = 390, 844
				}
				tt := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{})
				tt.Frame()
				if err := tt.Click(tr("Nodes")); err != nil {
					t.Fatalf("%s (phone %v): %v", s.id, phone, err)
				}
				tt.Frame()
				if a.v.page != pageNodes {
					t.Errorf("%s (phone %v): a click on Nodes went nowhere", s.id, phone)
				}
			}()
		}
	}
}
