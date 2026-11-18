package gui

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo/ui"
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
		w *= 0.55 + 0.45*math.Sin(float64(h/24)*0.9) // a rhythm of the days
		if t.Weekday() == time.Sunday {
			w *= 1.6
		}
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
	for range 26 {
		a.v.puzzle.step()
	}
	hosts := []string{"www.google.com", "api.github.com", "i.ytimg.com", "", "baidu.com", "update.googleapis.com", "cdn.discordapp.com", "", "registry.npmjs.org", "time.apple.com"}
	for i, h := range hosts {
		cn := ctl.Connection{ID: string(rune('a' + i)), Network: "tcp", Inbound: "TUN", Host: h, Port: 443, Route: "proxy",
			Start: now.Add(-time.Duration(i*i*7+3) * time.Second), Up: uint64(i*i) * 3100, Down: uint64(i*i*i+1) * 41000}
		switch h {
		case "":
			cn.IP, cn.Network, cn.Port, cn.Rule = "142.250.72.14", "udp", 443, ""
		case "baidu.com":
			cn.Route, cn.Rule = "direct", "direct.txt"
		case "time.apple.com":
			cn.Inbound, cn.Port = "Socks5", 123
		}
		s.conns = append(s.conns, cn)
	}
	s.lists = []ctl.List{
		{Name: "AWAvenue-Ads-Rule-Clash.yaml", URL: "x", Route: "reject", Size: 812, Updated: now.Add(-3 * time.Hour), Heeded: true},
		{Name: "_DOMAIN-SUFFIX,github.com", Route: "proxy", Heeded: true},
		{Name: "direct.txt", URL: "x", Route: "direct", Size: 116254, Updated: now.Add(-3 * time.Hour), Heeded: true},
		{Name: "cncidr.txt", URL: "x", Route: "direct", Size: 8921, Updated: now.Add(-50 * time.Hour), Heeded: true},
	}
	msgs := []struct{ l, m string }{
		{"info", "tsudoku 0.9.2 starting, tun utun7 (gvisor)"},
		{"info", "dns: fake-ip 198.18.0.0/15, answering on 198.18.0.2:53"},
		{"debug", "pool: session 1 open to 103.21.44.8:443 in 84ms"},
		{"debug", "pool: session 2 open to 103.21.44.8:443 in 91ms"},
		{"info", "rules: direct.txt 116254 rules, cncidr.txt 8921 rules"},
		{"warning", "rules: AWAvenue-Ads-Rule-Clash.yaml: download failed directly, trying through the server"},
		{"info", "rules: AWAvenue-Ads-Rule-Clash.yaml 812 rules"},
		{"debug", "tcp www.google.com:443 → proxy"},
		{"debug", "udp 142.250.72.14:443 → proxy"},
		{"error", "dial api.example.invalid:443: server: no such host"},
		{"info", "api: serving on 127.0.0.1:9090"},
	}
	for i, m := range msgs {
		s.logs.push(ctl.Log{Time: now.Add(time.Duration(i-len(msgs)) * 13 * time.Second), Level: m.l, Message: m.m})
	}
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

func TestNodes(t *testing.T) {
	a := fakeApp(running)
	a.v.page = pageNodes
	a.st.Nodes[1].Config.HTTPHT.Enable = true
	a.st.Nodes[2].Config.UDP = "off"
	a.v.tests = map[string]*ctl.Delay{a.st.Nodes[0].ID: {MS: 48}, a.st.Nodes[1].ID: {MS: 412},
		a.st.Nodes[2].ID: {Error: "timeout"}}
	snap(t, "nodes", a.view, 1040, 680, false)
	a.st.Nodes[0].Config.ServerKey = "Xk87sqxvH-zGhQ2mV0bW4n9sJcT1yLpR6eFuA3dK5oI"
	a.st.Nodes[0].Config.PrivateKey = "5sGfww_peZlbRXrdQEgz4fOdA1yM6aS65Jcm9mGjA0o"
	a.v.edit = newEditor(&a.st.Nodes[0])
	snap(t, "nodes-edit", a.view, 1040, 680, false)
	snap(t, "nodes-edit-dark", a.view, 1040, 680, true)
	a.v.edit, a.v.qr = nil, a.st.Nodes[0].ID
	snap(t, "nodes-share", a.view, 1040, 680, false)
	b := fakeApp(idle)
	b.v.page, b.st.Nodes = pageNodes, nil
	snap(t, "nodes-empty", b.view, 1040, 680, false)
}

func TestPages(t *testing.T) {
	for _, pg := range []page{pageConns, pageRules, pageLogs} {
		a := fakeApp(running)
		a.v.page = pg
		snap(t, pages[pg].name, a.view, 1040, 680, false)
		snap(t, pages[pg].name+"-dark", a.view, 1040, 680, true)
		b := fakeApp(idle)
		b.v.page = pg
		snap(t, pages[pg].name+"-idle", b.view, 1040, 680, false)
	}
}

func TestUsage(t *testing.T) {
	a := fakeApp(running)
	a.v.page = pageUsage
	snapAfter(t, "usage", a.view, 1040, 680, false, time.Second)
	a.v.usage = 1
	snapAfter(t, "usage-month-dark", a.view, 1040, 680, true, time.Second)
	tt := snapAfter(t, "", a.view, 1040, 680, false, time.Second)
	tt.Move(700, 500)
	tt.Frame()
	if dir := os.Getenv("SNAP"); dir != "" {
		f, _ := os.Create(dir + "/usage-hover.png")
		png.Encode(f, tt.Image())
		f.Close()
	}
}

func TestSettings(t *testing.T) {
	a := fakeApp(running)
	a.path = "/Users/ada/Library/Application Support/tsudoku/tsudoku.json"
	a.v.page, a.v.lanIP = pageSettings, "192.168.1.24"
	a.st.Settings.LAN, a.st.Settings.TUN = true, true
	a.st.Settings.API = profile.API{Listen: "127.0.0.1:9090", Secret: "s3cret", UI: "/Users/ada/zashboard"}
	a.ses.ready.API = "127.0.0.1:9090"
	snap(t, "settings-full", a.view, 1040, 1900, false)
	snap(t, "settings-full-dark", a.view, 1040, 1900, true)
	a.v.prefs.port = "7890"
	snapAfter(t, "settings-dirty", a.view, 1040, 680, false, time.Second)
}

func TestPanel(t *testing.T) {
	a := fakeApp(running)
	snap(t, "panel", a.panelView, panelWidth, 470, false)
	snap(t, "panel-dark", a.panelView, panelWidth, 470, true)
	snap(t, "panel-idle", fakeApp(idle).panelView, panelWidth, 470, false)
}

func TestChinese(t *testing.T) {
	zh = true
	defer func() { zh = false }()
	a := fakeApp(running)
	snap(t, "zh-overview", a.view, 1040, 680, false)
	a.v.page = pageNodes
	a.v.edit = newEditor(&a.st.Nodes[0])
	snap(t, "zh-nodes-edit", a.view, 1040, 680, false)
	a.v.edit = nil
	for _, pg := range []page{pageConns, pageRules, pageLogs, pageUsage} {
		a.v.page = pg
		snap(t, "zh-"+pages[pg].name, a.view, 1040, 680, false)
	}
	a.v.page, a.v.lanIP = pageSettings, "192.168.1.24"
	a.st.Settings.API = profile.API{Listen: "127.0.0.1:9090", Secret: "s3cret"}
	a.ses.ready.API = "127.0.0.1:9090"
	snap(t, "zh-settings", a.view, 1040, 1900, false)
	snap(t, "zh-panel", a.panelView, panelWidth, 470, false)
}

// TestReduceMotion: asked for less motion, every page is at rest on its
// first frame, and asks for no more.
func TestReduceMotion(t *testing.T) {
	views := map[string]func(*App){
		"overview": func(a *App) {},
		"usage":    func(a *App) { a.v.page = pageUsage },
		"settings": func(a *App) { a.v.page = pageSettings },
		"nodes":    func(a *App) { a.v.page = pageNodes },
		"conns":    func(a *App) { a.v.page = pageConns },
	}
	for name, set := range views {
		a := fakeApp(running)
		set(a)
		tt := ui.NewTesterWith(a.view, 1040, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		first := tt.Image()
		first = &image.RGBA{Pix: append([]byte(nil), first.Pix...), Stride: first.Stride, Rect: first.Rect}
		if tt.FramePending() {
			t.Errorf("%s: asks for frames", name)
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if !bytes.Equal(first.Pix, tt.Image().Pix) {
			t.Errorf("%s: moved", name)
		}
	}
}

func TestPhone(t *testing.T) {
	render := func(name string, view func(*ui.Context), dark bool, bottom float32) {
		tt := ui.NewTesterWith(view, 390, 844, ui.TesterOptions{Dark: dark})
		tt.SetScale(2)
		tt.SetInsets(44, 0, bottom, 0)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if dir := os.Getenv("SNAP"); dir != "" && name != "" {
			f, err := os.Create(dir + "/" + name + ".png")
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
	for _, pg := range []page{pageOverview, pageNodes, pageConns, pageRules, pageLogs, pageUsage, pageSettings} {
		a := fakeApp(running)
		a.path = "/data/user/0/io.github.sudoku-ascii.tsudoku/files/tsudoku/desktop.json"
		a.v.page, a.v.lanIP = pg, "192.168.1.24"
		a.st.Settings.LAN, a.st.Settings.TUN = true, true
		render("phone-"+pages[pg].name, a.view, false, 24)
	}
	a := fakeApp(running)
	render("phone-overview-dark", a.view, true, 24)
	a.v.page = pageNodes
	a.v.edit = newEditor(&a.st.Nodes[0])
	render("phone-nodes-edit", a.view, false, 24)
	render("phone-nodes-keyboard", a.view, false, 300)
	a.v.edit, a.v.qr = nil, a.st.Nodes[0].ID
	render("phone-nodes-share", a.view, false, 24)
}
