package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckIdentifierLabel(t *testing.T) {
	t.Parallel()

	valid := []string{"root", "data-1", "EFI_SYSTEM", "home.2", "données"}
	for _, label := range valid {
		require.NoError(t, checkIdentifierLabel(label), "label %q", label)
	}

	invalid := []string{
		"",
		"data copy",
		"data\tcopy",
		"data\ncopy",
		"data\rcopy",
		"data\vcopy",
		"data\fcopy",
		"data\u00a0copy",
		`data\040copy`,
		`"home"`,
		"'home'",
		`ho"me`,
	}
	for _, label := range invalid {
		assert.Error(t, checkIdentifierLabel(label), "label %q", label)
	}
}

func TestCheckMountIdentifierLabel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		part    Partition
		wantErr bool
	}{
		{"uuid ignores label", Partition{Name: "root", FSLabel: "my root", MountIdentifier: "uuid"}, false},
		{"default ignores label", Partition{Name: "root", FSLabel: "my root"}, false},
		{"label", Partition{Name: "root", FSLabel: "root", MountIdentifier: "label"}, false},
		{"label with space", Partition{Name: "root", FSLabel: "my root", MountIdentifier: "label"}, true},
		{"partlabel", Partition{Name: "root", PartLabel: "root", MountIdentifier: "partlabel"}, false},
		{"partlabel with quotes", Partition{Name: "root", PartLabel: `"root"`, MountIdentifier: "partlabel"}, true},
		{"partlabel defaults to name", Partition{Name: "my root", MountIdentifier: "partlabel"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.part.checkMountIdentifierLabel()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
