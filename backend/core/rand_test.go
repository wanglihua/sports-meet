package core

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestRandInt(t *testing.T) {
	for range 100 {
		var r = rand.Intn(999)
		fmt.Println(r)
	}
}
