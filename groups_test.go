package main

import "testing"

func TestLoopDeviceFilters(t *testing.T) {
	for _, tt := range []struct {
		only, hide string
		all        bool
		loop, disk bool
	}{
		{"", "", false, true, true},
		{"loops", "", false, true, false},
		{"loops,network", "", false, true, false},
		{"local", "", false, false, true},
		{"local,loops", "", false, true, true},
		{"", "loops", false, false, true},
		{"", "local", false, false, false},
		{"", "loops", true, true, true},
	} {
		filters := FilterOptions{
			OnlyDevices:   parseCommaSeparatedValues(tt.only),
			HiddenDevices: parseCommaSeparatedValues(tt.hide),
		}
		for device, want := range map[string]bool{"/dev/loop0": tt.loop, "/dev/sda1": tt.disk} {
			if got := filters.showDevice(device, localDevice, tt.all); got != want {
				t.Errorf("only=%q hide=%q all=%t device=%q: got %t, want %t",
					tt.only, tt.hide, tt.all, device, got, want)
			}
		}
	}
}
