package work

func Recursive(n int) int64 {
	if n < 2 {
		return int64(n)
	}
	return Recursive(n-1) + Recursive(n-2)
}
func Iterative(n int) int64 {
	var a, b int64 = 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}
