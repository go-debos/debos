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

Optional properties:

- origin -- reference to a named file or directory.
The default value is 'artifacts' directory in case if this property is omitted.

- destdir -- path inside the target rootfs to extract the tarball to. The
path will be created inside the target rootfs if it doesn't already exist.
If this property is omitted, the tarball is extracted to the root directory of
the target rootfs.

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

// CheckEnvironment checks that the commands needed to unpack the archive
// are available.
func (pf *UnpackAction) CheckEnvironment(_ *debos.Context) error {
	// Without a file name the archive is the origin itself, so its type is
	// only known once it exists, unless the compression shows it's a tarball.
	if pf.File == "" && pf.Compression == "" {
		return nil
	}

	archive, err := debos.NewArchive(pf.File)
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", pf.File, err)
	}

	var commands []string
	switch archive.Type() {
	case debos.Tar:
		commands = append(commands, "tar")
		// Without an explicit compression tar detects it from the archive,
		// so the program it will run isn't known yet.
		if program := debos.TarCompressionProgram(pf.Compression); program != "" {
			commands = append(commands, program)
		}
	case debos.Zip:
		commands = append(commands, "unzip")
	case debos.Deb:
		commands = append(commands, "dpkg")
	default:
	}

	for _, c := range commands {
		if _, err := debos.FindExecutable(c); err != nil {
			return fmt.Errorf("missing required command: %w", err)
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

	infile, err := debos.RestrictedPath(origin, pf.File)
	if err != nil {
		return fmt.Errorf("invalid file %s: %w", pf.File, err)
	}

	archive, err := debos.NewArchive(infile)
	if err != nil {
		return fmt.Errorf("failed to open archive %s: %w", infile, err)
	}
	if len(pf.Compression) > 0 {
		if err := archive.AddOption("tarcompression", pf.Compression); err != nil {
			return fmt.Errorf("failed to set archive compression: %w", err)
		}
	}

	destDir := context.Rootdir
	if len(pf.Destdir) > 0 {
		destDir, err = debos.RestrictedPath(context.Rootdir, pf.Destdir)
		if err != nil {
			return fmt.Errorf("invalid destdir %s: %w", pf.Destdir, err)
		}

		err := os.MkdirAll(destDir, 0o755)
		if err != nil {
			return fmt.Errorf("could not create destination '%s' inside target rootfs: %w", destDir, err)
		}
	}

	if err := archive.Unpack(destDir); err != nil {
		return fmt.Errorf("failed to unpack %s: %w", infile, err)
	}

	return nil
}
