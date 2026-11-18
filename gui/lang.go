package gui

import (
	"strings"

	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
	"github.com/egoist/mygo"
)

// The interface is written in English and shown in Chinese where the
// user reads it: tr gives a message in the language chosen.

var zh bool

func setLang(l string) {
	if l == "" {
		if p := mygo.App.PreferredLanguages(); len(p) > 0 {
			l = p[0]
		}
	}
	zh = strings.HasPrefix(l, "zh")
}

func tr(s string) string {
	if zh {
		if t, ok := zhs[s]; ok {
			return t
		}
	}
	return s
}

func setTheme(t string) {
	src := mygo.ThemeSystem
	bar := mygo.BarStyleAuto
	switch t {
	case "light":
		src, bar = mygo.ThemeLight, mygo.BarStyleDark
	case "dark":
		src, bar = mygo.ThemeDark, mygo.BarStyleLight
	}
	mygo.Theme.SetSource(src)
	mygo.SystemBars.SetStyle(bar)
	vpn.SetTheme(t)
}
