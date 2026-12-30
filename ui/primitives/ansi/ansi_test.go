package ansi

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestANSISpansInvalidExtendedColor(t *testing.T) {
	spans := Spans("\x1b[38;5;999mX\x1b[0mY", nil)
	var text strings.Builder
	for _, s := range spans {
		text.WriteString(s.Text)
		if s.Color == (ui.Color{}) {
			t.Fatalf("invalid color made text transparent: %+v", s)
		}
	}
	if text.String() != "XY" {
		t.Fatalf("text = %q, want %q", text.String(), "XY")
	}
}

func TestANSISpansParsesColors(t *testing.T) {
	spans := Spans("\x1b[31mred\x1b[0m plain\x1b[2J", nil)
	var got strings.Builder
	for _, s := range spans {
		got.WriteString(s.Text)
	}
	if got.String() != "red plain" {
		t.Fatalf("text = %q, want %q", got.String(), "red plain")
	}
	red := false
	for _, s := range spans {
		if s.Text == "red" && s.Color == Basic[1] {
			red = true
		}
	}
	if !red {
		t.Fatalf("red span not colored: %+v", spans)
	}
}

func TestANSISpansExtendedColors(t *testing.T) {
	spans := Spans("\x1b[38;5;196mX\x1b[0m\x1b[38;2;1;2;3mY\x1b[0m", nil)
	var got strings.Builder
	for _, s := range spans {
		got.WriteString(s.Text)
	}
	if got.String() != "XY" {
		t.Fatalf("text = %q", got.String())
	}
	var x, y bool
	for _, s := range spans {
		switch s.Text {
		case "X":
			x = s.Color == ui.RGB(255, 0, 0)
		case "Y":
			y = s.Color == ui.RGB(1, 2, 3)
		}
	}
	if !x || !y {
		t.Fatalf("extended colors not parsed: %+v", spans)
	}
}
