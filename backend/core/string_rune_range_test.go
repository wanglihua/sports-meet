package core

import (
	"fmt"
	"testing"
)

func TestStringRunRange(t *testing.T) {
	var str = "你好啊"
	for i, c := range str {
		fmt.Printf("%d: %c\n", i, c)
	}
}
