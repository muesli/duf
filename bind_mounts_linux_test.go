//go:build linux
// +build linux

package main

import (
	"testing"

	"golang.org/x/sys/unix"
)

func TestLinuxSubtreeMount(t *testing.T) {
	for _, tc := range []struct {
		name string
		line string
		bind bool
	}{
		{"ext4 directory", "61 47 8:4 /sources /src rw,relatime - ext4 /dev/sda4 rw", true},
		{"whole ext4 filesystem", "61 47 8:4 / /second rw - ext4 /dev/sda4 rw", false},
		{"namespace root", "61 47 8:4 /subtree / rw - ext4 /dev/sda4 rw", false},
		{"Btrfs subvolume", "35 33 0:31 /@persist /persist rw - btrfs /dev/sda4 rw,subvolid=256,subvol=/@persist", false},
		{"Btrfs subtree", "45 33 0:31 /@persist/var/log /var/log rw - btrfs /dev/sda4 rw,subvolid=256,subvol=/@persist", true},
		{"Btrfs sibling", "45 33 0:31 /@persist-old/data /data rw - btrfs /dev/sda4 rw,subvol=/@persist", false},
		{"Btrfs top-level subtree", "45 33 0:31 /files /files rw - btrfs /dev/sda4 rw,subvol=/", true},
		{"Btrfs missing subvolume", "45 33 0:31 /@home /home rw - btrfs /dev/sda4 rw", false},
		{"Btrfs trailing space in subvolume", `45 33 0:31 /@work\040/log /alias rw - btrfs /dev/sda4 rw,subvolid=256,subvol=/@work\040`, true},
		{"Btrfs comma in name", `45 33 0:31 /@a,b/dir /alias rw - btrfs /dev/sda4 rw,subvol=/@a\054b`, true},
		{"network export", "45 33 0:31 /export /share rw - nfs4 server:/export rw", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, fields := parseMountInfoLine(tc.line)
			if got := isLinuxSubtreeMount(fields); got != tc.bind {
				t.Errorf("isLinuxSubtreeMount() = %t, want %t", got, tc.bind)
			}
		})
	}
}

func TestOnlyBindsIncludesLoopAndSharedMemory(t *testing.T) {
	loopBind := Mount{
		Device: "/dev/loop0", Mountpoint: "/assets", Fstype: "ext4", bindMount: true,
		Blocks: 1, BlockSize: 4096, Metadata: unix.Statfs_t{Type: unix.EXT4_SUPER_MAGIC},
	}
	shmBind := Mount{
		Device: "shm", Mountpoint: "/scratch", Fstype: "tmpfs", bindMount: true,
		Blocks: 1, BlockSize: 4096, Metadata: unix.Statfs_t{Type: unix.TMPFS_MAGIC},
	}
	mounts := []Mount{loopBind, shmBind}
	filters := FilterOptions{OnlyDevices: parseCommaSeparatedValues("binds")}
	group := groupMounts(mounts, filters)[bindsMount]
	if len(group) != 2 {
		t.Fatalf("--only binds returned %d mounts, want 2", len(group))
	}
	filters.HiddenDevices = parseCommaSeparatedValues("loops")
	group = groupMounts(mounts, filters)[bindsMount]
	if len(group) != 1 || group[0].Mountpoint != "/scratch" {
		t.Errorf("--only binds --hide loops returned %v, want /scratch", group)
	}
}
