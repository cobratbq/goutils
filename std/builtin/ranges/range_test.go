package ranges

import (
	"testing"

	assert "github.com/cobratbq/goutils/std/testing"
	"github.com/cobratbq/goutils/types"
)

func TestLen(t *testing.T) {
	testdata := []struct {
		range_ [2]int
		length uint64
	}{
		{range_: [...]int{0, 0}, length: 1},
		{range_: [...]int{1, 1}, length: 1},
		{range_: [...]int{1, 0}, length: 0},
		{range_: [...]int{5, 3}, length: 0},
		{range_: [...]int{1, 2}, length: 2},
		{range_: [...]int{2, 3}, length: 2},
		{range_: [...]int{2, 8}, length: 7},
		{range_: [...]int{5, 40}, length: 36},
		{range_: [...]int{types.MaxInt, types.MinInt}, length: 0},
		{range_: [...]int{types.MaxInt, types.MaxInt}, length: 1},
		{range_: [...]int{0, types.MaxInt}, length: uint64(types.MaxInt) + 1},
		{range_: [...]int{types.MaxInt, 0}, length: 0},
		{range_: [...]int{types.MinInt, 0}, length: uint64(types.MaxInt) + 2},
	}
	for d := range testdata {
		assert.Equal(t, Len(testdata[d].range_), testdata[d].length)
	}
}

func TestContains(t *testing.T) {
	r := [...]uint{1, 111}
	assert.False(t, Contains(r, 0))
	assert.True(t, Contains(r, 1))
	assert.True(t, Contains(r, 99))
	assert.True(t, Contains(r, 51))
	assert.True(t, Contains(r, 111))
	assert.False(t, Contains(r, 112))
}

func TestOverlapping(t *testing.T) {
	r1, r2 := [...]uint{3, 33}, [...]uint{30, 60}
	assert.True(t, Overlaps(r1, r2))

	merged := Merge(r2, r1)
	assert.Equal(t, 58, Len(merged))
	assert.Equal(t, [...]uint{3, 60}, merged)

	merged2 := MergeAnyOverlapping([][2]uint{r2, r1})
	assert.Equal(t, 1, len(merged2))
	assert.Equal(t, 58, Len(merged2[0]))
	assert.Equal(t, [...]uint{3, 60}, merged2[0])
}

func TestMergePanicEmpty1(t *testing.T) {
	defer assert.RequirePanic(t)
	Merge([...]uint{1, 0}, [...]uint{10, 12})
	t.FailNow()
}

func TestMergePanicEmpty2(t *testing.T) {
	defer assert.RequirePanic(t)
	Merge([...]uint{10, 20}, [...]uint{15, 14})
	t.FailNow()
}

func TestMergePanicNonOverlapping(t *testing.T) {
	defer assert.RequirePanic(t)
	Merge([...]uint{10, 20}, [...]uint{25, 30})
	t.FailNow()
}

func TestMergeAnyOverlapping(t *testing.T) {
	r0, r1, r2, r3, r4 := [...]uint{0, 5}, [...]uint{11, 13}, [...]uint{15, 19}, [...]uint{19, 20}, [...]uint{4, 9}
	merged := MergeAnyOverlapping([][2]uint{r0, r1, r2, r3, r4})
	assert.Equal(t, 3, len(merged))
	assert.SliceContains(t, merged, [...]uint{0, 9})
	assert.SliceContains(t, merged, [...]uint{15, 20})
	assert.SliceContains(t, merged, [...]uint{11, 13})
}

func TestExpand(t *testing.T) {
	assert.SlicesEqual(t, []uint{1, 2, 3, 4, 5}, Expand([...]uint{1, 5}))
	assert.SlicesEqual(t, []uint{55, 56, 57, 58}, Expand([...]uint{55, 58}))
	assert.SlicesEqual(t, []uint{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, Expand([...]uint{1, 15}))
}
