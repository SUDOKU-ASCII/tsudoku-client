package core

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// farDNS resolves over DoH abroad, through the server: a name no rule
// routes may be one the user would not have a resolver in China see, and
// only once its address is found to be in China is it asked for there.
type farDNS struct {
	hc *http.Client
	mu sync.Mutex
	m  map[string]farEntry
}

type farEntry struct {
	ip      netip.Addr // invalid: none
	expires time.Time
}

var farServers = []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"}

const (
	farCache = 4096
	farTTL   = 10 * time.Minute
)

func newFarDNS(open func(string) (net.Conn, error)) *farDNS {
	t := &http.Transport{ForceAttemptHTTP2: true, MaxIdleConnsPerHost: 1, IdleConnTimeout: 2 * time.Minute,
		DialContext: func(_ context.Context, _, address string) (net.Conn, error) { return open(address) }}
	return &farDNS{hc: &http.Client{Transport: t, Timeout: 5 * time.Second}, m: make(map[string]farEntry)}
}

// lookup returns an IPv4 address of host, or an invalid one if there is
// none or no server answered.
func (f *farDNS) lookup(ctx context.Context, host string) netip.Addr {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	f.mu.Lock()
	e, ok := f.m[host]
	f.mu.Unlock()
	if ok && time.Now().Before(e.expires) {
		return e.ip
	}
	var err error
	for _, s := range farServers {
		if e.ip, err = f.query(ctx, s, host); err == nil {
			break
		}
	}
	if err != nil {
		return netip.Addr{} // not kept: the server may come back
	}
	f.mu.Lock()
	if len(f.m) >= farCache {
		clear(f.m)
	}
	f.m[host] = farEntry{e.ip, time.Now().Add(farTTL)}
	f.mu.Unlock()
	return e.ip
}

// ask forwards the query m, whose ID is 0, answering with the first
// server's answer.
func (f *farDNS) ask(ctx context.Context, m []byte) (resp []byte, err error) {
	for _, s := range farServers {
		if resp, err = f.post(ctx, s, m); err == nil || ctx.Err() != nil {
			break
		}
	}
	return resp, err
}

func (f *farDNS) post(ctx context.Context, server string, m []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server, bytes.NewReader(m))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := f.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("doh: " + resp.Status)
	}
	if len(body) < 12 {
		return nil, errors.New("doh: short answer")
	}
	return body, nil
}

func (f *farDNS) query(ctx context.Context, server, host string) (netip.Addr, error) {
	name, err := dnsmessage.NewName(host + ".")
	if err != nil {
		return netip.Addr{}, err
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{RecursionDesired: true})
	b.StartQuestions()
	b.Question(dnsmessage.Question{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET})
	msg, err := b.Finish()
	if err != nil {
		return netip.Addr{}, err
	}
	body, err := f.post(ctx, server, msg)
	if err != nil {
		return netip.Addr{}, err
	}
	var p dnsmessage.Parser
	h, err := p.Start(body)
	if err != nil {
		return netip.Addr{}, err
	}
	if h.RCode != dnsmessage.RCodeSuccess && h.RCode != dnsmessage.RCodeNameError {
		return netip.Addr{}, errors.New("doh: " + h.RCode.String())
	}
	p.SkipAllQuestions()
	for {
		rh, err := p.AnswerHeader()
		if err != nil {
			return netip.Addr{}, nil // none
		}
		if rh.Type != dnsmessage.TypeA {
			p.SkipAnswer()
			continue
		}
		a, err := p.AResource()
		if err != nil {
			return netip.Addr{}, nil
		}
		return netip.AddrFrom4(a.A), nil
	}
}
