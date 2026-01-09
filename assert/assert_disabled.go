// SPDX-License-Identifier: LGPL-3.0-only

//go:build disable_assert

package assert

import "github.com/cobratbq/goutils/types"

func False(_ bool) {}

func True(_ bool) {}

func Any[T comparable](actual T, _ ...T) T {
	return actual
}

func None[T comparable](actual T, _ ...T) T {
	return actual
}

func Equal[T comparable](_, _ T) {}

func EqualSlices[S ~[]E, E comparable](_, _ S) {}

func EqualMaps[M1, M2 ~map[K]V, K, V comparable](_ M1, _ M2) {}

func Unqual[T comparable](_, _ T) {}

func UnequalSlices[S ~[]E, E comparable](_, _ S) {}

func UnequalMaps[M1, M2 ~map[K]V, K, V comparable](_ M1, _ M2) {}

func Zero[T types.Integer](v T) T {
	return v
}

func ZeroSlice[E types.Integer](s []E) []E {
	return s
}

func NonZero[T types.Integer](v T) T {
	return v
}

func NonZeroSlice[E types.Integer](s []E) []E {
	return s
}

func Positive[T types.SignedInteger](v T) T {
	return v
}

func NonNegative[T types.SignedInteger](v T) T {
	return v
}

func Negative[T types.SignedInteger](v T) T {
	return v
}

func NonPositive[T types.SignedInteger](v T) T {
	return v
}

func EmptyString(_ string) {}

func NonEmptyString(_ string) {}

func EmptySlice[E any](_ []E) {}

func NonEmptySlice[E any](_ []E) {}

func EmptyMap[K comparable, V any](_ map[K]V) {}

func NonEmptyMap[K comparable, V any](_ map[K]V) {}

func AtLeast[C types.Ordered](_, value C) C {
	return value
}

func AtMost[C types.Ordered](_, value C) C {
	return value
}
