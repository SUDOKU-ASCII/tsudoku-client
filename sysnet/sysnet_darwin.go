package sysnet

import (
	"encoding/json"
	"errors"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// macOS keeps the settings per network service, set with networksetup.

const networksetup = "/usr/sbin/networksetup"

func ns(args ...string) (string, error) {
	out, err := exec.Command(networksetup, args...).CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		if s == "" {
			s = err.Error()
		}
		return "", errors.New(s)
	}
	return s, nil
}

// services are the enabled network services.
func services() ([]string, error) {
	out, err := ns("-listallnetworkservices")
	if err != nil {
		return nil, err
	}
	var l []string
	for i, s := range strings.Split(out, "\n") {
		if i > 0 && s != "" && !strings.HasPrefix(s, "*") {
			l = append(l, s)
		}
	}
	return l, nil
}

// each runs f for every service at once, networksetup being slow.
func each[T any](f func(svc string) (T, error)) (map[string]T, error) {
	svcs, err := services()
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	m := make(map[string]T, len(svcs))
	var errs []error
	for _, svc := range svcs {
		wg.Go(func() {
			v, err := f(svc)
			mu.Lock()
			if err != nil {
				errs = append(errs, errors.New(svc+": "+err.Error()))
			} else {
				m[svc] = v
			}
			mu.Unlock()
		})
	}
	wg.Wait()
	return m, errors.Join(errs...)
}

type proxy struct {
	On     bool   `json:"on,omitempty"`
	Server string `json:"server,omitempty"`
	Port   int    `json:"port,omitempty"`
}

type service struct {
	Web    proxy    `json:"web"`
	Secure proxy    `json:"secure"`
	Socks  proxy    `json:"socks"`
	Bypass []string `json:"bypass,omitempty"`
}

var kinds = [...]string{"webproxy", "securewebproxy", "socksfirewallproxy"}

func (s *service) proxies() [3]*proxy { return [3]*proxy{&s.Web, &s.Secure, &s.Socks} }

func getProxy(svc, kind string) (p proxy, err error) {
	out, err := ns("-get"+kind, svc)
	for l := range strings.SplitSeq(out, "\n") {
		k, v, _ := strings.Cut(l, ": ")
		switch k {
		case "Enabled":
			p.On = v == "Yes"
		case "Server":
			p.Server = v
		case "Port":
			p.Port, _ = strconv.Atoi(v)
		}
	}
	return p, err
}

// list is networksetup's list of values, one a line, or none if it says
// there aren't any.
func list(out string) []string {
	if out == "" || strings.HasPrefix(out, "There aren't any") {
		return nil
	}
	return strings.Split(out, "\n")
}

func proxySnapshot() (json.RawMessage, error) {
	m, err := each(func(svc string) (s service, err error) {
		for i, p := range s.proxies() {
			if *p, err = getProxy(svc, kinds[i]); err != nil {
				return s, err
			}
		}
		out, err := ns("-getproxybypassdomains", svc)
		s.Bypass = list(out)
		return s, err
	})
	if err != nil {
		return nil, err
	}
	return json.Marshal(m)
}

func proxySet(host string, port int) error {
	_, err := each(func(svc string) (struct{}, error) {
		for _, k := range kinds {
			if _, err := ns("-set"+k, svc, host, strconv.Itoa(port)); err != nil {
				return struct{}{}, err
			}
		}
		_, err := ns(append([]string{"-setproxybypassdomains", svc}, bypass...)...)
		return struct{}{}, err
	})
	return err
}

func proxyRestore(b json.RawMessage) error {
	var m map[string]service
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	var errs []error
	var mu sync.Mutex
	var wg sync.WaitGroup
	for svc, s := range m {
		wg.Go(func() {
			err := restoreService(svc, &s)
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

func restoreService(svc string, s *service) error {
	for i, p := range s.proxies() {
		k := kinds[i]
		if p.Server != "" {
			if _, err := ns("-set"+k, svc, p.Server, strconv.Itoa(p.Port)); err != nil {
				return err
			}
		}
		if !p.On || p.Server == "" {
			if _, err := ns("-set"+k+"state", svc, "off"); err != nil {
				return err
			}
		}
	}
	by := s.Bypass
	if len(by) == 0 {
		by = []string{"Empty"}
	}
	_, err := ns(append([]string{"-setproxybypassdomains", svc}, by...)...)
	return err
}

func dnsSnapshot() (json.RawMessage, error) {
	m, err := each(func(svc string) ([]string, error) {
		out, err := ns("-getdnsservers", svc)
		var l []string
		for _, s := range list(out) {
			if _, err := netip.ParseAddr(s); err == nil {
				l = append(l, s)
			}
		}
		return l, err
	})
	if err != nil {
		return nil, err
	}
	return json.Marshal(m)
}

func dnsSet(ip string) error {
	_, err := each(func(svc string) (struct{}, error) {
		_, err := ns("-setdnsservers", svc, ip)
		return struct{}{}, err
	})
	return err
}

func dnsRestore(b json.RawMessage) error {
	var m map[string][]string
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	var errs []error
	var mu sync.Mutex
	var wg sync.WaitGroup
	for svc, l := range m {
		if len(l) == 0 {
			l = []string{"Empty"}
		}
		wg.Go(func() {
			_, err := ns(append([]string{"-setdnsservers", svc}, l...)...)
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
