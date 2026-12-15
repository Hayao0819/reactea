package layout

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/Hayao0819/reactea/v2"
)

func TestFrameDecorationPreservesStyledContent(t *testing.T) {
	styles := []lipgloss.Style{
		lipgloss.NewStyle().Padding(1, 1, 0, 0),
		lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("6")).Padding(1, 2),
		lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Margin(1).Padding(1),
		lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Background(lipgloss.Color("2")).Bold(true).Padding(1),
		lipgloss.NewStyle().Underline(true).UnderlineSpaces(true).Padding(1),
		lipgloss.NewStyle().Transform(strings.ToUpper).Padding(1),
	}
	for index, style := range styles {
		for _, size := range [][2]int{{24, 10}, {8, 4}, {1, 1}} {
			text := "first"
			child := reactea.Func(func(*reactea.Ctx) string { return text })
			frame := Framed(style, child)
			app := reactea.New(frame, reactea.WithSize(size[0], size[1]))
			app.View()
			for _, next := range []string{"日本語\n\x1b[34mblue\x1b[0m", "👩‍💻 e\u0301\nxx", "last"} {
				text = next
				cached := app.View().Content
				fresh := reactea.New(Framed(style, child), reactea.WithSize(size[0], size[1])).View().Content
				if cached != fresh {
					t.Fatalf("cached decoration differs at %v: %q / %q", size, cached, fresh)
				}
				if size[0] > style.GetHorizontalFrameSize() && size[1] > style.GetVerticalFrameSize() {
					if w, h := lipgloss.Size(cached); w != size[0] || h != size[1] {
						t.Fatalf("style %d, text %q: size = %dx%d, want %v", index, text, w, h, size)
					}
				}
			}
		}
	}
}

func TestFrameStyleInvalidatesDecoration(t *testing.T) {
	frame := Framed(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), reactea.Text("value"))
	app := reactea.New(frame, reactea.WithSize(20, 6))
	first := app.View().Content
	frame.SetStyle(lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1))
	second := app.View().Content
	if first == second || !strings.Contains(second, "╭") {
		t.Fatalf("style change not rendered: %q", second)
	}
	frame.WhenFocused(lipgloss.NewStyle().Border(lipgloss.DoubleBorder()))
	third := app.View().Content
	if !strings.Contains(third, "╔") {
		t.Fatalf("focus style change not rendered: %q", third)
	}
}
