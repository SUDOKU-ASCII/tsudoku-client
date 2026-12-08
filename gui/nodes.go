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
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
)

// The nodes are a list set as a table of contents: the one in use marked
// with the accent, its actions showing as the pointer passes. A node opens
// in a sheet from the right; a link pasted adds nodes at once.

func (a *App) pagePad() (top, x, bottom float32) {
	cls := a.v.cls
	switch {
	case cls.short:
		return 18, 28, 14
	case cls.medium && mobile:
		return 36, 36, 20
	case cls.medium:
		return 48, 36, 20
	case mobile:
		return 36, 48, 24
	}
	return 56, 48, 24
}

func (a *App) nodes(p *palette) {
	pt, px, pb := a.pagePad()
	ui.Shortcut(ui.Cmd, ui.KeyV, func() { a.paste(mygo.Clipboard.ReadText()) })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(pt, px, pb)).Children(func() {
		a.pageHead(p, pageNodes, func() {
			button(tr("Test all")).Hidden(func() bool { return len(a.nodeList()) == 0 }).OnClick(a.testAll)
			button(tr("Paste link")).OnClick(func() { a.paste(mygo.Clipboard.ReadText()) })
			primaryButton(tr("Add node")).OnClick(func() { a.edit.Set(newEditor(nil)) })
		})
		ui.Show(func() bool { return len(a.nodeList()) == 0 }, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
				display(tr("No nodes yet."), 44).Style(slant(), s.TextColor(p.muted))
				ui.Text(tr("Paste a tsudoku:// link, or add one by hand.")).Style(s.FontSize(13), s.TextColor(p.muted))
			})
		}, func() {
			ui.List(a.nodeList, func(n profile.Node) string { return n.ID }, func(n profile.Node, r ui.ListRow) {
				a.nodeRow(p, n, r)
			}).RowHeight(68).MoveAnimation(ui.Snappy).Style(s.Grow(1))
		})
	})
}

func (a *App) nodeRow(p *palette, n profile.Node, r ui.ListRow) {
	cls := a.v.cls
	on := func() bool { return a.node() != nil && a.node().ID == n.ID }
	row := ui.Row().Focusable().Role(ui.RoleButton).Label(n.Name).Group().Style(
		s.Height(68), s.Padding(0, 4), s.Gap(20), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule),
		s.Cursor(s.CursorPointer), s.Background(p.ink.Alpha(0)),
		s.Hover(s.Background(p.ink.Alpha(0.035))), s.FocusWithin(s.Background(p.ink.Alpha(0.035))), colorsTo,
	)
	if cur.depth == puffy {
		row.Style(s.Radius(18), s.BorderColor(p.faint), s.When(on, s.Background(p.accent.Alpha(0.14))))
	}
	row.Children(func() {
		mark := ui.Box().Style(s.Width(7), s.Height(7), s.Background(p.accent), s.Opacity(0), s.When(on, s.Opacity(1)), snappy)
		if cur.depth == puffy {
			mark.Style(s.Radius(3.5), s.Background(p.hot))
		}
		ui.Text(func() string { return strconv.Itoa(r.Index() + 1) }).Style(monoStyle(10, p.muted), s.Width(18))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4), s.MinWidth(0)).Children(func() {
			ui.Text(n.Name).Style(s.FontSize(15), s.FontWeight(s.Medium), s.SingleLine(true))
			ui.Text(n.Config.Server).Style(monoStyle(11, p.muted), s.SingleLine(true))
		})
		for _, t := range traits(&n.Config) {
			ui.Text(t).Style(monoStyle(10, p.muted), s.LetterSpacing(0.4), s.Padding(3, 7), s.BorderWidth(1),
				s.BorderColor(p.rule), s.Radius(pill(20, 3)), s.NoWrap(true))
		}
		a.latency(p, n.ID)
		tools := ui.Row().Style(s.Gap(2), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), colorsTo)
		if mobile {
			tools.Style(s.Opacity(0.7))
		}
		tools.Children(func() {
			iconButton(p, "qr-code", tr("Share"), func() { a.qr.Set(n.ID) })
			iconButton(p, "pencil", tr("Edit"), func() { a.edit.Set(newEditor(&n)) })
		})
		if !cls.medium {
			ui.Box().Style(s.Width(52)).Children(func() {
				ui.Show(on, func() { label(tr("In use"), p.hot) })
			})
		}
	})
	row.OnClick(func() {
		if a.st.Current != n.ID {
			mygo.Haptics.Selection()
		}
		a.use(n.ID)
	})
}

// latencyOf is a node's test as it shows: its text and color, and
// whether it waits.
func (a *App) latencyOf(p *palette, id string) (string, s.Color, bool) {
	d, tested := a.testOf(id)
	switch {
	case !tested:
		return "— ms", p.muted.Alpha(0.6), false
	case d == nil:
		return "— ms", p.muted, true
	case d.Error == "timeout":
		return tr("timed out"), p.danger, false
	case d.Error != "":
		return tr("failed"), p.danger, false
	}
	return strconv.Itoa(d.MS) + " ms", msColor(p, d.MS), false
}

// latency is a node's last test, which a click runs again.
func (a *App) latency(p *palette, id string) {
	type lat struct {
		text string
		col  s.Color
		wait bool
	}
	at := func() lat { t, c, w := a.latencyOf(p, id); return lat{t, c, w} }
	tip := func() string {
		if d, ok := a.testOf(id); ok && d != nil && d.Error != "" && d.Error != "timeout" {
			return d.Error
		}
		return tr("Test the latency")
	}
	ui.Box().Focusable().Role(ui.RoleButton).Label(tr("Test the latency")).Tooltip(tip).Style(
		s.Width(64), s.Height(30), s.Align(s.Center), s.Justify(s.Center), s.Radius(pill(30, 5)), s.Cursor(s.CursorPointer),
		s.Background(p.ink.Alpha(0)), s.Hover(s.Background(p.ink.Alpha(0.07))), s.Pressed(s.Background(p.ink.Alpha(0.1))), colorsTo,
	).Children(func() {
		ui.DynamicOn(at, func(l lat) {
			t := ui.Text(l.text).Style(monoStyle(11, l.col), s.NoWrap(true))
			if l.wait {
				t.Style(breathe(0.3))
			}
		})
	}).OnClick(func() { a.test(id) })
}

// msColor is a delay's color: good, slow, or bad.
func msColor(p *palette, ms int) s.Color {
	switch {
	case ms >= 800:
		return p.danger
	case ms >= 300:
		return p.hot
	}
	return p.good
}

// testAll tests every node.
func (a *App) testAll() {
	ids := make([]string, len(a.st.Nodes))
	for i, n := range a.st.Nodes {
		ids[i] = n.ID
	}
	a.test(ids...)
}

// testing reports whether a test is under way.
func (a *App) testing() bool {
	a.t.nodes.Get()
	for _, d := range a.v.tests {
		if d == nil {
			return true
		}
	}
	return false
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
	bump(a.t.nodes)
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
	bump(a.t.nodes)
}

// tested keeps a test's result.
func (a *App) tested(d *ctl.Delay) {
	if _, ok := a.v.tests[d.ID]; ok {
		a.v.tests[d.ID] = d
		bump(a.t.nodes)
	}
}

// traits are the few facts that tell nodes apart.
func traits(cfg *profile.Config) []string {
	var t []string
	if cfg.HTTPHT.Enable {
		t = append(t, "HTTPHT")
	}
	if cfg.LowEntropy {
		t = append(t, "LOW ENTROPY")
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

// nodesChanged saves the nodes and tells the views.
func (a *App) nodesChanged() {
	bump(a.t.nodes)
	a.save()
	a.syncTray()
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
		a.nodesChanged()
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
	a.nodesChanged()
}

// editor is a node as its sheet edits it.
type editor struct {
	id   string // "" for a new node
	base profile.Config

	name, server, key, priv *ui.Signal[string]
	show                    *ui.Signal[bool] // the private key
	udp                     *ui.Signal[int]
	conns, padding          *ui.Signal[float64]
	httpht, lowEntropy      *ui.Signal[bool]
	host, rules, dns        *ui.Signal[string]
	expose                  *ui.Signal[string]
	err                     *ui.Signal[string]
	deleting                *ui.Signal[bool]
}

var udpModes = []string{"off", "on", "force"}

func newEditor(n *profile.Node) *editor {
	cfg := profile.Defaults()
	e := &editor{}
	name := ""
	if n != nil {
		cfg, name, e.id = n.Config, n.Name, n.ID
	}
	e.base = cfg
	e.name, e.server, e.key, e.priv = ui.NewSignal(name), ui.NewSignal(cfg.Server), ui.NewSignal(cfg.ServerKey), ui.NewSignal(cfg.PrivateKey)
	e.show = ui.NewSignal(false)
	e.udp = ui.NewSignal(max(0, slices.Index(udpModes, cfg.UDP)))
	e.conns, e.padding = ui.NewSignal(float64(max(cfg.Conns, 1))), ui.NewSignal(cfg.PaddingRate)
	e.httpht, e.lowEntropy = ui.NewSignal(cfg.HTTPHT.Enable), ui.NewSignal(cfg.LowEntropy)
	e.host = ui.NewSignal(cfg.HTTPHT.Host)
	e.rules, e.dns = ui.NewSignal(strings.Join(cfg.Rules, "\n")), ui.NewSignal(strings.Join(cfg.DNS, "\n"))
	names := make([]string, 0, len(cfg.Expose))
	for k := range cfg.Expose {
		names = append(names, k)
	}
	slices.Sort(names)
	var ex []string
	for _, k := range names {
		ex = append(ex, k+" = "+cfg.Expose[k])
	}
	e.expose = ui.NewSignal(strings.Join(ex, "\n"))
	e.err, e.deleting = ui.NewSignal(""), ui.NewSignal(false)
	return e
}

// config is the configuration the editor holds, or why it holds none.
func (e *editor) config() (profile.Config, error) {
	cfg := e.base
	cfg.Server = strings.TrimSpace(e.server.Peek())
	cfg.ServerKey = strings.TrimSpace(e.key.Peek())
	cfg.PrivateKey = strings.TrimSpace(e.priv.Peek())
	cfg.UDP = udpModes[e.udp.Peek()]
	cfg.Conns = int(e.conns.Peek())
	cfg.PaddingRate = e.padding.Peek()
	cfg.LowEntropy = e.lowEntropy.Peek()
	cfg.HTTPHT = profile.HTTPHT{Enable: e.httpht.Peek(), Host: strings.TrimSpace(e.host.Peek())}
	cfg.Rules = lines(e.rules.Peek())
	cfg.DNS = lines(e.dns.Peek())
	cfg.Expose = nil
	for _, l := range lines(e.expose.Peek()) {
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
		e.err.Set(err.Error())
		return
	}
	name := strings.TrimSpace(e.name.Peek())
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
	a.nodesChanged()
	a.edit.Set(nil)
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
	a.nodesChanged()
	a.edit.Set(nil)
}

// openOf is whether v holds a value, as a signal a dialog opens by:
// closing it, as Escape or a tap outside do, sets v back to its zero.
func openOf[T comparable](v *ui.Signal[T]) *ui.Signal[bool] {
	var zero T
	open := ui.NewSignal(ui.Untrack(v.Get) != zero)
	ui.Watch(func() bool { return v.Get() != zero }, func(on, _ bool) { open.Set(on) })
	ui.Watch(open.Get, func(on, _ bool) {
		if !on && v.Peek() != zero {
			v.Set(zero)
		}
	})
	return open
}

// keyboardUp is the least bottom inset taken for the keyboard's, not the
// system's bar.
const keyboardUp = 120

// dim is the backdrop of what opens over the page.
func dim(a float32) s.Attr { return s.Background(s.RGBA(10, 10, 9, a)) }

// sheet shows body over the window's right side while v holds a value:
// on a phone a page pushed over the page and its tabs, in the page's
// tree, which scrolls and springs at its edges as cheaply as the page,
// and which Android's back closes; elsewhere a dialog. Closing it sets v
// back to its zero.
func sheet[T comparable](a *App, p *palette, v *ui.Signal[T], name string, body func(item T, inTree bool)) {
	var zero T
	if a.v.phone {
		size := ui.Current().Size()
		ui.Show(func() bool { return v.Get() != zero }, func() {
			item := v.Peek()
			backKeys(func() { v.Set(zero) })
			w := ui.Untrack(size.Get).Width
			ui.Column().Role(ui.RoleDialog).Label(name).Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.ZIndex(20),
				s.Align(s.Stretch), s.Background(p.paper),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOut}}),
				s.Enter(s.X(w)), s.Exit(s.X(w)),
			).Children(func() { body(item, true) })
		})
		return
	}
	open := openOf(v)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		item := v.Peek()
		if item == zero {
			return
		}
		a.sheetStyle(p, backdrop, panel)
		panel.Label(name)
		body(item, false)
	})
}

// sheetStyle makes a panel a page over the window's right side: on a
// phone all of it, sliding in whole, as a page pushed.
func (a *App) sheetStyle(p *palette, backdrop, panel ui.Element) {
	backdrop.Style(s.Align(s.End), s.Justify(s.Start), dim(0.24))
	if a.v.phone {
		w := ui.Untrack(ui.Current().Size().Get).Width
		backdrop.Style(s.Padding(0))
		panel.Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.paper),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.EaseOut}}),
			s.Enter(s.X(w)), s.Exit(s.X(w)))
		return
	}
	panel.Style(s.Width(480), s.Height(s.Fill), s.Background(p.paper), s.BorderWidth(0, 0, 0, cur.stroke), s.BorderColor(p.rule),
		ui.Animate(&ui.Transition{Animation: ui.Smooth}), s.Enter(s.X(48), s.Opacity(0)), s.Exit(s.X(48), s.Opacity(0)))
	switch cur.depth {
	case soft:
		panel.Style(s.Shadow(s.BoxShadow{X: -12, Blur: 48, Color: s.RGBA(0, 0, 0, 0.14)}))
	case puffy:
		panel.Style(s.BorderColor(p.accent.Alpha(0.5)), s.Radius(28, 0, 0, 28),
			s.Shadow(s.BoxShadow{X: -10, Blur: 40, Color: p.hot.Alpha(0.18)}))
	}
}

// editSheet is the editor, a sheet over the right of the window.
func (a *App) editSheet(p *palette) {
	c := ui.Current()
	sheet(a, p, a.edit, tr("Edit node"), func(e *editor, inTree bool) {
		safe := c.SafeArea()
		bar := c.TitleBar()
		px := float32(32)
		if a.v.phone {
			px = 20
		}
		ui.Row().Style(s.Padding(0, px, 20), s.Align(s.End), s.Dynamic(func() s.Attr {
			top := max(bar.Get().Height, 28) + 8
			switch {
			case inTree:
				top = 16
			case mobile:
				top = max(safe.Get().Top+16, 24)
			}
			return s.PaddingTop(top)
		})).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(10), s.MinWidth(0)).Children(func() {
				h := tr("Edit node")
				if e.id == "" {
					h = tr("New node")
				}
				label(h, p.muted)
				display(func() string {
					if t := strings.TrimSpace(e.name.Get()); t != "" {
						return t
					}
					return tr("Untitled")
				}, 36).Style(s.SingleLine(true))
			})
			iconButton(p, "x", tr("Close"), func() { a.edit.Set(nil) })
		})
		hairline(p)
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Padding(24, px, 32), s.Gap(18)).Children(func() {
				section(p, 1, tr("Server"))
				field(p, tr("Name"), e.name, func(in *ui.TextInputElement) {
					in.Placeholder(tr("Tokyo")).ReturnKey(ui.ReturnNext)
				})
				field(p, tr("Server"), e.server, func(in *ui.TextInputElement) {
					in.Placeholder("example.com:443").Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).
						Autocorrect(false).ReturnKey(ui.ReturnNext).Style(s.Font(mono))
				})
				field(p, tr("Server key"), e.key, func(in *ui.TextInputElement) {
					in.Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnNext).Style(s.Font(mono))
				})
				ui.Column().Style(s.Gap(6)).Children(func() {
					label(tr("Private key"), p.muted)
					ui.Row().Style(s.Gap(8)).Children(func() {
						in := underline(p, e.priv)
						in.Password(func() bool { return !e.show.Get() }).Capitalize(ui.CapitalizeNone).Autocorrect(false).
							ReturnKey(ui.ReturnDone).Label(tr("Private key"))
						in.Style(s.Font(mono), s.Grow(1))
						eye(p, e.show)
					})
				})

				section(p, 2, tr("Transport"))
				ui.Row().Style(s.Wrap(true), s.Gap(24)).Children(func() {
					ui.Column().Style(s.Gap(8), s.NoShrink(true)).Children(func() {
						label("UDP", p.muted)
						choice(p, "udp", []string{tr("Off"), tr("On"), tr("Force")}, e.udp.Get, e.udp.Set)
					})
					ui.Column().Style(s.Gap(8)).Children(func() {
						label(tr("Sessions"), p.muted)
						ui.NumberInput(e.conns, 1, 16, 1)
					})
					ui.Column().Style(s.Gap(8)).Children(func() {
						label(tr("Padding"), p.muted)
						ui.NumberInput(e.padding, 0, 1, 0.05)
					})
				})
				option(p, e.lowEntropy, tr("Low entropy"))
				option(p, e.httpht, tr("Connect over HTTP"))
				ui.Show(e.httpht, func() {
					field(p, tr("Host"), e.host, func(in *ui.TextInputElement) {
						in.Placeholder("https://cdn.example.com/path").Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).
							Autocorrect(false).ReturnKey(ui.ReturnDone).Style(s.Font(mono))
					})
				})

				section(p, 3, tr("Routing"))
				area(p, tr("Rules"), e.rules, tr("One a line; none, the settings'."))
				area(p, "DNS", e.dns, tr("DoH servers, one a line; none, the settings'."))

				section(p, 4, tr("Expose"))
				area(p, tr("Services"), e.expose, "ssh = 192.168.1.1:22")
			})
		})
		hairline(p)
		ui.Column().Style(s.Padding(16, px, 20), s.Gap(10), s.Dynamic(func() s.Attr {
			if inTree {
				return s.Of()
			}
			return s.PaddingBottom(max(20, safe.Get().Bottom+12))
		})).Children(func() {
			ui.Show(func() bool { return e.err.Get() != "" }, func() {
				ui.Text(e.err).Style(s.FontSize(12), s.TextColor(p.danger))
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				if e.id != "" {
					button(func() string {
						if e.deleting.Get() {
							return tr("Delete — sure?")
						}
						return tr("Delete")
					}).Style(s.TextColor(p.danger)).OnClick(func() {
						if e.deleting.Peek() {
							a.remove(e.id)
							return
						}
						e.deleting.Set(true)
					})
				}
				ui.Spacer()
				button(tr("Cancel")).OnClick(func() { a.edit.Set(nil) })
				primaryButton(tr("Save")).OnClick(func() { a.commit(e) })
			})
		})
	})
}

// option is a switch of the editor, its name beside it.
func option(p *palette, on *ui.Signal[bool], name string) {
	ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Switch(on, "").Label(name)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(2)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Medium))
		}).OnClick(func() { on.Set(!on.Peek()) })
	})
}

// eye shows and hides what show says, as a password's.
func eye(p *palette, show *ui.Signal[bool]) ui.Element {
	sz := float32(30)
	if mobile {
		sz = 44
	}
	name := func() string {
		if show.Get() {
			return tr("Hide")
		}
		return tr("Show")
	}
	return ui.Box().Focusable().Role(ui.RoleButton).Label(name).Tooltip(name).Style(
		s.Width(sz), s.Height(sz), s.Radius(pill(sz, 5)), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Background(p.ink.Alpha(0)),
		s.Hover(s.Background(p.ink.Alpha(0.07))), s.Pressed(s.Background(p.ink.Alpha(0.12))), colorsTo,
	).Children(func() {
		ui.Icon(func() *ui.SVG {
			if show.Get() {
				return icon["eye-off"]
			}
			return icon["eye"]
		}).Style(s.FontSize(15), s.TextColor(p.ink)).ContentTransition(ui.ContentTransition{})
	}).OnClick(func() { show.Set(!show.Peek()) })
}

// shareDialog shows a node's link as a QR code, to scan into another
// device.
func (a *App) shareDialog(p *palette) {
	open := openOf(a.qr)
	c := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		n := a.st.Node(a.qr.Peek())
		if n == nil {
			return
		}
		w := ui.Untrack(c.Size().Get).Width
		pw := float32(380)
		if w > 0 && w-32 < pw {
			pw = max(w-32, 260)
		}
		backdrop.Style(dim(0.32))
		panel.Label(tr("Share"))
		panel.Style(s.Width(pw), s.Padding(28), s.Gap(16), s.Background(p.paper), s.BorderWidth(1), s.BorderColor(p.rule),
			s.Radius(rad(10)), raised(p, s.BoxShadow{Y: 24, Blur: 64, Color: s.RGBA(0, 0, 0, 0.22)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}), s.Enter(s.Scale(0.96), s.Opacity(0)), s.Exit(s.Scale(0.98), s.Opacity(0)))
		if mobile {
			panel.Style(s.Background(p.card), s.Radius(rad(24)))
		}
		link := n.Config.Link(n.Name)
		label(tr("Share"), p.muted)
		display(n.Name, 32).Style(s.SingleLine(true))
		qrCode(link).Style(s.AlignSelf(s.Center), s.Margin(4, 0))
		ui.Row().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Icon(icon["lock"]).Style(s.FontSize(12), s.TextColor(p.hot))
			ui.Text(tr("The link holds your private key: whoever has it connects as you.")).
				Style(s.FontSize(12), s.LineHeight(1.4), s.TextColor(p.muted), s.Shrink(1))
		})
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.End)).Children(func() {
			if mobile {
				button(tr("Share")).OnClick(func() { go mygo.Share(mygo.ShareOptions{Text: link}) })
			}
			button(tr("Copy link")).OnClick(func() {
				mygo.Clipboard.Write(transfer.TextData(link), mygo.ClipboardOptions{Concealed: true})
				a.toast(tr("Copied."))
			})
			primaryButton(tr("Done")).OnClick(func() { a.qr.Set("") })
		})
	})
}

// qrCode draws s as a QR code in ink on paper, its modules crisp.
func qrCode(str string) ui.Element {
	const side = 232
	code, err := qr.Encode(str, qr.M)
	// Dark modules on light, whatever the theme: not every scanner reads
	// a code inverted.
	box := ui.Box().Style(s.Width(side), s.Height(side), s.Background(s.Hex("#FBFAF7")), s.Radius(rad(6))).Cache()
	if err != nil {
		return box
	}
	ink := s.Hex("#121211")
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

// pageHead is a page's number, title and actions.
func (a *App) pageHead(p *palette, pg page, actions func()) {
	cls := a.v.cls
	sz, gap := float32(64), float32(24)
	if cls.short {
		sz, gap = 36, 14
	} else if cls.medium {
		sz, gap = 52, 20
	}
	ui.Row().Style(s.Wrap(true), s.Align(s.End), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(min(14, gap-4))).Children(func() {
			label(titled(int(pg)+1, tr(pages[pg].name)), p.muted)
			if cur.heart {
				ui.Row().Style(s.Align(s.Center), s.Gap(sz*0.16)).Children(func() {
					display(tr(pages[pg].name), sz).Style(s.NoWrap(true))
					heart(sz * 0.5)
				})
			} else {
				display(tr(pages[pg].name)+".", sz).Style(s.NoWrap(true))
			}
		})
		if actions != nil {
			ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center), s.Margin(0, 0, 4, 0)).Children(actions)
		}
	})
	ui.Box().Style(s.Height(gap), s.NoShrink(true))
	hairline(p)
}
