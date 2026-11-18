//go:build !android

package vpn

import (
	"errors"
	"net/netip"
)

func Prepare() error                    { return nil }
func StartService(title string) error   { return nil }
func StopService()                      {}
func Open(Options) (int, error)         { return 0, errors.ErrUnsupported }
func DNSServers() []netip.Addr          { return nil }
func HasIPv6() bool                     { return false }
func LANIP() string                     { return "" }
func OnNetworkChange(func(bool)) func() { return func() {} }
func OnRevoke(func()) func()            { return func() {} }
func OnTileToggle(func()) func()        { return func() {} }
func OnAlwaysOnConnect(func()) func()   { return func() {} }
func InstalledApps() ([]AppInfo, error) { return nil, nil }
func SyncUIState(UIState)               {}
func SetTheme(string)                   {}
func FrameShown()                       {}
