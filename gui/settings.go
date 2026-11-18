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
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// Settings are set at once where a click sets them; what is typed is a
// draft, applied together, so that the core starts again once.

// prefs are the settings typed.
type prefs struct {
	port, dns              string
	listen, secret, folder string
}

func prefsOf(s *profile.Settings) prefs {
	p := prefs{dns: strings.Join(s.DNS, "\n"), listen: s.API.Listen, secret: s.API.Secret, folder: s.API.UI}
	if s.Port != 0 {
		p.port = strconv.Itoa(s.Port)
	}
	return p
}

// apply checks the draft and, if it holds, sets it.
func (a *App) apply(d prefs) {
	s := &a.st.Settings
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
	s.Port, s.DNS = port, lines(d.dns)
	s.API = profile.API{Listen: listen, Secret: d.secret, UI: strings.TrimSpace(d.folder)}
	a.v.prefs = nil
	mygo.Haptics.Light()
	a.save()
	a.restart()
	a.toast(tr("Applied."))
}

func (a *App) settingsPage(c *ui.Context, p *palette) {
	s := &a.st.Settings
	v := &a.v
	saved := prefsOf(s)
	if v.prefs == nil {
		v.prefs = &prefs{}
		*v.prefs = saved
	}
	d := v.prefs
	dirty := *d != saved

	pt, px, _ := pagePad(c)
	ui.Column(c).Fill().Children(func() {
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(pt, px, 48).Children(func() {
				pageHead(c, p, pageSettings, nil)
				a.general(c, p, s)
				a.proxyPrefs(c, p, s, d)
				a.tunPrefs(c, p, s, d)
				a.apiPrefs(c, p, s, d)
				part(c, p, "05", tr("Logs"), func() {
					if compact(c) {
						ui.Column(c.Key("Level")).Padding(16, 0).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
							name(c, tr("Level"), "")
							if l, ok := choice(c, p, "log", logIndex(s.Log), tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")); ok {
								a.setLog(logLevels[l])
							}
						})
					} else {
						row(c, p, tr("Level"), "", func() {
							if l, ok := choice(c, p, "log", logIndex(s.Log), tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")); ok {
								a.setLog(logLevels[l])
							}
						})
					}
				})
				a.about(c, p)
			})
		})
		if dirty {
			_, _, bot, _ := c.SafeArea()
			botPad := float32(14)
			if mobile && !compact(c) {
				botPad = max(14, bot+8)
			}
			bar := ui.ElementTransition{Animation: &ui.Smooth, Enter: &ui.Motion{Y: 24, Opacity: 0}, Exit: &ui.Motion{Y: 24, Opacity: 0}}
			if compact(c) {
				ui.Column(c.Key("apply")).Padding(12, px, 12, px).Gap(10).
					Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Transition(bar).
					Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(7, 7).Background(p.accent)
							ui.Text(c, tr("Changes not applied. Applying starts the connection again.")).FontSize(12.5).TextColor(p.muted).Grow(1).Shrink(1)
						})
						ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
							if ui.Button(c, tr("Revert")).Clicked() {
								*d = saved
							}
							if ui.PrimaryButton(c, tr("Apply")).Clicked() {
								a.apply(*d)
							}
						})
					})
			} else {
				ui.Row(c.Key("apply")).Padding(14, px, botPad, px).Gap(10).AlignItems(ui.Center).
					Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).Transition(bar).
					Children(func() {
						ui.Box(c).Size(7, 7).Background(p.accent)
						ui.Text(c, tr("Changes not applied. Applying starts the connection again.")).FontSize(13).TextColor(p.muted).Grow(1).Shrink(1)
						if ui.Button(c, tr("Revert")).Clicked() {
							*d = saved
						}
						if ui.PrimaryButton(c, tr("Apply")).Clicked() {
							a.apply(*d)
						}
					})
			}
		}
	})
	if mobile {
		a.appsSheet(c, p)
	}
}

func (a *App) general(c *ui.Context, p *palette, s *profile.Settings) {
	part(c, p, "01", tr("General"), func() {
		row(c, p, tr("Language"), "", func() {
			if i, ok := choice(c, p, "lang", index(langs[:], s.Lang), tr("System"), "English", "中文"); ok {
				s.Lang = langs[i]
				setLang(s.Lang)
				a.save()
				a.syncTray()
			}
		})
		row(c, p, tr("Appearance"), "", func() {
			if i, ok := choice(c, p, "theme", index(themes[:], s.Theme), tr("System"), tr("Light"), tr("Dark")); ok {
				s.Theme = themes[i]
				setTheme(s.Theme)
				a.save()
			}
		})
		if !mobile {
			row(c, p, tr("Open at login"), "", func() {
				on := s.Login
				if ui.Switch(c, &on).Label(tr("Open at login")).Changed() {
					a.setLogin(on)
				}
			})
		}
		if runtime.GOOS == "darwin" && !mobile {
			row(c, p, tr("Speed in the menu bar"), "", func() {
				on := s.Speed
				if ui.Switch(c, &on).Label(tr("Speed in the menu bar")).Changed() {
					s.Speed = on
					a.save()
					a.syncTray()
				}
			})
		}
	})
}

func (a *App) proxyPrefs(c *ui.Context, p *palette, s *profile.Settings, d *prefs) {
	part(c, p, "02", tr("Proxy"), func() {
		row(c, p, tr("Port"), "", func() {
			underline(c, p, &d.port).Font(mono).Width(96).TextAlign(ui.End).
				Placeholder(strconv.Itoa(profile.DefaultPort)).Label(tr("Port")).
				Keyboard(ui.KeyboardNumber).Autocorrect(false).ReturnKey(ui.ReturnDone)
		})
		at := "" // where other devices reach the proxy
		if s.LAN && a.v.lanIP != "" {
			at = net.JoinHostPort(a.v.lanIP, portOf(s))
		}
		row(c, p, tr("Local network"), at, func() {
			on := s.LAN
			if ui.Switch(c, &on).Label(tr("Local network")).Changed() {
				s.LAN = on
				a.save()
				a.restart()
			}
		})
		if !mobile {
			row(c, p, tr("System proxy"), "", func() {
				on := s.Proxy
				if ui.Switch(c, &on).Label(tr("System proxy")).Changed() {
					a.setProxy(on)
				}
			})
		}
	})
}

func (a *App) tunPrefs(c *ui.Context, p *palette, s *profile.Settings, d *prefs) {
	part(c, p, "03", tr("TUN & DNS"), func() {
		row(c, p, tr("TUN"), "", func() {
			on := s.TUN
			if ui.Switch(c, &on).Label(tr("TUN")).Changed() {
				s.TUN = on
				a.save()
				a.restart()
			}
		})
		if mobile {
			row(c, p, tr("Per-app proxy"), appSummary(s), func() {
				if ui.Button(c, tr("Choose…")).Clicked() {
					a.openApps()
				}
			})
		} else {
			row(c, p, tr("Stack"), "", func() {
				i := 0
				if s.Stack == "system" {
					i = 1
				}
				if i, ok := choice(c, p, "stack", i, tr("Built-in"), tr("System")); ok {
					s.Stack = [...]string{"", "system"}[i]
					a.save()
					if s.TUN {
						a.restart()
					}
				}
			})
		}
		ui.Column(c).Padding(16, 0).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
			name(c, tr("DNS servers"), "")
			ui.TextArea(c, &d.dns).Lines(2, 6).Font(mono).FontSize(12).
				Placeholder("https://1.1.1.1/dns-query\nhttps://dns.google/dns-query").Label(tr("DNS servers")).
				Capitalize(ui.CapitalizeNone).Autocorrect(false)
		})
	})
}

func (a *App) apiPrefs(c *ui.Context, p *palette, s *profile.Settings, d *prefs) {
	narrow := compact(c)
	part(c, p, "04", tr("External API"), func() {
		if narrow {
			ui.Column(c.Key("Listen")).Padding(14, 0).Gap(6).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
				name(c, tr("Listen"), "")
				underline(c, p, &d.listen).Font(mono).Placeholder("127.0.0.1:9090").Label(tr("Listen")).
					Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
			})
			ui.Column(c.Key("Secret")).Padding(14, 0).Gap(6).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
				name(c, tr("Secret"), "")
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					in := underline(c, p, &d.secret).Font(mono).Grow(1).Label(tr("Secret")).
						Capitalize(ui.CapitalizeNone).Autocorrect(false).ReturnKey(ui.ReturnDone)
					if !a.v.showSecret {
						in.Password()
					}
					ic, tip := "eye", tr("Show")
					if a.v.showSecret {
						ic, tip = "eye-off", tr("Hide")
					}
					if iconButton(c, p, ic, tip) {
						a.v.showSecret = !a.v.showSecret
					}
					if iconButton(c, p, "refresh-cw", tr("Make one")) {
						d.secret = secret()
						a.v.showSecret = true
					}
				})
			})
		} else {
			row(c, p, tr("Listen"), "", func() {
				slot(c, func() {
					underline(c, p, &d.listen).Font(mono).Grow(1).Placeholder("127.0.0.1:9090").Label(tr("Listen")).
						Keyboard(ui.KeyboardURL).Capitalize(ui.CapitalizeNone).Autocorrect(false)
					ui.Box(c).Width(64)
				})
			})
			row(c, p, tr("Secret"), "", func() {
				slot(c, func() {
					in := underline(c, p, &d.secret).Font(mono).Grow(1).Label(tr("Secret")).
						Capitalize(ui.CapitalizeNone).Autocorrect(false)
					if !a.v.showSecret {
						in.Password()
					}
					ic, tip := "eye", tr("Show")
					if a.v.showSecret {
						ic, tip = "eye-off", tr("Hide")
					}
					if iconButton(c, p, ic, tip) {
						a.v.showSecret = !a.v.showSecret
					}
					if iconButton(c, p, "refresh-cw", tr("Make one")) {
						d.secret = secret()
						a.v.showSecret = true
					}
				})
			})
		}
		if !mobile {
			row(c, p, tr("Dashboard"), "", func() {
				slot(c, func() {
					underline(c, p, &d.folder).Font(mono).Grow(1).Shrink(1).Placeholder(tr("None")).Label(tr("Dashboard")).SingleLine().
						Capitalize(ui.CapitalizeNone).Autocorrect(false)
					if iconButton(c, p, "folder-open", tr("Choose…")) {
						a.chooseFolder(d)
					}
					ui.Box(c).Width(30)
				})
			})
		}
		if at := a.ses.ready.API; at != "" {
			url := "http://" + at
			ui.Row(c).Padding(16, 0).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(7, 7).Background(p.accent)
				ui.Text(c, tr("Serving at")).FontSize(13).TextColor(p.muted)
				ui.Text(c, url).Font(mono).FontSize(12.5).Selectable().Grow(1)
				if iconButton(c, p, "copy", tr("Copy the address")) {
					mygo.Clipboard.WriteText(url)
					a.toast(tr("Copied."))
				}
				if s.API.Secret != "" && iconButton(c, p, "lock", tr("Copy the secret")) {
					mygo.Clipboard.Write(transfer.TextData(s.API.Secret), mygo.ClipboardOptions{Concealed: true})
					a.toast(tr("Copied."))
				}
				if s.API.UI != "" && iconButton(c, p, "external-link", tr("Open the dashboard")) {
					mygo.Shell.OpenExternal(url + "/ui/")
				}
			})
		}
	})
}

func (a *App) about(c *ui.Context, p *palette) {
	part(c, p, "06", tr("About"), func() {
		version := mygo.App.Version()
		if version == "" {
			version = "dev"
		}
		row(c, p, "tsudoku "+version, "", nil)
		dir := filepath.Dir(a.path)
		if mobile {
			row(c, p, tr("Data"), tr("Nodes, rules and settings"), func() {
				ui.Row(c).Gap(8).Children(func() {
					if ui.Button(c, tr("Import")).Clicked() {
						a.importBackup()
					}
					if ui.Button(c, tr("Export")).Clicked() {
						a.exportBackup()
					}
				})
			})
			return
		}
		row(c, p, tr("Data"), dir, func() {
			if ui.Button(c, tr("Show")).Clicked() {
				mygo.Shell.ShowItemInFolder(a.path)
			}
		})
	})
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
			a.v.prefs = nil
			a.v.rulesDirty = false
			mygo.Haptics.Light()
			a.save()
			a.syncTray()
			a.restart()
			a.toast(tr("Imported."))
		})
	}()
}

// Per-app proxy (Android).

type appPicker struct {
	mode    int // 0 all (""), 1 bypass ("bypass"), 2 only ("only")
	picked  map[string]bool
	pinned  map[string]bool // picked when opened or query cleared, kept steady while toggling
	query   string
	system  bool
	loading bool
	all     []vpn.AppInfo
	shown   []int
	list    ui.ListState
}

var appModes = [...]string{"", "bypass", "only"}

func appSummary(s *profile.Settings) string {
	n := len(s.Apps)
	if n == 0 {
		return tr("All apps")
	}
	switch s.AppMode {
	case "bypass":
		return strconv.Itoa(n) + tr(" apps bypassed")
	case "only":
		return strconv.Itoa(n) + tr(" apps proxied")
	}
	return tr("All apps")
}

func (a *App) openApps() {
	s := &a.st.Settings
	picked := make(map[string]bool, len(s.Apps))
	pinned := make(map[string]bool, len(s.Apps))
	for _, pkg := range s.Apps {
		picked[pkg] = true
		pinned[pkg] = true
	}
	pk := &appPicker{
		mode:    index(appModes[:], s.AppMode),
		picked:  picked,
		pinned:  pinned,
		loading: a.v.cachedApps == nil,
		all:     a.v.cachedApps,
	}
	a.v.apps = pk
	go func() {
		apps, err := vpn.InstalledApps()
		if err != nil {
			a.post(func() {
				if a.v.apps == pk {
					pk.loading = false
				}
				a.toast(err.Error())
			})
			return
		}
		a.post(func() {
			a.v.cachedApps = apps
			if a.v.apps == pk {
				pk.all = apps
				pk.loading = false
			}
		})
	}()
}

func (a *App) appsSheet(c *ui.Context, p *palette) {
	pk := a.v.apps
	open := pk != nil
	narrow := compact(c)
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(10, 10, 9, 0.24)).AlignItems(ui.End).Justify(ui.Start)
		if narrow {
			panel.FillWidth().FillHeight().Background(p.paper)
		} else {
			panel.Width(480).FillHeight().Background(p.paper).BorderWidth(0, 0, 0, 1).BorderColor(p.rule).
				Shadow(-12, 0, 48, 0, ui.RGBA(0, 0, 0, 0.14))
		}
		panel.Transition(ui.ElementTransition{Animation: &ui.Smooth, Enter: &ui.Motion{X: 48, Opacity: 0}, Exit: &ui.Motion{X: 48, Opacity: 0}})
		top, _, bot, _ := c.SafeArea()
		px, topPad := float32(28), max(top+18, 24)
		if narrow {
			px, topPad = 20, top+16
		}
		ui.Row(c).Padding(topPad, px, 16).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).Gap(8).Children(func() {
				sub := tr("TUN & DNS")
				if pk.mode != 0 {
					sub += " · " + strconv.Itoa(len(pk.picked)) + tr(" selected")
				}
				label(c, sub).TextColor(p.muted)
				display(c, tr("Per-app proxy"), 34).SingleLine()
			})
			if iconButton(c, p, "x", tr("Close")) {
				a.v.apps = nil
			}
		})
		hairline(c, p)

		ui.Column(c).Padding(14, px).Gap(12).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).Children(func() {
			pk.mode, _ = choice(c, p, "appmode", pk.mode, tr("All apps"), tr("Bypass"), tr("Only proxy"))
			if pk.mode != 0 {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.SearchField(c, &pk.query).Placeholder(tr("App or package name")).
						Capitalize(ui.CapitalizeNone).Autocorrect(false).Grow(1)
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						label(c, tr("System apps")).TextColor(p.muted)
						ui.Switch(c, &pk.system).Label(tr("System apps"))
					})
				})
			}
		})

		if pk.mode == 0 {
			ui.Column(c).Grow(1).Center().Padding(32).Children(func() {
				slant(ui.Text(c, tr("All apps go through the VPN (recommended).")).Font(serif)).
					FontSize(22).TextColor(p.muted).TextAlign(ui.Center)
			})
		} else {
			q := strings.ToLower(strings.TrimSpace(pk.query))
			shown := pk.shown[:0]
			for pass := range 2 {
				for i := range pk.all {
					ap := &pk.all[i]
					isPinned := pk.pinned[ap.Package] || pk.picked[ap.Package]
					if q == "" {
						if (pass == 0) != isPinned {
							continue
						}
					} else if pass == 1 {
						continue
					}
					if ap.System && !pk.system && !pk.picked[ap.Package] {
						continue
					}
					if q != "" && !strings.Contains(strings.ToLower(ap.Name), q) && !strings.Contains(strings.ToLower(ap.Package), q) {
						continue
					}
					shown = append(shown, i)
				}
			}
			pk.shown = shown
			pk.list.KeepOffset = true
			pk.list.Key = func(i int) any { return pk.all[shown[i]].Package }
			ui.List(c, &pk.list, len(shown), func(i int) {
				ap := &pk.all[shown[i]]
				sel := pk.picked[ap.Package]
				r := ui.Row(c).Height(58).Padding(0, px).Gap(12).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Cursor(ui.CursorPointer)
				swChanged := false
				r.Children(func() {
					ui.Box(c).Size(6, 6).Background(p.accent).Opacity(b2f(sel))
					ui.Column(c).Grow(1).Shrink(1).Gap(3).Children(func() {
						ui.Text(c, ap.Name).FontSize(14).FontWeight(500).SingleLine()
						ui.Text(c, ap.Package).Font(mono).FontSize(10.5).TextColor(p.muted).SingleLine()
					})
					chk := sel
					if ui.Switch(c, &chk).Label(ap.Name).Changed() {
						swChanged = true
						mygo.Haptics.Selection()
						if chk {
							pk.picked[ap.Package] = true
						} else {
							delete(pk.picked, ap.Package)
						}
					}
				})
				if r.Clicked() && !swChanged {
					mygo.Haptics.Selection()
					if sel {
						delete(pk.picked, ap.Package)
					} else {
						pk.picked[ap.Package] = true
					}
				}
			}).Grow(1).Children(func() {
				if len(shown) == 0 {
					msg := tr("No matching apps.")
					if pk.loading {
						msg = tr("Loading apps…")
					}
					empty(c, p, msg)
				}
			})
		}

		hairline(c, p)
		ui.Row(c).Padding(16, px, max(20, bot+12)).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, tr("Cancel")).Clicked() {
				a.v.apps = nil
			}
			if ui.PrimaryButton(c, tr("Save")).Clicked() {
				var list []string
				for pkg := range pk.picked {
					list = append(list, pkg)
				}
				slices.Sort(list)
				s := &a.st.Settings
				s.AppMode = appModes[pk.mode]
				if pk.mode == 0 || len(list) == 0 {
					s.AppMode = ""
				}
				s.Apps = list
				a.v.apps = nil
				mygo.Haptics.Light()
				a.save()
				if s.TUN {
					a.restart()
				}
			}
		})
	})
	if !open {
		a.v.apps = nil
	}
}

func (a *App) chooseFolder(d *prefs) {
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: tr("A dashboard's folder"), Directory: true})
		if err != nil || len(dirs) == 0 {
			return
		}
		a.post(func() { d.folder = dirs[0] })
	}()
}

// part is a section of the settings: its number and name to the left, its
// rows to the right; stacked on a phone or an upright tablet.
func part(c *ui.Context, p *palette, n, title string, rows func()) {
	if compact(c) || medium(c) {
		ui.Column(c.Key(n)).Padding(24, 0, 4).Gap(6).Children(func() {
			ui.Row(c).Gap(8).Padding(0, 0, 6).BorderWidth(0, 0, 1, 0).BorderColor(p.rule).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, n).Font(mono).FontSize(10).TextColor(p.accent)
				ui.Text(c, title).Font(serif).FontSize(22).LineHeight(1.05)
			})
			ui.Column(c).Children(rows)
		})
		return
	}
	ui.Row(c.Key(n)).Padding(28, 0, 8).Gap(32).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Width(188).Gap(8).Padding(16, 0, 0).Children(func() {
			ui.Text(c, n).Font(mono).FontSize(10).TextColor(p.accent)
			ui.Text(c, title).Font(serif).FontSize(24).LineHeight(1.05)
		})
		ui.Column(c).Grow(1).Basis(0).Children(rows)
	})
}

// row is a setting: its name, and its value or control at the end.
func row(c *ui.Context, p *palette, title, value string, control func()) {
	gap := float32(24)
	if compact(c) {
		gap = 12
	}
	ui.Row(c.Key(title)).Padding(16, 0).Gap(gap).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Children(func() { name(c, title, value) })
		if control != nil {
			control()
		}
	})
}

// slot is the room of a typed setting's input and its buttons, the same
// in each row, so that the inputs line up.
func slot(c *ui.Context, f func()) {
	winW, _ := c.Size()
	w := float32(280)
	if winW > 0 && winW < 960 {
		w = 240
	}
	ui.Row(c).Width(w).Gap(4).AlignItems(ui.Center).Children(f)
}

func name(c *ui.Context, title, hint string) {
	p := look(c)
	ui.Column(c).Gap(4).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(500)
		if hint != "" {
			ui.Text(c, hint).FontSize(12).LineHeight(1.4).TextColor(p.muted)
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

func logIndex(l string) int {
	if l == "info" {
		l = ""
	}
	return max(0, index(logLevels[:], l))
}

func portOf(s *profile.Settings) string {
	_, port, _ := net.SplitHostPort(s.Listen())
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
