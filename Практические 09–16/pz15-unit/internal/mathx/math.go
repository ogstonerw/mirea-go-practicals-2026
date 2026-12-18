package mathx

import "errors"

var ErrZero = errors.New("divide by zero")

func Sum(a, b int) int { return a + b }
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrZero
	}
	return a / b, nil
}
