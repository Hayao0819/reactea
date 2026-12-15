package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestLineWidthMatchesGraphemeWidths(t *testing.T) {
	samples := []string{"plain ASCII", "\x1b[31mred\x1b[0m", "e\u0301", "日本語", "👩‍💻", "🏳️‍🌈", "1️⃣", "a\r\nb", string([]byte{0xff}), "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"}
	for r := rune(0x2500); r <= 0x28ff; r++ {
		samples = append(samples, "a"+string(r)+"b", string(r)+"\u0301", string(r)+"\ufe0f")
	}
	for _, s := range samples {
		if got, want := lineWidth(s), ansi.StringWidth(s); got != want {
			t.Fatalf("width(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestFitPadsEveryRow(t *testing.T) {
	for _, input := range []string{"abc\nx", "日本\na", "\x1b[31mabc\x1b[0m\nx", "👩‍💻a\ne\u0301"} {
		fitted := Fit(input, 4, 2)
		lines := strings.Split(fitted, "\n")
		if len(lines) != 2 {
			t.Fatalf("rows = %q", fitted)
		}
		for _, line := range lines {
			if got := ansi.StringWidth(line); got != 4 {
				t.Fatalf("row %q width = %d", line, got)
			}
		}
	}
}
