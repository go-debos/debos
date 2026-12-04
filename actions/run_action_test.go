package actions_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/stretchr/testify/require"
)

func TestRunActionLargeCommand(t *testing.T) {
	tmpDir := t.TempDir()
	outFile := filepath.Join(tmpDir, "out.txt")
	ctx := &debos.Context{
		RecipeDir:     tmpDir,
		CommonContext: &debos.CommonContext{Artifactdir: tmpDir, Rootdir: tmpDir},
	}

	// Exceed Linux MAX_ARG_STRLEN (32 * PAGE_SIZE) for a single argv element.
	limit := 32 * os.Getpagesize()
	pad := "# padding line to exceed MAX_ARG_STRLEN\n"
	cmd := strings.Repeat(pad, limit/len(pad)+10) + "printf ok > '" + outFile + "'\n"
	require.Greater(t, len(cmd), limit)

	require.NoError(t, (&actions.RunAction{Command: cmd}).Run(ctx))

	data, err := os.ReadFile(outFile)
	require.NoError(t, err)
	require.Equal(t, "ok", string(data))
}

func TestRunActionShellFlags(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := &debos.Context{
		RecipeDir:     tmpDir,
		CommonContext: &debos.CommonContext{Artifactdir: tmpDir, Rootdir: tmpDir},
	}

	marker := filepath.Join(tmpDir, "should-not-exist")
	require.Error(t, (&actions.RunAction{Command: "false\ntouch '" + marker + "'"}).Run(ctx))
	_, err := os.Stat(marker)
	require.ErrorIs(t, err, os.ErrNotExist)

	require.Error(t, (&actions.RunAction{Command: "echo $DEBOS_TEST_UNSET_VAR_739"}).Run(ctx))
}
