// Package sysnet points the system at the client: its proxy settings at
// the client's listen and, on macOS with a TUN, its DNS at the TUN. What
// it changes it first saves to a file, and restores, even at the next
// launch after a crash.
package sysnet

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"runtime"
	"strconv"
	"sync"
)

// Manager changes the settings and keeps what they were.
type Manager struct {
	mu   sync.Mutex
	path string
	st   state
}

// state is what the settings were before we changed them.
type state struct {
	Proxy json.RawMessage `json:"proxy,omitempty"`
	DNS   json.RawMessage `json:"dns,omitempty"`
}

// ErrUnsupported is a setting this system does not have, or that is left
// to the TUN.
var ErrUnsupported = errors.New("not supported on this system")

// Open returns a manager keeping its state at path, first restoring what
// a previous run left changed.
func Open(path string) (*Manager, error) {
	m := &Manager{path: path}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &m.st)
		return m, m.Restore()
	}
	return m, nil
}

// SetProxy points the system's HTTP, HTTPS and SOCKS proxies at listen.
func (m *Manager) SetProxy(listen string) error {
	host, p, err := net.SplitHostPort(listen)
	if err != nil {
		return err
	}
	port, _ := strconv.Atoi(p)
	if ip := net.ParseIP(host); host == "" || ip != nil && ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.Proxy == nil {
		snap, err := proxySnapshot()
		if err != nil {
			return err
		}
		m.st.Proxy = snap
		if err := m.save(); err != nil {
			m.st.Proxy = nil
			return err
		}
	}
	return proxySet(host, port)
}

// SetDNS points the system's DNS at ip.
func (m *Manager) SetDNS(ip string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.DNS == nil {
		snap, err := dnsSnapshot()
		if err != nil {
			return err
		}
		m.st.DNS = snap
		if err := m.save(); err != nil {
			m.st.DNS = nil
			return err
		}
	}
	return dnsSet(ip)
}

// ClearProxy restores the proxy settings.
func (m *Manager) ClearProxy() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.Proxy == nil {
		return nil
	}
	err := proxyRestore(m.st.Proxy)
	m.st.Proxy = nil
	return errors.Join(err, m.save())
}

// ClearDNS restores the DNS settings.
func (m *Manager) ClearDNS() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.DNS == nil {
		return nil
	}
	err := dnsRestore(m.st.DNS)
	m.st.DNS = nil
	return errors.Join(err, m.save())
}

// Undo puts back what the state file at path, another process's, says was
// changed, its DNS first. The file is left to its owner, who restores
// again, to the same, as it opens it.
func Undo(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|oNoFollow, 0)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var st state
	if err := json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&st); err != nil {
		return err
	}
	if st.DNS != nil {
		err = dnsRestore(st.DNS)
	}
	// Linux keeps the proxy in the user's desktop settings, which root
	// can't reach as theirs: the client restores it as it opens next.
	if st.Proxy != nil && (runtime.GOOS != "linux" || os.Geteuid() != 0) {
		err = errors.Join(err, proxyRestore(st.Proxy))
	}
	return err
}

// Restore restores everything changed.
func (m *Manager) Restore() error {
	return errors.Join(m.ClearDNS(), m.ClearProxy())
}

// Path is the state file's.
func (m *Manager) Path() string { return m.path }

// Proxied reports whether the proxy settings are ours.
func (m *Manager) Proxied() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st.Proxy != nil
}

func (m *Manager) save() error {
	if m.st.Proxy == nil && m.st.DNS == nil {
		if err := os.Remove(m.path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	b, _ := json.Marshal(m.st)
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.path)
}

// bypass is what the proxy is not asked for: this machine and the local
// networks.
var bypass = []string{"localhost", "127.0.0.1", "::1", "*.local", "10.0.0.0/8", "172.16.0.0/12",
	"192.168.0.0/16", "169.254.0.0/16", "100.64.0.0/10", "fe80::/10", "fc00::/7"}
