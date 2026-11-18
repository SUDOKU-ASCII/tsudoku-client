//go:build android

package launch

import (
	"errors"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/core"
	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
)

// Start runs a core in this process, first asking Android for VPN consent
// if it is to run a TUN.
func (la *Launcher) Start(st *ctl.Start) (*ctl.Conn, error) {
	if st.TUN {
		if err := vpn.Prepare(); err != nil {
			if errors.Is(err, vpn.ErrCanceled) {
				return nil, ErrCanceled
			}
			return nil, err
		}
	}
	if st.Tests == nil {
		title := st.Title
		if title == "" {
			title = st.Config.Server
		}
		if err := vpn.StartService(title); err != nil {
			return nil, err
		}
	}
	token := ctl.Token()
	ended := make(chan struct{})
	var why error
	go func() { why = core.Serve(la.l.Addr(), token); close(ended) }()
	c, err := la.l.Accept(token, time.Now().Add(startTimeout), ended)
	if err != nil {
		if st.Tests == nil {
			vpn.StopService()
		}
		select {
		case <-ended:
			return nil, why
		default:
			return nil, err
		}
	}
	if err := c.Send(st); err != nil {
		c.Close()
		if st.Tests == nil {
			vpn.StopService()
		}
		return nil, err
	}
	return c, nil
}

// StartRoot is Start: Android's VpnService needs no root.
func (la *Launcher) StartRoot(st *ctl.Start, _ []byte) (*ctl.Conn, error) {
	return la.Start(st)
}

// Elevated reports true on Android, where VpnService needs no elevation.
func Elevated() bool { return true }

const AsksPassword = false
