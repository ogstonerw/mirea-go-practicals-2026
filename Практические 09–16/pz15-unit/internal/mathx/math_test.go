package mathx

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSum(t *testing.T) {
	for _, c := range []struct {
		name       string
		a, b, want int
	}{{"positive", 2, 3, 5}, {"mixed", 10, -5, 5}, {"zero", 0, 0, 0}} {
		t.Run(c.name, func(t *testing.T) {
			if n := Sum(c.a, c.b); n != c.want {
				t.Fatalf("sum=%d, want %d", n, c.want)
			}
		})
	}
}
func TestDivide(t *testing.T) {
	t.Run("truncated quotient", func(t *testing.T) { n, e := Divide(-11, 2); require.NoError(t, e); assert.Equal(t, -5, n) })
	t.Run("zero divisor", func(t *testing.T) { n, e := Divide(5, 0); assert.ErrorIs(t, e, ErrZero); assert.Zero(t, n) })
}
