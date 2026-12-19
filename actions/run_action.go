/*
Run Action

Allows to run any available command or script in the filesystem or
in build process host environment: specifically inside the fakemachine created
by Debos.

	# Yaml syntax:
	- action: run
	  chroot: bool
	  postprocess: bool
	  script: script name
	  command: command line
	  label: string

Properties 'command' and 'script' are mutually exclusive.

- command -- command with arguments; the command expected to be accessible in
host's or chrooted environment -- depending on 'chroot' property.

- script -- script with arguments; script must be located in recipe directory.

Optional properties:

- chroot -- run script or command in target filesystem if set to true.
Otherwise the command or script is executed within the build process, with
access to the filesystem ($ROOTDIR), the image if any ($IMAGE), the
recipe directory ($RECIPEDIR), the artifact directory ($ARTIFACTDIR) and the
directory where the image is mounted ($IMAGEMNTDIR).
In both cases it is run with root privileges. If unset, chroot is set to false and
the command or script is run in the host environment.

- label -- if non-empty, this string is used to label output. If empty,
a label is derived from the command or script.

- postprocess -- if set script or command is executed after all other commands and
has access to the recipe directory ($RECIPEDIR) and the artifact directory ($ARTIFACTDIR).
The working directory will be set to the artifact directory.
Postprocess run actions are executed on the host once the whole build has
finished, i.e. after all other actions including those of child recipes, so
they must be listed at the end of the recipe. Any other action listed after a
postprocess run action (including a recipe action) is reported with a warning,
or is an error when debos is run with --strict or the recipe sets strict: true.
This also applies to postprocess run actions in a child recipe: they are
executed after any actions listed after the recipe action in the parent recipe.
This is not detected, so recipe actions including postprocess run actions
should also be listed at the end of the parent recipe.

Properties 'chroot' and 'postprocess' are mutually exclusive.
*/
package actions

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/go-debos/debos"
	"github.com/go-debos/fakemachine"
)

const (
	maxLabelLength = 40
)

// RunAction implements the run action.
type RunAction struct {
	debos.BaseAction `yaml:",inline"`

	Chroot      bool
	PostProcess bool
	Script      string
	Command     string
	Label       string
}

// extractScriptArgs returns the path to the script, relative to the recipe directory
// and its arguments as an array.
//
// Note: this function assumes there are no spaces in the script path itself, only
// a space between the path and arguments.
func (run *RunAction) extractScriptArgs(script string, recipeDir string) (string, []string) {
	args := strings.Split(script, " ")
	scriptPath := debos.CleanPathAt(args[0], recipeDir)

	return scriptPath, args[1:]
}

// Verify checks the properties of the run action.
func (run *RunAction) Verify(context *debos.Context) error {
	if run.PostProcess && run.Chroot {
		return errors.New("cannot run postprocessing in the chroot")
	}

	if run.Script == "" && run.Command == "" {
		return errors.New("need to set 'script' or 'command'")
	}
	if run.Script != "" && run.Command != "" {
		return errors.New("'script' and 'command' are mutually exclusive")
	}

	if run.Script == "" {
		return nil
	}

	scriptPath, _ := run.extractScriptArgs(run.Script, context.RecipeDir)

	/* Check the script exists on the filesystem (following symlinks) */
	stat, err := os.Stat(scriptPath)
	if err != nil {
		return fmt.Errorf("failed to stat script %s: %w", scriptPath, err)
	}

	mode := stat.Mode()

	if !mode.IsRegular() {
		return fmt.Errorf("script %s is not a regular file or valid symlink", scriptPath)
	}

	/* Check the script is readable */
	f, err := os.Open(scriptPath)
	if err != nil {
		return fmt.Errorf("script %s is not readable: %w", scriptPath, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close script %s: %w", scriptPath, err)
	}

	/* Check the script is executable */
	if mode&0o111 == 0 {
		return fmt.Errorf("script %s is not executable", scriptPath)
	}

	return nil
}

// PreMachine prepares the run action to run in the fake machine.
func (run *RunAction) PreMachine(context *debos.Context, m *fakemachine.Machine,
	_ *[]string,
) error {
	if run.Script == "" {
		return nil
	}

	scriptPath, _ := run.extractScriptArgs(run.Script, context.RecipeDir)

	if !run.PostProcess {
		m.AddVolume(path.Dir(scriptPath))
	}

	return nil
}

func setLabelFrom(userlabel string, label string, ellipsise bool) string {
	// User-supplied label always takes precedence
	truncated := false
	actualLabel := label
	if userlabel != "" {
		actualLabel = userlabel
	}

	// The passed label is checked for length, and truncated
	if len(actualLabel) > maxLabelLength {
		actualLabel = actualLabel[:maxLabelLength]
		actualLabel = strings.TrimSpace(actualLabel)
		truncated = true
	}

	// Long labels or explicitly requested ellipsised ones gets suffix
	if truncated || ellipsise {
		actualLabel += "..."
	}

	return actualLabel
}

func writeCommandScript(command string, chroot bool, cmd *debos.Command) (string, string, error) {
	baseDir, err := filepath.Abs(os.TempDir())
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve temporary directory: %w", err)
	}

	tmpDir, err := os.MkdirTemp(baseDir, "debos-run-*")
	if err != nil {
		return "", "", fmt.Errorf("failed to create temporary directory: %w", err)
	}

	scriptPath := filepath.Join(tmpDir, "run.sh")
	if err := os.WriteFile(scriptPath, []byte(command), 0o600); err != nil {
		_ = os.RemoveAll(tmpDir)

		return "", "", fmt.Errorf("failed to write temporary command script: %w", err)
	}

	if chroot {
		cmd.AddBindMount(tmpDir, "/tmp/script")
		scriptPath = "/tmp/script/run.sh"
	}

	return tmpDir, scriptPath, nil
}

func (run *RunAction) doRun(context debos.Context) (err error) {
	var cmdline []string
	var logCmd string
	var label string
	ellipsise := false
	var cmd debos.Command

	if run.Chroot {
		cmd = debos.NewChrootCommandForContext(context)
	} else {
		cmd = debos.Command{}
	}

	var tmpDir string
	defer func() {
		if tmpDir == "" {
			return
		}

		if removeErr := os.RemoveAll(tmpDir); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to remove %s: %w", tmpDir, removeErr))
		}
	}()

	if run.Script != "" {
		scriptPath, scriptArgs := run.extractScriptArgs(run.Script, context.RecipeDir)

		if run.Chroot {
			scriptDir := path.Dir(scriptPath)
			cmd.AddBindMount(scriptDir, "/tmp/script")
			scriptPath = strings.Replace(scriptPath, scriptDir, "/tmp/script", 1)
		}

		script := append([]string{scriptPath}, scriptArgs...)
		logCmd = strings.Join(script, " ")
		cmdline = []string{"sh", "-e", "-u", "-c", logCmd}
		label = path.Base(scriptPath)
		if len(scriptArgs) > 0 {
			label += " " + strings.Join(scriptArgs, " ")
		}
	} else {
		// Write command to a temporary file to avoid hitting Linux MAX_ARG_STRLEN
		// (32 pages) when passing large templated commands via sh -c.
		var scriptPath string
		var writeErr error
		tmpDir, scriptPath, writeErr = writeCommandScript(run.Command, run.Chroot, &cmd)
		if writeErr != nil {
			return writeErr
		}

		logCmd = run.Command
		cmdline = []string{"sh", "-e", "-u", scriptPath}

		// Remove leading and trailing spaces and — importantly — newlines
		// before splitting, so that single-line scripts split into an array
		// of a single string only.
		commands := strings.Split(strings.TrimSpace(run.Command), "\n")

		// Multiline commands get labeled based on the first command
		label = commands[0]
		ellipsise = len(commands) > 1
	}

	// Calculate what label value we'll show
	label = setLabelFrom(run.Label, label, ellipsise)

	if context.Verbose {
		log.Printf("Running command \"%s\"", logCmd)
	}

	if !run.Chroot {
		cmd.AddEnvKey("RECIPEDIR", context.RecipeDir)
		cmd.AddEnvKey("ARTIFACTDIR", context.Artifactdir)
	}

	if !run.PostProcess {
		if !run.Chroot {
			cmd.AddEnvKey("ROOTDIR", context.Rootdir)
			if context.ImageMntDir != "" {
				cmd.AddEnvKey("IMAGEMNTDIR", context.ImageMntDir)
			}
		}
		if context.Image != "" {
			cmd.AddEnvKey("IMAGE", context.Image)
		}
	}

	// For PostProcess commands, set cwd to artifactdir
	if run.PostProcess {
		cmd.Dir = context.Artifactdir
	}

	if err := cmd.Run(label, cmdline...); err != nil {
		return fmt.Errorf("failed to run %s: %w", label, err)
	}

	return nil
}

// Run runs the run action.
func (run *RunAction) Run(context *debos.Context) error {
	if run.PostProcess {
		/* This runs in postprocessing instead */
		return nil
	}

	return run.doRun(*context)
}

// PostMachine finishes the run action after the fake machine has run.
func (run *RunAction) PostMachine(context *debos.Context) error {
	if !run.PostProcess {
		return nil
	}

	return run.doRun(*context)
}
