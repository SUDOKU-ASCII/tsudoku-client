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
}
