package combinatorics

import (
	"iter"
	"math"
)

// Product returns the Cartesian product of the input slice (element options) repeated k times.
func Product[T any](slice []T, k int) iter.Seq[[]T] {
	n := len(slice)

	return func(yield func([]T) bool) {
		for i := range int(math.Pow(float64(n), float64(k))) {
			product := make([]T, k)
			for j := range k {
				product[k-1-j] = slice[i%n]
				i /= n
			}

			if !yield(product) {
				return
			}
		}
	}
}
