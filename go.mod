module github.com/SUDOKU-ASCII/tsudoku-client

go 1.27.3

toolchain go1.27.4

require (
	github.com/SUDOKU-ASCII/tsudoku v0.0.0-20261123131619-6b0464e8cc3a
	github.com/egoist/mygo v0.10.1-0.20261123085535-da81e0ca50f6
	github.com/sagernet/quic-go v0.61.0-sing-box-mod.14
	github.com/sagernet/sing v0.9.7-0.20261110095939-f545d0260412
	github.com/sagernet/sing-tun v0.9.7-0.20261117043832-294efeca1ba7
	go4.org/netipx v0.0.0-20260823151212-3075585bcbeb
	golang.org/x/net v0.63.0
	golang.org/x/sys v0.50.0
	rsc.io/qr v0.2.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/florianl/go-nfqueue/v2 v2.1.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/google/btree v1.1.3 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/klauspost/compress v1.20.5 // indirect
	github.com/mdlayher/netlink v1.11.2 // indirect
	github.com/mdlayher/socket v0.8.0 // indirect
	github.com/metacubex/utls v1.8.8 // indirect
	github.com/quic-go/qpack v0.6.0 // indirect
	github.com/sagernet/fswatch v0.1.2 // indirect
	github.com/sagernet/gvisor v0.0.0-20260727.0-sing-box-mod.3 // indirect
	github.com/sagernet/netlink v0.0.0-20261116064630-4ea47d5d44b1 // indirect
	github.com/sagernet/nftables v0.3.0-mod.4.0.20261114074246-0b310c3e010b // indirect
	github.com/sagernet/sing-quic v0.7.1 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	github.com/vishvananda/netns v0.0.5 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/exp v0.0.0-20261121134650-e1094eeca1b5 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
)

tool github.com/egoist/mygo/cmd/mygo

// Its tag of 2025 sorts above those of 2026, its date not being a number
// of the version: go get -u would take it, and sing-tun on macOS needs the
// later.
exclude github.com/sagernet/gvisor v0.0.0-20250811-sing-box-mod.1
