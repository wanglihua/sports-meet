package password_service

import (
	"fmt"
	"strings"
	"testing"
)

func TestEncrypt(t *testing.T) {
	var passwordService = GetPasswordService()
	var encryptPassword = passwordService.Encrypt("111111", "great_xyz_salt")

	// 111111 f82f9bfc136b2761b8ad4973997381849eb9eda510550f94d2974b471d8ce16f

	if strings.EqualFold(encryptPassword, "f82f9bfc136b2761b8ad4973997381849eb9eda510550f94d2974b471d8ce16f") != true {
		t.Errorf("password encrypt fail")
	}
}

func TestGenerateSalt(t *testing.T) {
	var passwordService = GetPasswordService()
	var salt = passwordService.GenerateSalt()

	fmt.Println(salt)

	if len(salt) < 10 {
		t.Errorf("wrong salt")
	}
}
