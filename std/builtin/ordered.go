package builtin

import "github.com/cobratbq/goutils/types"

func Min[E types.Ordered](a, b E) E {
	if a > b {
		return b
	}
	return a
}

func Max[E types.Ordered](a, b E) E {
	if a < b {
		return b
	}
	return a
}
