/*
Pack Action

Create tarball with filesystem.

	# Yaml syntax:
	- action: pack
	  file: filename.ext
	  compression: gz
	  subdir: usr/

Mandatory properties:

- file -- name of the output tarball, relative to the artifact directory.

Optional properties:

- compression -- compression type to use. Currently 'bzip2', 'gz', 'lzip', lzma', 'lzop',
'xz' and 'zstd' compression types are supported. Use 'none' for uncompressed tarball.
Use 'auto' to pick via file extension. The 'gz' compression type will be used by default.

- subdir -- path inside the target rootfs to include in the tarball. The path must
already exist inside the target rootfs. If this property is omitted, the whole target
rootfs is included in the tarball. Symlinks in this path must be relative and remain
inside the target rootfs.
*/
package actions

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/go-debos/debos"
)

var tarOpts = map[string]string{
	"bzip2": "--bzip2",
	"gz":    "--gzip",
	"lzip":  "--lzip",
	"lzma":  "--lzma",
	"lzop":  "--lzop",
	"xz":    "--xz",
	"zstd":  "--zstd",
	"auto":  "--auto-compress",
	"none":  "",
}

// PackAction implements the pack action.
type PackAction struct {
	debos.BaseAction `yaml:",inline"`

	Compression string
	File        string
	Subdir      string
}

// NewPackAction returns a new PackAction.
func NewPackAction() *PackAction {
	d := PackAction{}
	// Use gz by default
	d.Compression = "gz"

	return &d
}

// Verify checks the properties of the pack action.
func (pf *PackAction) Verify(_ *debos.Context) error {
	_, compressionAvailable := tarOpts[pf.Compression]
	if compressionAvailable {
		return nil
	}

	possibleTypes := make([]string, 0, len(tarOpts))
	for key := range tarOpts {
		possibleTypes = append(possibleTypes, key)
	}

	return fmt.Errorf("option 'compression' has an unsupported type: `%s`; possible types are %s",
		pf.Compression, strings.Join(possibleTypes, ", "))
}

// Run runs the pack action.
func (pf *PackAction) Run(context *debos.Context) error {
	usePigz := false
	if pf.Compression == "gz" {
		if _, err := exec.LookPath("pigz"); err == nil {
			usePigz = true
		}
	}
	outfile := path.Join(context.Artifactdir, pf.File)

	command := []string{"tar"}
	command = append(command, "cf")
	command = append(command, outfile)
	command = append(command, "--xattrs")
	command = append(command, "--xattrs-include=*.*")
	if usePigz {
		command = append(command, "--use-compress-program=pigz")
	} else if tarOpts[pf.Compression] != "" {
		command = append(command, tarOpts[pf.Compression])
	}

	subdir, err := debos.RootRelativePath(context.Rootdir, pf.Subdir)
	if err != nil {
		return fmt.Errorf("invalid subdir %s: %w", pf.Subdir, err)
	}
	root, err := os.OpenRoot(context.Rootdir)
	if err != nil {
		return fmt.Errorf("failed to open rootfs: %w", err)
	}
	defer func() { _ = root.Close() }()
	source, err := root.Open(subdir)
	if err != nil {
		return fmt.Errorf("failed to open subdir %s: %w", pf.Subdir, err)
	}
	defer func() { _ = source.Close() }()

	command = append(command, "-C", "/proc/self/fd/3")
	command = append(command, ".")

	log.Printf("Compressing to %s\n", outfile)
	err = (debos.Command{ExtraFiles: []*os.File{source}}).Run("packing", command...)
	if err != nil {
		return fmt.Errorf("failed to pack %s: %w", outfile, err)
	}

	return nil
}
