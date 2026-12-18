package work

import "testing"

func TestEquivalent(t *testing.T) {
	for n := 0; n <= 25; n++ {
		if a, b := Recursive(n), Iterative(n); a != b {
			t.Fatalf("n=%d: %d != %d", n, a, b)
		}
	}
}

var result int64

func BenchmarkRecursive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result = Recursive(30)
	}
}
func BenchmarkIterative(b *testing.B) {
	for i := 0; i < b.N; i++ {
		result = Iterative(30)
	}
}
