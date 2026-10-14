package core

import (
	"fmt"
	"testing"
	"time"
)

func TestLoadAsiaShanghaiTimeLocation(t *testing.T) {
	l, err := LoadAsiaShanghaiTimeLocation()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("%v\n", l)

	var ll = time.Local
	fmt.Printf("%v\n", ll)
}
