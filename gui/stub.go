package gui

import "github.com/egoist/mygo/ui"

type editor struct{}

func (a *App) panelView(c *ui.Context) {}

// use makes the node of id the current one, starting it if one runs.
func (a *App) use(id string) {
	if a.st.Current == id {
		return
	}
	a.st.Current = id
	a.save()
	a.restart()
}
