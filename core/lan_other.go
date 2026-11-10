//go:build !darwin && !linux && !windows

package core

import "net/netip"

func localServers(string) []netip.Addr { return nil }
