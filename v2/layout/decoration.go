package layout

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type frameDecoration struct {
	width, height int
	focused       bool
	natural       bool
	parts         []string
}

func (f *Frame) decorate(style lipgloss.Style, content string, width, height, innerWidth, innerHeight int, focused bool) (string, bool) {
	cached := f.decoration
	if cached == nil || cached.width != width || cached.height != height || cached.focused != focused {
		cached = &frameDecoration{width: width, height: height, focused: focused}
		f.decoration = cached
		if innerWidth <= 0 || innerHeight <= 0 || !plainFrame(style) {
			return "", false
		}
		cached.natural = narrowBorder(style.GetBorderStyle())
		marker := strings.Repeat("x", innerWidth)
		body := strings.TrimSuffix(strings.Repeat(marker+"\n", innerHeight), "\n")
		template := style.UnsetWidth().UnsetHeight().UnsetMaxWidth().UnsetMaxHeight().Render(body)
		parts := strings.Split(template, marker)
		if len(parts) != innerHeight+1 {
			return "", false
		}
		if w, h := lipgloss.Size(template); w != width || h != height {
			return "", false
		}
		cached.parts = parts
	}
	if cached.parts == nil {
		return "", false
	}
	var out strings.Builder
	out.Grow(len(content) + len(cached.parts)*16)
	i := 0
	for line := range strings.SplitSeq(content, "\n") {
		out.WriteString(cached.parts[i])
		out.WriteString(line)
		i++
	}
	out.WriteString(cached.parts[i])
	return out.String(), true
}

func narrowBorder(border lipgloss.Border) bool {
	for _, edge := range []string{border.Top, border.Bottom, border.Left, border.Right, border.TopLeft, border.TopRight, border.BottomLeft, border.BottomRight} {
		if lipgloss.Width(edge) > 1 {
			return false
		}
	}
	return true
}

func plainFrame(style lipgloss.Style) bool {
	_, foreground := style.GetForeground().(lipgloss.NoColor)
	_, background := style.GetBackground().(lipgloss.NoColor)
	_, underline := style.GetUnderlineColor().(lipgloss.NoColor)
	link, _ := style.GetHyperlink()
	return foreground && background && underline && link == "" && style.Value() == "" && style.GetTransform() == nil &&
		!style.GetBold() && !style.GetItalic() && !style.GetUnderline() && !style.GetStrikethrough() &&
		!style.GetReverse() && !style.GetBlink() && !style.GetFaint() && !style.GetInline() &&
		!style.GetUnderlineSpaces() && !style.GetStrikethroughSpaces()
}
