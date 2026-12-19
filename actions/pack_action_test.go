package actions_test

import (
	"os/exec"
	"testing"

	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/stretchr/testify/require"
)

func TestPackCheckEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		compression string
		file        string
		commands    []string
		missing     string
	}{
		{name: "none", compression: "none", commands: []string{"tar"}},
		{name: "missing tar", compression: "none", missing: "tar"},
		{name: "xz", compression: "xz", commands: []string{"tar", "xz"}},
		{name: "missing xz", compression: "xz", commands: []string{"tar"}, missing: "xz"},
		{name: "gz with gzip", compression: "gz", commands: []string{"tar", "gzip"}},
		{name: "gz with pigz", compression: "gz", commands: []string{"tar", "pigz"}},
		{name: "missing gzip", compression: "gz", commands: []string{"tar"}, missing: "gzip"},
		{name: "auto", compression: "auto", file: "out.tar.zst", commands: []string{"tar", "zstd"}},
		{name: "auto missing zstd", compression: "auto", file: "out.tar.zst", commands: []string{"tar"}, missing: "zstd"},
		{name: "auto gz needs gzip", compression: "auto", file: "out.tar.gz", commands: []string{"tar", "pigz"}, missing: "gzip"},
		{name: "auto unknown suffix", compression: "auto", file: "out.tar", commands: []string{"tar"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFakePath(t, tt.commands...)

			pf := actions.PackAction{Compression: tt.compression, File: tt.file}
			err := pf.CheckEnvironment(&debos.Context{})
			if tt.missing == "" {
				require.NoError(t, err)

				return
			}

			require.ErrorIs(t, err, exec.ErrNotFound)
			require.ErrorContains(t, err, tt.missing)
		})
	}
}
