package gui

import (
	"errors"
	"io"
	"net"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/launch"
	"github.com/SUDOKU-ASCII/tsudoku-client/sysnet"
	"github.com/egoist/mygo"
)

// A session runs cores, one after another as the node or the settings
// change, each started by the last so that root, once given, carries
// over. Its state is the main thread's; each core has a goroutine of its
// own reading its events, which it posts to the main thread.

type phase int

const (
	idle     phase = iota // no core
	starting              // a core is starting, or its successor
	running
)

type session struct {
	a   *App
	la  *launch.Launcher
	sys *sysnet.Manager

	logsDue bool // the Logs page draws again soon, a burst of logs at once

	sysq   chan func() // changes to the system's settings, in order
	sysmu  sync.Mutex  // held while one runs
	closed atomic.Bool // no more changes: we are quitting

	phase phase
	cur   *core // the core running or starting, or nil
	spare *core // a root core waiting for a Start, or coming: root kept till we quit
	err   string
	ready ctl.Ready
	since time.Time // connected at

	// What the cores report, over the session.
	rate     ring
	at       time.Time // the last sample's
	up, down uint64    // bytes this session
	conns    []ctl.Connection
	lists    []ctl.List
	logs     logRing
	delay    *ctl.Delay
	delaying bool
}

// core is a core process, as its connection.
type core struct {
	conn  *ctl.Conn
	root  bool // it runs as root, or elevated
	tun   bool
	quiet bool          // told to hold 1 Hz traffic and logs
	next  chan respawn  // the successor's Start, given before asking for it
	start *ctl.Start    // a spare's, given before it came
	hand  *ctl.Handover // a spare's, from its predecessor, once it came

	upTotal, downTotal uint64 // its last report
}

type respawn struct {
	token string
	st    *ctl.Start
	spare *core // the successor as a spare, if st is nil
}

func newSession(a *App, la *launch.Launcher, sys *sysnet.Manager) *session {
	s := &session{a: a, la: la, sys: sys, sysq: make(chan func(), 16)}
	go func() {
		for f := range s.sysq {
			s.sysmu.Lock()
			if !s.closed.Load() {
				f()
			}
			s.sysmu.Unlock()
		}
	}()
	return s
}

// needsRoot reports whether a Start must run with root.
func needsRoot(st *ctl.Start) bool { return st.TUN && !launch.Elevated() }

// start runs a core for st, as root with password if it needs it, and
// calls done with the outcome on the main thread.
func (s *session) start(st *ctl.Start, password []byte, done func(error)) {
	if s.phase != idle {
		s.stop()
	}
	root := needsRoot(st)
	s.phase, s.err = starting, ""
	c := &core{root: root || launch.Elevated(), tun: st.TUN, next: make(chan respawn, 1)}
	s.cur = c
	go func() {
		var conn *ctl.Conn
		var err error
		if root {
			conn, err = s.la.StartRoot(st, password)
		} else {
			conn, err = s.la.Start(st)
		}
		s.a.post(func() {
			if s.cur != c { // stopped meanwhile
				if conn != nil {
					conn.Close()
				}
				return
			}
			if err != nil {
				s.cur, s.phase = nil, idle
				if !errors.Is(err, launch.ErrPassword) && !errors.Is(err, launch.ErrCanceled) {
					s.err = err.Error()
				}
			} else {
				c.conn = conn
				go s.read(c)
			}
			if done != nil {
				done(err)
			}
		})
	}()
}

// read posts c's events until it ends, and on a handover, accepts its
// successor.
func (s *session) read(c *core) {
	for {
		var ev ctl.Event
		err := c.conn.Recv(&ev)
		if err == nil && ev.Handover != nil {
			c.conn.Close()
			r := <-c.next
			if r.spare != nil {
				conn, err := s.la.Accept(r.token, nil)
				s.a.post(func() { s.spareCame(r.spare, ev.Handover, conn, err) })
				return
			}
			r.st.Handover = ev.Handover
			conn, err := s.la.Accept(r.token, r.st)
			s.a.post(func() { s.succeeded(c, r.st, conn, err) })
			return
		}
		if err != nil {
			why := "" // the core went, or we closed it
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				why = err.Error() // or what it said made no sense
			}
			s.a.post(func() { s.ended(c, why) })
			return
		}
		mygo.RunOnMain(func() {
			win, panel := s.handle(c, &ev)
			if win && s.a.win != nil {
				s.a.win.Invalidate()
			}
			if panel && s.a.panel != nil {
				s.a.panel.Invalidate()
			}
		})
	}
}

// logsLater draws the Logs page again within a tenth of a second, so a
// busy core does not draw it for every line, nor stall a scroll.
func (s *session) logsLater(vis bool) {
	if !vis || s.a.v.page != pageLogs || s.logsDue {
		return
	}
	s.logsDue = true
	time.AfterFunc(100*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			s.logsDue = false
			if s.a.win != nil {
				s.a.win.Invalidate()
			}
		})
	})
}

// handle takes an event of c on the main thread, reporting which windows
// need to draw again.
func (s *session) handle(c *core, ev *ctl.Event) (win, panel bool) {
	if s.cur != c {
		return false, false
	}
	vis := !s.a.suspended && s.a.win != nil && s.a.win.IsVisible()
	switch {
	case ev.Ready != nil:
		s.phase, s.ready = running, *ev.Ready
		if s.since.IsZero() {
			s.since = time.Now()
		}
		s.applySystem()
		s.send(ctl.Command{Lists: true})
		s.a.started()
		return !s.a.suspended, !s.a.suspended
	case ev.Traffic != nil:
		t := ev.Traffic
		du, dd := t.UpTotal-min(c.upTotal, t.UpTotal), t.DownTotal-min(c.downTotal, t.DownTotal)
		c.upTotal, c.downTotal = t.UpTotal, t.DownTotal
		s.up += du
		s.down += dd
		if len(t.Seconds) > 0 { // held while quiet, the chart's all the same
			for _, x := range t.Seconds {
				s.rate.push(sample{float32(x[0]), float32(x[1])})
			}
		} else {
			s.rate.push(sample{float32(t.Up), float32(t.Down)})
		}
		now := time.Now()
		s.at = now
		wasDirty := s.a.usage.dirty
		s.a.usage.add(now, du, dd)
		if s.a.usage.dirty {
			if s.a.suspended {
				s.a.saveUsage()
			} else if !wasDirty {
				s.a.armUsageSave()
			}
		}
		s.a.tick()
		// The phone's home draws on its clock's seconds (App.clock); the
		// overview, a tablet's too, on the traffic's.
		return vis && (s.a.v.page == pageOverview && !s.a.v.phone || s.a.v.page == pageUsage && (du > 0 || dd > 0)), !s.a.suspended && s.a.panel != nil
	case ev.Log != nil:
		s.logs.push(*ev.Log)
		s.logsLater(vis)
	case len(ev.Logs) > 0:
		for _, l := range ev.Logs {
			s.logs.push(l)
		}
		s.logsLater(vis)
	case ev.Conns != nil:
		s.conns = ev.Conns
		return vis && s.a.v.page == pageConns, false
	case ev.Lists != nil:
		s.lists = ev.Lists
		return vis && s.a.v.page == pageRules, false
	case ev.Delay != nil && ev.Delay.ID != "":
		s.a.tested(ev.Delay)
		return vis && s.a.v.page == pageNodes, false
	case ev.Delay != nil:
		s.delay, s.delaying = ev.Delay, false
		return !s.a.suspended, !s.a.suspended
	case ev.Mode != "" || ev.Level != "":
		s.a.told(ev.Mode, ev.Level)
		return !s.a.suspended, !s.a.suspended
	case ev.Fatal != "":
		s.err = ev.Fatal
		return !s.a.suspended, !s.a.suspended
	}
	return false, false
}

// ended is c's end, without a successor.
func (s *session) ended(c *core, why string) {
	select {
	case r := <-c.next: // a successor asked for, that won't come
		if r.spare != nil {
			s.ended(r.spare, why)
		}
	default:
	}
	if s.spare == c {
		s.spare = nil
	}
	if s.cur != c {
		return
	}
	switch said := s.lastWords(); {
	case said != "":
		s.err = said
	case why != "":
		s.err = why
	case s.err == "":
		s.err = "the core ended"
	}
	s.reset()
}

// lastWords is why a core ended unasked, as it said: the first line, the
// panic, for the overview, and the rest, the stack, for the logs.
func (s *session) lastWords() string {
	said := s.la.LastWords()
	if said == "" {
		return ""
	}
	lines := strings.Split(said, "\n")
	why := ""
	now := time.Now()
	for _, l := range lines[:min(len(lines), 64)] {
		if l = strings.TrimRight(l, "\r"); l == "" {
			continue
		}
		s.logs.push(ctl.Log{Time: now, Level: "error", Message: l})
		if why == "" && !logged(l) {
			why = l // a panic's, a signal's, or the error the core ended with
		}
	}
	if why == "" {
		why = strings.TrimSpace(lines[len(lines)-1])
	}
	return why
}

// logged reports whether l is a line of tsudoku's log, which begins with
// the date: an error before the core's end, but not why it ended.
func logged(l string) bool {
	_, err := time.Parse(time.DateTime, l[:min(len(l), len(time.DateTime))])
	return err == nil
}

// succeeded is the successor of c, or why it did not come.
func (s *session) succeeded(c *core, st *ctl.Start, conn *ctl.Conn, err error) {
	if s.cur != c {
		if conn != nil {
			conn.Close()
		}
		return
	}
	if err != nil {
		s.ended(c, err.Error())
		return
	}
	n := &core{conn: conn, root: c.root, tun: st.TUN, next: make(chan respawn, 1)}
	s.cur, s.phase = n, starting
	go s.read(n)
}

// respawn has the core start its successor with st, passing on root and
// the fake addresses. It reports false if the core can't: it is not
// running, or st needs root it lacks.
func (s *session) respawn(st *ctl.Start) bool {
	c := s.cur
	if c == nil || c.conn == nil || st.TUN && !c.root {
		return false
	}
	token := ctl.Token()
	c.next <- respawn{token: token, st: st}
	s.phase = starting
	s.a.untested("the core restarted") // its tests' results won't come
	go c.conn.Send(ctl.Command{Respawn: token})
	return true
}

// spareCame is the spare n come, with its predecessor's handover, or why
// it did not; it may have been given its Start already.
func (s *session) spareCame(n *core, h *ctl.Handover, conn *ctl.Conn, err error) {
	switch {
	case err != nil:
		s.ended(n, err.Error())
	case s.closed.Load():
		conn.Close()
	default:
		n.conn, n.hand = conn, h
		go s.read(n)
		if st := n.start; st != nil {
			st.Handover = h
			go conn.Send(st)
		}
	}
}

// useSpare runs st on the spare, if there is one, as root.
func (s *session) useSpare(st *ctl.Start) bool {
	c := s.spare
	if c == nil {
		return false
	}
	s.stop()
	s.spare, s.cur, s.phase, s.err, c.tun = nil, c, starting, "", st.TUN
	if c.conn != nil {
		st.Handover = c.hand
		go c.conn.Send(st)
	} else {
		c.start = st
	}
	return true
}

// stop ends the core, and puts the system's settings back. A root core
// running hands over to a spare, which waits for the next Start, so the
// password is asked once a launch.
func (s *session) stop() {
	c := s.cur
	if c == nil {
		return
	}
	if c.root && !launch.Elevated() && s.phase == running && s.spare == nil {
		token := ctl.Token()
		s.spare = &core{root: true, next: make(chan respawn, 1)}
		c.next <- respawn{token: token, spare: s.spare}
		go c.conn.Send(ctl.Command{Respawn: token})
		s.cur = nil // its connection closes as it hands over
	}
	s.err = ""
	s.reset()
}

// reset forgets the core, which goes once the system's settings are put
// back: gone first, its TUN would take the DNS they point at with it.
func (s *session) reset() {
	var conn *ctl.Conn
	if c := s.cur; c != nil {
		conn = c.conn
	}
	s.system(func() error {
		err := s.sys.Restore()
		if conn != nil {
			conn.Close()
		}
		return err
	})
	s.cur, s.phase, s.ready = nil, idle, ctl.Ready{}
	s.since, s.up, s.down, s.conns, s.delay, s.delaying = time.Time{}, 0, 0, nil, nil, false
	s.rate = ring{}
	s.a.untested("the core ended")
	s.a.stopped()
}

// send sends a command to the running core.
func (s *session) send(cmd ctl.Command) {
	if c := s.cur; c != nil && c.conn != nil {
		go c.conn.Send(cmd)
	}
}

func (s *session) setQuiet(q bool) {
	c := s.cur
	if c == nil || c.conn == nil || s.phase != running || c.quiet == q {
		return
	}
	c.quiet = q
	go c.conn.Send(ctl.Command{Quiet: &q})
}

// root reports whether the core runs as root.
func (s *session) root() bool { return s.cur != nil && s.cur.root }

// tun reports whether the core runs a TUN.
func (s *session) tun() bool { return s.ready.TUN != "" }

// applySystem points the system's proxy, and its DNS on macOS with a
// TUN, at the core, as the settings say.
func (s *session) applySystem() {
	proxy, listen := s.a.st.Settings.Proxy, s.a.st.Settings.Listen()
	dns := ""
	if runtime.GOOS == "darwin" {
		dns = s.ready.DNS
	}
	s.system(func() error {
		var err error
		if proxy {
			err = s.sys.SetProxy(listen)
		} else {
			err = s.sys.ClearProxy()
		}
		if dns != "" {
			err = errors.Join(err, s.sys.SetDNS(dns))
		} else {
			err = errors.Join(err, s.sys.ClearDNS())
		}
		return err
	})
}

// system changes the system's settings with f, in order, off the main
// thread, telling of what fails.
func (s *session) system(f func() error) {
	s.sysq <- func() {
		if err := f(); err != nil {
			s.a.post(func() { s.a.toast(err.Error()) })
		}
	}
}

// close ends the session as we quit: the system's settings put back,
// then the cores, before we return.
func (s *session) close() {
	s.closed.Store(true)
	s.sysmu.Lock()
	s.sys.Restore()
	s.sysmu.Unlock()
	for _, c := range []*core{s.cur, s.spare} {
		if c != nil && c.conn != nil {
			c.conn.Close()
		}
	}
}

// sample is bytes a second, up and down.
type sample struct{ up, down float32 }

// ring keeps the last samples, one a second.
type ring struct {
	s     [300]sample
	head  int // the next to write
	n     int
	total uint64 // samples pushed, ever
}

func (r *ring) push(v sample) {
	r.s[r.head] = v
	r.head = (r.head + 1) % len(r.s)
	r.n = min(r.n+1, len(r.s))
	r.total++
}

// last returns the ith sample from the newest, 0 being it, or zero.
func (r *ring) last(i int) sample {
	if i >= r.n {
		return sample{}
	}
	return r.s[(r.head-1-i+2*len(r.s))%len(r.s)]
}

// logRing keeps the last logs.
type logRing struct {
	l    [2000]ctl.Log
	head int
	n    int
	seq  uint64 // logs pushed, ever
}

func (r *logRing) push(v ctl.Log) {
	r.l[r.head] = v
	r.head = (r.head + 1) % len(r.l)
	r.n = min(r.n+1, len(r.l))
	r.seq++
}

// at returns the ith log from the oldest kept.
func (r *logRing) at(i int) *ctl.Log {
	return &r.l[(r.head-r.n+i+len(r.l))%len(r.l)]
}

func (r *logRing) clear() { r.head, r.n = 0, 0 }
