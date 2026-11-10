package gui

import (
	"strconv"
	"time"
)

// rate is bytes a second as a figure of up to three digits and its unit.
func rate(b float64) (string, string) {
	n, i := scale(b)
	return n, [...]string{"B/s", "KB/s", "MB/s", "GB/s", "TB/s"}[i]
}

// size is bytes as a figure of up to three digits and its unit.
func size(b uint64) (string, string) {
	n, i := scale(float64(b))
	return n, [...]string{"B", "KB", "MB", "GB", "TB"}[i]
}

func scale(b float64) (string, int) {
	i := 0
	for b >= 1000 && i < 4 {
		b /= 1024
		i++
	}
	prec := 0
	if i > 0 && b < 10 {
		prec = 1
	}
	return strconv.FormatFloat(b, 'f', prec, 64), i
}

// clock is a duration as h:mm:ss, or m:ss under an hour.
func clock(d time.Duration) string {
	s := int(d.Seconds())
	h, m := s/3600, s/60%60
	pad := func(n int) string {
		if n < 10 {
			return "0" + strconv.Itoa(n)
		}
		return strconv.Itoa(n)
	}
	if h > 0 {
		return strconv.Itoa(h) + ":" + pad(m) + ":" + pad(s%60)
	}
	return strconv.Itoa(m) + ":" + pad(s%60)
}
