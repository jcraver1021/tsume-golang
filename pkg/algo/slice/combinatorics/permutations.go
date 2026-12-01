package combinatorics

import (
	"iter"
	"slices"
)

// Permutations is a type-agnostic implementation of Heap's algorithm for generating all permutations of a slice.
func Permutations[T any](slice []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		perm := slices.Clone(slice)

		swap := func(i, j int) {
			perm[i], perm[j] = perm[j], perm[i]
		}

		// permutations reports whether iteration should continue
		var permutations func(int) bool
		permutations = func(k int) bool {
			// base case: k <= 1 means a single permutation remains
			// this also means the empty slice has one permutation: the empty one.
			if k <= 1 {
				return yield(slices.Clone(perm))
			}

			// last element is fixed
			if !permutations(k - 1) {
				// iteration has stopped, report that we're done
				return false
			}

			// last element will be swapped with others based on the parity of k
			for i := range k - 1 {
				switch k % 2 {
				case 0:
					swap(i, k-1)
				default:
					swap(0, k-1)
				}

				if !permutations(k - 1) {
					// iteration has stopped, report that we're done
					return false
				}
			}

			return true
		}

		permutations(len(perm))
	}
}
