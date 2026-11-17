package modal_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Hayao0819/reactea/v2"
	"github.com/Hayao0819/reactea/v2/modal"
)

// requester opens a modal with its own request and records which request an
// answer reached.
type requester struct {
	reactea.BasicComponent

	mine, other modal.Request[string]

	answer    *modal.Result[string]
	stolen    bool
	broadcast bool
}

func (c *requester) Render(*reactea.Ctx) string { return "requester" }

func (c *requester) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if reactea.Key(msg, "a") {
		return c.mine.Push(ctx, &prompt{name: "answer"})
	}

	if reactea.Key(msg, "d") {
		return c.mine.Push(ctx, &quitter{})
	}

	if result, ok := c.mine.Handle(msg); ok {
		c.answer = &result
	}

	if _, ok := c.other.Handle(msg); ok {
		c.stolen = true
	}

	if _, ok := msg.(modal.Result[string]); ok {
		c.broadcast = true
	}

	return nil
}

func TestARequestGetsOnlyItsOwnAnswer(t *testing.T) {
	page := &requester{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Start()

	app.Send(tea.KeyPressMsg{Code: 'a', Text: "a"})

	if stack.Top() == nil {
		t.Fatal("the request pushed nothing")
	}

	app.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

	if page.answer == nil || page.answer.Value != "answer" {
		t.Fatalf("answer = %+v", page.answer)
	}

	if page.stolen {
		t.Error("another request took the answer")
	}

	if page.broadcast {
		t.Error("the answer also went out as a plain Result")
	}

	if stack.Top() != nil {
		t.Error("the modal was not popped")
	}
}

// quitter closes itself without an answer.
type quitter struct {
	reactea.BasicComponent
}

func (c *quitter) Render(*reactea.Ctx) string { return "quitter" }

func (c *quitter) Update(ctx *reactea.Ctx, msg tea.Msg) tea.Cmd {
	if reactea.Key(msg, "esc") {
		return modal.Dismiss(ctx)
	}

	return nil
}

func TestADismissedRequestHearsNothing(t *testing.T) {
	page := &requester{}
	stack := modal.New(page)

	app := reactea.New(stack, reactea.WithSize(20, 5))
	app.Start()

	app.Send(tea.KeyPressMsg{Code: 'd', Text: "d"})

	if stack.Top() == nil {
		t.Fatal("the request pushed nothing")
	}

	app.Send(tea.KeyPressMsg{Code: tea.KeyEscape})

	if stack.Top() != nil {
		t.Fatal("Dismiss left the modal up")
	}

	if page.answer != nil {
		t.Errorf("a dismissed request heard %+v", *page.answer)
	}
}

func TestARequestWithoutAStackDoesNothing(t *testing.T) {
	var request modal.Request[string]

	app := reactea.New(reactea.Text(""))

	if cmd := request.Push(app.Ctx(), &prompt{}); cmd != nil {
		t.Error("Push without a stack returned a command")
	}
}
