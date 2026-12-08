// Package gui is the client's interface: a window (or screen on a phone), a
// menu bar or tray icon with its panel, and the session of cores they control.
package gui

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/launch"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/SUDOKU-ASCII/tsudoku-client/sysnet"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// App is the client. Its state is the main thread's.
type App struct {
	path  string // the store's
	st    *profile.Store
	ses   *session
	usage *usage
	la    *launch.Launcher

	win         *mygo.Window
	panel       *mygo.Window // the tray's, while it shows
	tray        *mygo.Tray   // nil where the system has none
	awake       func()       // ends the activity that keeps App Nap off, while the window is hidden
	usageTimer  *time.Timer  // coalesces writes of usage.json while traffic flows
	suspended   bool         // the screen is off or the app is in the background
	suspendedAt time.Time    // when suspended became true
	clocking    bool         // the clock waits for its next second
	quitting    bool
	again       bool // the settings changed while a core started: restart it once ready

	io     chan func() // file writes, in order, off the main thread
	ioDone chan struct{}

	t     ticks
	clock tick // a second of the session's uptime, on the second

	// What the window shows, beyond the state.
	page  *ui.Signal[page]
	look  *ui.Signal[lookKey]    // the skin and the language, which the view is made anew on
	edit  *ui.Signal[*editor]    // the node being edited
	qr    *ui.Signal[string]     // the ID of the node shared
	apps  *ui.Signal[*appPicker] // Android's per-app proxy
	menu  *ui.Signal[string]     // the node whose menu (a long press) shows
	sudo  *ui.Signal[*sudoAsk]   // the password asked for, to start the TUN
	actC  *ui.Signal[bool]       // the phone's activity tab shows connections, not logs
	level *ui.Signal[int]        // the logs shown: all, info and up, warnings and up, errors
	query *ui.Signal[string]     // the connections searched for
	span  *ui.Signal[int]        // the usage page's: 0 the last day, 1 the last month
	pin   *ui.Signal[int]        // the bar of the usage chart held by a tap, or -1
	toast func(string)           // shows a message in the window, once its view is made
	early []string               // what was to be told before
	v     view
}

// lookKey is what the view is set in: the skin and the language.
type lookKey struct {
	skin string
	zh   bool
}

// newApp is an app of st, its usage u.
func newApp(st *profile.Store, u *usage) *App {
	a := &App{st: st, usage: u, t: newTicks(), clock: newTick()}
	a.page = ui.NewSignal(pageOverview)
	a.look = ui.NewSignal(lookKey{skin: cur.id, zh: zh})
	a.edit = ui.NewSignal[*editor](nil)
	a.qr = ui.NewSignal("")
	a.apps = ui.NewSignal[*appPicker](nil)
	a.menu = ui.NewSignal("")
	a.sudo = ui.NewSignal[*sudoAsk](nil)
	a.actC = ui.NewSignal(false)
	a.level = ui.NewSignal(0)
	a.query = ui.NewSignal("")
	a.span = ui.NewSignal(0)
	a.pin = ui.NewSignal(-1)
	a.v.prefs = newPrefs()
	a.v.rules = ui.NewSignal("")
	a.v.showSecret = ui.NewSignal(false)
	a.v.lanIP = ui.NewSignal("")
	a.toast = func(m string) { a.early = append(a.early, m) }
	a.v.prefs.load(&st.Settings)
	return a
}

// Run runs the client until it quits.
func Run() error {
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.SetName("tsudoku")
	mygo.App.WhenReady(func() {
		if _, err := ready(); err != nil {
			go func() {
				mygo.Dialog.Error("tsudoku", err.Error())
				mygo.App.Quit()
			}()
		}
	})
	return mygo.App.Run()
}

func ready() (*App, error) {
	if err := registerFonts(); err != nil {
		return nil, err
	}
	path, err := profile.Path()
	if err != nil {
		return nil, err
	}
	st, err := profile.Load(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	dir := filepath.Dir(path)
	// What a crash left changed is put back first; a failure there is
	// told, but does not keep the app from starting.
	sys, sysErr := sysnet.Open(filepath.Join(dir, "system.json"))
	la, err := launch.New(launch.Core(), filepath.Join(dir, "run"))
	if err != nil {
		return nil, err
	}
	setLang(st.Settings.Lang)
	setTheme(st.Settings.Theme)
	setSkin(st.Settings.Skin)
	a := newApp(st, loadUsage(filepath.Join(dir, "usage.json")))
	a.path, a.la = path, la
	a.ses = newSession(a, la, sys)
	a.io, a.ioDone = make(chan func(), 16), make(chan struct{})
	go func() {
		for f := range a.io {
			f()
		}
		close(a.ioDone)
	}()
	a.syncTray()

	login := mygo.App.WasOpenedAtLogin()
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "tsudoku",
		Width:           1040,
		Height:          680,
		MinWidth:        880,
		MinHeight:       580,
		StateKey:        "main",
		TitleBarStyle:   mygo.TitleBarHidden,
		BackgroundColor: cur.background(),
		Hidden:          login,
		Content:         ui.View(a.view),
	})
	if runtime.GOOS != "android" {
		a.makeTray()
	}
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting && a.tray != nil {
			e.PreventDefault()
			a.hide()
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if a.tray == nil && runtime.GOOS != "android" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnQuitCanceled(func() { a.quitting = false })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.close() })
	mygo.App.OnSecondInstance(func([]string, string) { a.show() })
	if runtime.GOOS != "android" {
		mygo.App.OnActivate(func(bool) { a.show() })
	}
	mygo.App.OnOpenURL(func(u string) {
		a.post(func() {
			a.paste(u)
			a.goTo(pageNodes)
		})
		a.show()
	})
	mygo.Power.OnSuspend(func() {
		a.suspended, a.suspendedAt = true, time.Now()
		a.syncQuiet()
		a.saveUsage()
		if runtime.GOOS == "android" {
			time.AfterFunc(5*time.Second, func() {
				a.post(func() {
					if a.suspended {
						go debug.FreeOSMemory()
					}
				})
			})
		}
	})
	mygo.Power.OnResume(func() {
		slept := time.Duration(0)
		if !a.suspendedAt.IsZero() {
			slept = time.Since(a.suspendedAt)
		}
		a.post(func() {
			a.suspended = false
			a.syncQuiet()
			if a.ses.phase == running && slept >= 20*time.Second {
				a.ses.send(ctl.Command{Rebind: true})
				a.probe()
			}
			a.poll()
			a.armClock()
			bump(a.t.traffic) // what held while away shows at once
		})
	})
	vpn.OnRevoke(func() { a.post(func() { a.ses.stop() }) })
	vpn.OnTileToggle(func() { a.post(func() { a.toggle() }) })
	vpn.OnAlwaysOnConnect(func() {
		a.post(func() {
			if a.ses.phase == idle {
				a.connect()
			}
		})
	})

	if sysErr != nil {
		a.toast(tr("Could not restore the system's network settings: ") + sysErr.Error())
	}
	if login {
		a.hide()
		a.connect()
	}
	return a, nil
}

// close ends everything as the app quits: the core, the system's settings
// put back, and what is unsaved written.
func (a *App) close() {
	a.ses.close()
	a.saveUsage()
	close(a.io)
	<-a.ioDone
	a.la.Close()
}

// post runs fn on the main thread, as the window runs a handler: what it
// changes shows in the window and in the panel, which read the same state.
func (a *App) post(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	mygo.RunOnMain(fn)
}

// setSkin sets the interface in the skin of id, at once: the view is made
// anew in it.
func (a *App) setSkin(id string) {
	setSkin(id)
	a.st.Settings.Skin = id
	a.save()
	a.look.Set(lookKey{skin: cur.id, zh: zh})
	if a.win != nil {
		a.win.SetBackgroundColor(cur.background())
	}
}

// setLanguage sets the interface in the language l, at once.
func (a *App) setLanguage(l string) {
	a.st.Settings.Lang = l
	setLang(l)
	a.save()
	a.syncTray()
	a.look.Set(lookKey{skin: cur.id, zh: zh})
}

// write writes a file off the main thread, after those before it.
func (a *App) write(path string, b []byte) {
	if a.io == nil {
		return // a test's app, which keeps nothing
	}
	a.io <- func() {
		if err := profile.WriteFile(path, b); err != nil {
			a.post(func() { a.toast(err.Error()) })
		}
	}
}

// save saves the nodes and settings, and tells the views they changed.
func (a *App) save() {
	a.changed()
	b, err := a.st.Marshal()
	if err != nil {
		a.toast(err.Error())
		return
	}
	a.write(a.path, b)
}

func (a *App) armUsageSave() {
	if a.usageTimer != nil || a.quitting {
		return
	}
	a.usageTimer = time.AfterFunc(time.Minute, func() {
		mygo.RunOnMain(a.saveUsage)
	})
}

func (a *App) saveUsage() {
	if a.usageTimer != nil {
		a.usageTimer.Stop()
		a.usageTimer = nil
	}
	if b := a.usage.encode(); b != nil {
		a.write(a.usage.path, b)
	}
}

// visible reports whether the window shows.
func (a *App) visible() bool {
	return !a.suspended && a.win != nil && a.win.IsVisible()
}

// watching reports whether any part of the interface shows live figures.
func (a *App) watching() bool {
	if a.suspended {
		return false
	}
	if a.visible() || a.panel != nil {
		return true
	}
	return a.tray != nil && a.st.Settings.Speed && runtime.GOOS == "darwin"
}

func (a *App) syncQuiet() {
	a.ses.setQuiet(!a.watching())
}

// armClock ticks the clock on the next second of the session, while it
// runs and something shows it: the traffic, a second apart but not on
// the second, would let a slow frame show 32 and then 34.
func (a *App) armClock() {
	s := a.ses
	if a.clocking || s.since.IsZero() || s.phase != running || !(a.visible() || a.panel != nil) {
		return
	}
	a.clocking = true
	d := time.Second - time.Since(s.since)%time.Second + 15*time.Millisecond
	time.AfterFunc(d, func() {
		a.post(func() {
			a.clocking = false
			bump(a.clock)
			a.armClock()
		})
	})
}

// uptime is how long the session has run, on its clock.
func (a *App) uptime() time.Duration {
	a.clock.Get()
	a.t.state.Get()
	if a.ses.since.IsZero() {
		return 0
	}
	return time.Since(a.ses.since).Truncate(time.Second)
}

// The window comes and goes; the tray stays. On macOS the app is in the
// Dock only while its window shows, and kept from App Nap while it does
// not: napping, with its timers coalesced, the tray's panel and menu
// answered clicks late.

func (a *App) show() {
	if runtime.GOOS == "darwin" {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
	}
	if a.awake != nil {
		a.awake()
		a.awake = nil
	}
	a.win.Show()
	a.win.Focus()
	a.syncQuiet()
	a.post(func() {
		a.poll()
		a.armClock()
		bump(a.t.traffic)
	})
}

func (a *App) hide() {
	a.win.Hide()
	if runtime.GOOS == "darwin" {
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	}
	if a.awake == nil {
		a.awake = mygo.Power.KeepRunning("In the menu bar")
	}
	a.syncQuiet()
}

// Connecting.

// starter is what a core starts with now, or nil without a node.
func (a *App) starter() *ctl.Start {
	n := a.st.Node(a.st.Current)
	if n == nil {
		return nil
	}
	s := &a.st.Settings
	sys := ""
	if a.ses.sys != nil {
		sys = a.ses.sys.Path()
	}
	return &ctl.Start{
		Config:  s.Effective(n),
		Title:   n.Name,
		TUN:     s.TUN,
		Stack:   s.Stack,
		AppMode: s.AppMode,
		Apps:    s.Apps,
		System:  sys,
	}
}

// connect starts a core, asking for the password first if it needs root.
func (a *App) connect() {
	defer a.changed()
	a.again = false
	st := a.starter()
	if st == nil {
		a.goTo(pageNodes)
		if a.win != nil {
			a.show()
		}
		a.toast(tr("Add a node to connect through."))
		return
	}
	// Root, once given, runs every core till we quit: a user's core could
	// not take the port that a root core's connections linger on.
	if a.ses.useSpare(st) {
		return
	}
	if needsRoot(st) && launch.AsksPassword {
		a.askRoot(st)
		return
	}
	a.ses.start(st, nil, nil)
	a.syncTray()
}

func (a *App) toggle() {
	if a.ses.phase == idle {
		a.connect()
	} else {
		a.ses.stop()
	}
	a.changed()
}

// restart starts the core again on a change of the node or the settings,
// if one runs: passing root on if it has it, else asking for it.
func (a *App) restart() {
	defer a.changed()
	switch a.ses.phase {
	case idle:
		return
	case starting:
		a.again = true
		return
	}
	if st := a.starter(); st != nil && a.ses.respawn(st) {
		return
	}
	a.connect()
}

// setMode changes the routing, at once if a core runs.
func (a *App) setMode(m string) {
	a.st.Settings.Mode = m
	a.save()
	if m == "" {
		m = "pac"
	}
	a.ses.send(ctl.Command{Mode: m})
}

// told keeps the mode and the log level that the external API set, as
// if set here.
func (a *App) told(mode, level string) {
	s := &a.st.Settings
	switch mode {
	case "":
	case "pac":
		s.Mode = ""
	default:
		s.Mode = mode
	}
	switch level {
	case "":
	case "info":
		s.Log = ""
	case "warning":
		s.Log = "warn"
	default:
		s.Log = level
	}
	a.save()
	a.syncTray()
}

// setLog changes the level of the logs, at once if a core runs.
func (a *App) setLog(l string) {
	a.st.Settings.Log = l
	a.save()
	if l == "" {
		l = "info"
	}
	a.ses.send(ctl.Command{Log: l})
}

// setProxy turns the system proxy on or off.
func (a *App) setProxy(on bool) {
	a.st.Settings.Proxy = on
	a.save()
	if a.ses.phase == running {
		a.ses.applySystem()
	}
}

func (a *App) setLogin(on bool) {
	if err := mygo.App.SetOpenAtLogin(on); err != nil {
		a.toast(err.Error())
		a.changed() // the switch goes back
		return
	}
	a.st.Settings.Login = on
	a.save()
}

// setTUN turns the TUN on or off, starting the core again.
func (a *App) setTUN(on bool) {
	if a.st.Settings.TUN == on {
		return
	}
	mygo.Haptics.Light()
	a.st.Settings.TUN = on
	a.save()
	a.restart()
}

// The session's hooks.

func (a *App) started() {
	if a.again {
		a.again = false
		a.restart()
	} else {
		a.probe()
	}
	a.syncTray()
	a.syncQuiet()
	a.armClock()
}

func (a *App) stopped() {
	a.again = false
	a.syncTray()
}

// tick is a second of traffic.
func (a *App) tick() {
	if a.visible() {
		pg := a.page.Peek()
		if pg == pageOverview && !a.v.phone { // the phone shows no puzzle
			a.v.puzzle.step()
		}
		if pg == pageConns {
			a.ses.send(ctl.Command{Conns: true})
		}
	}
	if a.tray != nil && a.st.Settings.Speed && runtime.GOOS == "darwin" {
		a.tray.SetTitle(speedTitle(a.ses.rate.last(0)))
	}
}

// The root password, asked in the app and given to sudo once.

type sudoAsk struct {
	st    *ctl.Start
	pw    *ui.Signal[string] // the password as typed; emptied as it is given
	busy  *ui.Signal[bool]
	wrong *ui.Signal[bool]
	shake *ui.Signal[int] // a wrong password's count, which shakes the dialog
}

func (a *App) askRoot(st *ctl.Start) {
	a.sudo.Set(&sudoAsk{st: st, pw: ui.NewSignal(""), busy: ui.NewSignal(false),
		wrong: ui.NewSignal(false), shake: ui.NewSignal(0)})
	if a.win != nil {
		a.show()
	}
}

// allow starts the core with the password, which StartRoot clears.
func (a *App) allow(k *sudoAsk) {
	pw := []byte(k.pw.Peek())
	k.pw.Set("")
	k.busy.Set(true)
	k.wrong.Set(false)
	a.ses.start(k.st, pw, func(err error) {
		k.busy.Set(false)
		if errors.Is(err, launch.ErrPassword) {
			k.wrong.Set(true)
			k.shake.Set(k.shake.Peek() + 1)
			return
		}
		if a.sudo.Peek() == k {
			a.sudo.Set(nil)
		}
	})
	a.changed()
}

func (a *App) deny() {
	if k := a.sudo.Peek(); k != nil {
		k.pw.Set("")
	}
	a.sudo.Set(nil)
}
