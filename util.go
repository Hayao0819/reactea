package reactea

import (
	"fmt"
	"reflect"

	tea "github.com/charmbracelet/bubbletea"
)

type RerenderMsg struct{}

// Utility tea.Cmd for requesting rerender
func Rerender() tea.Msg {
	return RerenderMsg{}
}

// Renders all AnyRenderers in one function
//
// Note: If you are using ProplessRenderer/DumbRenderer just pass
// reactea.NoProps{} or struct{}{}
//
// Note: Using named return type for 100% coverage
func RenderAny[TProps any, TRenderer AnyRenderer[TProps]](renderer TRenderer, props TProps, width, height int) (result string) {
	switch renderer := any(renderer).(type) {
	case func(TProps, int, int) string:
		result = renderer(props, width, height)
	case Renderer[TProps]:
		result = renderer(props, width, height)
	case ProplessRenderer:
		result = renderer(width, height)
	case DumbRenderer:
		result = renderer()
	default:
		result = renderReflect(renderer, props, width, height)
	}

	return
}

// Handles rendering of all AnyProplessRenderers in one function
//
// Note: Using named return type for 100% coverage
func RenderDumb[TRenderer AnyProplessRenderer](renderer TRenderer, width, height int) (result string) {
	switch renderer := any(renderer).(type) {
	case ProplessRenderer:
		result = renderer(width, height)
	case DumbRenderer:
		result = renderer()
	default:
		result = renderReflect(renderer, struct{}{}, width, height)
	}

	return
}

// reflect fallback for named function types, which cannot be matched by a
// type switch against their unnamed underlying function type.
func renderReflect(renderer any, props any, width, height int) (result string) {
	value := reflect.ValueOf(renderer)
	if value.Kind() != reflect.Func {
		return ""
	}

	args := make([]reflect.Value, 0, 3)
	switch value.Type().NumIn() {
	case 0:
	case 2:
		args = append(args, reflect.ValueOf(width), reflect.ValueOf(height))
	case 3:
		prop := reflect.ValueOf(props)
		propType := value.Type().In(0)
		if !prop.IsValid() {
			prop = reflect.Zero(propType)
		} else if !prop.Type().AssignableTo(propType) {
			if !prop.Type().ConvertibleTo(propType) {
				return ""
			}
			prop = prop.Convert(propType)
		}
		args = append(args, prop, reflect.ValueOf(width), reflect.ValueOf(height))
	default:
		return ""
	}

	out := value.Call(args)
	if len(out) != 1 || out[0].Kind() != reflect.String {
		return ""
	}

	return out[0].String()
}

// Wraps propful into propless renderer
func PropfulToLess[TProps any](renderer Renderer[TProps], props TProps) ProplessRenderer {
	return func(width, height int) string {
		return renderer(props, width, height)
	}
}

// Static component for displaying static text
type staticComponent struct {
	BasicComponent

	content string
}

func (c *staticComponent) Render(int, int) string { return c.content }

func StaticComponent(content string) Component {
	return &staticComponent{content: content}
}

// Transformer for AnyRenderer -> Component
type componentTransformer[TProps any, TRenderer AnyRenderer[TProps]] struct {
	BasicComponent

	props    TProps
	renderer TRenderer
}

func (c *componentTransformer[TProps, TRenderer]) Render(width, height int) string {
	return RenderAny(c.renderer, c.props, width, height)
}

// Componentifies AnyRenderer
// Returns uninitialized component with renderer taking care of .Render()
func Componentify[TProps any, TRenderer AnyRenderer[TProps]](renderer TRenderer, props TProps) Component {
	return &componentTransformer[TProps, TRenderer]{renderer: renderer, props: props}
}

// Transformer for AnyProplessRenderer -> Component
type dumbComponentTransformer[TRenderer AnyProplessRenderer] struct {
	BasicComponent

	renderer TRenderer
}

func (c *dumbComponentTransformer[T]) Render(width, height int) string {
	return RenderDumb(c.renderer, width, height)
}

// Componentifies AnyProplessRenderer
// Returns uninitialized component with renderer taking care of .Render()
func ComponentifyDumb[TRenderer AnyProplessRenderer](renderer TRenderer) Component {
	return &dumbComponentTransformer[TRenderer]{renderer: renderer}
}

// Reactifies Bubbletea's models into reactea's components
type Reactified[TModel tea.Model] struct {
	Model TModel
}

func (c *Reactified[TModel]) Init() tea.Cmd {
	return c.Model.Init()
}

func (c *Reactified[TModel]) Destroy() {}

func (c *Reactified[TModel]) Update(msg tea.Msg) tea.Cmd {
	updated, cmd := c.Model.Update(msg)

	model, ok := updated.(TModel)
	if !ok {
		panic(fmt.Sprintf("reactea: reactified model update returned %T, expected %T", updated, c.Model))
	}

	c.Model = model
	return cmd
}

func (c *Reactified[TModel]) Render(int, int) string {
	return c.Model.View()
}

// Used for tests
type mockComponent[TState any] struct {
	initFunc    func(Component, *TState) tea.Cmd
	updateFunc  func(Component, *TState, tea.Msg) tea.Cmd
	renderFunc  func(Component, *TState, int, int) string
	destroyFunc func(Component, *TState)

	state TState
}

func (c *mockComponent[TState]) Init() tea.Cmd {
	if c.initFunc == nil {
		return nil
	}

	return c.initFunc(c, &c.state)
}

func (c *mockComponent[TState]) Update(msg tea.Msg) tea.Cmd {
	if c.updateFunc == nil {
		return nil
	}

	return c.updateFunc(c, &c.state, msg)
}

func (c *mockComponent[TState]) Render(width, height int) string {
	if c.renderFunc == nil {
		return ""
	}

	return c.renderFunc(c, &c.state, width, height)
}

func (c *mockComponent[TState]) Destroy() {
	if c.destroyFunc == nil {
		return
	}

	c.destroyFunc(c, &c.state)
}
