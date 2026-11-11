package core

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// The core's own lines join tsudoku's on their way to the client, or
// before it is connected, standard error.
var (
	logTo   atomic.Pointer[ctl.Conn]
	logWant atomic.Int32 // the level sent, as tsudoku's: 0 error … 3 debug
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
	l := &ctl.Log{Time: time.Now(), Level: levelNames[level], Message: fmt.Sprintf(format, a...)}
	if c := logTo.Load(); c != nil {
		c.Send(ctl.Event{Log: l})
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
