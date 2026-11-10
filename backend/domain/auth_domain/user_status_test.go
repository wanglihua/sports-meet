package auth_domain

import "testing"

func TestUserStatusEqual(t *testing.T) {
	var userStatus = UserStatus{}

	var enabled1 = userStatus.Enabled()
	var enabled2 = userStatus.Enabled()
	if enabled1 != enabled2 {
		t.Errorf("enabled1 should be equal to enabled2")
	}

	var disabled1 = userStatus.Disabled()
	var disabled2 = userStatus.Disabled()
	if disabled1 != disabled2 {
		t.Errorf("disabled1 should be equal to disabled2")
	}

	if enabled1 == disabled1 {
		t.Errorf("enabled1 should not be equal to disabled1")
	}
}
