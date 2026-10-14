package core

import (
	"strings"
	"testing"
)

func TestStringLeft(t *testing.T) {
	const loginUrl = "/api/login"
	const loginUrlLen = len(loginUrl)
	const url = "/api/Login?returnUrl=/admin"

	var urlLeft = url[:loginUrlLen]
	if strings.EqualFold(loginUrl, urlLeft) == false {
		t.Error("string not equal")
	}
}
