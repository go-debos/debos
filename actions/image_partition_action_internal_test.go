// Copyright (c) Qualcomm Technologies, Inc. and/or its subsidiaries.

package actions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/go-debos/debos"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeNodes redirects ensureBlockDevice to temporary sysfs and /dev
// directories. Device nodes can't be created unprivileged, so fake nodes are
// regular files holding their device number.
func fakeNodes(t *testing.T) (string, string, *[]string) {
	t.Helper()

	sys, dev := t.TempDir(), t.TempDir()
	var created []string

	oldSys, oldDev, oldMknod, oldRdev := sysBlockDir, devDir, mknod, blockNodeRdev
	t.Cleanup(func() {
		sysBlockDir, devDir, mknod, blockNodeRdev = oldSys, oldDev, oldMknod, oldRdev
	})

	sysBlockDir, devDir = sys, dev
	mknod = func(path string, mode uint32, d int) error {
		if mode&syscall.S_IFMT != syscall.S_IFBLK {
			return errors.New("not a block device")
		}
		created = append(created, path)

		return os.WriteFile(path, []byte(strconv.Itoa(d)), 0o600)
	}
	blockNodeRdev = func(path string) (uint64, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return 0, fmt.Errorf("failed to read fake node: %w", err)
		}

		return strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
	}

	return sys, dev, &created
}

func writeSysfsDev(t *testing.T, sys, name, dev string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(sys, name), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(sys, name, "dev"), []byte(dev+"\n"), 0o600))
}

func readNode(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data)
}

func TestMkdev(t *testing.T) {
	// Values as encoded by glibc's makedev()
	assert.Equal(t, uint64(0x0700), mkdev(7, 0))
	assert.Equal(t, uint64(0x0708), mkdev(7, 8))
	assert.Equal(t, uint64(0x10301), mkdev(259, 1))
	assert.Equal(t, uint64(0x110307), mkdev(259, 0x107))
	assert.Equal(t, uint64(0x103ff), mkdev(259, 0xff))
	assert.Equal(t, uint64(0x100300), mkdev(3, 0x100))
	assert.Equal(t, uint64(0x100000000000), mkdev(0x1000, 0))
}

func TestEnsureBlockDevice_CreatesMissingNode(t *testing.T) {
	sys, dev, created := fakeNodes(t)
	writeSysfsDev(t, sys, "loop8", "7:8")

	made, err := ensureBlockDevice("loop8")
	require.NoError(t, err)
	assert.True(t, made)
	assert.Equal(t, []string{filepath.Join(dev, "loop8")}, *created)
	assert.Equal(t, strconv.FormatUint(mkdev(7, 8), 10), readNode(t, filepath.Join(dev, "loop8")))
}

func TestEnsureBlockDevice_KeepsMatchingNode(t *testing.T) {
	sys, dev, created := fakeNodes(t)
	writeSysfsDev(t, sys, "loop0p1", "259:0")
	node := filepath.Join(dev, "loop0p1")
	require.NoError(t, os.WriteFile(node, []byte(strconv.FormatUint(mkdev(259, 0), 10)), 0o600))

	made, err := ensureBlockDevice("loop0p1")
	require.NoError(t, err)
	assert.False(t, made)
	assert.Empty(t, *created)
}

func TestEnsureBlockDevice_ReplacesStaleNode(t *testing.T) {
	sys, dev, created := fakeNodes(t)
	writeSysfsDev(t, sys, "loop0p1", "259:3")
	node := filepath.Join(dev, "loop0p1")
	require.NoError(t, os.WriteFile(node, []byte(strconv.FormatUint(mkdev(259, 0), 10)), 0o600))

	made, err := ensureBlockDevice("loop0p1")
	require.NoError(t, err)
	assert.True(t, made)
	assert.Equal(t, []string{node}, *created)
	assert.Equal(t, strconv.FormatUint(mkdev(259, 3), 10), readNode(t, node))
}

func TestEnsureBlockDevice_MissingSysfs(t *testing.T) {
	_, _, created := fakeNodes(t)

	made, err := ensureBlockDevice("loop0p9")
	require.Error(t, err)
	assert.False(t, made)
	assert.Empty(t, *created)
}

func TestEnsureDeviceNode_RecordsCreatedNodesOnce(t *testing.T) {
	sys, dev, _ := fakeNodes(t)
	writeSysfsDev(t, sys, "loop8", "7:8")
	node := filepath.Join(dev, "loop8")

	i := &ImagePartitionAction{}
	require.NoError(t, i.ensureDeviceNode(node))
	require.NoError(t, os.WriteFile(filepath.Join(sys, "loop8", "dev"), []byte("7:9\n"), 0o600))
	require.NoError(t, i.ensureDeviceNode(node))
	assert.Equal(t, []string{node}, i.createdNodes)
}

func TestRemoveCreatedNodes(t *testing.T) {
	dev := t.TempDir()
	kept := filepath.Join(dev, "loop0")
	nodes := []string{filepath.Join(dev, "loop8"), filepath.Join(dev, "loop8p1"), filepath.Join(dev, "loop8p2")}
	for _, node := range append([]string{kept}, nodes[:2]...) {
		require.NoError(t, os.WriteFile(node, nil, 0o600))
	}

	// A node that has already gone isn't an error
	i := &ImagePartitionAction{createdNodes: nodes}
	require.NoError(t, i.removeCreatedNodes())
	assert.Empty(t, i.createdNodes)
	for _, node := range nodes {
		assert.NoFileExists(t, node)
	}
	assert.FileExists(t, kept)
}

func TestStatBlockNodeRdev_RejectsNonBlockDevices(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	_, err := statBlockNodeRdev(file)
	require.Error(t, err)

	_, err = statBlockNodeRdev("/dev/null")
	require.Error(t, err)
}

func TestTriggerDeviceNodes_SkipsWithoutUdev(t *testing.T) {
	old := udevControl
	t.Cleanup(func() { udevControl = old })
	udevControl = filepath.Join(t.TempDir(), "control")

	// Must return without running udevadm, which would wait forever
	// for a udevd that isn't there.
	i := &ImagePartitionAction{}
	require.NoError(t, i.triggerDeviceNodes(&debos.Context{CommonContext: &debos.CommonContext{Image: "/nonexistent"}}))
}
