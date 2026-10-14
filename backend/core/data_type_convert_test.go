package core

import (
	"fmt"
	"testing"
)

func TestInt64InterfaceConvert(t *testing.T) {
	var i interface{} = int64(123456)

	v, ok := i.(int64)
	if ok == false {
		t.Error("convert to int64 fail")
	}

	fmt.Println(v)

}
