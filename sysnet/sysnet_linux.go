//go:build linux && !android

package sysnet

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Linux has no one proxy setting: GNOME's, which GTK applications and
// Chromium read, and KDE's are set, where present. DNS is left to the
// TUN, whose routes take it.

type linuxProxy struct {
	Gnome map[string]string `json:"gnome,omitempty"` // key: GVariant text
	KDE   map[string]string `json:"kde,omitempty"`
}

var gnomeKeys = []string{"org.gnome.system.proxy mode", "org.gnome.system.proxy ignore-hosts",
	"org.gnome.system.proxy.http host", "org.gnome.system.proxy.http port",
	"org.gnome.system.proxy.https host", "org.gnome.system.proxy.https port",
	"org.gnome.system.proxy.socks host", "org.gnome.system.proxy.socks port"}

var kdeKeys = []string{"ProxyType", "httpProxy", "httpsProxy", "socksProxy", "NoProxyFor"}

func gsettings() bool { _, err := exec.LookPath("gsettings"); return err == nil }

// kwrite is KDE's configuration writer, if this is KDE.
func kwrite() string {
	if !strings.Contains(os.Getenv("XDG_CURRENT_DESKTOP"), "KDE") {
		return ""
	}
	for _, c := range []string{"kwriteconfig6", "kwriteconfig5"} {
		if _, err := exec.LookPath(c); err == nil {
			return c
		}
	}
	return ""
}

func run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

func proxySnapshot() (json.RawMessage, error) {
	var p linuxProxy
	if gsettings() {
		p.Gnome = map[string]string{}
		for _, k := range gnomeKeys {
			v, err := run("gsettings", append([]string{"get"}, strings.Fields(k)...)...)
			if err != nil {
				return nil, err
			}
			p.Gnome[k] = v
		}
	}
	if w := kwrite(); w != "" {
		p.KDE = map[string]string{}
		r := strings.Replace(w, "write", "read", 1)
		for _, k := range kdeKeys {
			p.KDE[k], _ = run(r, "--file", "kioslaverc", "--group", "Proxy Settings", "--key", k)
		}
	}
	if p.Gnome == nil && p.KDE == nil {
		return nil, ErrUnsupported
	}
	return json.Marshal(p)
}

func proxySet(host string, port int) error {
	var p linuxProxy
	if gsettings() {
		ps := strconv.Itoa(port)
		quoted := make([]string, len(bypass))
		for i, b := range bypass {
			quoted[i] = "'" + b + "'"
		}
		p.Gnome = map[string]string{"org.gnome.system.proxy mode": "'manual'",
			"org.gnome.system.proxy ignore-hosts": "[" + strings.Join(quoted, ", ") + "]",
			"org.gnome.system.proxy.http host":    "'" + host + "'", "org.gnome.system.proxy.http port": ps,
			"org.gnome.system.proxy.https host": "'" + host + "'", "org.gnome.system.proxy.https port": ps,
			"org.gnome.system.proxy.socks host": "'" + host + "'", "org.gnome.system.proxy.socks port": ps}
	}
	if kwrite() != "" {
		hp := host + " " + strconv.Itoa(port)
		p.KDE = map[string]string{"ProxyType": "1", "httpProxy": "http://" + hp, "httpsProxy": "http://" + hp,
			"socksProxy": "socks://" + hp, "NoProxyFor": strings.Join(bypass, ",")}
	}
	return writeProxy(p)
}

func proxyRestore(b json.RawMessage) error {
	var p linuxProxy
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	return writeProxy(p)
}

func writeProxy(p linuxProxy) error {
	var errs []error
	if p.Gnome != nil {
		// The mode last, once the rest is in place; or first, to turn it off.
		mode := p.Gnome["org.gnome.system.proxy mode"]
		keys := gnomeKeys[1:]
		if mode == "'manual'" {
			keys = append(keys, gnomeKeys[0])
		} else {
			keys = append([]string{gnomeKeys[0]}, keys...)
		}
		for _, k := range keys {
			if v, ok := p.Gnome[k]; ok && v != "" {
				_, err := run("gsettings", append(append([]string{"set"}, strings.Fields(k)...), v)...)
				errs = append(errs, err)
			}
		}
	}
	if w := kwrite(); p.KDE != nil && w != "" {
		for _, k := range kdeKeys {
			args := []string{"--file", "kioslaverc", "--group", "Proxy Settings", "--key", k}
			if v := p.KDE[k]; v != "" {
				args = append(args, v)
			} else {
				args = append(args, "--delete")
			}
			_, err := run(w, args...)
			errs = append(errs, err)
		}
		run("dbus-send", "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseSlaveConfiguration", "string:")
	}
	return errors.Join(errs...)
}

func dnsSnapshot() (json.RawMessage, error) { return nil, ErrUnsupported }
func dnsSet(string) error                   { return ErrUnsupported }
func dnsRestore(json.RawMessage) error      { return nil }
