package gui

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// snap renders view to a PNG in $SNAP, for looking at.
func snap(t *testing.T, name string, view func(*ui.Context), w, h int, dark bool) *ui.Tester {
	t.Helper()
	return snapAfter(t, name, view, w, h, dark, 0)
}

// snapAfter renders view once d has passed, its motion settled.
func snapAfter(t *testing.T, name string, view func(*ui.Context), w, h int, dark bool, d time.Duration) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: dark})
	tt.SetScale(2)
	tt.Frame()
	if d > 0 {
		tt.Advance(d)
		tt.Frame()
	}
	if dir := os.Getenv("SNAP"); dir != "" && name != "" {
		f, err := os.Create(dir + "/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
	return tt
}

func TestMain(m *testing.M) {
	if err := registerFonts(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestType(t *testing.T) {
	snap(t, "type", func(c *ui.Context) {
		p := look(c)
		ui.Column(c).Fill().Padding(32).Gap(14).Background(p.paper).Children(func() {
			label(c, "Status").TextColor(p.muted)
			display(c, "Connected.", 72)
			display(c, "Connecting…", 72).Italic()
			display(c, "已连接 数独", 56)
			figure(c, "↓ 12.4 MB/s", 28)
			for _, w := range []int{400, 500, 600, 700} {
				ui.Textf(c, "Geist %d — Tokyo · 103.21.4.8:443 · 连接", w).FontWeight(w).FontSize(15)
			}
			ui.Text(c, "tsudoku://Xk87sqxvH-zGh@example.com:443").Font(mono).FontSize(12).TextColor(p.muted)
			ui.Row(c).Gap(8).Children(func() {
				for _, n := range []string{"power", "globe", "server", "activity", "settings-2", "zap"} {
					ui.Icon(c, icon[n]).FontSize(18)
				}
			})
		})
	}, 640, 620, false)
}
