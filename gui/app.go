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
	// Until uncover, on Android, the frames tell the host's cover that Go
	// drew: the first after a start or resume may come before the surface.
	uncover, nudged time.Time
	ticking         bool // the home's clock waits for its next second
	quitting        bool
	again           bool // the settings changed while a core started: restart it once ready

	io     chan func() // file writes, in order, off the main thread
	ioDone chan struct{}

	toasts []string // to show on the next frame
	v      view
}

// Run runs the client until it quits.
func Run() error {
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.SetName("tsudoku")
	a := &App{}
	if mobile {
		a.uncover = time.Now().Add(6 * time.Second) // the first frames lift the cover too
	}
	mygo.App.WhenReady(func() {
		if err := a.ready(); err != nil {
			go func() {
				mygo.Dialog.Error("tsudoku", err.Error())
				mygo.App.Quit()
			}()
		}
	})
	return mygo.App.Run()
}

func (a *App) ready() error {
	if err := registerFonts(); err != nil {
		return err
	}
	path, err := profile.Path()
	if err != nil {
		return err
	}
	st, err := profile.Load(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	dir := filepath.Dir(path)
	// What a crash left changed is put back first; a failure there is
	// told, but does not keep the app from starting.
	sys, sysErr := sysnet.Open(filepath.Join(dir, "system.json"))
	la, err := launch.New(launch.Core(), filepath.Join(dir, "run"))
	if err != nil {
		return err
	}
	a.path, a.st, a.la = path, st, la
	a.usage = loadUsage(filepath.Join(dir, "usage.json"))
	a.ses = newSession(a, la, sys)
	a.io, a.ioDone = make(chan func(), 16), make(chan struct{})
	go func() {
		for f := range a.io {
			f()
		}
		close(a.ioDone)
	}()
	setLang(st.Settings.Lang)
	setTheme(st.Settings.Theme)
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
		BackgroundColor: "light-dark(#F4F2EC, #22211E)",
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
		a.paste(u)
		a.v.page = pageNodes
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
		a.suspended = false
		if runtime.GOOS == "android" {
			a.uncover = time.Now().Add(3 * time.Second)
		}
		a.syncQuiet()
		if a.ses.phase == running && slept >= 20*time.Second {
			a.ses.send(ctl.Command{Rebind: true})
			a.probe()
		}
		a.poll()
		a.win.Invalidate()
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
	return nil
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

// post runs fn on the main thread, then draws what it changed.
func (a *App) post(fn func()) {
	a.win.Update(func() {
		fn()
		if a.panel != nil {
			a.panel.Invalidate()
		}
	})
}

// toast tells the user of something that happened outside the view.
func (a *App) toast(msg string) {
	a.toasts = append(a.toasts, msg)
	a.win.Invalidate()
}

// write writes a file off the main thread, after those before it.
func (a *App) write(path string, b []byte) {
	a.io <- func() {
		if err := profile.WriteFile(path, b); err != nil {
			a.post(func() { a.toast(err.Error()) })
		}
	}
}

// save saves the nodes and settings.
func (a *App) save() {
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

// watching reports whether any part of the interface shows live figures.
func (a *App) watching() bool {
	if a.suspended {
		return false
	}
	if a.win != nil && a.win.IsVisible() {
		return true
	}
	if a.panel != nil {
		return true
	}
	return a.tray != nil && a.st.Settings.Speed && runtime.GOOS == "darwin"
}

func (a *App) syncQuiet() {
	a.ses.setQuiet(!a.watching())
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
	a.poll()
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
	return &ctl.Start{
		Config:  s.Effective(n),
		Title:   n.Name,
		TUN:     s.TUN,
		Stack:   s.Stack,
		AppMode: s.AppMode,
		Apps:    s.Apps,
		System:  a.ses.sys.Path(),
	}
}

// connect starts a core, asking for the password first if it needs root.
func (a *App) connect() {
	a.again = false
	st := a.starter()
	if st == nil {
		a.v.page = pageNodes
		a.show()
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
}

// restart starts the core again on a change of the node or the settings,
// if one runs: passing root on if it has it, else asking for it.
func (a *App) restart() {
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
		return
	}
	a.st.Settings.Login = on
	a.save()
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
}

func (a *App) stopped() {
	a.again = false
	a.syncTray()
}

// tick is a second of traffic.
func (a *App) tick() {
	if !a.suspended && a.win != nil && a.win.IsVisible() {
		if a.v.page == pageOverview && !mobile { // the phone shows no puzzle
			a.v.puzzle.step()
		}
		if a.v.page == pageConns {
			a.ses.send(ctl.Command{Conns: true})
		}
	}
	if a.tray != nil && a.st.Settings.Speed && runtime.GOOS == "darwin" {
		a.tray.SetTitle(speedTitle(a.ses.rate.last(0)))
	}
}

// The root password, asked in the app and given to sudo once.

type sudoState struct {
	open  bool
	st    *ctl.Start
	busy  bool
	wrong bool
	shake time.Time // the last wrong password's
	key   int       // a new field each time, so no password stays in one
}

func (a *App) askRoot(st *ctl.Start) {
	a.v.sudo = sudoState{open: true, st: st, key: a.v.sudo.key + 1}
	a.show()
}

// allow starts the core with the password, which StartRoot clears.
func (a *App) allow(password []byte) {
	s := &a.v.sudo
	s.busy, s.wrong = true, false
	a.ses.start(s.st, password, func(err error) {
		s.busy = false
		s.key++
		if errors.Is(err, launch.ErrPassword) {
			s.wrong, s.shake = true, time.Now()
			return
		}
		s.open, s.st = false, nil
	})
}

func (a *App) deny() { a.v.sudo = sudoState{key: a.v.sudo.key + 1} }
