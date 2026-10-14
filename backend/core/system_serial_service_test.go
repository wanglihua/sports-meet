package core

import (
	"fmt"
	"testing"
)

func TestGetSerialNumber(t *testing.T) {
	var serialNumberService = GetSystemSerialService()
	serialNumber, err := serialNumberService.GetSerial()
	if err != nil {
		t.Error(err)
	}

	fmt.Println(serialNumber)
}
