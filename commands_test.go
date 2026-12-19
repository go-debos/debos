package debos_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/go-debos/debos"
	"github.com/stretchr/testify/require"
)

func TestBasicCommand(t *testing.T) {
	require.NoError(t, debos.Command{}.Run("out", "ls", "-l"))
}

func TestEmptyCommand(t *testing.T) {
	require.EqualError(t, debos.Command{}.Run("out"), "no command given")
}

func TestUnknownChrootMethod(t *testing.T) {
	cmd := debos.Command{ChrootMethod: 42}
	require.EqualError(t, cmd.Run("out", "ls"), "unknown chroot method 42")
}

func TestBasicCommandFailure(t *testing.T) {
	err := debos.Command{}.Run("out", "this-command-does-not-exist")
	require.Error(t, err)
}

func TestFindExecutable(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "executable")
	require.NoError(t, os.WriteFile(executable, []byte("#!/bin/sh\n"), 0o755))
	notExecutable := filepath.Join(dir, "not-executable")
	require.NoError(t, os.WriteFile(notExecutable, []byte("#!/bin/sh\n"), 0o644))
	t.Setenv("PATH", dir)

	path, err := debos.FindExecutable("executable")
	require.NoError(t, err)
	require.Equal(t, executable, path)

	path, err = debos.FindExecutable(executable)
	require.NoError(t, err)
	require.Equal(t, executable, path)

	_, err = debos.FindExecutable("not-executable")
	require.ErrorIs(t, err, exec.ErrNotFound)
	require.EqualError(t, err, "not-executable: "+exec.ErrNotFound.Error())

	_, err = debos.FindExecutable("does-not-exist")
	require.ErrorIs(t, err, exec.ErrNotFound)

	_, err = debos.FindExecutable(notExecutable)
	require.ErrorIs(t, err, fs.ErrPermission)

	_, err = debos.FindExecutable(filepath.Join(dir, "does-not-exist"))
	require.ErrorIs(t, err, fs.ErrNotExist)
}
