package actions_test

import (
	"os/exec"
	"testing"

	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/stretchr/testify/require"
)

func TestUnpackCheckEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		file        string
		compression string
		commands    []string
		missing     string
	}{
		{name: "tar", file: "rootfs.tar.gz", commands: []string{"tar"}},
		{name: "missing tar", file: "rootfs.tar.gz", missing: "tar"},
		{name: "tar with compression", file: "rootfs.tar.xz", compression: "xz", commands: []string{"tar", "xz"}},
		{name: "missing compression", file: "rootfs.tar.xz", compression: "xz", commands: []string{"tar"}, missing: "xz"},
		{name: "zip", file: "files.zip", commands: []string{"unzip"}},
		{name: "missing unzip", file: "files.zip", commands: []string{"tar"}, missing: "unzip"},
		{name: "deb", file: "package.deb", commands: []string{"dpkg"}},
		{name: "origin only", file: "", commands: []string{"dpkg"}},
		{name: "origin only with compression", file: "", compression: "xz", commands: []string{"tar", "xz"}},
		{name: "origin only missing compression", file: "", compression: "xz", commands: []string{"tar"}, missing: "xz"},
		{name: "missing dpkg", file: "package.deb", commands: []string{"tar"}, missing: "dpkg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFakePath(t, tt.commands...)

			pf := actions.UnpackAction{File: tt.file, Compression: tt.compression}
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
