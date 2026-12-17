package render_test

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/Hayao0819/reactea/v2/render"
)

func TestFittingCountsDisplayCellsNotBytes(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"ascii", "abc"},
		{"wide characters", "日本語"},
		{"styled text", lipgloss.NewStyle().Bold(true).Render("abc")},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			for _, width := range []int{1, 3, 8} {
				if got := lipgloss.Width(render.Left(test.text, width)); got != width {
					t.Errorf("Left(%q, %d) is %d cells wide", test.text, width, got)
				}

				if got := lipgloss.Width(render.Right(test.text, width)); got != width {
					t.Errorf("Right(%q, %d) is %d cells wide", test.text, width, got)
				}

				if got := lipgloss.Width(render.Clip(test.text, width)); got > width {
					t.Errorf("Clip(%q, %d) is %d cells wide", test.text, width, got)
				}
			}
		})
	}
}

func TestNoRoomRendersNothing(t *testing.T) {
	for _, width := range []int{0, -1} {
		if got := render.Left("abc", width); got != "" {
			t.Errorf("Left at width %d = %q", width, got)
		}

		if got := render.Clip("abc", width); got != "" {
			t.Errorf("Clip at width %d = %q", width, got)
		}
	}

	if got := render.Fit("abc", 0, 4); got != "" {
		t.Errorf("Fit with no width = %q", got)
	}
}

func TestFitHoldsBothAxes(t *testing.T) {
	fitted := render.Fit("a\nb", 5, 4)

	if width, height := lipgloss.Size(fitted); width != 5 || height != 4 {
		t.Errorf("Fit gave %dx%d, want 5x4", width, height)
	}
}

func TestEllipsizeMarksOnlyATrimmedLine(t *testing.T) {
	if got := render.Ellipsize("abcdef", 4); got != "abc…" {
		t.Errorf("Ellipsize trimmed to %q", got)
	}

	if got := render.Ellipsize("abc", 4); got != "abc" {
		t.Errorf("Ellipsize changed a short line to %q", got)
	}

	if got := lipgloss.Width(render.Ellipsize("日本語", 4)); got > 4 {
		t.Errorf("Ellipsize gave %d cells for 4", got)
	}
}

func TestSidesFillsExactlyTheWidth(t *testing.T) {
	cases := []struct {
		name        string
		left, right string
		width       int
		want        string
	}{
		{"both fit", "ab", "cd", 7, "ab   cd"},
		{"left is trimmed", "abcdef", "cd", 6, "abc cd"},
		{"right takes everything", "ab", "abcdef", 4, "abcd"},
		{"wide characters", "日本語", "x", 5, "日  x"},
		{"empty right at width", "abcde", "", 5, "abcde"},
		{"empty right trims left", "abcdef", "", 5, "abcde"},
		{"empty sides", "", "", 5, "     "},
		{"wide characters with empty right", "日本語", "", 4, "日本"},
		{"wide characters pad with empty right", "日本語", "", 3, "日 "},
		{"exact fit without gap", "abc", "de", 5, "abcde"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := render.Sides(test.left, test.right, test.width)

			if got != test.want {
				t.Errorf("Sides = %q, want %q", got, test.want)
			}

			if width := lipgloss.Width(got); width != test.width {
				t.Errorf("Sides is %d cells wide, want %d", width, test.width)
			}
		})
	}
}

func TestSidesEllipsizeFillsExactlyTheWidth(t *testing.T) {
	cases := []struct {
		name        string
		left, right string
		width       int
		want        string
	}{
		{"both fit", "ab", "cd", 7, "ab   cd"},
		{"left is trimmed", "abcdef", "cd", 6, "ab… cd"},
		{"empty right pads", "abc", "", 5, "abc  "},
		{"empty right trims", "abcdef", "", 5, "abcd…"},
		{"right takes everything", "a", "abcdef", 4, "abc…"},
		{"empty sides", "", "", 5, "     "},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := render.SidesEllipsize(test.left, test.right, test.width)

			if got != test.want {
				t.Errorf("SidesEllipsize = %q, want %q", got, test.want)
			}

			if width := lipgloss.Width(got); width != test.width {
				t.Errorf("SidesEllipsize is %d cells wide, want %d", width, test.width)
			}
		})
	}

	if got := lipgloss.Width(render.SidesEllipsize("a", "日本語", 4)); got != 4 {
		t.Errorf("wide right side is %d cells, want 4", got)
	}

	if got := render.SidesEllipsize("x", "y", 0); got != "" {
		t.Errorf("zero width gave %q", got)
	}
}
