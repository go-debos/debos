package actions_test

import (
	"archive/tar"
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/stretchr/testify/require"
)

func TestRootedActionPaths(t *testing.T) {
	root, artifacts, outside := t.TempDir(), t.TempDir(), t.TempDir()
	ctx := &debos.Context{
		CommonContext: &debos.CommonContext{Rootdir: root, Artifactdir: artifacts, Origins: map[string]string{"archive": filepath.Join(artifacts, "input.tar")}},
		RecipeDir:     artifacts,
	}
	require.NoError(t, os.Mkdir(filepath.Join(root, "inside"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "inside", "file"), []byte("contents"), 0o644))
	require.NoError(t, os.Symlink("inside", filepath.Join(root, "local")))
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "escape")))
	require.NoError(t, os.Symlink("../"+filepath.Base(outside), filepath.Join(root, "relative-escape")))

	pack := actions.PackAction{File: "packed.tar", Compression: "none", Subdir: "/local"}
	require.NoError(t, pack.Run(ctx))
	for _, name := range []string{"escape", "relative-escape", "../" + filepath.Base(root) + "-sibling"} {
		pack.Subdir = name
		require.Error(t, pack.Run(ctx))
	}

	f, err := os.Create(filepath.Join(artifacts, "input.tar"))
	require.NoError(t, err)
	writer := tar.NewWriter(f)
	require.NoError(t, writer.WriteHeader(&tar.Header{Name: "file", Mode: 0o644, Size: 8}))
	_, err = writer.Write([]byte("contents"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.NoError(t, f.Close())

	require.NoError(t, os.Symlink("input.tar", filepath.Join(artifacts, "local.tar")))
	unpack := actions.UnpackAction{File: "/local.tar", Destdir: "from-link"}
	require.NoError(t, unpack.Run(ctx))
	contents, err := os.ReadFile(filepath.Join(root, "from-link", "file"))
	require.NoError(t, err)
	require.Equal(t, "contents", string(contents))
	unpack.File = "../input.tar"
	require.Error(t, unpack.Run(ctx))

	unpack = actions.UnpackAction{File: "input.tar", Destdir: "/local/extracted"}
	require.NoError(t, unpack.Run(ctx))
	contents, err = os.ReadFile(filepath.Join(root, "inside", "extracted", "file"))
	require.NoError(t, err)
	require.Equal(t, "contents", string(contents))
	unpack.Origin, unpack.File, unpack.Destdir = "archive", "", "from-origin"
	require.NoError(t, unpack.Run(ctx))
	zipFile, err := os.Create(filepath.Join(artifacts, "input.zip"))
	require.NoError(t, err)
	zipWriter := zip.NewWriter(zipFile)
	entry, err := zipWriter.Create("file")
	require.NoError(t, err)
	_, err = entry.Write([]byte("zip contents"))
	require.NoError(t, err)
	require.NoError(t, zipWriter.Close())
	require.NoError(t, zipFile.Close())
	unpack.Origin, unpack.File, unpack.Destdir = "", "input.zip", "zip"
	require.NoError(t, unpack.Run(ctx))
	contents, err = os.ReadFile(filepath.Join(root, "zip", "file"))
	require.NoError(t, err)
	require.Equal(t, "zip contents", string(contents))
	unpack.Origin, unpack.File, unpack.Destdir = "", "input.tar", "escape/new"
	require.Error(t, unpack.Run(ctx))
	_, err = os.Stat(filepath.Join(outside, "new"))
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, os.Link(filepath.Join(artifacts, "input.tar"), filepath.Join(outside, "input.tar")))
	require.NoError(t, os.Symlink(filepath.Join(outside, "input.tar"), filepath.Join(artifacts, "escape.tar")))
	unpack.File, unpack.Destdir = "escape.tar", ""
	require.Error(t, unpack.Run(ctx))

	source := filepath.Join(artifacts, "source")
	require.NoError(t, os.Mkdir(source, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(source, "file"), []byte("overlay"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(source, "sticky"), 0o755))
	require.NoError(t, os.Chmod(filepath.Join(source, "sticky"), 0o755|os.ModeSticky))
	overlay := actions.OverlayAction{Source: "source", Destination: "/local"}
	require.NoError(t, overlay.Run(ctx))
	sticky, err := os.Stat(filepath.Join(root, "inside", "sticky"))
	require.NoError(t, err)
	require.NotZero(t, sticky.Mode()&os.ModeSticky)
	contents, err = os.ReadFile(filepath.Join(root, "inside", "file"))
	require.NoError(t, err)
	require.Equal(t, "overlay", string(contents))
	require.NoError(t, os.Mkdir(filepath.Join(source, "escape"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(source, "escape", "file"), []byte("overlay"), 0o644))
	overlay.Destination = "/"
	require.Error(t, overlay.Run(ctx))
	_, err = os.Stat(filepath.Join(outside, "file"))
	require.ErrorIs(t, err, os.ErrNotExist)
	overlay.Destination = "/escape/new"
	require.Error(t, overlay.Run(ctx))
}
