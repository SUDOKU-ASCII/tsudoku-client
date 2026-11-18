package core

import (
	"errors"
	"net/netip"
)

// The TUN's addresses. Its DNS address, the next one, is where the system
// is told to ask, and every query on port 53 is answered as if asked there.
var (
	tunNet4 = netip.MustParsePrefix("172.19.0.1/30")
	tunNet6 = netip.MustParsePrefix("fdfe:dcba:9876::1/126")
	tunDNS  = tunNet4.Addr().Next()
)

var errNoNetwork = errors.New("no network")
