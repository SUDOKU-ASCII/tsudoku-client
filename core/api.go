package core

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/websocket"

	"github.com/SUDOKU-ASCII/tsudoku/route"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
)

// external is the API served to dashboards: tsudoku's, its log level ours
// and its changes told to the client, and with a TUN, the TUN's
// connections joined to its proxy's.
func (e *engine) external() http.Handler {
	m := http.NewServeMux()
	m.Handle("/", e.h)
	m.HandleFunc("GET /configs", func(w http.ResponseWriter, r *http.Request) {
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, r)
		var c map[string]any
		if json.Unmarshal(rec.Body.Bytes(), &c) != nil {
			w.WriteHeader(rec.Code)
			w.Write(rec.Body.Bytes())
			return
		}
		c["log-level"] = levelNames[logWant.Load()]
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(c)
	})
	m.HandleFunc("PATCH /configs", e.patchConfigs)
	if e.flows == nil {
		return m
	}
	m.HandleFunc("GET /connections", func(w http.ResponseWriter, r *http.Request) {
		if !isWebSocket(r) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(e.snapshot())
			return
		}
		stream(w, r, func(ctx context.Context, send func(any) error) {
			every(ctx, interval(r), send, e.snapshot)
		})
	})
	m.HandleFunc("DELETE /connections", func(w http.ResponseWriter, _ *http.Request) {
		e.closeConn("*")
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("DELETE /connections/{id}", func(w http.ResponseWriter, r *http.Request) {
		e.closeConn(r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("GET /traffic", func(w http.ResponseWriter, r *http.Request) {
		stream(w, r, func(ctx context.Context, send func(any) error) {
			up, down := e.totals()
			every(ctx, time.Second, send, func() any {
				u, d := e.totals()
				m := map[string]uint64{"up": u - up, "down": d - down, "upTotal": u, "downTotal": d}
				up, down = u, d
				return m
			})
		})
	})
	return m
}

// patchConfigs changes the mode, by tsudoku, and the log level, ours, and
// tells the client of both, as if it had changed them.
func (e *engine) patchConfigs(w http.ResponseWriter, r *http.Request) {
	var p map[string]any
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&p) != nil {
		fail(w, http.StatusBadRequest, "Body invalid")
		return
	}
	level, _ := p["log-level"].(string)
	delete(p, "log-level")
	if level != "" {
		if level = strings.ToLower(level); level == "silent" {
			level = "error"
		}
		if level = levelName(level); level == "" {
			fail(w, http.StatusBadRequest, "log-level: error, warning, info or debug")
			return
		}
	}
	b, _ := json.Marshal(p)
	r.Body = io.NopCloser(bytes.NewReader(b))
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	if rec.Code/100 != 2 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
		return
	}
	ev := ctl.Event{Level: level}
	if _, ok := p["mode"]; ok {
		ev.Mode = e.rt.Mode()
	}
	if level != "" {
		e.setLevel(level)
	}
	if ev.Mode != "" || ev.Level != "" {
		tell(ev)
	}
	w.WriteHeader(http.StatusNoContent)
}

func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"message": msg})
}

// snapshot is tsudoku's /connections, with the TUN's flows in its form.
func (e *engine) snapshot() any {
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/connections", nil))
	var s struct {
		Up     uint64            `json:"uploadTotal"`
		Down   uint64            `json:"downloadTotal"`
		Conns  []json.RawMessage `json:"connections"`
		Memory uint64            `json:"memory"`
	}
	json.Unmarshal(rec.Body.Bytes(), &s)
	conns := make([]any, 0, len(s.Conns))
	for _, c := range s.Conns {
		conns = append(conns, c)
	}
	global := e.rt.Mode() == "global"
	for _, f := range e.flows.list() {
		src, sport := "", ""
		if f.Source.IsValid() {
			src, sport = f.Source.Addr().String(), strconv.Itoa(int(f.Source.Port()))
		}
		rule, payload := "RuleSet", f.Rule
		switch f.Rule {
		case "":
			rule = "Match"
		case "local":
			rule, payload = "Local", ""
		}
		chains := []string{[...]string{route.Reject: "REJECT", route.Proxy: e.cfg.Server, route.Direct: "DIRECT"}[f.Action]}
		if f.Rule == "" && global {
			chains = append(chains, "GLOBAL")
		}
		conns = append(conns, map[string]any{
			"id": f.ID,
			"metadata": map[string]string{"network": f.Network, "type": "Tun", "sourceIP": src, "sourcePort": sport,
				"destinationIP": ipString(f.IP), "destinationPort": strconv.Itoa(int(f.Port)),
				"inboundIP": "", "inboundPort": "", "inboundName": "tun", "host": f.Host, "dnsMode": "fake-ip",
				"process": "", "processPath": "", "specialRules": "", "sniffHost": ""},
			"upload": f.up.Load(), "download": f.down.Load(), "start": f.Start,
			"chains": chains, "rule": rule, "rulePayload": payload,
		})
	}
	u, d := e.flows.totals()
	return map[string]any{"uploadTotal": s.Up + u, "downloadTotal": s.Down + d, "connections": conns, "memory": s.Memory}
}

func isWebSocket(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

// stream runs run, which sends values until ctx ends or a send fails, as
// WebSocket messages if r asks for a WebSocket, else as JSON lines: as
// tsudoku's API streams.
func stream(w http.ResponseWriter, r *http.Request, run func(ctx context.Context, send func(any) error)) {
	if isWebSocket(r) {
		websocket.Server{Handler: func(ws *websocket.Conn) {
			ctx, cancel := context.WithCancel(r.Context())
			defer cancel()
			go func() { // until the client closes
				var b [512]byte
				for {
					if _, err := ws.Read(b[:]); err != nil {
						cancel()
						return
					}
				}
			}()
			run(ctx, func(v any) error { return websocket.JSON.Send(ws, v) })
		}}.ServeHTTP(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	rc := http.NewResponseController(w)
	enc := json.NewEncoder(w)
	run(r.Context(), func(v any) error {
		if err := enc.Encode(v); err != nil {
			return err
		}
		return rc.Flush()
	})
}

// every sends next() now, then every d, until ctx ends or a send fails.
func every(ctx context.Context, d time.Duration, send func(any) error, next func() any) {
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		if send(next()) != nil {
			return
		}
		select {
		case <-t.C:
		case <-ctx.Done():
			return
		}
	}
}

// interval is the ?interval= in milliseconds, by default a second.
func interval(r *http.Request) time.Duration {
	ms, _ := strconv.Atoi(r.URL.Query().Get("interval"))
	if ms <= 0 {
		return time.Second
	}
	return max(time.Duration(ms)*time.Millisecond, 100*time.Millisecond)
}
