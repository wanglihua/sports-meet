package password_encrypt

import (
	"fmt"
	"strings"
	"testing"
)

func TestEncrypt(t *testing.T) {
	var encryptPassword = Encrypt("111111", "8de6b7a66aa836ecf89ed9b8a7ff21488cdc59d1953f7c107ca67aa2c511c601")

	// 111111 a82c1022ba1dd6035f79783de62dfe3c7b37866a4e0233a4e7ffc6083badc784

	fmt.Println(encryptPassword)

	if strings.EqualFold(encryptPassword, "a82c1022ba1dd6035f79783de62dfe3c7b37866a4e0233a4e7ffc6083badc784") != true {
		t.Errorf("password encrypt fail")
	}
}

func TestGenerateSalt(t *testing.T) {
	var salt = GenerateSalt()

	fmt.Println(salt)

	if len(salt) < 10 {
		t.Errorf("wrong salt")
	}
}
