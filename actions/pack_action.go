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
rootfs is included in the tarball.
*/
package actions

import (
	"errors"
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

// tarAutoCompressionPrograms maps the file suffixes tar's --auto-compress
// option recognises to the compression program tar runs for them.
var tarAutoCompressionPrograms = map[string]string{
	".gz":   "gzip",
	".tgz":  "gzip",
	".taz":  "gzip",
	".bz2":  "bzip2",
	".tz2":  "bzip2",
	".tbz":  "bzip2",
	".tbz2": "bzip2",
	".lz":   "lzip",
	".lzma": "lzma",
	".tlz":  "lzma",
	".lzo":  "lzop",
	".xz":   "xz",
	".txz":  "xz",
	".zst":  "zstd",
	".tzst": "zstd",
}

// CheckEnvironment checks that tar and the compression program tar will
// run are available.
func (pf *PackAction) CheckEnvironment(_ *debos.Context) error {
	// With auto compression tar picks the program itself, so pigz isn't
	// used for gzip.
	var program string
	if pf.Compression == "auto" {
		program = tarAutoCompressionPrograms[path.Ext(pf.File)]
	} else {
		program = debos.TarCompressionProgram(pf.Compression)
	}

	commands := []string{"tar"}
	if program != "" {
		commands = append(commands, program)
	}

	for _, c := range commands {
		if _, err := debos.FindExecutable(c); err != nil {
			return fmt.Errorf("missing required command: %w", err)
		}
	}

	return nil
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

	sourceDir := context.Rootdir
	if len(pf.Subdir) > 0 {
		var err error
		sourceDir, err = debos.RestrictedPath(context.Rootdir, pf.Subdir)
		if err != nil {
			return fmt.Errorf("invalid subdir %s: %w", pf.Subdir, err)
		}

		if _, err := os.Stat(sourceDir); errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("subdir '%s' does not exist in rootfs", pf.Subdir)
		} else if err != nil {
			return fmt.Errorf("failed to stat %s: %w", sourceDir, err)
		}
	}

	command = append(command, "-C", sourceDir)
	command = append(command, ".")

	log.Printf("Compressing to %s\n", outfile)
	err := debos.Command{}.Run("packing", command...)
	if err != nil {
		return fmt.Errorf("failed to pack %s: %w", outfile, err)
	}

	return nil
}
