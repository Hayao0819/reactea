// Package render provides terminal display-cell fitting shared by containers.
package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Fit pads or trims content exactly to its component box.
func Fit(content string, width, height int) string {
	// Lipgloss treats zero maxima as unset, so zero-sized boxes produce their
	// empty output here.
	if width <= 0 || height <= 0 {
		return ""
	}

	exact := strings.Count(content, "\n")+1 == height
	if exact {
		for line := range strings.SplitSeq(content, "\n") {
			if lineWidth(line) != width {
				exact = false
				break
			}
		}
	}
	if exact {
		return content
	}

	return lipgloss.NewStyle().
		Width(width).Height(height).
		MaxWidth(width).MaxHeight(height).
		Render(content)
}

func lineWidth(line string) int {
	for _, r := range line {
		if r >= 0x80 && !(r >= 0x2500 && r <= 0x259f) && !(r >= 0x2800 && r <= 0x28ff) {
			return ansi.StringWidth(line)
		}
	}
	return ansi.StringWidthWc(line)
}

// Left fits one line to exactly width terminal cells. It trims by display width
// and pads any cell left after clipping a double-width character.
func Left(text string, width int) string {
	if width <= 0 {
		return ""
	}

	trimmed := Clip(text, width)

	if gap := width - lipgloss.Width(trimmed); gap > 0 {
		return trimmed + strings.Repeat(" ", gap)
	}

	return trimmed
}

// Right is Left against the other edge.
func Right(text string, width int) string {
	if width <= 0 {
		return ""
	}

	trimmed := Clip(text, width)

	if gap := width - lipgloss.Width(trimmed); gap > 0 {
		return strings.Repeat(" ", gap) + trimmed
	}

	return trimmed
}

// Clip trims one line and leaves a short one short.
func Clip(text string, width int) string {
	if width <= 0 {
		return ""
	}

	return lipgloss.NewStyle().MaxWidth(width).Render(text)
}

// Ellipsize is Clip that marks a trimmed line with an ellipsis.
func Ellipsize(text string, width int) string {
	if width <= 0 {
		return ""
	}

	return ansi.Truncate(text, width, "…")
}

// Sides puts left and right at the two edges of exactly width cells. When both
// do not fit, right is kept and left is trimmed.
func Sides(left, right string, width int) string {
	if width <= 0 {
		return ""
	}

	rightWidth := lipgloss.Width(right)
	if rightWidth == 0 {
		return Left(left, width)
	}

	if gap := width - lipgloss.Width(left) - rightWidth; gap >= 0 {
		return left + strings.Repeat(" ", gap) + right
	}

	if rightWidth >= width {
		return Right(right, width)
	}

	return Left(left, width-rightWidth-1) + " " + right
}

// SidesEllipsize is Sides with overflowing text ending in an ellipsis. A right
// side wider than width is trimmed in place; otherwise left is trimmed.
func SidesEllipsize(left, right string, width int) string {
	if width <= 0 {
		return ""
	}

	rightWidth := lipgloss.Width(right)
	if rightWidth == 0 {
		return Left(Ellipsize(left, width), width)
	}

	if rightWidth >= width {
		return Right(Ellipsize(right, width), width)
	}

	return Sides(Ellipsize(left, width-rightWidth-1), right, width)
}
