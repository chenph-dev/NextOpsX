package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"nextopsx/ui/primitives/markdown"
	"nextopsx/ui/theme"
)

func TestViewTableRenders(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		markdown.View(c, "| 指标 | 数值 |\n|---|---|\n| CPU | 12% |")
	}, 1000, 900)
	for _, want := range []string{"指标", "数值", "CPU", "12%"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestViewLightThemeUsesPrimaryTextColor(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, theme.ModeLight, 100)
		t := c.Theme()
		ui.Column(c).Background(t.Surface).Padding(8).Children(func() {
			// ASCII text so the test does not depend on CJK fonts being
			// installed on the CI runner: glyphs must actually rasterize.
			markdown.View(c, "Disk usage result:\n\n| Filesystem | Size |\n|---|---|\n| /dev/vda3 | 197G |")
		})
	}, 800, 400)
	r, ok := tt.Find("Disk usage result:")
	if !ok {
		t.Fatalf("message text missing: %q", tt.Texts())
	}
	img := tt.Image()
	minLum := uint32(1 << 30)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			lum := (uint32(c.R)*3 + uint32(c.G)*6 + uint32(c.B)) / 10
			if lum < minLum {
				minLum = lum
			}
		}
	}
	if minLum > 110 {
		t.Fatalf("light theme markdown text too faint: darkest pixel luminance %d", minLum)
	}
}
