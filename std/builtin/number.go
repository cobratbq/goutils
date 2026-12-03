// SPDX-License-Identifier: LGPL-3.0-only

package builtin

import "github.com/cobratbq/goutils/types"

// NumDigitsDecimalUint returns number of digits in a uint decimal value.
// (NOTE: this is duplicated in log.)
func NumDigitsDecimalUint(v uint64) int {
	switch {
	case v < 10:
		return 1
	case v < 100:
		return 2
	case v < 1000:
		return 3
	case v < 10000:
		return 4
	case v < 100000:
		return 5
	case v < 1000000:
		return 6
	case v < 10000000:
		return 7
	case v < 100000000:
		return 8
	case v < 1000000000:
		return 9
	case v < 10000000000:
		return 10
	case v < 100000000000:
		return 11
	case v < 1000000000000:
		return 12
	case v < 10000000000000:
		return 13
	case v < 100000000000000:
		return 14
	case v < 1000000000000000:
		return 15
	case v < 10000000000000000:
		return 16
	case v < 100000000000000000:
		return 17
	case v < 1000000000000000000:
		return 18
	case v < 10000000000000000000:
		return 19
	default:
		return 20
	}
}

// Negate negates the provided value.
func Negate[T types.Signed](v T) T {
	return -v
}

// Zero tests whether provided value `v` is zero.
func Zero[T types.Number](v T) bool {
	return v == 0
}

// NonZero tests whether provided value `v` is non-zero.
func NonZero[T types.Number](v T) bool {
	return v != 0
}

// Add is a trivial func. It does not protect its boundaries, e.g. overflowing.
// It can be referenced, for example in `Reduce`.
func Add[T types.Number](a, b T) T {
	return a + b
}

// Multiply is a trivial func. It does not protect its boundaries, e.g. overflowing.
// It can be referenced, for example in `Reduce`.
func Multiply[T types.Number](a, b T) T {
	return a * b
}
