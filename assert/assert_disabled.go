// SPDX-License-Identifier: LGPL-3.0-only

//go:build disable_assert

package assert

import "github.com/cobratbq/goutils/types"

func False(_ bool) {}

func True(_ bool) {}

func Any[T comparable](_ T, _ ...T) {}

func None[T comparable](_ T, _ ...T) {}

func Equal[T comparable](_, _ T) {}

func EqualSlices[S ~[]E, E comparable](_, _ S) {}

func EqualMaps[M1, M2 ~map[K]V, K, V comparable](_ M1, _ M2) {}

func Unqual[T comparable](_, _ T) {}

func Positive[T types.SignedInteger](_ T) {}

func NonNegative[T types.SignedInteger](_ T) {}

func Negative[T types.SignedInteger](_ T) {}

func NonPositive[T types.SignedInteger](_ T) {}
