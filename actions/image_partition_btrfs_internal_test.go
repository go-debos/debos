package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSubvolumePropertyOrder(t *testing.T) {
	t.Parallel()

	assert.Empty(t, subvolumePropertyOrder(nil))
	assert.Equal(t, []string{"compression"}, subvolumePropertyOrder(map[string]string{"compression": "zstd"}))
	assert.Equal(t, []string{"compression", "label", "ro"}, subvolumePropertyOrder(map[string]string{
		"ro":          "true",
		"label":       "data",
		"compression": "zstd",
	}))
}

func TestVerifyMountpointSubvolume(t *testing.T) {
	t.Parallel()

	btrfs := &Partition{
		Name: "root",
		FS:   "btrfs",
		Subvolumes: []Subvolume{
			{Name: "@"},
			{Name: "@home"},
			{Name: "with space"},
			{Name: "with,comma"},
		},
	}
	ext4 := &Partition{Name: "data", FS: "ext4"}

	tests := []struct {
		name    string
		mount   Mountpoint
		wantErr bool
	}{
		{"no subvolume", Mountpoint{Mountpoint: "/data", part: ext4}, false},
		{"subvolume", Mountpoint{Mountpoint: "/", Subvolume: "@", part: btrfs}, false},
		{"subvolume with options", Mountpoint{Mountpoint: "/home", Subvolume: "@home", Options: []string{"compress=zstd", "noatime"}, part: btrfs}, false},
		{"not btrfs", Mountpoint{Mountpoint: "/data", Subvolume: "@", part: ext4}, true},
		{"undefined subvolume", Mountpoint{Mountpoint: "/", Subvolume: "@missing", part: btrfs}, true},
		{"name with space", Mountpoint{Mountpoint: "/", Subvolume: "with space", part: btrfs}, true},
		{"name with comma", Mountpoint{Mountpoint: "/", Subvolume: "with,comma", part: btrfs}, true},
		{"subvol option", Mountpoint{Mountpoint: "/", Subvolume: "@", Options: []string{"subvol=@home"}, part: btrfs}, true},
		{"subvolid option", Mountpoint{Mountpoint: "/", Subvolume: "@", Options: []string{"subvolid=256"}, part: btrfs}, true},
		{"embedded subvol option", Mountpoint{Mountpoint: "/", Subvolume: "@", Options: []string{"compress=zstd,subvol=@home"}, part: btrfs}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := verifyMountpointSubvolume(&tt.mount)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
