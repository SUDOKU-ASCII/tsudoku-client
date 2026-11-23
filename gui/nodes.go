package gui

import (
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
)

// The nodes are a list set as a table of contents: the one in use marked
// with the accent, its actions showing as the pointer passes. A node opens
// in a sheet from the right; a link pasted adds nodes at once.

func pagePad(c *ui.Context) (top, x, bottom float32) {
	w, _ := c.Size()
	if compact(c) { // a page under a bar of its own
		if w > 0 && w < 375 {
			return 12, 16, 14
		}
		return 12, 24, 16
	}
	if short(c) {
		return 18, 28, 14
	}
	if medium(c) {
		if mobile {
			return 36, 36, 20
		}
		return 48, 36, 20
	}
	if mobile {
		return 36, 48, 24
	}
	return 56, 48, 24
}

func (a *App) nodes(c *ui.Context, p *palette) {
	pt, px, pb := pagePad(c)
	ui.Column(c).Fill().Padding(pt, px, pb).Children(func() {
		if a.v.edit == nil && a.v.qr == "" {
			c.OnWindowShortcut(ui.Cmd, ui.KeyV, func() { a.paste(mygo.Clipboard.ReadText()) })
		}
		pageHead(c, p, pageNodes, func() {
			if len(a.st.Nodes) > 0 && ui.Button(c, tr("Test all")).Clicked() {
				a.testAll()
			}
			if ui.Button(c, tr("Paste link")).Clicked() {
				a.paste(mygo.Clipboard.ReadText())
			}
			if primaryButton(c, tr("Add node")).Clicked() {
				a.v.edit = newEditor(nil)
			}
		})
		if len(a.st.Nodes) == 0 {
			ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
				slant(display(c, tr("No nodes yet."), 44)).TextColor(p.muted)
				ui.Text(c, tr("Paste a tsudoku:// link, or add one by hand.")).FontSize(13).TextColor(p.muted)
			})
			return
		}
		nodes := a.st.Nodes
		a.v.nodeList.Key = func(i int) any { return nodes[i].ID }
		ui.List(c, &a.v.nodeList, len(nodes), func(i int) { a.nodeRow(c, p, i) }).Grow(1)
	})
	a.sheet(c, p)
	a.share(c, p)
}

func (a *App) nodeRow(c *ui.Context, p *palette, i int) {
	n := &a.st.Nodes[i]
	c = c.Key(n.ID)
	on := n.ID == a.st.Current
	row := ui.Row(c).Height(68).Padding(0, 4).Gap(20).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).
		Cursor(ui.CursorPointer).Focusable().Label(n.Name).
		Transition(ui.ElementTransition{Animation: &ui.Smooth, Enter: &ui.Motion{Y: 8, Opacity: 0}, Exit: &ui.Motion{Collapse: true, Opacity: 0}})
	hot := row.Hovered() || row.FocusWithin()
	row.Background(row.AnimateColor("bg", p.ink.Alpha(0.035*b2f(hot)), ui.Snappy))
	row.Children(func() {
		ui.Box(c).Size(7, 7).Background(p.accent).Opacity(row.AnimateTo("on", b2f(on), ui.Snappy))
		ui.Text(c, strconv.Itoa(i+1)).Font(mono).FontSize(10).TextColor(p.muted).Width(18)
		ui.Column(c).Grow(1).Shrink(1).Gap(4).Children(func() {
			ui.Text(c, n.Name).FontSize(15).FontWeight(500).SingleLine()
			ui.Text(c, n.Config.Server).Font(mono).FontSize(11).TextColor(p.muted).SingleLine()
		})
		for _, t := range traits(&n.Config) {
			ui.Text(c, t).Font(mono).FontSize(10).LetterSpacing(0.4).TextColor(p.muted).
				Padding(3, 7).Border(1, p.rule).Radius(rad(3)).NoWrap()
		}
		a.latency(c, p, n.ID)
		toolsOp := b2f(hot)
		if mobile {
			toolsOp = max(0.68, toolsOp)
		}
		ui.Row(c).Gap(2).Opacity(row.AnimateTo("tools", toolsOp, ui.Snappy)).Children(func() {
			if iconButton(c, p, "qr-code", tr("Share")) {
				a.v.qr = n.ID
			}
			if iconButton(c, p, "pencil", tr("Edit")) {
				a.v.edit = newEditor(n)
			}
		})
		if !medium(c) {
			if on {
				label(c, tr("In use")).TextColor(p.hot).Width(52)
			} else {
				ui.Box(c).Width(52)
			}
		}
	})
	if row.Clicked() {
		if a.st.Current != n.ID {
			mygo.Haptics.Selection()
		}
		a.use(n.ID)
	}
}

// latency is a node's last test, which a click runs again.
func (a *App) latency(c *ui.Context, p *palette, id string) {
	d, tested := a.v.tests[id]
	b := ui.Box(c.Key("latency")).Width(64).Height(30).Center().Radius(rad(5)).Cursor(ui.CursorPointer).
		Focusable().Label(tr("Test the latency")).Tooltip(tr("Test the latency"))
	b.Background(b.AnimateColor("bg", p.ink.Alpha(0.07*b2f(b.Hovered() || b.Pressed())), ui.Snappy))
	s, col, op := "— ms", p.muted, float32(0.5)
	switch {
	case !tested:
	case d == nil:
		op = 0.3 + 0.7*pulse(b, "wait", time.Second)
	case d.Error == "timeout":
		s, col, op = tr("timed out"), p.danger, 1
	case d.Error != "":
		s, col, op = tr("failed"), p.danger, 1
		b.Tooltip(d.Error)
	default:
		s, col, op = strconv.Itoa(d.MS)+" ms", p.ink, 1
		if d.MS >= 800 {
			col = p.danger
		} else if d.MS >= 300 {
			col = p.hot
		}
	}
	b.Children(func() {
		ui.Text(c, s).Font(mono).FontSize(11).TextColor(col).Opacity(op).NoWrap().
			ContentTransition(ui.ContentTransition{Numeric: true})
	})
	if b.Clicked() {
		a.test(id)
	}
}

// testAll tests every node.
func (a *App) testAll() {
	ids := make([]string, len(a.st.Nodes))
	for i, n := range a.st.Nodes {
		ids[i] = n.ID
	}
	a.test(ids...)
}

// test tests the nodes of ids, each through a client of its own: by the
// core if one runs, which dials past its TUN, else by a core started for
// the tests alone.
func (a *App) test(ids ...string) {
	if a.v.tests == nil {
		a.v.tests = map[string]*ctl.Delay{}
	}
	var l []ctl.Test
	for _, id := range ids {
		n := a.st.Node(id)
		if d, ok := a.v.tests[id]; n == nil || ok && d == nil {
			continue // gone, or being tested
		}
		a.v.tests[id] = nil
		l = append(l, ctl.Test{ID: id, URL: probeURL, Config: a.st.Settings.Effective(n)})
	}
	if len(l) == 0 {
		return
	}
	if s := a.ses; s.phase == running {
		for i := range l {
			s.send(ctl.Command{Test: &l[i]})
		}
		return
	}
	go func() {
		conn, err := a.la.Start(&ctl.Start{Tests: l})
		for err == nil {
			var ev ctl.Event
			if err = conn.Recv(&ev); err == nil && ev.Delay != nil {
				a.post(func() { a.tested(ev.Delay) })
			}
		}
		why := "the core ended"
		if conn != nil {
			conn.Close()
		} else {
			why = err.Error()
		}
		a.post(func() { a.untested(why) })
	}()
}

// untested fails the tests that never came back, for why.
func (a *App) untested(why string) {
	for id, d := range a.v.tests {
		if d == nil {
			a.v.tests[id] = &ctl.Delay{ID: id, Error: why}
		}
	}
}

// tested keeps a test's result.
func (a *App) tested(d *ctl.Delay) {
	if _, ok := a.v.tests[d.ID]; ok {
		a.v.tests[d.ID] = d
	}
}

// traits are the few facts that tell nodes apart.
func traits(cfg *profile.Config) []string {
	var t []string
	if cfg.HTTPHT.Enable {
		t = append(t, "HTTPHT")
	}
	switch cfg.UDP {
	case "off":
		t = append(t, "NO UDP")
	case "force":
		t = append(t, "UDP FORCED")
	}
	if len(cfg.Expose) > 0 {
		t = append(t, "EXPOSE")
	}
	return t
}

// use makes the node of id the current one, starting it if one runs.
func (a *App) use(id string) {
	if a.st.Current == id {
		return
	}
	a.st.Current = id
	a.save()
	a.syncTray()
	a.restart()
}

// paste adds the nodes of the links, or the configuration, in s.
func (a *App) paste(s string) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") {
		cfg, err := profile.Decode([]byte(s))
		if err != nil {
			a.toast(tr("Not a client configuration: ") + err.Error())
			return
		}
		a.st.Add("", cfg)
		a.save()
		a.syncTray()
		mygo.Haptics.Light()
		a.toast(tr("Added a node."))
		return
	}
	added := 0
	for l := range strings.FieldsSeq(s) {
		cfg, name, err := profile.ParseLink(l)
		if err != nil {
			continue
		}
		a.st.Add(name, cfg)
		added++
	}
	switch added {
	case 0:
		a.toast(tr("The clipboard holds no tsudoku:// link."))
		return
	case 1:
		a.toast(tr("Added a node."))
	default:
		a.toast(strconv.Itoa(added) + tr(" nodes added."))
	}
	mygo.Haptics.Light()
	a.save()
	a.syncTray()
}

// editor is a node as its sheet edits it.
type editor struct {
	id                       string // "" for a new node
	base                     profile.Config
	name, server, key, priv  string
	show                     bool // the private key
	udp                      int
	conns, padding           float64
	httpht                   bool
	host, rules, dns, expose string
	err                      string
	deleting                 bool
}

var udpModes = []string{"off", "on", "force"}

func newEditor(n *profile.Node) *editor {
	if n == nil {
		return &editor{base: profile.Defaults(), udp: 1, conns: 2}
	}
	cfg := n.Config
	e := &editor{id: n.ID, base: cfg, name: n.Name, server: cfg.Server, key: cfg.ServerKey, priv: cfg.PrivateKey,
		udp: max(0, slices.Index(udpModes, cfg.UDP)), conns: float64(max(cfg.Conns, 1)), padding: cfg.PaddingRate,
		httpht: cfg.HTTPHT.Enable, host: cfg.HTTPHT.Host,
		rules: strings.Join(cfg.Rules, "\n"), dns: strings.Join(cfg.DNS, "\n")}
	names := make([]string, 0, len(cfg.Expose))
	for k := range cfg.Expose {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, k := range names {
		e.expose += k + " = " + cfg.Expose[k] + "\n"
	}
	e.expose = strings.TrimSuffix(e.expose, "\n")
	return e
}

// config is the configuration the editor holds, or why it holds none.
func (e *editor) config() (profile.Config, error) {
	cfg := e.base
	cfg.Server = strings.TrimSpace(e.server)
	cfg.ServerKey = strings.TrimSpace(e.key)
	cfg.PrivateKey = strings.TrimSpace(e.priv)
	cfg.UDP = udpModes[e.udp]
	cfg.Conns = int(e.conns)
	cfg.PaddingRate = e.padding
	cfg.HTTPHT = profile.HTTPHT{Enable: e.httpht, Host: strings.TrimSpace(e.host)}
	cfg.Rules = lines(e.rules)
	cfg.DNS = lines(e.dns)
	cfg.Expose = nil
	for _, l := range lines(e.expose) {
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			k, v, ok = strings.Cut(l, " ")
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" || v == "" {
			return cfg, errors.New(tr("Expose: one name = host:port a line."))
		}
		if cfg.Expose == nil {
			cfg.Expose = map[string]string{}
		}
		cfg.Expose[k] = v
	}
	switch {
	case cfg.Server == "":
		return cfg, errors.New(tr("The server is needed."))
	case cfg.ServerKey == "":
		return cfg, errors.New(tr("The server key is needed."))
	case cfg.PrivateKey == "":
		return cfg, errors.New(tr("The private key is needed."))
	}
	if _, _, err := net.SplitHostPort(cfg.Server); err != nil {
		return cfg, errors.New(tr("The server is a host:port."))
	}
	// What tsudoku would refuse is refused here, not as it starts.
	b, _ := json.Marshal(cfg)
	if _, err := profile.Decode(b); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func lines(s string) []string {
	var l []string
	for x := range strings.SplitSeq(s, "\n") {
		if x = strings.TrimSpace(x); x != "" {
			l = append(l, x)
		}
	}
	return l
}

// commit saves the editor's node, and restarts the session if it runs it.
func (a *App) commit(e *editor) {
	cfg, err := e.config()
	if err != nil {
		e.err = err.Error()
		return
	}
	name := strings.TrimSpace(e.name)
	if n := a.st.Node(e.id); n != nil {
		if name == "" {
			name = cfg.Server
		}
		n.Name, n.Config = name, cfg
		if n.ID == a.st.Current {
			a.restart()
		}
	} else {
		a.st.Add(name, cfg)
	}
	mygo.Haptics.Light()
	a.save()
	a.syncTray()
	a.v.edit = nil
}

// remove deletes the node of id, stopping the session if it ran it.
func (a *App) remove(id string) {
	a.st.Nodes = slices.DeleteFunc(a.st.Nodes, func(n profile.Node) bool { return n.ID == id })
	if a.st.Current == id {
		a.st.Current = ""
		if len(a.st.Nodes) > 0 {
			a.st.Current = a.st.Nodes[0].ID
		}
		if a.ses.phase != idle {
			a.ses.stop()
		}
	}
	mygo.Haptics.Light()
	a.save()
	a.syncTray()
	a.v.edit = nil
}

// layer is what opens over a page. On a phone it is a part of the page's
// tree, drawn as cheaply as the page and closed by the window's back
// (view); elsewhere, a dialog in the overlay. A tap on the backdrop
// closes it.
func layer(c *ui.Context, key string, dim float32, open *bool, fn func(backdrop, panel ui.Element)) {
	if !compact(c) {
		ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
			if panel.OverlayShortcut(0, ui.KeyBack) { // Android's back, as Escape
				*open = false
			}
			backdrop.Background(ui.RGBA(10, 10, 9, dim))
			fn(backdrop, panel)
		})
		return
	}
	if !*open {
		return
	}
	// Over the system's bars too, as the overlay, the keyboard aside: the
	// root keeps the page inside them.
	top, right, _, left := c.SafeArea()
	foot := layerFoot(c)
	// The dim, on its own, fades in and out cheaply.
	ui.Box(c.Key(key + ".dim")).Absolute().Left(-left).Top(-top).Right(-right).Bottom(-foot).Background(ui.RGBA(10, 10, 9, dim)).
		Transition(ui.ElementTransition{Duration: 220 * time.Millisecond, Ease: ui.EaseOut, Enter: &ui.Motion{Opacity: 0}, Exit: &ui.Motion{Opacity: 0}})
	back := ui.Box(c.Key(key)).Absolute().Left(-left).Top(-top).Right(-right).Bottom(-foot).Center()
	if back.Clicked() {
		*open = false
	}
	back.Children(func() {
		panel := ui.Box(c).Role(ui.RoleDialog)
		panel.Clicked() // a tap on it is not one on the backdrop
		panel.Children(func() { fn(back, panel) })
	})
}

// keyboardUp is the least bottom inset taken for the keyboard's, not the
// system's bar.
const keyboardUp = 120

// layerFoot is the room at the foot of what layer opens that the system
// covers: on a phone, its bar, which the layer reaches under, but not the
// keyboard, above which it ends as the page does; in a dialog, over the
// whole window, both.
func layerFoot(c *ui.Context) float32 {
	_, _, bot, _ := c.SafeArea()
	if compact(c) && bot > keyboardUp {
		return 0
	}
	return bot
}

// sheet is the editor, a sheet over the right of the window.
func (a *App) sheet(c *ui.Context, p *palette) {
	e := a.v.edit
	open := e != nil
	narrow := compact(c)
	layer(c, "edit", 0.24, &open, func(backdrop, panel ui.Element) {
		backdrop.AlignItems(ui.End).Justify(ui.Start)
		sheet(c, p, panel, narrow)
		bar := c.TitleBar()
		top, _, _, _ := c.SafeArea()
		bot := layerFoot(c)
		px, topPad := float32(32), max(bar.Height, 28)+8
		if narrow {
			px, topPad = 20, top+16
		} else if mobile {
			topPad = max(top+18, 24)
		}
		ui.Row(c).Padding(topPad, px, 20).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(10).Children(func() {
				head := tr("Edit node")
				if e.id == "" {
					head = tr("New node")
				}
				label(c, head).TextColor(p.muted)
				title := strings.TrimSpace(e.name)
				if title == "" {
					title = tr("Untitled")
				}
				display(c, title, 36).SingleLine()
			})
			if iconButton(c, p, "x", tr("Close")) {
				a.v.edit = nil
			}
		})
		hairline(c, p)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(24, px, 32).Gap(18).Children(func() {
				section(c, p, 1, tr("Server"))
				field(c, p, tr("Name"), &e.name).Placeholder(tr("Tokyo")).ReturnKey(ui.ReturnNext)
				field(c, p, tr("Server"), &e.server).Font(mono).Placeholder("example.com:443").
					Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnNext)
				field(c, p, tr("Server key"), &e.key).Font(mono).
					Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnNext)
				ui.Column(c).Gap(6).Children(func() {
					label(c, tr("Private key")).TextColor(p.muted)
					ui.Row(c).Gap(8).Children(func() {
						in := underline(c, p, &e.priv).Font(mono).Grow(1).
							Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
						if !e.show {
							in.Password()
						}
						ic, tip := "eye", tr("Show")
						if e.show {
							ic, tip = "eye-off", tr("Hide")
						}
						if iconButton(c, p, ic, tip) {
							e.show = !e.show
						}
					})
				})

				section(c, p, 2, tr("Transport"))
				ui.Row(c).Wrap().Gap(24).Children(func() {
					ui.Column(c).Gap(8).Shrink(0).Children(func() {
						label(c, "UDP").TextColor(p.muted)
						e.udp, _ = choice(c, p, "udp", e.udp, tr("Off"), tr("On"), tr("Force"))
					})
					ui.Column(c).Gap(8).Children(func() {
						label(c, tr("Sessions")).TextColor(p.muted)
						ui.NumberInput(c, &e.conns, 1, 16, 1)
					})
					ui.Column(c).Gap(8).Children(func() {
						label(c, tr("Padding")).TextColor(p.muted)
						ui.NumberInput(c, &e.padding, 0, 1, 0.05)
					})
				})
				ui.Row(c).Gap(12).Children(func() {
					ui.Switch(c, &e.httpht).Label("HTTPHT")
					ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
						ui.Text(c, tr("Connect over HTTP")).FontSize(13).FontWeight(500)
						ui.Text(c, tr("For networks that pass only the web.")).FontSize(12).TextColor(p.muted)
					})
				})
				if e.httpht {
					field(c, p, tr("Host"), &e.host).Font(mono).Placeholder("https://cdn.example.com/path").
						Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
				}

				section(c, p, 3, tr("Routing"))
				area(c, p, tr("Rules"), &e.rules, tr("One a line; none, the settings'."))
				area(c, p, "DNS", &e.dns, tr("DoH servers, one a line; none, the settings'."))

				section(c, p, 4, tr("Expose"))
				area(c, p, tr("Services"), &e.expose, "ssh = 192.168.1.1:22")
			})
		})
		hairline(c, p)
		ui.Column(c).Padding(16, px, max(20, bot+12)).Gap(10).Children(func() {
			if e.err != "" {
				ui.Text(c, e.err).FontSize(12).TextColor(p.danger)
			}
			ui.Row(c).Gap(8).Children(func() {
				if e.id != "" {
					del := tr("Delete")
					if e.deleting {
						del = tr("Delete — sure?")
					}
					b := ui.Button(c, del).TextColor(p.danger)
					if b.Clicked() {
						if e.deleting {
							a.remove(e.id)
							return
						}
						e.deleting = true
					}
				}
				ui.Spacer(c)
				if ui.Button(c, tr("Cancel")).Clicked() {
					a.v.edit = nil
				}
				if primaryButton(c, tr("Save")).Clicked() {
					a.commit(e)
				}
			})
		})
	})
	if !open {
		a.v.edit = nil
	}
}

// share shows a node's link as a QR code, to scan into another device.
func (a *App) share(c *ui.Context, p *palette) {
	n := a.st.Node(a.v.qr)
	open := n != nil
	w, _ := c.Size()
	pw := float32(380)
	if w > 0 && w-32 < pw {
		pw = max(w-32, 260)
	}
	layer(c, "share", 0.32, &open, func(backdrop, panel ui.Element) {
		panel.Width(pw).Padding(28).Gap(16)
		if mobile { // a card, its shadow too much for a phone's frame
			framed(panel.Background(p.card).Radius(rad(24)), p)
		} else {
			raised(panel.Background(p.paper).Border(1, p.rule).Radius(rad(10)), p, 6, 0, 24, 64, ui.RGBA(0, 0, 0, 0.22))
		}
		panel.Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Scale: 0.96, Opacity: 0}, Exit: &ui.Motion{Scale: 0.98, Opacity: 0}})
		link := n.Config.Link(n.Name)
		label(c, tr("Share")).TextColor(p.muted)
		display(c, n.Name, 32).SingleLine()
		qrCode(c, p, link).AlignSelf(ui.Center).Margin(4, 0)
		ui.Row(c).Gap(8).Children(func() {
			ui.Icon(c, icon["lock"]).FontSize(12).TextColor(p.hot)
			ui.Text(c, tr("The link holds your private key: whoever has it connects as you.")).
				FontSize(12).LineHeight(1.4).TextColor(p.muted).Shrink(1)
		})
		ui.Row(c).Wrap().Gap(8).Justify(ui.End).Children(func() {
			if mobile {
				if ui.Button(c, tr("Share")).Clicked() {
					go mygo.Share(mygo.ShareOptions{Text: link})
				}
			}
			if ui.Button(c, tr("Copy link")).Clicked() {
				mygo.Clipboard.Write(transfer.TextData(link), mygo.ClipboardOptions{Concealed: true})
				a.toast(tr("Copied."))
			}
			if primaryButton(c, tr("Done")).Clicked() {
				a.v.qr = ""
			}
		})
	})
	if !open {
		a.v.qr = ""
	}
}

// qrCode draws s as a QR code in ink on paper, its modules crisp.
func qrCode(c *ui.Context, p *palette, s string) ui.Element {
	const side = 232
	code, err := qr.Encode(s, qr.M)
	// Dark modules on light, whatever the theme: not every scanner reads
	// a code inverted.
	box := ui.Box(c).Size(side, side).Background(skins[0].light.paper).Radius(rad(6)).Cache()
	if err != nil {
		return box
	}
	ink := skins[0].light.ink
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		n := code.Size + 8 // a quiet zone of four modules
		m := r.W / float32(n)
		for y := range code.Size {
			for x := range code.Size {
				if code.Black(x, y) {
					pt.Fill(ui.Rect{X: r.X + float32(x+4)*m, Y: r.Y + float32(y+4)*m, W: m + 0.01, H: m + 0.01}, ink, 0)
				}
			}
		}
	})
}

// The parts of a page.

// pageHead is a page's number, title and actions.
func pageHead(c *ui.Context, p *palette, pg page, actions func()) {
	if compact(c) { // its name is in the bar
		if actions != nil {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Padding(0, 0, 14).Children(actions)
		}
		return
	}
	sz := float32(64)
	gap := float32(24)
	if short(c) {
		sz, gap = 36, 14
	} else if medium(c) {
		sz, gap = 52, 20
	}
	ui.Row(c).Wrap().AlignItems(ui.End).Gap(12).Children(func() {
		ui.Column(c).Grow(1).Gap(min(14, gap-4)).Children(func() {
			label(c, titled(int(pg)+1, tr(pages[pg].name))).TextColor(p.muted)
			display(c, tr(pages[pg].name)+".", sz).NoWrap()
		})
		if actions != nil {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Margin(0, 0, 4, 0).Children(actions)
		}
	})
	ui.Box(c).Height(gap)
	hairline(c, p)
}

// section heads a part of a form: a number and a name over a rule.
func section(c *ui.Context, p *palette, n int, name string) {
	ui.Row(c).Gap(10).Margin(10, 0, 0, 0).Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
		num(c, n, p.hot)
		shown(ui.Text(c, name)).FontSize(20).LineHeight(1)
	})
}

// field is a labelled input, ruled under.
func field(c *ui.Context, p *palette, name string, v *string) ui.Element {
	var in ui.Element
	ui.Column(c.Key(name)).Gap(6).Children(func() {
		label(c, name).TextColor(p.muted)
		in = underline(c, p, v).Label(name)
	})
	return in
}

// underline is an input with a rule under it that inks as it takes the
// focus.
func underline(c *ui.Context, p *palette, v *string) ui.Element {
	in := ui.TextInputBase(c, v).FontSize(14).Padding(6, 0)
	col := p.rule
	if in.Focused() {
		col = p.hot
	} else if in.Hovered() {
		col = p.ink.Alpha(0.4)
	}
	return in.BorderWidth(0, 0, 1, 0).BorderColor(in.AnimateColor("rule", col, ui.Snappy))
}

// area is a labelled multi-line input.
func area(c *ui.Context, p *palette, name string, v *string, hint string) {
	ui.Column(c.Key(name)).Gap(6).Children(func() {
		label(c, name).TextColor(p.muted)
		ui.TextArea(c, v).Lines(2, 8).Font(mono).FontSize(12).Placeholder(hint).Label(name).
			Capitalize(ui.CapitalizeNone).Autocorrect(false)
	})
}

// iconButton is an icon that acts, its name in a tooltip.
func iconButton(c *ui.Context, p *palette, ic, name string) bool {
	sz := float32(30)
	if mobile {
		sz = 36
	}
	b := ui.Box(c.Key(ic)).Size(sz, sz).Radius(rad(5)).Center().Cursor(ui.CursorPointer).Focusable().Label(name).Tooltip(name)
	hot := b.Hovered()
	b.Background(b.AnimateColor("bg", p.ink.Alpha(0.07*b2f(hot || b.Pressed())), ui.Snappy))
	b.Children(func() {
		ui.Icon(c, icon[ic]).FontSize(15).TextColor(p.ink)
	})
	return b.Clicked()
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// sheet makes panel a page over the window's right side: on a phone all of
// it, sliding in whole, as a page pushed; it stays opaque as it moves, which
// a phone's frame draws without a layer.
func sheet(c *ui.Context, p *palette, panel ui.Element, narrow bool) {
	if narrow {
		w, _ := c.Size()
		panel.FillWidth().FillHeight().Background(p.paper).
			Transition(ui.ElementTransition{Duration: 280 * time.Millisecond, Ease: ui.EaseOut, Enter: &ui.Motion{X: w}, Exit: &ui.Motion{X: w}})
		return
	}
	panel.Width(480).FillHeight().Background(p.paper).BorderWidth(0, 0, 0, cur.stroke).BorderColor(p.rule)
	if cur.depth == soft {
		panel.Shadow(-12, 0, 48, 0, ui.RGBA(0, 0, 0, 0.14))
	}
	panel.Transition(ui.ElementTransition{Animation: &ui.Smooth, Enter: &ui.Motion{X: 48, Opacity: 0}, Exit: &ui.Motion{X: 48, Opacity: 0}})
}
