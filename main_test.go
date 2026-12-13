package main

import "testing"

func TestValidateUsageThresholds(t *testing.T) {
	for _, value := range []string{"0.5,0.9", "0,1", "1e-1,0.8"} {
		if err := validateUsageThresholds(value); err != nil {
			t.Errorf("%q: %v", value, err)
		}
	}
	for _, value := range []string{"0.5", "0,0.5,1", ",1", "0,x", "-0.1,0.9", "0.5,1.1", "NaN,0.9", "0,+Inf", "-Inf,1"} {
		if err := validateUsageThresholds(value); err == nil {
			t.Errorf("expected error for %q", value)
		}
	}
}
