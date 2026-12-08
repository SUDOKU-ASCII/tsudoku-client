package gui

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// Settings are set at once where a click sets them; what is typed is a
// draft, applied together, so that the core starts again once.

// prefs are the settings typed.
type prefs struct {
	port, dns              *ui.Signal[string]
	listen, secret, folder *ui.Signal[string]
	saved                  *ui.Signal[draft] // the settings the draft began from
}

// draft is what prefs hold, as plain values.
type draft struct{ port, dns, listen, secret, folder string }

func newPrefs() *prefs {
	return &prefs{port: ui.NewSignal(""), dns: ui.NewSignal(""), listen: ui.NewSignal(""), secret: ui.NewSignal(""),
		folder: ui.NewSignal(""), saved: ui.NewSignal(draft{})}
}

func draftOf(st *profile.Settings) draft {
	d := draft{dns: strings.Join(st.DNS, "\n"), listen: st.API.Listen, secret: st.API.Secret, folder: st.API.UI}
	if st.Port != 0 {
		d.port = strconv.Itoa(st.Port)
	}
	return d
}

// load sets the draft to the settings.
func (p *prefs) load(st *profile.Settings) {
	d := draftOf(st)
	p.saved.Set(d)
	p.port.Set(d.port)
	p.dns.Set(d.dns)
	p.listen.Set(d.listen)
	p.secret.Set(d.secret)
	p.folder.Set(d.folder)
}

func (p *prefs) get() draft {
	return draft{p.port.Get(), p.dns.Get(), p.listen.Get(), p.secret.Get(), p.folder.Get()}
}

// dirty reports whether the draft differs from the settings.
func (p *prefs) dirty() bool { return p.get() != p.saved.Get() }

// apply checks the draft and, if it holds, sets it.
func (a *App) apply() {
	d := ui.Untrack(a.v.prefs.get)
	st := &a.st.Settings
	port := 0
	if t := strings.TrimSpace(d.port); t != "" {
		n, err := strconv.Atoi(t)
		if err != nil || n < 1 || n > 65535 {
			a.toast(tr("The port is a number from 1 to 65535."))
			return
		}
		port = n
	}
	listen := strings.TrimSpace(d.listen)
	if listen != "" {
		ap, err := netip.ParseAddrPort(listen)
		if err != nil {
			a.toast(tr("The API listens on an IP and a port, as 127.0.0.1:9090."))
			return
		}
		if !ap.Addr().IsLoopback() && d.secret == "" {
			a.toast(tr("Set a secret to serve the API beyond this computer."))
			return
		}
	}
	st.Port, st.DNS = port, lines(d.dns)
	st.API = profile.API{Listen: listen, Secret: d.secret, UI: strings.TrimSpace(d.folder)}
	a.v.prefs.load(st)
	mygo.Haptics.Light()
	a.save()
	a.restart()
	a.toast(tr("Applied."))
}

// set saves a setting changed by a click, as fn changes it, and starts
// the core again if restart.
func (a *App) set(fn func(st *profile.Settings), restart bool) {
	fn(&a.st.Settings)
	a.save()
	if restart {
		a.restart()
	}
}

func (a *App) settingsPage(p *palette) {
	if a.v.phone {
		a.phoneSettings(p)
		return
	}
	pt, px, _ := a.pagePad()
	c := ui.Current()
	safe := c.SafeArea()
	st := ui.NewScrollState()
	st.ScrollTo(0, a.v.settingsY)
	ui.OnCleanup(func() { a.v.settingsY = st.Y() })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.ScrollView().TrackScroll(st).Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Padding(pt, px, 48)).Children(func() {
				a.pageHead(p, pageSettings, nil)
				a.general(p)
				a.proxyPrefs(p)
				a.tunPrefs(p)
				a.apiPrefs(p)
				a.part(p, 5, tr("Logs"), func() {
					row(p, tr("Level"), "", func() {
						choice(p, "log", []string{tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")},
							func() int { return logIndex(a.settings().Log) },
							func(i int) { a.setLog(logLevels[i]) })
					})
				})
				a.about(p)
			})
		})
		ui.Show(a.v.prefs.dirty, func() {
			bar := ui.Row().Style(s.Padding(14, px, 14, px), s.Gap(10), s.Align(s.Center),
				s.Background(p.paper), s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.rule),
				ui.Animate(&ui.Transition{Animation: ui.Smooth}), s.Enter(s.Y(24), s.Opacity(0)), s.Exit(s.Y(24), s.Opacity(0)))
			if mobile {
				bar.Style(s.Dynamic(func() s.Attr {
					if b := safe.Get().Bottom; b <= keyboardUp { // above the keyboard, the root's inset is room enough
						return s.PaddingBottom(max(14, b+8))
					}
					return s.Of()
				}))
			}
			bar.Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(pill(7, 0)), s.Background(p.accent))
				ui.Text(tr("Changes not applied. Applying starts the connection again.")).
					Style(s.FontSize(13), s.TextColor(p.muted), s.Grow(1), s.Shrink(1))
				button(tr("Revert")).OnClick(func() { a.v.prefs.load(&a.st.Settings) })
				primaryButton(tr("Apply")).OnClick(a.apply)
			})
		})
	})
}

func (a *App) general(p *palette) {
	a.part(p, 1, tr("General"), func() {
		row(p, tr("Language"), "", func() {
			choice(p, "lang", []string{tr("System"), "English", "中文"},
				func() int { return index(langs[:], a.settings().Lang) },
				func(i int) { a.setLanguage(langs[i]) })
		})
		row(p, tr("Appearance"), "", func() {
			choice(p, "theme", []string{tr("System"), tr("Light"), tr("Dark")},
				func() int { return index(themes[:], a.settings().Theme) },
				func(i int) {
					a.st.Settings.Theme = themes[i]
					setTheme(themes[i])
					a.save()
				})
		})
		ui.Column().Style(s.Padding(16, 0), s.Gap(14), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint)).Children(func() {
			name(p, tr("Skin"), tr("A school of design, in its own colors, light and dark."))
			a.skinPicker(p, 0)
		})
		if !mobile {
			row(p, tr("Open at login"), "", func() {
				toggle(tr("Open at login"), func() bool { return a.settings().Login }, a.setLogin)
			})
		}
		if runtime.GOOS == "darwin" && !mobile {
			row(p, tr("Speed in the menu bar"), "", func() {
				toggle(tr("Speed in the menu bar"), func() bool { return a.settings().Speed }, func(on bool) {
					a.set(func(st *profile.Settings) { st.Speed = on }, false)
					a.syncTray()
				})
			})
		}
	})
}

// lanAt is where other devices reach the proxy, or "".
func (a *App) lanAt() string {
	st := a.settings()
	if ip := a.v.lanIP.Get(); st.LAN && ip != "" {
		return net.JoinHostPort(ip, portOf(st))
	}
	return ""
}

func (a *App) proxyPrefs(p *palette) {
	d := a.v.prefs
	a.part(p, 2, tr("Proxy"), func() {
		row(p, tr("Port"), "", func() {
			in := underline(p, d.port).Placeholder(strconv.Itoa(profile.DefaultPort)).Keyboard(ui.KeyboardNumber).
				Autocorrect(false).ReturnKey(ui.ReturnDone)
			in.Label(tr("Port"))
			in.Style(s.Font(mono), s.Width(96), s.TextAlign(s.End))
		})
		rowFn(p, tr("Local network"), a.lanAt, func() {
			toggle(tr("Local network"), func() bool { return a.settings().LAN }, func(on bool) {
				a.set(func(st *profile.Settings) { st.LAN = on }, true)
			})
		})
		if !mobile {
			row(p, tr("System proxy"), "", func() {
				toggle(tr("System proxy"), func() bool { return a.settings().Proxy }, a.setProxy)
			})
		}
	})
}

func (a *App) tunPrefs(p *palette) {
	d := a.v.prefs
	a.part(p, 3, tr("TUN & DNS"), func() {
		row(p, tr("TUN"), "", func() {
			toggle(tr("TUN"), func() bool { return a.settings().TUN }, a.setTUN)
		})
		if mobile {
			rowFn(p, tr("Per-app proxy"), func() string { return appSummary(a.settings()) }, func() {
				button(tr("Choose…")).OnClick(a.openApps)
			})
		} else {
			row(p, tr("Stack"), "", func() {
				choice(p, "stack", []string{tr("Built-in"), tr("System")},
					func() int { return b2i(a.settings().Stack == "system") },
					func(i int) {
						a.set(func(st *profile.Settings) { st.Stack = [...]string{"", "system"}[i] }, a.st.Settings.TUN)
					})
			})
		}
		ui.Column().Style(s.Padding(16, 0), s.Gap(10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint)).Children(func() {
			name(p, tr("DNS servers"), "")
			dnsArea(d.dns)
		})
	})
}

func dnsArea(v *ui.Signal[string]) {
	ta := ui.TextArea(v).Lines(2, 6).Placeholder("https://1.1.1.1/dns-query\nhttps://dns.google/dns-query").
		Capitalize(ui.CapitalizeNone).Autocorrect(false)
	ta.Label(tr("DNS servers"))
	ta.Style(s.Font(mono), s.FontSize(12))
	if cur.depth == puffy {
		ta.Style(s.Radius(12))
	}
}

// secretInput is the API's secret, hidden but on asking, and a button
// that makes one.
func (a *App) secretInput(p *palette, make func(name, ic string, fn func())) {
	d := a.v.prefs
	in := underline(p, d.secret).Password(func() bool { return !a.v.showSecret.Get() }).
		Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
	in.Label(tr("Secret"))
	in.Style(s.Font(mono), s.Grow(1))
	eye(p, a.v.showSecret)
	make(tr("Make one"), "refresh-cw", func() {
		d.secret.Set(secret())
		a.v.showSecret.Set(true)
	})
}

func (a *App) apiPrefs(p *palette) {
	d := a.v.prefs
	a.part(p, 4, tr("External API"), func() {
		row(p, tr("Listen"), "", func() {
			a.slot(func() {
				in := underline(p, d.listen).Placeholder("127.0.0.1:9090").Keyboard(ui.KeyboardURL).
					Capitalize(ui.CapitalizeNone).Autocorrect(false)
				in.Label(tr("Listen"))
				in.Style(s.Font(mono), s.Grow(1))
				ui.Box().Style(s.Width(64))
			})
		})
		row(p, tr("Secret"), "", func() {
			a.slot(func() {
				a.secretInput(p, func(n, ic string, fn func()) { iconButton(p, ic, n, fn) })
			})
		})
		if !mobile {
			row(p, tr("Dashboard"), "", func() {
				a.slot(func() {
					in := underline(p, d.folder).Placeholder(tr("None")).Capitalize(ui.CapitalizeNone).Autocorrect(false)
					in.Label(tr("Dashboard"))
					in.Style(s.Font(mono), s.Grow(1), s.Shrink(1), s.SingleLine(true))
					iconButton(p, "folder-open", tr("Choose…"), a.chooseFolder)
					ui.Box().Style(s.Width(30))
				})
			})
		}
		ui.Show(func() bool { return a.serving() != "" }, func() {
			url := func() string { return "http://" + a.serving() }
			ui.Row().Style(s.Padding(16, 0), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(pill(7, 0)), s.Background(p.accent))
				ui.Text(tr("Serving at")).Style(s.FontSize(13), s.TextColor(p.muted))
				ui.Text(url).Selectable().Style(monoStyle(12.5, p.ink), s.Grow(1))
				iconButton(p, "copy", tr("Copy the address"), func() {
					mygo.Clipboard.WriteText(url())
					a.toast(tr("Copied."))
				})
				iconButton(p, "lock", tr("Copy the secret"), a.copySecret).Hidden(func() bool { return a.settings().API.Secret == "" })
				if !mobile {
					iconButton(p, "external-link", tr("Open the dashboard"), func() { mygo.Shell.OpenExternal(url() + "/ui/") }).
						Hidden(func() bool { return a.settings().API.UI == "" })
				}
			})
		})
	})
}

// serving is where the external API answers, or "".
func (a *App) serving() string {
	a.t.state.Get()
	return a.ses.ready.API
}

func (a *App) copySecret() {
	mygo.Clipboard.Write(transfer.TextData(a.st.Settings.API.Secret), mygo.ClipboardOptions{Concealed: true})
	a.toast(tr("Copied."))
}

func (a *App) about(p *palette) {
	a.part(p, 6, tr("About"), func() {
		row(p, "tsudoku "+version(), "", nil)
		if mobile {
			row(p, tr("Data"), tr("Nodes, rules and settings"), func() {
				ui.Row().Style(s.Gap(8)).Children(func() {
					button(tr("Import")).OnClick(a.importBackup)
					button(tr("Export")).OnClick(a.exportBackup)
				})
			})
			return
		}
		row(p, tr("Data"), filepath.Dir(a.path), func() {
			button(tr("Show")).OnClick(func() { mygo.Shell.ShowItemInFolder(a.path) })
		})
	})
}

func version() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}

func (a *App) exportBackup() {
	b, err := a.st.Marshal()
	if err != nil {
		a.toast(err.Error())
		return
	}
	go func() {
		f, err := os.CreateTemp("", "tsudoku-backup-*.json")
		if err != nil {
			a.post(func() { a.toast(err.Error()) })
			return
		}
		tmp := f.Name()
		defer os.Remove(tmp)
		_, werr := f.Write(b)
		cerr := f.Close()
		if werr != nil || cerr != nil {
			a.post(func() { a.toast("write failed") })
			return
		}
		saved, err := mygo.Dialog.SaveCopy(tmp, "tsudoku-backup.json")
		if err != nil {
			a.post(func() { a.toast(err.Error()) })
			return
		}
		if saved != "" {
			a.post(func() {
				mygo.Haptics.Light()
				a.toast(tr("Exported."))
			})
		}
	}()
}

func (a *App) importBackup() {
	go func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
		})
		if err != nil || len(files) == 0 {
			return
		}
		st, err := profile.Load(files[0])
		if err != nil {
			a.post(func() { a.toast(err.Error()) })
			return
		}
		a.post(func() {
			*a.st = *st
			setLang(a.st.Settings.Lang)
			setTheme(a.st.Settings.Theme)
			a.v.prefs.load(&a.st.Settings)
			a.v.rules.Set(strings.Join(a.st.Settings.Rules, "\n"))
			mygo.Haptics.Light()
			a.setSkin(a.st.Settings.Skin) // saves, and makes the view anew in its language
			a.nodesChanged()
			a.restart()
			a.toast(tr("Imported."))
		})
	}()
}

// Per-app proxy (Android).

type appPicker struct {
	mode    *ui.Signal[int] // 0 all (""), 1 bypass ("bypass"), 2 only ("only")
	picked  *ui.Set[string]
	pinned  map[string]bool // picked when opened, kept at the top while toggling
	query   *ui.Signal[string]
	system  *ui.Signal[bool]
	loading *ui.Signal[bool]
	all     *ui.Signal[[]vpn.AppInfo]
}

var appModes = [...]string{"", "bypass", "only"}

func appSummary(st *profile.Settings) string {
	n := len(st.Apps)
	if n == 0 {
		return tr("All apps")
	}
	switch st.AppMode {
	case "bypass":
		return strconv.Itoa(n) + tr(" apps bypassed")
	case "only":
		return strconv.Itoa(n) + tr(" apps proxied")
	}
	return tr("All apps")
}

func (a *App) openApps() {
	st := &a.st.Settings
	pinned := make(map[string]bool, len(st.Apps))
	for _, pkg := range st.Apps {
		pinned[pkg] = true
	}
	pk := &appPicker{
		mode:    ui.NewSignal(index(appModes[:], st.AppMode)),
		picked:  ui.NewSet(st.Apps...),
		pinned:  pinned,
		query:   ui.NewSignal(""),
		system:  ui.NewSignal(false),
		loading: ui.NewSignal(a.v.cachedApps == nil),
		all:     ui.NewSignalFunc(a.v.cachedApps, nil),
	}
	a.apps.Set(pk)
	go func() {
		apps, err := vpn.InstalledApps()
		a.post(func() {
			pk.loading.Set(false)
			if err != nil {
				a.toast(err.Error())
				return
			}
			a.v.cachedApps = apps
			pk.all.Set(apps)
		})
	}()
}

// shownApps is the apps the picker lists: those picked first, then the
// rest; those the query finds, and the system's if asked.
func (pk *appPicker) shownApps() []vpn.AppInfo {
	all := pk.all.Get()
	q := strings.ToLower(strings.TrimSpace(pk.query.Get()))
	sys := pk.system.Get()
	var out []vpn.AppInfo
	for pass := range 2 {
		for _, ap := range all {
			first := pk.pinned[ap.Package]
			if q == "" {
				if (pass == 0) != first {
					continue
				}
			} else if pass == 1 {
				continue
			}
			if ap.System && !sys && !pk.pinned[ap.Package] && !ui.Untrack(func() bool { return pk.picked.Has(ap.Package) }) {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(ap.Name), q) && !strings.Contains(strings.ToLower(ap.Package), q) {
				continue
			}
			out = append(out, ap)
		}
	}
	return out
}

func (a *App) appsSheet(p *palette) {
	open := openOf(a.apps)
	c := ui.Current()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		pk := a.apps.Peek()
		if pk == nil {
			return
		}
		a.sheetStyle(p, backdrop, panel)
		panel.Label(tr("Per-app proxy"))
		safe := c.SafeArea()
		px := float32(28)
		if a.v.phone {
			px = 20
		}
		ui.Row().Style(s.Padding(0, px, 16), s.Align(s.End), s.Dynamic(func() s.Attr {
			return s.PaddingTop(max(safe.Get().Top+16, 24))
		})).Children(func() {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(8)).Children(func() {
				labelFn(func() string {
					sub := tr("TUN & DNS")
					if pk.mode.Get() != 0 {
						sub += " · " + strconv.Itoa(pk.picked.Len()) + tr(" selected")
					}
					return sub
				}, p.muted)
				display(tr("Per-app proxy"), 34).Style(s.SingleLine(true))
			})
			iconButton(p, "x", tr("Close"), func() { a.apps.Set(nil) })
		})
		hairline(p)
		ui.Column().Style(s.Padding(14, px), s.Gap(12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule)).Children(func() {
			choice(p, "appmode", []string{tr("All apps"), tr("Bypass"), tr("Only proxy")}, pk.mode.Get, pk.mode.Set)
			ui.Show(func() bool { return pk.mode.Get() != 0 }, func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					sf := ui.SearchField(pk.query).Placeholder(tr("App or package name")).Capitalize(ui.CapitalizeNone).Autocorrect(false)
					sf.Style(s.Grow(1))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						label(tr("System apps"), p.muted)
						ui.Switch(pk.system, "").Label(tr("System apps"))
					})
				})
			})
		})
		ui.Show(func() bool { return pk.mode.Get() == 0 }, func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(32)).Children(func() {
				ui.Text(tr("All apps go through the VPN (recommended).")).
					Style(shownStyle(), slant(), s.FontSize(22), s.TextColor(p.muted), s.TextAlign(s.Center))
			})
		}, func() {
			ui.List(pk.shownApps, func(ap vpn.AppInfo) string { return ap.Package }, func(ap vpn.AppInfo, _ ui.ListRow) {
				on := func() bool { return pk.picked.Has(ap.Package) }
				flip := func() {
					mygo.Haptics.Selection()
					if pk.picked.PeekHas(ap.Package) {
						pk.picked.Delete(ap.Package)
					} else {
						pk.picked.Add(ap.Package)
					}
				}
				ui.Row().Style(s.Height(58), s.Padding(0, px), s.Gap(12), s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(pill(6, 0)), s.Background(p.accent), s.Opacity(0), s.When(on, s.Opacity(1)), colorsTo)
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3), s.MinWidth(0)).Children(func() {
						ui.Text(ap.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.SingleLine(true))
						ui.Text(ap.Package).Style(monoStyle(10.5, p.muted), s.SingleLine(true))
					})
					toggle(ap.Name, on, func(bool) { flip() })
				}).OnClick(flip)
			}).RowHeight(58).Style(s.Grow(1)).Children(func() {
				empty(p, func() string {
					if pk.loading.Get() {
						return tr("Loading apps…")
					}
					return tr("No matching apps.")
				})
			})
		})
		hairline(p)
		ui.Row().Style(s.Padding(16, px, 20), s.Gap(8), s.Justify(s.End), s.Dynamic(func() s.Attr {
			return s.PaddingBottom(max(20, safe.Get().Bottom+12))
		})).Children(func() {
			button(tr("Cancel")).OnClick(func() { a.apps.Set(nil) })
			primaryButton(tr("Save")).OnClick(func() {
				var list []string
				for _, ap := range pk.all.Peek() {
					if pk.picked.PeekHas(ap.Package) {
						list = append(list, ap.Package)
					}
				}
				for pkg := range pk.pinned { // picked, though not installed now
					if pk.picked.PeekHas(pkg) && !slices.Contains(list, pkg) {
						list = append(list, pkg)
					}
				}
				slices.Sort(list)
				st := &a.st.Settings
				st.AppMode = appModes[pk.mode.Peek()]
				if pk.mode.Peek() == 0 || len(list) == 0 {
					st.AppMode = ""
				}
				st.Apps = list
				a.apps.Set(nil)
				mygo.Haptics.Light()
				a.save()
				if st.TUN {
					a.restart()
				}
			})
		})
	})
}

func (a *App) chooseFolder() {
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: tr("A dashboard's folder"), Directory: true})
		if err != nil || len(dirs) == 0 {
			return
		}
		a.post(func() { a.v.prefs.folder.Set(dirs[0]) })
	}()
}

// part is a section of the settings: its number and name to the left, its
// rows to the right; stacked on an upright tablet.
func (a *App) part(p *palette, n int, title string, rows func()) {
	if a.v.cls.medium {
		ui.Column().Style(s.Padding(24, 0, 4), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Padding(0, 0, 6), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.rule), s.Align(s.Baseline)).Children(func() {
				num(n, p.hot)
				ui.Text(title).Style(shownStyle(), s.FontSize(22), s.LineHeight(1.05))
			})
			ui.Column().Children(rows)
		})
		return
	}
	ui.Row().Style(s.Padding(28, 0, 8), s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Width(188), s.Gap(8), s.Padding(16, 0, 0), s.NoShrink(true)).Children(func() {
			num(n, p.hot)
			ui.Text(title).Style(shownStyle(), s.FontSize(24), s.LineHeight(1.05))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(rows)
	})
}

// row is a setting: its name, and its value or control at the end.
func row(p *palette, title, value string, control func()) {
	rowFn(p, title, func() string { return value }, control)
}

// rowFn is a row whose value follows fn.
func rowFn(p *palette, title string, value func() string, control func()) {
	ui.Row().Style(s.Padding(16, 0), s.Gap(24), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.faint)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Medium))
			ui.Text(value).Style(s.FontSize(12), s.LineHeight(1.4), s.TextColor(p.muted)).
				Hidden(func() bool { return value() == "" })
		})
		if control != nil {
			control()
		}
	})
}

// slot is the room of a typed setting's input and its buttons, the same
// in each row, so that the inputs line up.
func (a *App) slot(f func()) {
	w := float32(280)
	if a.v.cls.medium {
		w = 240
	}
	ui.Row().Style(s.Width(w), s.Gap(4), s.Align(s.Center)).Children(f)
}

func name(p *palette, title, hint string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Medium))
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(12), s.LineHeight(1.4), s.TextColor(p.muted))
		}
	})
}

var (
	langs     = [...]string{"", "en", "zh"}
	themes    = [...]string{"", "light", "dark"}
	logLevels = [...]string{"error", "warn", "", "debug"}
)

func index(of []string, s string) int {
	for i, o := range of {
		if o == s {
			return i
		}
	}
	return 0
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func logIndex(l string) int {
	if l == "info" {
		l = ""
	}
	return max(0, index(logLevels[:], l))
}

func portOf(st *profile.Settings) string {
	_, port, _ := net.SplitHostPort(st.Listen())
	return port
}

// secret is 24 characters, random.
func secret() string {
	b := make([]byte, 18)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// lanIP is this computer's address on its local network, or "": the
// first private IPv4 address that is not a TUN's.
func lanIP() string {
	if mobile {
		return vpn.LANIP()
	}
	addrs, _ := net.InterfaceAddrs()
	fake := netip.MustParsePrefix("198.18.0.0/15")
	tun4 := netip.MustParsePrefix("172.19.0.0/30")
	for _, ad := range addrs {
		pn, ok := ad.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(pn.IP)
		if ip = ip.Unmap(); ok && ip.Is4() && ip.IsPrivate() && !fake.Contains(ip) && !tun4.Contains(ip) {
			return ip.String()
		}
	}
	return ""
}
