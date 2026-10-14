package core

import (
	"fmt"
	"testing"
)

func TestFloatFormat(t *testing.T) {
	var f = 12.3456
	fmt.Printf("%.2f\n", f)
	fmt.Printf("%0.2f\n", f)

	f = 0.1245678
	fmt.Printf("%.2f\n", f)
	fmt.Printf("%0.2f\n", f)
}
