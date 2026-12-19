package actions

import (
	"os"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateActionFileMode(t *testing.T) {
	valid := []struct {
		yaml string
		mode os.FileMode
	}{
		{"", 0o644},
		{"mode: 0755", 0o755},
		{`mode: "0755"`, 0o755},
		{"mode: '0600'", 0o600},
		{"mode: 755", 0o755},
		{"mode: 0o755", 0o755},
		{"mode: 0644 # comment", 0o644},
		{"mode: 0", 0},
		{`mode: "4755"`, os.ModeSetuid | 0o755},
		{"mode: 2750", os.ModeSetgid | 0o750},
		{"mode: 1777", os.ModeSticky | 0o777},
	}
	for _, tc := range valid {
		t.Run(tc.yaml, func(t *testing.T) {
			var action TemplateAction
			require.NoError(t, yaml.Unmarshal([]byte(tc.yaml), &action))
			mode, err := action.fileMode()
			require.NoError(t, err)
			assert.Equal(t, tc.mode, mode)
		})
	}

	invalid := []string{`mode: "abc"`, "mode: 08", "mode: 10000", "mode: -1", "mode: 0x1ed"}
	for _, in := range invalid {
		t.Run(in, func(t *testing.T) {
			var action TemplateAction
			require.NoError(t, yaml.Unmarshal([]byte(in), &action))
			_, err := action.fileMode()
			require.Error(t, err)
		})
	}
}
