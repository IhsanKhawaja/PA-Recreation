package client

import (
	"fmt"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// With many units in view several cores ask for the strides of the same models at the same moment.
// They all get the same one, and the game goes on: a plain map ended it.
func TestStridesSideBySide(t *testing.T) {
	const n = 4096
	got := make([]*stride, n)
	def := func(i int) protocol.DefID { return protocol.DefID(fmt.Sprint("test walker ", i%50)) }
	sideBySide(n, func(from, to int) {
		for i := from; i < to; i++ {
			got[i] = strideFor(def(i), &lookgen.Walk{})
		}
	})
	for i, s := range got {
		if s == nil || s != strideFor(def(i), &lookgen.Walk{}) {
			t.Fatalf("unit %d has a stride of its own", i)
		}
	}
}
