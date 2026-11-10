package gui

import (
	"strings"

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
	switch t {
	case "light":
		src = mygo.ThemeLight
	case "dark":
		src = mygo.ThemeDark
	}
	mygo.Theme.SetSource(src)
}

var zhs = map[string]string{
	"Could not restore the system's network settings: ": "无法恢复系统网络设置：",
	"Add a node to connect through.":                    "先添加一个节点再连接。",
	"Offline":                                           "未连接",
	"Connecting…":                                       "正在连接…",
	"Connected":                                         "已连接",
	"Connect":                                           "连接",
	"Disconnect":                                        "断开",
	"Node":                                              "节点",
	"Mode":                                              "模式",
	"Rule":                                              "规则",
	"Global":                                            "全局",
	"Direct":                                            "直连",
	"Open tsudoku":                                      "打开 tsudoku",
	"Quit":                                              "退出",
}
