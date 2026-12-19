package actions_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/stretchr/testify/require"
)

// setFakePath replaces PATH with a directory which only contains the given
// commands.
func setFakePath(t *testing.T, commands ...string) {
	t.Helper()

	dir := t.TempDir()
	for _, c := range commands {
		require.NoError(t, os.WriteFile(filepath.Join(dir, c), []byte("#!/bin/sh\n"), 0o755))
	}
	t.Setenv("PATH", dir)
}

func TestImagePartitionCheckEnvironment(t *testing.T) {
	tests := []struct {
		name       string
		sectorSize int
		diskID     string
		partition  actions.Partition
		missing    []string
	}{
		{
			name:      "formatted partition with UUID",
			partition: actions.Partition{FS: "ext4", FSUUID: "11111111-2222-3333-4444-555555555555"},
		},
		{
			name:      "unformatted partition",
			partition: actions.Partition{FS: "none"},
		},
		{
			name:      "formatted partition without UUID needs blkid",
			partition: actions.Partition{FS: "ext4"},
			missing:   []string{"blkid"},
		},
		{
			name:      "disk ID needs sfdisk",
			diskID:    "0x12345678",
			partition: actions.Partition{FS: "none"},
			missing:   []string{"sfdisk"},
		},
		{
			name:      "partition type needs sfdisk",
			partition: actions.Partition{FS: "none", PartType: "linux"},
			missing:   []string{"sfdisk"},
		},
		{
			name:      "partition attributes need sfdisk",
			partition: actions.Partition{FS: "none", PartAttrs: []string{"2"}},
			missing:   []string{"sfdisk"},
		},
		{
			name:      "partition UUID needs sfdisk",
			partition: actions.Partition{FS: "none", PartUUID: "11111111-2222-3333-4444-555555555555"},
			missing:   []string{"sfdisk"},
		},
		{
			name:      "filesystem needs its mkfs",
			partition: actions.Partition{FS: "btrfs", FSUUID: "11111111-2222-3333-4444-555555555555"},
			missing:   []string{"mkfs.btrfs"},
		},
		{
			name:       "non-default sector size needs losetup",
			sectorSize: 4096,
			partition:  actions.Partition{FS: "none"},
			missing:    []string{"losetup"},
		},
		{
			name:      "every missing command is reported",
			partition: actions.Partition{FS: "btrfs", PartType: "linux"},
			missing:   []string{"mkfs.btrfs", "sfdisk", "blkid"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFakePath(t, "parted", "udevadm", "mkfs.ext4")

			sectorSize := tt.sectorSize
			if sectorSize == 0 {
				sectorSize = 512
			}

			i := actions.ImagePartitionAction{DiskID: tt.diskID, Partitions: []actions.Partition{tt.partition}}
			err := i.CheckEnvironment(&debos.Context{SectorSize: sectorSize})
			if len(tt.missing) == 0 {
				require.NoError(t, err)

				return
			}

			require.ErrorIs(t, err, exec.ErrNotFound)
			for _, m := range tt.missing {
				require.ErrorContains(t, err, m)
			}
		})
	}
}

func TestImagePartitionCheckEnvironmentKeepsHFSX(t *testing.T) {
	setFakePath(t, "parted", "udevadm", "blkid")

	i := actions.ImagePartitionAction{Partitions: []actions.Partition{{FS: "hfsx"}}}
	require.ErrorContains(t, i.CheckEnvironment(&debos.Context{SectorSize: 512}), "mkfs.hfsplus")
	require.Equal(t, "hfsx", i.Partitions[0].FS)
}
