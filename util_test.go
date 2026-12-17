package reactea

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type testRendererProps struct {
	Label string
}

type namedPropRenderer func(testRendererProps, int, int) string

type namedProplessRenderer func(int, int) string

type namedDumbRenderer func() string

func TestRenderAny(t *testing.T) {
	t.Run("renderer", func(t *testing.T) {
		renderer := func(struct{}, int, int) string {
			return "working"
		}

		if result := RenderAny(renderer, struct{}{}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("definedRenderer", func(t *testing.T) {
		var renderer Renderer[testRendererProps] = func(props testRendererProps, width, height int) string {
			return props.Label
		}

		if result := RenderAny(renderer, testRendererProps{Label: "working"}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedPropRenderer", func(t *testing.T) {
		renderer := namedPropRenderer(func(props testRendererProps, width, height int) string {
			return props.Label
		})

		if result := RenderAny(renderer, testRendererProps{Label: "working"}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("proplessRenderer", func(t *testing.T) {
		proplessRenderer := func(int, int) string {
			return "working"
		}

		if result := RenderAny(proplessRenderer, struct{}{}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedProplessRenderer", func(t *testing.T) {
		renderer := namedProplessRenderer(func(width, height int) string {
			return "working"
		})

		if result := RenderAny(renderer, struct{}{}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("dumbRenderer", func(t *testing.T) {
		dumbRenderer := func() string {
			return "working"
		}

		if result := RenderAny(dumbRenderer, struct{}{}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedDumbRenderer", func(t *testing.T) {
		renderer := namedDumbRenderer(func() string {
			return "working"
		})

		if result := RenderAny(renderer, struct{}{}, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})
}

func TestRenderDumb(t *testing.T) {
	t.Run("proplessRenderer", func(t *testing.T) {
		renderer := func(width, height int) string {
			return "working"
		}

		if result := RenderDumb(renderer, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedProplessRenderer", func(t *testing.T) {
		renderer := namedProplessRenderer(func(width, height int) string {
			return "working"
		})

		if result := RenderDumb(renderer, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("dumbRenderer", func(t *testing.T) {
		renderer := func() string {
			return "working"
		}

		if result := RenderDumb(renderer, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedDumbRenderer", func(t *testing.T) {
		renderer := namedDumbRenderer(func() string {
			return "working"
		})

		if result := RenderDumb(renderer, 1, 1); result != "working" {
			t.Errorf("invalid result, expected \"working\", got \"%s\"", result)
		}
	})
}

func TestPropfulToLess(t *testing.T) {
	t.Run("renderer", func(t *testing.T) {
		renderer := func(struct{}, int, int) string {
			return "working"
		}

		proplessRenderer := PropfulToLess(renderer, struct{}{})

		if result := proplessRenderer(1, 1); result != "working" {
			t.Errorf("wrapped value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("definedRenderer", func(t *testing.T) {
		var renderer Renderer[testRendererProps] = func(props testRendererProps, width, height int) string {
			return props.Label
		}

		proplessRenderer := PropfulToLess(renderer, testRendererProps{Label: "working"})

		if result := proplessRenderer(1, 1); result != "working" {
			t.Errorf("wrapped value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedPropRenderer", func(t *testing.T) {
		renderer := namedPropRenderer(func(props testRendererProps, width, height int) string {
			return props.Label
		})

		proplessRenderer := PropfulToLess(Renderer[testRendererProps](renderer), testRendererProps{Label: "working"})

		if result := proplessRenderer(1, 1); result != "working" {
			t.Errorf("wrapped value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})
}

func TestComponentify(t *testing.T) {
	t.Run("renderer", func(t *testing.T) {
		renderer := func(struct{}, int, int) string {
			return "working"
		}

		if result := Componentify(renderer, struct{}{}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("definedRenderer", func(t *testing.T) {
		var renderer Renderer[testRendererProps] = func(props testRendererProps, width, height int) string {
			return props.Label
		}

		if result := Componentify(renderer, testRendererProps{Label: "working"}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedPropRenderer", func(t *testing.T) {
		renderer := namedPropRenderer(func(props testRendererProps, width, height int) string {
			return props.Label
		})

		if result := Componentify(renderer, testRendererProps{Label: "working"}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("proplessRenderer", func(t *testing.T) {
		proplessRenderer := func(int, int) string {
			return "working"
		}

		if result := Componentify(proplessRenderer, struct{}{}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedProplessRenderer", func(t *testing.T) {
		renderer := namedProplessRenderer(func(width, height int) string {
			return "working"
		})

		if result := Componentify(renderer, struct{}{}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("dumbRenderer", func(t *testing.T) {
		dumbRenderer := func() string {
			return "working"
		}

		if result := Componentify(dumbRenderer, struct{}{}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})

	t.Run("namedDumbRenderer", func(t *testing.T) {
		renderer := namedDumbRenderer(func() string {
			return "working"
		})

		if result := Componentify(renderer, struct{}{}).Render(1, 1); result != "working" {
			t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
		}
	})
}

func TestComponentifyDumb(t *testing.T) {
	cases := []struct {
		name     string
		renderer any
	}{
		{
			name: "proplessRenderer",
			renderer: func(int, int) string {
				return "working"
			},
		},
		{
			name: "namedProplessRenderer",
			renderer: namedProplessRenderer(func(int, int) string {
				return "working"
			}),
		},
		{
			name: "dumbRenderer",
			renderer: func() string {
				return "working"
			},
		},
		{
			name: "namedDumbRenderer",
			renderer: namedDumbRenderer(func() string {
				return "working"
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var component Component
			switch renderer := tc.renderer.(type) {
			case func(int, int) string:
				component = ComponentifyDumb(renderer)
			case namedProplessRenderer:
				component = ComponentifyDumb(renderer)
			case func() string:
				component = ComponentifyDumb(renderer)
			case namedDumbRenderer:
				component = ComponentifyDumb(renderer)
			default:
				t.Fatalf("unexpected renderer type %T", tc.renderer)
			}

			if result := component.Render(1, 1); result != "working" {
				t.Errorf("transformed value doesn't render correctly, expected \"working\", got \"%s\"", result)
			}
		})
	}
}

type reactifiedTestModel struct {
	value string
}

func (m *reactifiedTestModel) Init() tea.Cmd { return nil }

func (m *reactifiedTestModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if next, ok := msg.(string); ok {
		m.value = next
	}
	return m, func() tea.Msg { return nextMessage{} }
}

func (m *reactifiedTestModel) View() string { return m.value }

type nextMessage struct{}

type reactifiedWrongModel struct{}

func (m *reactifiedWrongModel) Init() tea.Cmd { return nil }

func (m *reactifiedWrongModel) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }

func (m *reactifiedWrongModel) View() string { return "" }

type reactifiedSwitchingModel struct {
	wrong bool
}

func (m *reactifiedSwitchingModel) Init() tea.Cmd { return nil }

func (m *reactifiedSwitchingModel) Update(tea.Msg) (tea.Model, tea.Cmd) {
	if m.wrong {
		return &reactifiedWrongModel{}, nil
	}
	return m, nil
}

func (m *reactifiedSwitchingModel) View() string { return "" }

func TestReactified(t *testing.T) {
	model := &reactifiedTestModel{value: "initial"}
	component := &Reactified[*reactifiedTestModel]{Model: model}

	if cmd := component.Init(); cmd != nil {
		t.Errorf("expected nil init cmd, got %T", cmd)
	}

	if result := component.Render(1, 1); result != "initial" {
		t.Errorf("expected current model view \"initial\", got %q", result)
	}

	cmd := component.Update("updated")
	if cmd == nil {
		t.Fatalf("expected update command to be forwarded")
	}
	if _, ok := cmd().(nextMessage); !ok {
		t.Errorf("expected update command from model, got unexpected message")
	}

	if component.Model != model || component.Model.value != "updated" {
		t.Errorf("expected model to be updated in place")
	}
	if result := component.Render(1, 1); result != "updated" {
		t.Errorf("expected updated model view \"updated\", got %q", result)
	}

	component.Destroy()
}

func TestReactifiedUpdatePanicsOnWrongModelType(t *testing.T) {
	component := &Reactified[*reactifiedSwitchingModel]{
		Model: &reactifiedSwitchingModel{wrong: true},
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic when update returns a different model type")
		}
		if message, ok := r.(string); !ok || !strings.Contains(message, "expected") {
			t.Errorf("expected clear panic message mentioning expected type, got %v", r)
		}
	}()

	component.Update(nil)
}
