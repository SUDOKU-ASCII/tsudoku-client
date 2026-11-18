//go:build !darwin && !windows && (!linux || android)

package sysnet

import "encoding/json"

func proxySnapshot() (json.RawMessage, error) { return nil, ErrUnsupported }
func proxySet(string, int) error              { return ErrUnsupported }
func proxyRestore(json.RawMessage) error      { return nil }
func dnsSnapshot() (json.RawMessage, error)   { return nil, ErrUnsupported }
func dnsSet(string) error                     { return ErrUnsupported }
func dnsRestore(json.RawMessage) error        { return nil }
