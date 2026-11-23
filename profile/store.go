package profile

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

// Store is what the desktop client keeps: its nodes and settings. It holds
// private keys, so its file is the user's alone (0600). No password is
// ever kept, here or elsewhere.
type Store struct {
	Nodes    []Node   `json:"nodes"`
	Current  string   `json:"current,omitempty"` // the ID of the node in use
	Settings Settings `json:"settings"`
}

// Node is a server to go through.
type Node struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Config Config `json:"config"`
}

// Settings apply whichever node is in use.
type Settings struct {
	Mode    string   `json:"mode,omitempty"`     // pac (""), global or direct
	TUN     bool     `json:"tun,omitempty"`      // capture all traffic
	Proxy   bool     `json:"proxy,omitempty"`    // set the system proxy
	Port    int      `json:"port,omitempty"`     // the SOCKS5 and HTTP proxy's; 0: 1080
	LAN     bool     `json:"lan,omitempty"`      // serve the proxy to the local network
	API     API      `json:"api,omitzero"`       // mihomo's API, for dashboards
	Log     string   `json:"log,omitempty"`      // error, warn, info ("") or debug
	Rules   []string `json:"rules,omitempty"`    // for nodes with none; absent: route.Default
	DNS     []string `json:"dns,omitempty"`      // for nodes with none; absent: doh.Servers
	Stack   string   `json:"stack,omitempty"`    // the TUN stack: go ("") or system
	Login   bool     `json:"login,omitempty"`    // open at login
	Lang    string   `json:"lang,omitempty"`     // en or zh; "": the system's
	Theme   string   `json:"theme,omitempty"`    // light or dark; "": the system's
	Skin    string   `json:"skin,omitempty"`     // the interface's design: mono, quiet, guofeng, neo, swiss; "": paper
	Speed   bool     `json:"speed,omitempty"`    // show the speed in the menu bar
	AppMode string   `json:"app-mode,omitempty"` // Android TUN: "" (all), "bypass" or "only"
	Apps    []string `json:"apps,omitempty"`     // Android package names bypassed or proxied
}

const DefaultPort = 1080

// Listen is the proxy's address.
func (s *Settings) Listen() string {
	host, port := "127.0.0.1", s.Port
	if s.LAN {
		host = "0.0.0.0"
	}
	if port == 0 {
		port = DefaultPort
	}
	return host + ":" + strconv.Itoa(port)
}

// Effective is the configuration n runs with under s.
func (s *Settings) Effective(n *Node) Config {
	cfg := n.Config
	cfg.Mode, cfg.Listen, cfg.Log, cfg.API = s.Mode, s.Listen(), s.Log, s.API
	if len(cfg.Rules) == 0 {
		cfg.Rules = s.Rules
	}
	if len(cfg.DNS) == 0 {
		cfg.DNS = s.DNS
	}
	return cfg
}

// Node returns the node of that ID, or nil.
func (st *Store) Node(id string) *Node {
	for i := range st.Nodes {
		if st.Nodes[i].ID == id {
			return &st.Nodes[i]
		}
	}
	return nil
}

// Add adds a node, naming it after its server if it has no name, and
// returns its ID.
func (st *Store) Add(name string, cfg Config) string {
	if name == "" {
		name = cfg.Server
	}
	b := make([]byte, 6)
	rand.Read(b)
	id := hex.EncodeToString(b)
	st.Nodes = append(st.Nodes, Node{ID: id, Name: name, Config: cfg})
	if st.Current == "" {
		st.Current = id
	}
	return id
}

// Path is the store's file: tsudoku/desktop.json in the user's
// configuration directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tsudoku", "desktop.json"), nil
}

// Load reads the store at path; a missing file is an empty store.
func Load(path string) (*Store, error) {
	st := &Store{}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if runtime.GOOS == "android" {
			st.Settings.TUN = true
		}
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	return st, json.Unmarshal(b, st)
}

// Save writes the store to path, whole or not at all.
func (st *Store) Save(path string) error {
	b, err := st.Marshal()
	if err != nil {
		return err
	}
	return WriteFile(path, b)
}

// Marshal is the store as its file holds it.
func (st *Store) Marshal() ([]byte, error) { return json.MarshalIndent(st, "", "  ") }

// WriteFile writes b to path through a temporary file, so that a crash
// leaves the old file or the new one, readable only by the user.
func WriteFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(f.Name(), 0o600)
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
