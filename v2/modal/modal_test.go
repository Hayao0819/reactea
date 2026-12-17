package modal_test

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Hayao0819/reactea/v2"
	"github.com/Hayao0819/reactea/v2/modal"
)

type prompt struct {
	reactea.BasicComponent

	name      string
	destroyed bool
	ctx       *reactea.Ctx
}

func (c *prompt) Render(*reactea.Ctx) string { return "prompt:" + c.name }

func (c *prompt) Init(ctx *reactea.Ctx) tea.Cmd {
	c.ctx = ctx
	ctx.OnDestroy(func() { c.destroyed = true })

	return nil
}

func (c *prompt) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	c.ctx = ctx

	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "enter" {
		return modal.Return(ctx, c.name)
	}

	return nil
}

type base struct {
	reactea.BasicComponent

	seen int
}

func (c *base) Render(*reactea.Ctx) string { return "base" }

func (c *base) Update(*reactea.Ctx, tea.Msg) tea.Cmd {
	c.seen++

	return nil
}

func drive(t *testing.T, app *reactea.App, msg tea.Msg) {
	t.Helper()

	for depth := 0; msg != nil && depth < 8; depth++ {
		_, cmd := app.Update(msg)
		if cmd == nil {
			return
		}

		next := cmd()

		if batch, ok := next.(tea.BatchMsg); ok {
			for _, sub := range batch {
				if produced := sub(); produced != nil {
					drive(t, app, produced)
				}
			}

			return
		}

		msg = next
	}
}

func TestPushRendersTheModalOverTheBase(t *testing.T) {
	page := &base{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	if got := app.View().Content; got != "base" {
		t.Fatalf("content = %q", got)
	}

	drive(t, app, stack.Push(&prompt{name: "who"})())

	if got := app.View().Content; !strings.Contains(got, "prompt:who") {
		t.Errorf("content = %q", got)
	}
}

func TestModalTakesTheInput(t *testing.T) {
	page := &base{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()
	app.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	if page.seen != 1 {
		t.Fatalf("base saw %d messages before the modal", page.seen)
	}

	drive(t, app, stack.Push(&prompt{name: "who"})())

	app.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	if page.seen != 1 {
		t.Errorf("base saw input while a modal was up (%d)", page.seen)
	}
}

func TestReturnPopsAndDeliversTheResult(t *testing.T) {
	seen := &watcher{}
	seen.stack = modal.New(seen)

	app := reactea.New(seen.stack, reactea.WithSize(20, 5))
	app.Start()

	shown := &prompt{name: "answer"}

	app.Send(seen.stack.Push(shown)())
	app.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

	if seen.result == nil {
		t.Fatal("the answer never arrived")
	}

	if !seen.result.Ok() || seen.result.Value != "answer" {
		t.Errorf("result = %+v", *seen.result)
	}

	if seen.stack.Top() != nil {
		t.Error("the modal was not popped")
	}

	if !shown.destroyed {
		t.Error("the popped modal's cleanup never ran")
	}

	if got := app.View().Content; got != "base" {
		t.Errorf("content after the modal = %q", got)
	}
}

// watcher records what the stack looked like at the moment the answer reached
// it, which is what "atomic" has to mean.
type watcher struct {
	reactea.BasicComponent

	stack   *modal.Stack
	result  *modal.Result[string]
	stillUp bool
}

func (c *watcher) Render(*reactea.Ctx) string { return "base" }

func (c *watcher) Update(_ *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if answer, ok := msg.(modal.Result[string]); ok {
		c.result = &answer
		c.stillUp = c.stack.Top() != nil
	}

	return nil
}

func TestFailDeliversAnError(t *testing.T) {
	seen := &watcher{}
	seen.stack = modal.New(seen)

	app := reactea.New(seen.stack, reactea.WithSize(20, 5))
	app.Start()

	shown := &prompt{name: "x"}
	app.Send(seen.stack.Push(shown)())
	app.Send(modal.Fail[string](shown.ctx, errors.New("nope"))())

	if seen.result == nil {
		t.Fatal("the answer never arrived")
	}

	if seen.result.Ok() {
		t.Error("a failed result reported Ok")
	}

	if seen.stack.Top() != nil {
		t.Error("Fail did not pop the modal")
	}
}

// The pop and the answer used to be two commands in a tea.Batch, whose order
// Bubble Tea does not promise. Reversing the batches shows whether a handler
// could see the modal still up.
func TestTheAnswerArrivesAfterTheModalIsGone(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		seen := &watcher{}
		seen.stack = modal.New(seen)

		app := reactea.New(seen.stack, reactea.WithSize(20, 5))
		app.ReverseBatches(reversed)
		app.Start()

		app.Send(seen.stack.Push(&prompt{name: "x"})())
		app.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

		if seen.result == nil {
			t.Fatalf("reversed=%v: the answer never arrived", reversed)
		}

		if seen.stillUp {
			t.Errorf("reversed=%v: the handler saw the modal still up", reversed)
		}
	}
}

func TestRootTeardownReachesEveryModal(t *testing.T) {
	stack := modal.New(&base{})

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	first, second := &prompt{name: "a"}, &prompt{name: "b"}

	drive(t, app, stack.Push(first)())
	drive(t, app, stack.Push(second)())

	app.Scope().Close()

	if !first.destroyed || !second.destroyed {
		t.Errorf("stacked modals were not cleaned up: %v %v", first.destroyed, second.destroyed)
	}
}

func TestDismissOnlyTearsDownTheTop(t *testing.T) {
	stack := modal.New(&base{})

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	first, second := &prompt{name: "a"}, &prompt{name: "b"}

	drive(t, app, stack.Push(first)())
	drive(t, app, stack.Push(second)())

	app.Send(modal.Dismiss(second.ctx)())

	if !second.destroyed {
		t.Error("the dismissed modal's cleanup never ran")
	}

	if first.destroyed {
		t.Error("dismissing the top modal tore down the one below it")
	}

	if stack.Top() != first {
		t.Error("the modal below did not come back to the top")
	}
}

type tickMsg struct{}

func TestDataReachesTheBaseWhileAModalIsUp(t *testing.T) {
	page := &base{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	shown := &prompt{name: "x"}
	drive(t, app, stack.Push(shown)())

	before := page.seen

	app.Update(tickMsg{})

	if page.seen != before+1 {
		t.Error("the base was starved of a data message while a modal was up")
	}

	app.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	if page.seen != before+1 {
		t.Error("input reached the base while a modal was up")
	}
}

func TestAModalCapturesInput(t *testing.T) {
	stack := modal.New(&base{})

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	shown := &prompt{name: "x"}
	drive(t, app, stack.Push(shown)())

	if !app.InputCaptured() {
		t.Error("a modal did not capture the input")
	}

	app.Send(modal.Dismiss(shown.ctx)())

	if app.InputCaptured() {
		t.Error("dismissing the modal did not release the input")
	}
}

type filler struct {
	reactea.BasicComponent

	fill rune
}

func (c *filler) Render(ctx *reactea.Ctx) string {
	width, height := ctx.Size()

	rows := make([]string, height)
	for i := range rows {
		rows[i] = strings.Repeat(string(c.fill), width)
	}

	return strings.Join(rows, "\n")
}

func TestPushAtLeavesTheBaseVisible(t *testing.T) {
	stack := modal.New(&filler{fill: '.'})

	app := reactea.New(stack, reactea.WithSize(10, 5))

	app.Init()

	drive(t, app, stack.PushAt(&filler{fill: '#'}, modal.Placement{
		X: modal.Center, Y: modal.Center, Width: 4, Height: 1,
	})())

	content := app.View().Content

	if width, height := lipgloss.Size(content); width != 10 || height != 5 {
		t.Fatalf("rendered %dx%d, want 10x5", width, height)
	}

	lines := strings.Split(content, "\n")

	if lines[0] != ".........." {
		t.Errorf("the base was covered: %q", lines[0])
	}

	if want := "...####..."; lines[2] != want {
		t.Errorf("middle row = %q, want %q", lines[2], want)
	}
}

func TestPushCoversTheWholeBox(t *testing.T) {
	stack := modal.New(&filler{fill: '.'})

	app := reactea.New(stack, reactea.WithSize(6, 2))

	app.Init()

	drive(t, app, stack.Push(&filler{fill: '#'})())

	if content := app.View().Content; content != "######\n######" {
		t.Errorf("content = %q", content)
	}
}

func TestAPlacedModalOnlyTakesClicksInsideIt(t *testing.T) {
	page := &base{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(10, 5))

	app.Init()

	inside := &clickRecorder{}

	drive(t, app, stack.PushAt(inside, modal.Placement{X: 4, Y: 2, Width: 4, Height: 2})())

	app.Update(tea.MouseClickMsg{X: 5, Y: 3, Button: tea.MouseLeft})

	if len(inside.clicks) != 1 || inside.clicks[0] != [2]int{1, 1} {
		t.Errorf("clicks = %v, want one at the modal's own (1, 1)", inside.clicks)
	}

	app.Update(tea.MouseClickMsg{X: 0, Y: 0, Button: tea.MouseLeft})

	if len(inside.clicks) != 1 {
		t.Errorf("a click beside the modal was delivered: %v", inside.clicks)
	}
}

type clickRecorder struct {
	reactea.BasicComponent

	clicks [][2]int
}

func (c *clickRecorder) Render(*reactea.Ctx) string { return "" }

func (c *clickRecorder) Update(_ *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if click, ok := msg.(tea.MouseClickMsg); ok {
		c.clicks = append(c.clicks, [2]int{click.X, click.Y})
	}

	return nil
}

// overflowing ignores the box it was given.
type overflowing struct {
	reactea.BasicComponent

	content string
}

func (c *overflowing) Render(*reactea.Ctx) string { return c.content }

func TestAModalCannotOverrunTheStacksBox(t *testing.T) {
	stack := modal.New(&filler{fill: '.'})

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	drive(t, app, stack.PushAt(&overflowing{content: strings.Repeat("M\n", 6)}, modal.Placement{
		X: 6, Y: 1, Width: 8, Height: 3,
	})())

	if width, height := lipgloss.Size(app.View().Content); width != 20 || height != 5 {
		t.Errorf("rendered %dx%d, want 20x5", width, height)
	}
}

func TestAFullScreenModalCoversTheBase(t *testing.T) {
	stack := modal.New(&filler{fill: '.'})

	app := reactea.New(stack, reactea.WithSize(20, 4))

	app.Init()

	drive(t, app, stack.Push(&overflowing{content: "confirm?"})())

	if content := app.View().Content; strings.Contains(content, ".") {
		t.Errorf("the base showed through a full-screen modal:\n%s", content)
	}
}

type cursorPage struct {
	reactea.BasicComponent
}

func (c *cursorPage) Render(ctx *reactea.Ctx) string {
	ctx.CursorAt(3, 1)

	return "page"
}

func TestTheBaseCursorHidesUnderAModal(t *testing.T) {
	stack := modal.New(&cursorPage{})

	app := reactea.New(stack, reactea.WithSize(20, 5))

	app.Init()

	if app.View().Cursor == nil {
		t.Fatal("the base had no cursor to begin with")
	}

	shown := &prompt{name: "cursor cover"}
	drive(t, app, stack.Push(shown)())

	if cursor := app.View().Cursor; cursor != nil {
		t.Errorf("the base's cursor showed through the modal: %+v", cursor)
	}

	app.Send(modal.Dismiss(shown.ctx)())

	if app.View().Cursor == nil {
		t.Error("the base's cursor did not come back")
	}
}

func TestTheStackHoldsItsBox(t *testing.T) {
	stack := modal.New(&filler{fill: '.'})

	app := reactea.New(stack, reactea.WithSize(20, 4))

	app.Init()

	drive(t, app, stack.Push(&overflowing{content: "confirm?"})())

	if width, height := lipgloss.Size(app.View().Content); width != 20 || height != 4 {
		t.Errorf("rendered %dx%d, want 20x4", width, height)
	}
}

// asker pushes a modal from wherever it is mounted, with no callback handed down
// to it.
type asker struct {
	reactea.BasicComponent

	pushed bool
}

func (c *asker) Render(*reactea.Ctx) string { return "base" }

func (c *asker) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if !reactea.Key(msg, "a") {
		return nil
	}

	c.pushed = true

	return modal.PushAt(ctx, &prompt{name: "ASKED"}, modal.Centered(12, 1))
}

func TestAComponentFindsTheStackThroughItsCtx(t *testing.T) {
	base := &asker{}
	stack := modal.New(base)

	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Start()

	app.Send(tea.KeyPressMsg{Code: 'a', Text: "a"})

	if !base.pushed {
		t.Fatal("the component never found a host")
	}

	if got := app.View().Content; !strings.Contains(got, "prompt:ASKED") {
		t.Errorf("content = %q, want the pushed modal", got)
	}
}

// A stack inside a modal is nearer than the one that opened it, so a component
// under it must reach the inner one.
func TestTheNearestStackWins(t *testing.T) {
	inner := &asker{}
	nested := modal.New(inner)
	outer := modal.New(nested)

	app := reactea.New(outer, reactea.WithSize(20, 5))
	app.Start()

	app.Send(tea.KeyPressMsg{Code: 'a', Text: "a"})

	if nested.Top() == nil {
		t.Error("the push went past the nearest stack")
	}

	if outer.Top() != nil {
		t.Error("the outer stack took a push meant for the inner one")
	}
}

func TestNestedModalClosesItsOwnStack(t *testing.T) {
	innerBase := &asker{}
	inner := modal.New(innerBase)
	outer := modal.New(&base{})

	app := reactea.New(outer, reactea.WithSize(20, 5))
	app.Start()
	app.Send(outer.Push(inner)())
	app.Send(tea.KeyPressMsg{Code: 'a', Text: "a"})

	if inner.Top() == nil {
		t.Fatal("the inner modal was not opened")
	}

	app.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

	if inner.Top() != nil {
		t.Error("the inner modal remained open")
	}

	if outer.Top() != inner {
		t.Error("closing the inner modal closed the outer modal")
	}
}

func TestStaleDismissDoesNotCloseANewerModal(t *testing.T) {
	stack := modal.New(&base{})
	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Start()

	first := &prompt{name: "first"}
	app.Send(stack.Push(first)())
	stale := modal.Dismiss(first.ctx)()
	app.Send(stale)

	second := &prompt{name: "second"}
	app.Send(stack.Push(second)())
	app.Send(stale)

	if stack.Top() != second {
		t.Error("an old dismiss closed a newer modal")
	}
}

type sized struct {
	reactea.BasicComponent
	init, update [2]int
}

func (c *sized) Init(ctx *reactea.Ctx) tea.Cmd {
	c.init[0], c.init[1] = ctx.Size()

	return nil
}

func (c *sized) Update(ctx *reactea.Ctx, _ tea.Msg) tea.Cmd {
	c.update[0], c.update[1] = ctx.Size()

	return nil
}

func (c *sized) Render(*reactea.Ctx) string { return "" }

func TestPlacedModalUsesItsBoxInEveryPhase(t *testing.T) {
	stack := modal.New(&base{})
	app := reactea.New(stack, reactea.WithSize(20, 10))
	app.Start()

	shown := &sized{}
	app.Send(stack.PushAt(shown, modal.Centered(8, 3))())
	app.Send(tickMsg{})

	if shown.init != [2]int{8, 3} || shown.update != [2]int{8, 3} {
		t.Errorf("sizes: Init=%v Update=%v, want [8 3]", shown.init, shown.update)
	}
}

func TestUnmountClearsOpenModalsAndTheirCapture(t *testing.T) {
	stack := modal.New(&base{})
	app := reactea.New(&base{}, reactea.WithSize(20, 5))
	scope := app.Scope().Child()
	ctx := app.Ctx().WithScope(scope)

	stack.Init(ctx)
	stack.Update(ctx, stack.Push(&prompt{name: "MODAL"})())

	if stack.Top() == nil || !app.InputCaptured() {
		t.Fatal("the modal did not open and capture input")
	}

	scope.Close()

	if stack.Top() != nil {
		t.Error("an unmounted stack retained its modal")
	}
	if app.InputCaptured() {
		t.Error("an unmounted stack retained its input capture")
	}
}

type focusedCursor struct {
	reactea.BasicComponent

	ctx         *reactea.Ctx
	renderFocus []bool
}

func (c *focusedCursor) Render(ctx *reactea.Ctx) string {
	c.renderFocus = append(c.renderFocus, ctx.Focused())
	if ctx.Focused() {
		ctx.CursorAt(2, 1)
	}

	return "focused cursor"
}

func (c *focusedCursor) Init(ctx *reactea.Ctx) tea.Cmd {
	c.ctx = ctx

	return nil
}

func (c *focusedCursor) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	c.ctx = ctx

	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "enter" {
		return modal.Return(ctx, "cursor")
	}

	return nil
}

func TestALowerModalDoesNotClaimFocusOrCursor(t *testing.T) {
	stack := modal.New(&base{})
	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Init()

	bottom := &focusedCursor{}
	drive(t, app, stack.Push(bottom)())

	if app.View().Cursor == nil {
		t.Fatal("the bottom modal had no cursor to begin with")
	}

	top := &prompt{name: "top"}
	drive(t, app, stack.Push(top)())

	if cursor := app.View().Cursor; cursor != nil {
		t.Errorf("a lower modal's cursor showed through the top modal: %+v", cursor)
	}

	if bottom.renderFocus[len(bottom.renderFocus)-1] {
		t.Error("a lower modal rendered focused under the top modal")
	}

	drive(t, app, modal.Dismiss(top.ctx)())

	if app.View().Cursor == nil {
		t.Error("the lower modal's cursor did not come back")
	}
}

type focusRecorder struct {
	reactea.BasicComponent

	seen []bool
}

func (c *focusRecorder) Render(*reactea.Ctx) string { return "focus" }

func (c *focusRecorder) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if _, ok := msg.(tickMsg); ok {
		c.seen = append(c.seen, ctx.Focused())
	}

	return nil
}

func TestOnlyTheTopModalReceivesFocus(t *testing.T) {
	base := &focusRecorder{}
	stack := modal.New(base)
	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Init()

	app.Update(tickMsg{})

	if got := base.seen[len(base.seen)-1]; !got {
		t.Error("the base was unfocused without a modal")
	}

	bottom := &focusRecorder{}
	top := &focusRecorder{}

	drive(t, app, stack.Push(bottom)())
	drive(t, app, stack.Push(top)())

	app.Update(tickMsg{})

	if base.seen[len(base.seen)-1] {
		t.Error("the base was focused while a modal was open")
	}

	if bottom.seen[len(bottom.seen)-1] {
		t.Error("a lower modal was focused while another was on top")
	}

	if !top.seen[len(top.seen)-1] {
		t.Error("the top modal was not focused")
	}

	stack.Update(app.Ctx().WithFocus(false), tickMsg{})

	if top.seen[len(top.seen)-1] {
		t.Error("the top modal ignored the stack's unfocused state")
	}
}

func TestLowerModalCompletesWhileAnotherIsOnTop(t *testing.T) {
	cases := []struct {
		name  string
		close func(*prompt) tea.Cmd
	}{
		{name: "return", close: func(p *prompt) tea.Cmd { return modal.Return[string](p.ctx, p.name) }},
		{name: "fail", close: func(p *prompt) tea.Cmd { return modal.Fail[string](p.ctx, errors.New("nope")) }},
		{name: "dismiss", close: func(p *prompt) tea.Cmd { return modal.Dismiss(p.ctx) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := &watcher{}
			stack := modal.New(page)
			page.stack = stack

			app := reactea.New(stack, reactea.WithSize(20, 5))
			app.Start()

			bottom := &prompt{name: "bottom"}
			top := &prompt{name: "top"}
			app.Send(stack.Push(bottom)())
			app.Send(stack.Push(top)())

			app.Send(tc.close(bottom)())

			if !bottom.destroyed {
				t.Error("the lower modal was not torn down")
			}

			if top.destroyed {
				t.Error("completing the lower modal tore down the top modal")
			}

			if stack.Top() != top {
				t.Error("the lower modal did not close on its own")
			}

			if tc.name == "dismiss" {
				if page.result != nil {
					t.Errorf("dismiss delivered a result: %+v", *page.result)
				}
			} else if page.result == nil {
				t.Error("the lower modal's result was never delivered")
			} else if tc.name == "return" {
				if !page.result.Ok() || page.result.Value != "bottom" {
					t.Errorf("result = %+v", *page.result)
				}
			} else if page.result.Ok() {
				t.Error("a failed lower modal reported Ok")
			}

			app.Send(modal.Dismiss(top.ctx)())

			if stack.Top() != nil {
				t.Error("the completed lower modal came back after the top closed")
			}

			if app.InputCaptured() {
				t.Error("input remained captured after both modals closed")
			}
		})
	}
}

func TestStaleCompletionDoesNotCloseANewerModal(t *testing.T) {
	stack := modal.New(&base{})
	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Start()

	first := &prompt{name: "first"}
	app.Send(stack.Push(first)())

	stale := modal.Return[string](first.ctx, "first")()
	app.Send(modal.Dismiss(first.ctx)())

	second := &prompt{name: "second"}
	app.Send(stack.Push(second)())
	app.Send(stale)

	if stack.Top() != second {
		t.Error("a stale completion closed a newer modal")
	}

	if second.destroyed {
		t.Error("a stale completion tore down a newer modal")
	}

	app.Send(modal.Dismiss(second.ctx)())

	if stack.Top() != nil {
		t.Error("the newer modal could not be closed afterwards")
	}
}
