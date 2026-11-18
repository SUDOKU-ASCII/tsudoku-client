// Package vpn runs the Android VpnService and watches the underlying
// network where netlink is unavailable. Elsewhere its calls report
// errors.ErrUnsupported, or do nothing.
package vpn

import (
	"errors"
	"net/netip"
)

// ErrCanceled is a VPN permission prompt declined by the user.
var ErrCanceled = errors.New("canceled")

// Options are what Android's VpnService.Builder establishes a TUN with.
type Options struct {
	Title     string
	MTU       uint32
	Addresses []netip.Prefix
	DNS       []netip.Addr
	Routes    []netip.Prefix
	AppMode   string   // "" (all), "bypass" or "only"
	Apps      []string // package names for AppMode
}

// AppInfo describes an installed Android application that uses the network.
type AppInfo struct {
	Package string `json:"pkg"`
	Name    string `json:"name"`
	System  bool   `json:"system"`
}

// UIState describes the client's live state for the Android notification
// and Quick Settings tile.
type UIState struct {
	Phase   string // "idle", "starting" or "running"
	Node    string // current node's display name, or ""
	HasNode bool
	Zh      bool
}
