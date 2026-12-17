package modal

import (
	"github.com/Hayao0819/reactea"
	tea "github.com/charmbracelet/bubbletea"
)

type Modal[T any] struct {
	ch chan<- ModalResult[T]
	c  *Controller
}

//lint:ignore U1000 This function is used, but through interface
func (modal *Modal[T]) initModal(resultChan chan<- ModalResult[T], controller *Controller) {
	modal.ch = resultChan
	modal.c = controller
}

func (modal *Modal[T]) Return(result ModalResult[T]) tea.Cmd {
	// Hand the result to the flow goroutine (parked in Show/Get), then wait for
	// it to advance to the next stable state before letting this Update pass
	// continue. See Controller for why this handshake is needed for liveness.
	select {
	case modal.ch <- result:
	case <-modal.c.destroyedCh:
		return reactea.Rerender
	}

	select {
	case <-modal.c.resume:
	case <-modal.c.destroyedCh:
	}

	return reactea.Rerender
}

func (modal *Modal[T]) Ok(result T) tea.Cmd {
	return modal.Return(Ok(result))
}

func (modal *Modal[T]) Error(err error) tea.Cmd {
	return modal.Return(Error[T](err))
}

func Show[T any](c *Controller, modal ModalComponent[T]) ModalResult[T] {
	var zero ModalResult[T]
	resultChan := make(chan ModalResult[T], 1)

	modal.initModal(resultChan, c)

	c.mu.Lock()
	if c.destroyed {
		c.mu.Unlock()
		return zero
	}
	prevShown := c.shown
	c.shown = true
	c.modal = modal
	c.initCmd = modal.Init()
	c.cond.Broadcast()
	c.mu.Unlock()

	// If a previous modal's Return is waiting for the flow to advance, release
	// it now that this modal is installed.
	if prevShown {
		select {
		case c.resume <- struct{}{}:
		case <-c.destroyedCh:
		}
	}

	// Block this flow goroutine until the modal calls Return or the controller
	// is destroyed.
	var result ModalResult[T]
	destroyed := false
	select {
	case result = <-resultChan:
		c.mu.Lock()
		destroyed = c.destroyed
	case <-c.destroyedCh:
		c.mu.Lock()
		result = zero
	}

	// Tear the modal down deterministically here (on the flow goroutine), while
	// holding the lock, so Render can never observe or destroy the wrong modal.
	if c.modal == modal {
		modal.Destroy()
		c.modal = nil
	}
	c.mu.Unlock()

	if destroyed {
		return zero
	}
	return result
}

func Get[T any](c *Controller, modal ModalComponent[T]) T {
	return Show(c, modal).Return
}
