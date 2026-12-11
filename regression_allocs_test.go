//go:build go1.20

package gocast

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Go 1.18 and 1.19 compilers allocate when converting a []byte to a string
// inside generic code, so the zero-allocation guarantee holds from Go 1.20.
func TestRegressionNumberNoAllocs(t *testing.T) {
	// Box the arguments up front: whether the compiler keeps the caller's
	// interface box on the stack depends on the Go version. This test checks
	// that the conversion itself does not allocate.
	var (
		bs any = []byte("12345")
		n  any = int64(100500)
		s  any = "12345"
		nb any = regBytes("12345")
	)
	allocs := testing.AllocsPerRun(100, func() {
		_ = Int(nb)
		_ = Int(bs)
		_ = Int(n)
		_ = Int(s)
		_ = Float64(s)
	})
	assert.Equal(t, 0., allocs)
}
