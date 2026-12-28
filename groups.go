package main

import (
	"strings"
)

const (
	localDevice   = "local"
	networkDevice = "network"
	fuseDevice    = "fuse"
	specialDevice = "special"
	loopsDevice   = "loops"
	bindsMount    = "binds"
)

// FilterOptions contains all filters.
type FilterOptions struct {
	HiddenDevices map[string]struct{}
	OnlyDevices   map[string]struct{}

	HiddenFilesystems map[string]struct{}
	OnlyFilesystems   map[string]struct{}

	HiddenMountPoints map[string]struct{}
	OnlyMountPoints   map[string]struct{}
}

func (f FilterOptions) showDevice(device, group string, showAll bool) bool {
	if strings.HasPrefix(device, "/dev/loop") {
		if _, hidden := f.HiddenDevices[loopsDevice]; hidden && !showAll {
			return false
		}
		// Loop devices share a table with other devices, so --only
		// must match the "loops" selector on each individual row.
		if len(f.OnlyDevices) != 0 {
			_, selected := f.OnlyDevices[loopsDevice]
			return selected
		}
	}

	_, selected := f.OnlyDevices[group]
	_, hidden := f.HiddenDevices[group]
	return showAll || selected || (len(f.OnlyDevices) == 0 && !hidden)
}

// renderTables renders all tables.
func renderTables(m []Mount, filters FilterOptions, opts TableOptions) {
	deviceMounts := make(map[string][]Mount)
	hasOnlyDevices := len(filters.OnlyDevices) != 0

	_, hideBinds := filters.HiddenDevices[bindsMount]
	_, onlyBinds := filters.OnlyDevices[bindsMount]

	// sort/filter devices
	for _, v := range m {
		if len(filters.OnlyFilesystems) != 0 {
			// skip not onlyFs
			if _, ok := filters.OnlyFilesystems[strings.ToLower(v.Fstype)]; !ok {
				continue
			}
		} else {
			// skip hideFs
			if _, ok := filters.HiddenFilesystems[strings.ToLower(v.Fstype)]; ok {
				continue
			}
		}

		// skip hidden devices
		if isHiddenFs(v) && !*all {
			continue
		}

		// skip bind-mounts
		if strings.Contains(v.Opts, "bind") {
			if (hasOnlyDevices && !onlyBinds) || (hideBinds && !*all) {
				continue
			}
		}

		// skip special devices
		if v.Blocks == 0 && !*all {
			continue
		}

		// skip zero size devices
		if v.BlockSize == 0 && !*all {
			continue
		}

		// skip not only mount point
		if len(filters.OnlyMountPoints) != 0 {
			if !findInKey(v.Mountpoint, filters.OnlyMountPoints) {
				continue
			}
		}

		// skip hidden mount point
		if len(filters.HiddenMountPoints) != 0 {
			if findInKey(v.Mountpoint, filters.HiddenMountPoints) {
				continue
			}
		}

		t := deviceType(v)
		if filters.showDevice(v.Device, t, *all) {
			deviceMounts[t] = append(deviceMounts[t], v)
		}
	}

	// print tables
	for _, devType := range groups {
		if mounts := deviceMounts[devType]; len(mounts) > 0 {
			printTable(devType, mounts, opts)
		}
	}
}
