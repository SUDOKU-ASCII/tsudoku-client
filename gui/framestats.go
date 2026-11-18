package gui

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/egoist/mygo"
)

// frameStats has mygo tell, in the log, of each frame on a phone slower
// than a 120 Hz screen allows, with what took the time, while the log
// keeps debug lines: an APK of the releases reads no environment of adb.
func (a *App) frameStats() {
	if !mobile || a.st.Settings.Log != "debug" {
		return
	}
	os.Setenv("MYGO_FRAME_STATS", "9")
	log.SetFlags(0)
	log.SetOutput(logWriter{a})
}

type logWriter struct{ a *App }

func (w logWriter) Write(b []byte) (int, error) {
	l := ctl.Log{Time: time.Now(), Level: "debug", Message: strings.TrimSpace(string(b))}
	mygo.RunOnMain(func() {
		w.a.ses.logs.push(l)
		w.a.ses.logsLater(!w.a.suspended && w.a.win != nil && w.a.win.IsVisible())
	})
	return len(b), nil
}
