package user_status

import "testing"

func TestUserStatusEqual(t *testing.T) {
	var enabled1 = Enabled()
	var enabled2 = Enabled()
	if enabled1 != enabled2 {
		t.Errorf("enabled1 should be equal to enabled2")
	}

	var disabled1 = Disabled()
	var disabled2 = Disabled()
	if disabled1 != disabled2 {
		t.Errorf("disabled1 should be equal to disabled2")
	}

	if enabled1 == disabled1 {
		t.Errorf("enabled1 should not be equal to disabled1")
	}
}
