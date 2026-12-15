package debos_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-debos/debos"
	"github.com/stretchr/testify/require"
)

// copyTreeWithLink copies a tree holding one symlink named "link" that points
// to "new-target" and returns the destination tree.
func copyTreeWithLink(t *testing.T, prepare func(target string)) string {
	t.Helper()

	source, destination := t.TempDir(), t.TempDir()
	require.NoError(t, os.Symlink("new-target", filepath.Join(source, "link")))
	if prepare != nil {
		prepare(filepath.Join(destination, "link"))
	}
	require.NoError(t, debos.CopyTree(source, destination))

	return destination
}

func requireOnlyLink(t *testing.T, destination string) {
	t.Helper()

	link, err := os.Readlink(filepath.Join(destination, "link"))
	require.NoError(t, err)
	require.Equal(t, "new-target", link)

	entries, err := os.ReadDir(destination)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestCopyTreeSymlinkMissing(t *testing.T) {
	requireOnlyLink(t, copyTreeWithLink(t, nil))
}

func TestCopyTreeSymlinkReplacesSymlink(t *testing.T) {
	destination := copyTreeWithLink(t, func(target string) {
		require.NoError(t, os.Symlink("old-target", target))
	})
	requireOnlyLink(t, destination)
}

func TestCopyTreeSymlinkReplacesSymlinkToDirectory(t *testing.T) {
	oldDirectory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(oldDirectory, "keep"), []byte("keep contents"), 0o600))

	destination := copyTreeWithLink(t, func(target string) {
		require.NoError(t, os.Symlink(oldDirectory, target))
	})
	requireOnlyLink(t, destination)

	// The directory the old link pointed to is left alone.
	contents, err := os.ReadFile(filepath.Join(oldDirectory, "keep"))
	require.NoError(t, err)
	require.Equal(t, "keep contents", string(contents))
}

func TestCopyTreeSymlinkReplacesFile(t *testing.T) {
	destination := copyTreeWithLink(t, func(target string) {
		require.NoError(t, os.WriteFile(target, []byte("old contents"), 0o600))
	})
	requireOnlyLink(t, destination)
}

func TestCopyTreeSymlinkOverDirectoryFails(t *testing.T) {
	source, destination := t.TempDir(), t.TempDir()
	require.NoError(t, os.Symlink("new-target", filepath.Join(source, "link")))
	directory := filepath.Join(destination, "link")
	require.NoError(t, os.Mkdir(directory, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "old"), []byte("old contents"), 0o600))

	require.Error(t, debos.CopyTree(source, destination))

	// The directory and its contents are left alone, and no temporary
	// directory is left behind.
	contents, err := os.ReadFile(filepath.Join(directory, "old"))
	require.NoError(t, err)
	require.Equal(t, "old contents", string(contents))
	entries, err := os.ReadDir(destination)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestCopyTreeSymlinkedSourceOverDirectoryFails(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	require.NoError(t, os.Symlink(t.TempDir(), source))
	destination := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(destination, "keep"), []byte("keep contents"), 0o600))

	require.Error(t, debos.CopyTree(source, destination))

	contents, err := os.ReadFile(filepath.Join(destination, "keep"))
	require.NoError(t, err)
	require.Equal(t, "keep contents", string(contents))
}

func TestCopyTreeSymlinkedSourceCreatesMissingDestination(t *testing.T) {
	source := filepath.Join(t.TempDir(), "source")
	require.NoError(t, os.Symlink(t.TempDir(), source))
	destination := filepath.Join(t.TempDir(), "destination")

	require.NoError(t, debos.CopyTree(source, destination))

	info, err := os.Lstat(destination)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeSymlink)
}

func TestRestrictedPathBoundary(t *testing.T) {
	base := filepath.Join(t.TempDir(), "root")
	for _, name := range []string{"", ".", "/inside", "a/../inside"} {
		_, err := debos.RestrictedPath(base, name)
		require.NoError(t, err)
	}
	for _, name := range []string{"../outside", "../root-sibling"} {
		_, err := debos.RestrictedPath(base, name)
		require.Error(t, err)
	}
}

func TestRootRelativePath(t *testing.T) {
	for name, expected := range map[string]string{
		"": ".", "/": ".", "/inside": "inside", "a/../inside": "inside",
	} {
		result, err := debos.RootRelativePath(name)
		require.NoError(t, err, name)
		require.Equal(t, expected, result)
	}
	for _, name := range []string{"../outside", "/../outside", "a/../../outside"} {
		_, err := debos.RootRelativePath(name)
		require.Error(t, err, name)
	}
}

func TestCopyFileModeAndReplacement(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "source"), filepath.Join(dir, "destination")
	require.NoError(t, os.WriteFile(src, []byte("new"), 0o600))
	require.NoError(t, os.WriteFile(dst, []byte("old"), 0o600))

	require.NoError(t, debos.CopyFile(src, dst, 0o751))
	info, err := os.Stat(dst)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o751), info.Mode().Perm())
	content, err := os.ReadFile(dst)
	require.NoError(t, err)
	require.Equal(t, "new", string(content))
}
