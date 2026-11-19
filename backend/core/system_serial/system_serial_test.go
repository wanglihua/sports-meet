package system_serial

import (
	"fmt"
	"testing"
)

func TestGetSerialNumber(t *testing.T) {
	serialNumber, err := GetSerial()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println(serialNumber)
}
