package core

import (
	"fmt"
	"testing"
)

func sampleReturnSliceFunc1() (ints []int) { // 这里【不需要】make()
	for i := range 100 {
		ints = append(ints, i)
	}

	return
}
func sampleReturnSliceFunc2() []int {
	var ints = make([]int, 0) // 这里【必须要】make()
	for i := range 100 {
		ints = append(ints, i)
	}

	return ints
}

func TestFuncReturnSlice(t *testing.T) {
	var r1 = sampleReturnSliceFunc1()
	var r2 = sampleReturnSliceFunc2()

	fmt.Println(r1)
	fmt.Println(r2)
}
