package gui

import (
	"encoding/json"
	"os"
	"time"
)

// usage is the traffic of each hour, kept for keep: what the history page
// shows. It holds totals only, never what was visited.
type usage struct {
	path  string
	hours map[int64][2]uint64 // the hour's start, in Unix seconds: up, down
	dirty bool
}

const keep = 90 * 24 * time.Hour

func loadUsage(path string) *usage {
	u := &usage{path: path, hours: map[int64][2]uint64{}}
	if b, err := os.ReadFile(path); err == nil {
		var l [][3]uint64
		if json.Unmarshal(b, &l) == nil {
			for _, h := range l {
				u.hours[int64(h[0])] = [2]uint64{h[1], h[2]}
			}
		}
	}
	return u
}

func (u *usage) add(t time.Time, up, down uint64) {
	if up == 0 && down == 0 {
		return
	}
	h := t.Truncate(time.Hour).Unix()
	v := u.hours[h]
	v[0] += up
	v[1] += down
	u.hours[h], u.dirty = v, true
}

// encode returns the hours kept as [hour, up, down] triples, to be
// written to the file, or nil if they have not changed since.
func (u *usage) encode() []byte {
	if !u.dirty {
		return nil
	}
	old := time.Now().Add(-keep).Unix()
	l := make([][3]uint64, 0, len(u.hours))
	for h, v := range u.hours {
		if h < old {
			delete(u.hours, h)
			continue
		}
		l = append(l, [3]uint64{uint64(h), v[0], v[1]})
	}
	b, _ := json.Marshal(l)
	u.dirty = false
	return b
}

// span sums the traffic from from for n steps of step, in local time,
// into one total a step.
func (u *usage) span(from time.Time, step time.Duration, n int) [][2]uint64 {
	out := make([][2]uint64, n)
	end := from.Add(step * time.Duration(n))
	for h, v := range u.hours {
		t := time.Unix(h, 0)
		if t.Before(from) || !t.Before(end) {
			continue
		}
		i := int(t.Sub(from) / step)
		out[i][0] += v[0]
		out[i][1] += v[1]
	}
	return out
}

// days sums the traffic of the last n days, today last.
func (u *usage) days(now time.Time, n int) [][2]uint64 {
	y, m, d := now.Date()
	out := make([][2]uint64, n)
	for h, v := range u.hours {
		t := time.Unix(h, 0)
		ty, tm, td := t.Date()
		i := n - 1 - int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC))/(24*time.Hour))
		if i >= 0 && i < n {
			out[i][0] += v[0]
			out[i][1] += v[1]
		}
	}
	return out
}
