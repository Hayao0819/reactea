package reactea_test

import (
	"testing"

	"github.com/Hayao0819/reactea/v2"
)

var _ reactea.Component = (*reactea.InvisibleComponent)(nil)

func TestInvisibleComponentRendersNothing(t *testing.T) {
	var c reactea.Component = &reactea.InvisibleComponent{}

	if got := c.Render(nil); got != "" {
		t.Errorf("Render() = %q, want empty", got)
	}
}
