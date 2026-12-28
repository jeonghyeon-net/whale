package bash

import "testing"

func TestParametersAreValidJSON(t *testing.T) {
	if !(Tool{}).Parameters().IsValid() {
		t.Fatal("invalid JSON")
	}
}
