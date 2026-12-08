package gui

import (
	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo/ui"
)

// The app's state is plain Go, the main thread's, as the session and the
// store keep it. What the views read of it they read through a tick: a
// signal of a count, which a change of that part of the state bumps, and
// which the bindings that show that part read first. A tick bumped wakes
// only what reads it: a second of traffic runs the figures and repaints
// the chart, and nothing else.

type tick = *ui.Signal[uint64]

func newTick() tick { return ui.NewSignal[uint64](0) }

func bump(t tick) { t.Set(t.Peek() + 1) }

// ticks are the parts of the state the views follow.
type ticks struct {
	state   tick // the session's phase, error, latency, readiness; the node in use; the settings
	traffic tick // a second of traffic
	conns   tick // the connections listed
	lists   tick // the rule lists
	logs    tick // logs came or went
	nodes   tick // the nodes, and their tests
	usage   tick // the usage kept
}

func newTicks() ticks {
	return ticks{newTick(), newTick(), newTick(), newTick(), newTick(), newTick(), newTick()}
}

// viewKey is what the window's view is made anew on: the skin, the
// language, and the size class of the screen.
type viewKey struct {
	skin  string
	zh    bool
	class class
}

// class is the room a window has: a desktop's, short or not; a phone's,
// held upright; an upright tablet's, or a phone on its side; a wide
// tablet's.
type class struct {
	phone, medium, short, low bool
}

// classOf is the class of a window of w×h.
func classOf(w, h float32) class {
	if !mobile {
		return class{low: h > 0 && h < 640}
	}
	return class{
		phone:  w > 0 && w < 640,
		medium: w >= 640 && w < 960,
		short:  h > 0 && h < 500,
	}
}

// Readers of the state, for bindings: each reads the tick of what it
// returns, so that the binding runs again as it changes.

func (a *App) phase() phase {
	a.t.state.Get()
	return a.ses.phase
}

// node is the node in use, or nil.
func (a *App) node() *profile.Node {
	a.t.state.Get()
	a.t.nodes.Get()
	return a.st.Node(a.st.Current)
}

// settings are the settings, as saved.
func (a *App) settings() *profile.Settings {
	a.t.state.Get()
	return &a.st.Settings
}

// nodeList is the nodes, copied: a list keeps what it was given.
func (a *App) nodeList() []profile.Node {
	a.t.nodes.Get()
	return append([]profile.Node(nil), a.st.Nodes...)
}

// testOf is the test of the node of id: not tested, under way (nil), or
// its result.
func (a *App) testOf(id string) (*ctl.Delay, bool) {
	a.t.nodes.Get()
	d, ok := a.v.tests[id]
	return d, ok
}

// sample0 is the speeds of the last second.
func (a *App) sample0() sample {
	a.t.traffic.Get()
	return a.ses.rate.last(0)
}

// changed tells the views the session or the settings changed.
func (a *App) changed() { bump(a.t.state) }
