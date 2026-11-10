package gui

import (
	"math"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-desktop/profile"
)

// fakeApp is an app with a session that has run for a while, without a
// window or a core.
func fakeApp(ph phase) *App {
	st := &profile.Store{}
	cfg := profile.Defaults()
	cfg.Server = "103.21.44.8:443"
	st.Add("Tokyo — Shibuya", cfg)
	cfg.Server = "sg.example.net:8443"
	st.Add("Singapore", cfg)
	cfg.Server = "fra.example.net:443"
	st.Add("Frankfurt", cfg)
	a := &App{st: st, usage: &usage{hours: map[int64][2]uint64{}}}
	a.ses = &session{a: a, phase: ph}
	now := time.Now()
	for h := range 24 * 30 {
		t := now.Add(-time.Duration(h) * time.Hour)
		w := 0.5 + 0.5*math.Sin(float64(t.Hour())/24*2*math.Pi-1.6)
		a.usage.add(t, uint64(w*40e6), uint64(w*900e6*(1+0.3*math.Sin(float64(h)))))
	}
	if ph == idle {
		return a
	}
	s := a.ses
	s.since = now.Add(-(1*time.Hour + 12*time.Minute + 9*time.Second))
	s.up, s.down = 48_300_000, 1_270_000_000
	s.delay = &ctl.Delay{MS: 42}
	for i := range 200 {
		x := float64(i)
		down := 400e3 + 300e3*math.Sin(x/9) + 250e3*math.Sin(x/3.1)
		if i > 150 && i < 170 {
			down += 3.2e6 * math.Sin((x-150)/20*math.Pi)
		}
		up := 40e3 + 30e3*math.Sin(x/5+1) + 20e3*math.Sin(x/2.3)
		if i%37 == 0 {
			down = 0
		}
		s.rate.push(sample{float32(max(up, 0)), float32(max(down, 0))})
	}
	s.at = now.Add(-2 * time.Second)
	return a
}

func TestOverview(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "overview"
		if dark {
			name += "-dark"
		}
		snap(t, name, fakeApp(running).view, 1040, 680, dark)
	}
	snap(t, "overview-idle", fakeApp(idle).view, 1040, 680, false)
}
