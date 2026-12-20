/*
Unpack Action

Unpack files from archive to the filesystem.
Useful for creating target rootfs from saved tarball with prepared file structure.

Only (compressed) tar archives are supported currently.

	# Yaml syntax:
	- action: unpack
	  origin: name
	  file: file.ext
	  destdir: usr/
	  compression: gz

Mandatory properties:

- file -- archive's file name. It is possible to skip this property if 'origin'
referenced to downloaded file.

One of the mandatory properties may be omitted with limitations mentioned above.
It is expected to find archive with name pointed in `file` property inside of `origin` in case if both properties are used.
Symlinks in a nonempty file path must be relative and remain inside the origin directory.

Optional properties:

- origin -- reference to a named file or directory.
The default value is 'artifacts' directory in case if this property is omitted.

- destdir -- path inside the target rootfs to extract the tarball to. The
path will be created inside the target rootfs if it doesn't already exist.
If this property is omitted, the tarball is extracted to the root directory of
the target rootfs. Symlinks in this path must be relative and remain inside the
target rootfs.

- compression -- optional hint for unpack allowing to use proper compression method.

Currently 'bzip2', 'gz', 'lzip', 'lzma', 'lzop', 'xz', 'zstd' and 'none' compression
types are supported. If this property is omitted or set to 'none', no compression
type is passed to tar, which autodetects the compression type from the archive
contents; uncompressed tarballs are unpacked as-is. The 'none' type is accepted
for symmetry with the pack action.
*/
package actions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-debos/debos"
)

// UnpackAction implements the unpack action.
type UnpackAction struct {
	debos.BaseAction `yaml:",inline"`

	Compression string
	Origin      string
	File        string
	Destdir     string
}

// Verify checks the properties of the unpack action.
func (pf *UnpackAction) Verify(_ *debos.Context) error {
	if len(pf.Origin) == 0 && len(pf.File) == 0 {
		return errors.New("filename can't be empty. Please add 'file' and/or 'origin' property")
	}

	archive, err := debos.NewArchive(pf.File)
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", pf.File, err)
	}
	if len(pf.Compression) > 0 {
		if archive.Type() != debos.Tar {
			return errors.New("option 'compression' is supported for Tar archives only")
		}
		if err := archive.AddOption("tarcompression", pf.Compression); err != nil {
			return fmt.Errorf("'%s': %w", pf.File, err)
		}
	}

	return nil
}

// Run runs the unpack action.
func (pf *UnpackAction) Run(context *debos.Context) error {
	var origin string

	if len(pf.Origin) > 0 {
		var found bool
		// Try to get a filename from origins first
		origin, found = context.Origin(pf.Origin)
		if !found {
			return fmt.Errorf("origin not found '%s'", pf.Origin)
		}
	} else {
		origin = context.Artifactdir
	}

	infile := origin
	name := ""
	if pf.File != "" {
		var err error
		name, err = debos.RootRelativePath(pf.File)
		if err != nil {
			return fmt.Errorf("invalid file %s: %w", pf.File, err)
		}
		infile = filepath.Join(origin, name)
	}

	archive, err := debos.NewArchive(infile)
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", infile, err)
	}
	var input *os.File
	if pf.File == "" {
		input, err = os.Open(origin)
	} else {
		input, err = os.OpenInRoot(origin, name)
	}
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", infile, err)
	}
	defer func() { _ = input.Close() }()

	destDir, err := debos.RootRelativePath(pf.Destdir)
	if err != nil {
		return fmt.Errorf("invalid destdir %s: %w", pf.Destdir, err)
	}
	root, err := os.OpenRoot(context.Rootdir)
	if err != nil {
		return fmt.Errorf("failed to open rootfs: %w", err)
	}
	defer func() { _ = root.Close() }()
	if err := debos.MkdirAllInRoot(root, destDir, 0o755); err != nil {
		return fmt.Errorf("could not create destination '%s' inside target rootfs: %w", destDir, err)
	}
	destination, err := root.Open(destDir)
	if err != nil {
		return fmt.Errorf("could not open destination '%s' inside target rootfs: %w", destDir, err)
	}
	defer func() { _ = destination.Close() }()

	archive, err = debos.NewArchive("/proc/self/fd/3", archive.Type())
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", infile, err)
	}
	if len(pf.Compression) > 0 {
		if err := archive.AddOption("tarcompression", pf.Compression); err != nil {
			return fmt.Errorf("failed to set archive compression: %w", err)
		}
	}
	if err := archive.UnpackWithFiles("/proc/self/fd/4", input, destination); err != nil {
		return fmt.Errorf("failed to unpack %s: %w", infile, err)
	}

	return nil
}
