package core

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
)

// The core's own lines join tsudoku's on their way to the client, or
// before it is connected, standard error. While quiet, lines are held in
// memory so background traffic wakes neither the control socket nor the
// client's UI thread.
var (
	logTo    atomic.Pointer[ctl.Conn]
	logWant  atomic.Int32 // the level sent, as tsudoku's: 0 error … 3 debug
	logQuiet atomic.Bool

	heldMu   sync.Mutex
	heldBuf  [2000]ctl.Log
	heldHead int
	heldN    int
)

var levelNames = [...]string{"error", "warning", "info", "debug"}

// levelName is a level's name, as ours or mihomo's, as levelNames has
// it; "" if none.
func levelName(l string) string {
	switch l {
	case "error", "info", "debug", "warning":
		return l
	case "warn":
		return "warning"
	}
	return ""
}

func resetLogState(c *ctl.Conn) {
	heldMu.Lock()
	logQuiet.Store(false)
	heldHead, heldN = 0, 0
	heldMu.Unlock()
	logWant.Store(lInfo)
	logTo.Store(c)
}

func setLogQuiet(q bool, c *ctl.Conn) {
	var batch []ctl.Log
	heldMu.Lock()
	logQuiet.Store(q)
	if !q && heldN > 0 {
		batch = make([]ctl.Log, heldN)
		start := (heldHead - heldN + len(heldBuf)) % len(heldBuf)
		for i := range heldN {
			batch[i] = heldBuf[(start+i)%len(heldBuf)]
		}
		heldHead, heldN = 0, 0
	}
	heldMu.Unlock()
	if len(batch) > 0 && c != nil {
		c.Send(ctl.Event{Logs: batch})
	}
}

// tell sends ev to the client, if connected.
func tell(ev ctl.Event) {
	if c := logTo.Load(); c != nil {
		c.Send(ev)
	}
}

func logf(level int32, format string, a ...any) {
	if level > logWant.Load() {
		return
	}
	l := ctl.Log{Time: time.Now(), Level: levelNames[level], Message: fmt.Sprintf(format, a...)}
	if c := logTo.Load(); c != nil {
		if logQuiet.Load() {
			heldMu.Lock()
			if logQuiet.Load() {
				heldBuf[heldHead] = l
				heldHead = (heldHead + 1) % len(heldBuf)
				heldN = min(heldN+1, len(heldBuf))
				heldMu.Unlock()
				return
			}
			heldMu.Unlock()
		}
		c.Send(ctl.Event{Log: &l})
		return
	}
	fmt.Fprintf(os.Stderr, "%s  %-7s  %s\n", l.Time.Format(time.DateTime), l.Level, l.Message)
}

const (
	lError int32 = iota
	lWarn
	lInfo
	lDebug
)

// singLog takes sing-tun's log.
type singLog struct{}

func (singLog) Trace(...any)   {}
func (singLog) Debug(a ...any) { logf(lDebug, "tun › %s", fmt.Sprint(a...)) }
func (singLog) Info(a ...any)  { logf(lDebug, "tun › %s", fmt.Sprint(a...)) }
func (singLog) Warn(a ...any)  { logf(lWarn, "tun › %s", fmt.Sprint(a...)) }
func (singLog) Error(a ...any) { logf(lError, "tun › %s", fmt.Sprint(a...)) }
func (singLog) Fatal(a ...any) { logf(lError, "tun › %s", fmt.Sprint(a...)) }
func (singLog) Panic(a ...any) { logf(lError, "tun › %s", fmt.Sprint(a...)) }
