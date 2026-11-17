package modal

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Hayao0819/reactea/v2"
)

// Request pushes modals whose results come back to it alone, so two pages
// asking the same kind of question do not take each other's answer. Its zero
// value is ready to use.
type Request[T any] struct {
	// Pointers to zero-size values may compare equal.
	_ byte
}

type owned interface {
	pushFor(owner any, component reactea.Component, placement Placement) tea.Cmd
}

type replyMsg struct {
	owner any
	msg   tea.Msg
}

func reply(owner any, result tea.Cmd) tea.Cmd {
	if owner == nil || result == nil {
		return result
	}

	return func() tea.Msg { return replyMsg{owner: owner, msg: result()} }
}

// Push opens component over the whole box of the nearest Stack above ctx.
func (r *Request[T]) Push(ctx *reactea.Ctx, component reactea.Component) tea.Cmd {
	return r.PushAt(ctx, component, Placement{})
}

// PushAt opens component at placement on the nearest Stack above ctx.
func (r *Request[T]) PushAt(ctx *reactea.Ctx, component reactea.Component, placement Placement) tea.Cmd {
	host, ok := ctx.Overlay()
	if !ok {
		return nil
	}

	stack, ok := host.(owned)
	if !ok {
		return nil
	}

	return stack.pushFor(r, component, placement)
}

// Handle returns the result of a modal this request pushed. Dismiss delivers
// nothing.
func (r *Request[T]) Handle(msg tea.Msg) (Result[T], bool) {
	answer, ok := msg.(replyMsg)
	if !ok || answer.owner != r {
		return Result[T]{}, false
	}

	result, ok := answer.msg.(Result[T])

	return result, ok
}
