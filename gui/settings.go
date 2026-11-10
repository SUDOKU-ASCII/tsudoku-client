package gui

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"net/netip"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/profile"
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

	ui.Column(c).Fill().Children(func() {
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(56, 48, 48).Children(func() {
				pageHead(c, p, pageSettings, nil)
				a.general(c, p, s)
				a.proxyPrefs(c, p, s, d)
				a.tunPrefs(c, p, s, d)
				a.apiPrefs(c, p, s, d)
				part(c, p, "05", tr("Logs"), tr("What the core tells, from errors alone to everything."), func() {
					row(c, p, tr("Level"), tr("Debug is for finding a fault; it tells a lot."), func() {
						if l, ok := choice(c, p, "log", logIndex(s.Log), tr("Errors"), tr("Warnings"), tr("Info"), tr("Debug")); ok {
							a.setLog(logLevels[l])
						}
					})
				})
				a.about(c, p)
			})
		})
		if dirty {
			ui.Row(c.Key("apply")).Padding(14, 48).Gap(10).AlignItems(ui.Center).
				Background(p.paper).BorderWidth(1, 0, 0, 0).BorderColor(p.rule).
				Transition(ui.ElementTransition{Animation: &ui.Smooth, Enter: &ui.Motion{Y: 24, Opacity: 0}, Exit: &ui.Motion{Y: 24, Opacity: 0}}).
				Children(func() {
					ui.Box(c).Size(7, 7).Background(p.accent)
					ui.Text(c, tr("Changes not applied. Applying starts the connection again.")).FontSize(13).TextColor(p.muted).Grow(1)
					if ui.Button(c, tr("Revert")).Clicked() {
						*d = saved
					}
					if ui.PrimaryButton(c, tr("Apply")).Clicked() {
						a.apply(*d)
					}
				})
		}
	})
}

func (a *App) general(c *ui.Context, p *palette, s *profile.Settings) {
	part(c, p, "01", tr("General"), tr("How tsudoku looks, and when it opens."), func() {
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
		row(c, p, tr("Open at login"), tr("Starts in the menu bar, without a window."), func() {
			on := s.Login
			if ui.Switch(c, &on).Label(tr("Open at login")).Changed() {
				a.setLogin(on)
			}
		})
		if runtime.GOOS == "darwin" {
			row(c, p, tr("Speed in the menu bar"), tr("The download and upload rates beside the icon, while connected."), func() {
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
	part(c, p, "02", tr("Proxy"), tr("A SOCKS5 and HTTP proxy, on one port, for the apps that ask for one."), func() {
		row(c, p, tr("Port"), tr("The SOCKS5 and HTTP proxy's."), func() {
			underline(c, p, &d.port).Font(mono).Width(96).TextAlign(ui.End).
				Placeholder(strconv.Itoa(profile.DefaultPort)).Label(tr("Port"))
		})
		hint := tr("Other devices of this network may use the proxy.")
		if s.LAN && a.v.lanIP != "" {
			hint = tr("Other devices reach it at ") + net.JoinHostPort(a.v.lanIP, portOf(s))
		}
		row(c, p, tr("Local network"), hint, func() {
			on := s.LAN
			if ui.Switch(c, &on).Label(tr("Local network")).Changed() {
				s.LAN = on
				a.save()
				a.restart()
			}
		})
		row(c, p, tr("System proxy"), tr("Points the system's proxy here while connected; put back as it was after."), func() {
			on := s.Proxy
			if ui.Switch(c, &on).Label(tr("System proxy")).Changed() {
				a.setProxy(on)
			}
		})
	})
}

func (a *App) tunPrefs(c *ui.Context, p *palette, s *profile.Settings, d *prefs) {
	part(c, p, "03", tr("TUN & DNS"), tr("TUN takes every app's traffic, and answers DNS itself, so no query leaks."), func() {
		row(c, p, tr("TUN"), tr("Needs the administrator's password, asked here, once a connection."), func() {
			on := s.TUN
			if ui.Switch(c, &on).Label(tr("TUN")).Changed() {
				s.TUN = on
				a.save()
				a.restart()
			}
		})
		row(c, p, tr("Stack"), tr("Try System if the built-in one is slow on this computer."), func() {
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
		ui.Column(c).Padding(16, 0).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
			name(c, tr("DNS servers"), tr("For nodes without their own, asked over HTTPS through the node. None: AliDNS and DNSPod, Cloudflare, Google."))
			ui.TextArea(c, &d.dns).Lines(2, 6).Font(mono).FontSize(12).
				Placeholder("https://1.1.1.1/dns-query\nhttps://dns.google/dns-query").Label(tr("DNS servers"))
		})
	})
}

func (a *App) apiPrefs(c *ui.Context, p *palette, s *profile.Settings, d *prefs) {
	part(c, p, "04", tr("External API"), tr("mihomo's API, for dashboards and scripts. Off while no address is set."), func() {
		row(c, p, tr("Listen"), tr("An IP and a port. Beyond 127.0.0.1, it needs a secret."), func() {
			slot(c, func() {
				underline(c, p, &d.listen).Font(mono).Grow(1).Placeholder("127.0.0.1:9090").Label(tr("Listen"))
				ui.Box(c).Width(64)
			})
		})
		row(c, p, tr("Secret"), tr("Asked of every request, as a bearer token."), func() {
			slot(c, func() {
				in := underline(c, p, &d.secret).Font(mono).Grow(1).Label(tr("Secret"))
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
		row(c, p, tr("Dashboard"), tr("A dashboard's folder, served at /ui/."), func() {
			slot(c, func() {
				underline(c, p, &d.folder).Font(mono).Grow(1).Shrink(1).Placeholder(tr("None")).Label(tr("Dashboard")).SingleLine()
				if iconButton(c, p, "folder-open", tr("Choose…")) {
					a.chooseFolder(d)
				}
				ui.Box(c).Width(30)
			})
		})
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
	part(c, p, "06", tr("About"), "", func() {
		version := mygo.App.Version()
		if version == "" {
			version = "dev"
		}
		row(c, p, "tsudoku "+version, tr("Free software, under the GNU GPL, version 3."), nil)
		row(c, p, tr("Data"), filepath.Dir(a.path), func() {
			if ui.Button(c, tr("Show")).Clicked() {
				mygo.Shell.ShowItemInFolder(a.path)
			}
		})
	})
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

// part is a section of the settings: its number, name and gist to the
// left, its rows to the right.
func part(c *ui.Context, p *palette, n, title, gist string, rows func()) {
	ui.Row(c.Key(n)).Padding(28, 0, 8).Gap(32).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Width(188).Gap(8).Padding(16, 0, 0).Children(func() {
			ui.Text(c, n).Font(mono).FontSize(10).TextColor(p.accent)
			ui.Text(c, title).Font(serif).FontSize(24).LineHeight(1.05)
			if gist != "" {
				ui.Text(c, gist).FontSize(12).LineHeight(1.45).TextColor(p.muted)
			}
		})
		ui.Column(c).Grow(1).Basis(0).Children(rows)
	})
}

// row is a setting: its name and hint, and its control at the end.
func row(c *ui.Context, p *palette, title, hint string, control func()) {
	ui.Row(c.Key(title)).Padding(16, 0).Gap(24).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(p.faint).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).Children(func() { name(c, title, hint) })
		if control != nil {
			control()
		}
	})
}

// slot is the room of a typed setting's input and its buttons, the same
// in each row, so that the inputs line up.
func slot(c *ui.Context, f func()) {
	ui.Row(c).Width(280).Gap(4).AlignItems(ui.Center).Children(f)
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
	addrs, _ := net.InterfaceAddrs()
	fake := netip.MustParsePrefix("198.18.0.0/15")
	for _, ad := range addrs {
		pn, ok := ad.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(pn.IP)
		if ip = ip.Unmap(); ok && ip.Is4() && ip.IsPrivate() && !fake.Contains(ip) {
			return ip.String()
		}
	}
	return ""
}
