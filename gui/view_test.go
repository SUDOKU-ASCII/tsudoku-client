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
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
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
	snap(t, "overview-min", fakeApp(running).view, 880, 580, false)
	zh = true
	az := fakeApp(running)
	az.st.Settings.TUN = true
	snap(t, "overview-min-zh", az.view, 880, 580, false)
	az.v.page = pageRules
	snap(t, "rules-min-zh", az.view, 880, 580, false)
	az.v.page, az.v.lanIP = pageSettings, "192.168.1.24"
	az.st.Settings.API = profile.API{Listen: "127.0.0.1:9090", Secret: "s3cret"}
	snap(t, "settings-min-zh", az.view, 880, 580, false)
	zh = false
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
	oldMobile := mobile
	mobile = true
	defer func() { mobile = oldMobile }()

	render := func(name string, view func(*ui.Context), w, h int, dark bool, top, right, bottom, left float32) *ui.Tester {
		tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: dark})
		tt.SetScale(2)
		tt.SetInsets(top, right, bottom, left)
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
		return tt
	}
	for _, pg := range []page{pageOverview, pageNodes, pageConns, pageRules, pageLogs, pageUsage, pageSettings} {
		a := fakeApp(running)
		a.path = "/data/user/0/io.github.sudokuascii.tsudoku/files/tsudoku/desktop.json"
		a.v.page, a.v.lanIP = pg, "192.168.1.24"
		a.st.Settings.LAN, a.st.Settings.TUN = true, true
		a.st.Nodes[1].Config.HTTPHT.Enable = true
		a.v.tests = map[string]*ctl.Delay{a.st.Nodes[0].ID: {MS: 48}, a.st.Nodes[1].ID: {MS: 412}, a.st.Nodes[2].ID: {Error: "timeout"}}
		render("phone-"+pages[pg].name, a.view, 390, 844, false, 44, 0, 24, 0)
	}
	a := fakeApp(running)
	a.st.Settings.TUN = true
	render("phone-overview-dark", a.view, 390, 844, true, 44, 0, 24, 0)
	render("phone-overview-idle", fakeApp(idle).view, 390, 844, false, 44, 0, 24, 0)

	// Narrow 360dp phone & Chinese typography.
	render("phone360-Overview", a.view, 360, 780, false, 36, 0, 20, 0)
	aLogs := fakeApp(running)
	aLogs.v.page = pageLogs
	render("phone360-Logs", aLogs.view, 360, 780, false, 36, 0, 20, 0)
	zh = true
	for _, pg := range []page{pageOverview, pageNodes, pageConns, pageRules, pageLogs, pageUsage, pageSettings} {
		azh := fakeApp(running)
		azh.path = "/data/user/0/io.github.sudokuascii.tsudoku/files/tsudoku/desktop.json"
		azh.v.page, azh.v.lanIP = pg, "192.168.1.24"
		azh.st.Settings.LAN, azh.st.Settings.TUN = true, true
		azh.st.Settings.API = profile.API{Listen: "127.0.0.1:9090", Secret: "s3cret"}
		azh.st.Nodes[1].Config.HTTPHT.Enable = true
		azh.v.tests = map[string]*ctl.Delay{azh.st.Nodes[0].ID: {MS: 48}, azh.st.Nodes[1].ID: {MS: 412}, azh.st.Nodes[2].ID: {Error: "timeout"}}
		h := 844
		if pg == pageSettings {
			h = 1320
		}
		render("phone-zh-"+pages[pg].name, azh.view, 390, h, false, 44, 0, 24, 0)
	}
	azhDirty := fakeApp(running)
	azhDirty.v.page = pageSettings
	render("", azhDirty.view, 390, 844, false, 44, 0, 24, 0)
	azhDirty.v.prefs.port = "7890"
	render("phone-zh-Settings-dirty", azhDirty.view, 390, 844, false, 44, 0, 24, 0)

	// Per-app proxy sheet and Android Back gesture navigation.
	aApps := fakeApp(running)
	aApps.v.page = pageSettings
	aApps.st.Settings.AppMode = "bypass"
	aApps.st.Settings.Apps = []string{"com.tencent.mm", "com.eg.android.AlipayGphone"}
	aApps.v.cachedApps = []vpn.AppInfo{
		{Package: "com.eg.android.AlipayGphone", Name: "支付宝"},
		{Package: "com.android.chrome", Name: "Chrome"},
		{Package: "org.telegram.messenger", Name: "Telegram"},
		{Package: "com.tencent.mm", Name: "微信"},
		{Package: "com.android.providers.downloads", Name: "下载管理", System: true},
	}
	aApps.v.apps = &appPicker{
		mode:   1,
		picked: map[string]bool{"com.tencent.mm": true, "com.eg.android.AlipayGphone": true},
		pinned: map[string]bool{"com.tencent.mm": true, "com.eg.android.AlipayGphone": true},
		all:    aApps.v.cachedApps,
	}
	ttApps := render("phone-zh-Apps", aApps.view, 390, 844, false, 44, 0, 24, 0)
	aApps.v.apps = nil
	ttApps.Frame()
	ttApps.Key(0, ui.KeyBack)
	ttApps.Frame()
	if aApps.v.page != pageOverview {
		t.Fatalf("Android Back on Settings landed on page %v, want pageOverview", aApps.v.page)
	}
	zh = false

	// Landscape phone.
	render("phone-landscape-Overview", a.view, 844, 390, false, 0, 32, 16, 32)

	// Sheets, keyboard and QR share.
	a.v.page = pageNodes
	a.v.edit = newEditor(&a.st.Nodes[0])
	render("phone-nodes-edit", a.view, 390, 844, false, 44, 0, 24, 0)
	render("phone-nodes-keyboard", a.view, 390, 844, false, 44, 0, 300, 0)
	a.v.edit, a.v.qr = nil, a.st.Nodes[0].ID
	render("phone-nodes-share", a.view, 390, 844, false, 44, 0, 24, 0)

	// The tabs, the pages that push over the settings, and Back.
	at := fakeApp(running)
	tp := render("", at.view, 390, 844, false, 44, 0, 24, 0)
	for i, want := range []page{pageOverview, pageNodes, pageLogs, pageSettings} {
		tp.ClickAt(390*(float32(i)+0.5)/4, 790)
		tp.Frame()
		if at.v.page != want {
			t.Fatalf("tab %d shows page %v, want %v", i, at.v.page, want)
		}
	}
	at.v.page, at.v.actConns = pageRules, true
	tp.Frame()
	tp.Key(0, ui.KeyBack)
	tp.Frame()
	if at.v.page != pageSettings {
		t.Fatalf("Back on Rules landed on page %v, want pageSettings", at.v.page)
	}
	tp.ClickAt(390*2.5/4, 790)
	tp.Frame()
	if at.v.page != pageConns {
		t.Fatalf("the activity tab shows page %v, want pageConns, which it showed last", at.v.page)
	}
	at.v.page, at.v.menuID, at.v.menuOpen = pageNodes, at.st.Nodes[1].ID, true
	render("phone-nodes-menu", at.view, 390, 844, false, 44, 0, 24, 0)
	at.v.menuOpen = false

	// Tap-to-pin on Usage chart.
	au := fakeApp(running)
	au.v.page = pageUsage
	tt := render("", au.view, 390, 844, false, 44, 0, 24, 0)
	tt.ClickAt(200, 560)
	tt.Frame()
	if !au.v.usagePinned {
		t.Fatal("tapping usage chart on phone did not pin a bar")
	}
	if dir := os.Getenv("SNAP"); dir != "" {
		f, _ := os.Create(dir + "/phone-usage-pinned.png")
		png.Encode(f, tt.Image())
		f.Close()
	}
}

func TestTablet(t *testing.T) {
	oldMobile := mobile
	mobile = true
	defer func() { mobile = oldMobile }()

	render := func(name string, view func(*ui.Context), w, h int, dark bool) {
		tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: dark})
		tt.SetScale(2)
		tt.SetInsets(28, 0, 20, 0)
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

	// Portrait tablet (768×1024).
	for _, pg := range []page{pageOverview, pageNodes, pageConns, pageRules, pageLogs, pageUsage, pageSettings} {
		a := fakeApp(running)
		a.path = "/data/user/0/io.github.sudokuascii.tsudoku/files/tsudoku/desktop.json"
		a.v.page, a.v.lanIP = pg, "192.168.1.24"
		a.st.Settings.LAN, a.st.Settings.TUN = true, true
		a.st.Nodes[1].Config.HTTPHT.Enable = true
		a.st.Nodes[2].Config.UDP = "off"
		a.v.tests = map[string]*ctl.Delay{a.st.Nodes[0].ID: {MS: 48}, a.st.Nodes[1].ID: {MS: 412}, a.st.Nodes[2].ID: {Error: "timeout"}}
		render("tablet-portrait-"+pages[pg].name, a.view, 768, 1024, false)
	}
	a := fakeApp(running)
	a.st.Settings.TUN = true
	render("tablet-portrait-Overview-dark", a.view, 768, 1024, true)
	a.v.page = pageNodes
	a.v.edit = newEditor(&a.st.Nodes[0])
	render("tablet-portrait-nodes-edit", a.view, 768, 1024, false)

	// Landscape tablet (1180×820).
	for _, pg := range []page{pageOverview, pageNodes, pageRules, pageSettings} {
		al := fakeApp(running)
		al.path = "/data/user/0/io.github.sudokuascii.tsudoku/files/tsudoku/desktop.json"
		al.v.page, al.v.lanIP = pg, "192.168.1.24"
		al.st.Settings.LAN, al.st.Settings.TUN = true, true
		al.st.Nodes[1].Config.HTTPHT.Enable = true
		al.v.tests = map[string]*ctl.Delay{al.st.Nodes[0].ID: {MS: 48}, al.st.Nodes[1].ID: {MS: 412}}
		render("tablet-landscape-"+pages[pg].name, al.view, 1180, 820, false)
	}
	alDark := fakeApp(running)
	alDark.st.Settings.TUN = true
	render("tablet-landscape-Overview-dark", alDark.view, 1180, 820, true)

	// ReduceMotion check on phone and tablet: zero idle frame requests!
	for _, sz := range [][2]int{{390, 844}, {768, 1024}} {
		ar := fakeApp(running)
		ar.st.Settings.TUN = true
		tt := ui.NewTesterWith(ar.view, sz[0], sz[1], ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetInsets(28, 0, 20, 0)
		tt.Frame()
		if tt.FramePending() {
			t.Errorf("%dx%d: asks for idle frames under ReduceMotion", sz[0], sz[1])
		}
	}
}

// With the keyboard up, the phone's editor keeps its fields in sight
// between its head and its foot, the foot above the keyboard.
func TestPhoneEditKeyboard(t *testing.T) {
	oldMobile := mobile
	mobile = true
	defer func() { mobile = oldMobile }()

	const w, h, kb = 390, 844, 330
	a := fakeApp(running)
	a.v.page = pageNodes
	a.v.edit = newEditor(&a.st.Nodes[0])
	tt := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{})
	tt.SetInsets(44, 0, kb, 0)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if dir := os.Getenv("SNAP"); dir != "" {
		f, _ := os.Create(dir + "/phone-edit-keyboard.png")
		png.Encode(f, tt.Image())
		f.Close()
	}
	name, ok := tt.Access(tr("Name"))
	if !ok || name.Bounds.H <= 0 {
		t.Fatalf("the Name field's label is out of sight: %+v", name.Bounds)
	}
	save, ok := tt.Access(tr("Save"))
	if !ok || save.Bounds.H <= 0 || save.Bounds.Y+save.Bounds.H > h-kb {
		t.Fatalf("Save is not above the keyboard: %+v", save.Bounds)
	}
	if save.Bounds.Y-(name.Bounds.Y+name.Bounds.H) < 120 {
		t.Fatalf("no room for the fields: Name at %+v, Save at %+v", name.Bounds, save.Bounds)
	}
}

// The phone's interface is built where a phone is held upright; the
// desktop's, which the traffic redraws, on a tablet.
func TestPhoneOrTablet(t *testing.T) {
	oldMobile := mobile
	mobile = true
	defer func() { mobile = oldMobile }()
	for _, sz := range []struct {
		w, h  int
		phone bool
	}{{390, 844, true}, {768, 1024, false}, {1180, 820, false}, {844, 390, false}} {
		a := fakeApp(running)
		tt := ui.NewTesterWith(a.view, sz.w, sz.h, ui.TesterOptions{})
		tt.Frame()
		if a.v.phone != sz.phone {
			t.Errorf("%dx%d: phone %v, want %v", sz.w, sz.h, a.v.phone, sz.phone)
		}
	}
}
