// Package profile keeps the nodes and settings of the desktop client: a
// node is a tsudoku client configuration, as cmd/tsudoku reads it, and
// travels as its tsudoku:// link.
package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Config is a tsudoku client configuration, field for field cmd/tsudoku's,
// less what only a server reads.
type Config struct {
	Listen      string  `json:"listen,omitempty"`
	PrivateKey  string  `json:"private-key,omitempty"`
	PaddingRate float64 `json:"padding-rate,omitempty"`
	UDP         string  `json:"udp"`             // native UDP: off, on or force
	HTTPHT      HTTPHT  `json:"httpht,omitzero"` // connect over httpht
	Log         string  `json:"log,omitempty"`   // error, warn, info or debug
	API         API     `json:"api,omitzero"`    // mihomo's API

	Server     string            `json:"server,omitempty"`      // host:port, or where to reach httpht.host
	ServerKey  string            `json:"server-key,omitempty"`  // the server's public key
	LowEntropy bool              `json:"low-entropy,omitempty"` // the session in the low-entropy layout
	Conns      int               `json:"conns,omitempty"`       // sessions in the pool
	Mode       string            `json:"mode,omitempty"`        // pac, global or direct
	Rules      []string          `json:"rules,omitempty"`       // lists and rules; absent: route.Default
	DNS        []string          `json:"dns,omitempty"`         // DoH servers; absent: doh.Servers
	Expose     map[string]string `json:"expose,omitempty"`      // name: host:port, served on the server's reverse port
}

type HTTPHT struct {
	Enable bool   `json:"enable,omitempty"`
	Host   string `json:"host,omitempty"` // URL prefix; absent: http://server
}

type API struct {
	Listen string `json:"listen,omitempty"`
	Secret string `json:"secret,omitempty"`
	UI     string `json:"ui,omitempty"` // a dashboard's directory, served at /ui/
}

// Defaults is what an absent field means.
func Defaults() Config { return Config{UDP: "on", Conns: 2} }

// Decode reads a configuration, refusing fields tsudoku does not know.
func Decode(b []byte) (Config, error) {
	cfg := Defaults()
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	err := d.Decode(&cfg)
	if e, ok := err.(*json.UnmarshalTypeError); ok && e.Field == "udp" {
		err = fmt.Errorf(`udp: "off", "on" or "force", not a %s`, e.Value)
	}
	if err == nil && cfg.ServerKey == "" {
		err = errors.New("server-key: required: this is not a client configuration")
	}
	return cfg, err
}

// ParseLink reads a link: the server key and private key as user and
// password, the server as host, every other field that differs from its
// default as a query parameter of the same name, a JSON value or, for
// strings, the bare string, and the node's name as the fragment.
//
//	tsudoku://SERVER-KEY:PRIVATE-KEY@example.com:443?udp=off#Tokyo
//
// A sudoku:// link is the same link.
func ParseLink(s string) (cfg Config, name string, err error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || !IsScheme(u.Scheme) || u.User == nil {
		return Config{}, "", errors.New("not a tsudoku://SERVER-KEY:PRIVATE-KEY@HOST:PORT link")
	}
	priv, _ := u.User.Password()
	m := map[string]json.RawMessage{}
	for k, v := range u.Query() {
		raw := []byte(v[0])
		if !json.Valid(raw) {
			raw, _ = json.Marshal(v[0])
		}
		m[k] = raw
	}
	m["server"], _ = json.Marshal(u.Host)
	m["server-key"], _ = json.Marshal(u.User.Username())
	m["private-key"], _ = json.Marshal(priv)
	b, _ := json.Marshal(m)
	cfg, err = Decode(b)
	return cfg, u.Fragment, err
}

// Schemes are those of a link, which the app opens: tsudoku, and sudoku,
// which means the same.
var Schemes = []string{"tsudoku", "sudoku"}

// IsScheme reports whether s is a link's scheme, in any case.
func IsScheme(s string) bool {
	for _, x := range Schemes {
		if strings.EqualFold(s, x) {
			return true
		}
	}
	return false
}

// Link returns the link of cfg, named name. What only this computer
// needs, the listen, API and log level, stays out of it.
func (cfg Config) Link(name string) string {
	var m, def map[string]json.RawMessage
	b, _ := json.Marshal(cfg)
	json.Unmarshal(b, &m)
	b, _ = json.Marshal(Defaults())
	json.Unmarshal(b, &def)
	q := url.Values{}
	for k, v := range m {
		switch k {
		case "server", "server-key", "private-key", "api", "listen", "log":
			continue
		}
		if bytes.Equal(v, def[k]) {
			continue
		}
		var s string
		if json.Unmarshal(v, &s) != nil || json.Valid([]byte(s)) {
			s = string(v)
		}
		q.Set(k, s)
	}
	u := url.URL{Scheme: "tsudoku", User: url.UserPassword(cfg.ServerKey, cfg.PrivateKey), Host: cfg.Server,
		RawQuery: q.Encode(), Fragment: name}
	return u.String()
}
