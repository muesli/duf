package main

import "testing"

func TestSnapshotFilters(t *testing.T) {
	dataset := Mount{Fstype: "zfs", Device: "tank/home"}
	snapshot := Mount{Fstype: "zfs", Device: "tank/home@daily"}
	other := Mount{Fstype: "ext4", Device: "/dev/data@home"}

	for _, tc := range []struct {
		hide, only string
		mount      Mount
		want       bool
	}{
		{"", "", snapshot, true},
		{"snapshots", "", snapshot, false},
		{"snapshots", "", dataset, true},
		{"snapshots", "", other, true},
		{"", "snapshots", dataset, false},
		{"", "snapshots", snapshot, true},
		{"", "snapshots", other, false},
		{"", "local,snapshots", dataset, true},
		{"local", "", snapshot, false},
		{"", "network", dataset, false},
	} {
		filters := FilterOptions{
			HiddenDevices: parseCommaSeparatedValues(tc.hide),
			OnlyDevices:   parseCommaSeparatedValues(tc.only),
		}
		if err := validateGroups(filters.HiddenDevices); err != nil {
			t.Fatal(err)
		}
		if got := filters.includeLocalMount(tc.mount); got != tc.want {
			t.Errorf("hide=%q only=%q device=%s: got %t, want %t", tc.hide, tc.only, tc.mount.Device, got, tc.want)
		}
	}
}
