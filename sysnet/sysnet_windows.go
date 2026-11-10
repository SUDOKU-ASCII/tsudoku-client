package sysnet

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Windows keeps the proxy in the user's WinINet settings, which browsers
// and most applications read; DNS is left to the TUN.

const internetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

type winProxy struct {
	Enable   uint32 `json:"enable"`
	Server   string `json:"server,omitempty"`
	Override string `json:"override,omitempty"`
}

func proxySnapshot() (json.RawMessage, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer k.Close()
	var p winProxy
	if v, _, err := k.GetIntegerValue("ProxyEnable"); err == nil {
		p.Enable = uint32(v)
	}
	p.Server, _, _ = k.GetStringValue("ProxyServer")
	p.Override, _, _ = k.GetStringValue("ProxyOverride")
	return json.Marshal(p)
}

func proxySet(host string, port int) error {
	var by []string
	for _, b := range bypass {
		if i := strings.IndexByte(b, '/'); i < 0 { // WinINet takes wildcards, not prefixes
			by = append(by, b)
		}
	}
	by = append(by, "10.*", "172.16.*", "192.168.*", "<local>")
	return writeProxy(winProxy{Enable: 1, Server: host + ":" + strconv.Itoa(port), Override: strings.Join(by, ";")})
}

func proxyRestore(b json.RawMessage) error {
	var p winProxy
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	return writeProxy(p)
}

func writeProxy(p winProxy) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	err = errors.Join(k.SetDWordValue("ProxyEnable", p.Enable), k.SetStringValue("ProxyServer", p.Server),
		k.SetStringValue("ProxyOverride", p.Override))
	// Applications already running are told to read the settings again.
	const settingsChanged, refresh = 39, 37
	setOption.Call(0, settingsChanged, 0, 0)
	setOption.Call(0, refresh, 0, 0)
	return err
}

var setOption = windows.NewLazySystemDLL("wininet.dll").NewProc("InternetSetOptionW")

func dnsSnapshot() (json.RawMessage, error) { return nil, ErrUnsupported }
func dnsSet(string) error                   { return ErrUnsupported }
func dnsRestore(json.RawMessage) error      { return nil }
