package gui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestPhoneBack closes what is open over a page with the system's back,
// rather than leaving the app.
func TestPhoneBack(t *testing.T) {
	old := mobile
	mobile = true
	defer func() { mobile = old }()
	a := fakeApp(running)
	tt := ui.NewTesterWith(a.view, 390, 844, ui.TesterOptions{})
	a.v.page = pageNodes
	for name, open := range map[string]func(){
		"editor": func() { a.v.edit = newEditor(&a.st.Nodes[0]) },
		"share":  func() { a.v.qr = a.st.Nodes[0].ID },
		"menu":   func() { a.v.menuID, a.v.menuOpen = a.st.Nodes[0].ID, true },
		"apps":   func() { a.v.apps = &appPicker{} },
	} {
		open()
		tt.Frame()
		tt.Frame()
		tt.Key(0, ui.KeyEscape) // as Android's back comes
		tt.Key(0, ui.KeyBack)
		tt.Frame()
		tt.Frame()
		if a.v.edit != nil || a.v.qr != "" || a.v.menuOpen || a.v.apps != nil {
			t.Errorf("back left the %s open", name)
		}
		if a.v.page != pageNodes {
			t.Errorf("back on the %s went to page %v", name, a.v.page)
		}
		a.v.edit, a.v.qr, a.v.menuOpen, a.v.apps = nil, "", false, nil
	}
}
