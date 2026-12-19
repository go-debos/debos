// Command debos is the debos image builder command line tool.
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/docker/go-units"
	"github.com/go-debos/debos"
	"github.com/go-debos/debos/actions"
	"github.com/go-debos/fakemachine"
	"github.com/jessevdk/go-flags"
)

var Version string

func determineVersionFromBuild() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}

	// Try vcs version first as it will only be set on a local build
	var revision string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	if revision != "" {
		if modified {
			return revision + "-dirty"
		}

		return revision
	}

	if info.Main.Version != "" {
		return info.Main.Version
	}

	return "unknown"
}

func handleError(context *debos.Context, err error, a debos.Action, stage string) bool {
	if err == nil {
		return false
	}

	context.State = debos.Failed
	log.Printf("Action `%s` failed at stage %s, error: %s", a, stage, err)
	debos.DebugShell(*context)

	return true
}

func doRun(r actions.Recipe, context *debos.Context) (success bool) { //nolint:nonamedreturns // deferred cleanups must be able to clear success
	for _, a := range r.Actions {
		log.Printf("==== %s ====\n", a)
		err := a.Run(context)

		// Cleanup after all actions which attempted to run, even if the
		// previous cleanup failed. Fail on any errors produced during cleanup,
		// but allow all actions to cleanup before failing.
		defer func(action debos.Action) {
			err := action.Cleanup(context)

			if handleError(context, err, action, "Cleanup") {
				success = false
			}
		}(a)

		// Check the state of Run method
		if handleError(context, err, a, "Run") {
			return false
		}
	}

	return true
}

func warnLocalhost(variable string, value string) {
	message := `WARNING: Environment variable %[1]s contains a reference to
		    localhost. This may not work when running from fakemachine.
		    Consider using an address that is valid on your network.`

	if strings.Contains(value, "localhost") ||
		strings.Contains(value, "127.0.0.1") ||
		strings.Contains(value, "::1") {
		log.Printf(message, variable)
	}
}

// machineLogDir is where the directory holding the log file is shared inside
// the fakemachine. fakemachine can't mount at paths containing whitespace, so
// a fixed path is used rather than the host path.
const machineLogDir = "/debos-log"

// openLogFile opens (or creates) the log file in append mode. The name "auto"
// generates a timestamped file name in dir. The absolute path of the log file
// is returned with symlinks resolved, so its directory can be shared with the
// fakemachine.
//
// Only output from the log package is written to the log file. Boot/console
// messages shown with --show-boot are written by the fakemachine backend
// directly to stdout and are not included in the log file.
func openLogFile(name string, dir string) (string, *os.File, error) {
	if name == "auto" {
		name = path.Join(dir, fmt.Sprintf("debos-%s.log", time.Now().Format("20060102-150405")))
	}

	name, err := debos.CleanPath(name)
	if err != nil {
		return "", nil, fmt.Errorf("failed to resolve log file path: %w", err)
	}

	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return "", nil, fmt.Errorf("failed to open log file %s: %w", name, err)
	}

	realName, err := filepath.EvalSymlinks(name)
	if err != nil {
		return "", nil, errors.Join(fmt.Errorf("failed to resolve log file path: %w", err), f.Close())
	}

	return realName, f, nil
}

func main() { //nolint:cyclop,maintidx // defers stacked in main must run when it returns
	context := debos.Context{
		CommonContext: &debos.CommonContext{},
		RecipeDir:     "",
		Architecture:  "",
		SectorSize:    512,
	}
	var options struct {
		Backend            string            `short:"b" long:"fakemachine-backend" description:"Fakemachine backend to use" default:"auto"`
		ArtifactDir        string            `long:"artifactdir" description:"Directory for packed archives and ostree repositories (default: current directory)"`
		InternalImage      string            `long:"internal-image" hidden:"true"`
		TemplateVars       map[string]string `short:"t" long:"template-var" description:"Template variables (use -t VARIABLE:VALUE syntax)"`
		DebugShell         bool              `long:"debug-shell" description:"Fall into interactive shell on error"`
		Shell              string            `short:"s" long:"shell" description:"Redefine interactive shell binary (default: bash)" optionsl:"" default:"/bin/bash"`
		ScratchSize        string            `long:"scratchsize" description:"Size of disk-backed scratch space (parsed with human-readable suffix; assumed bytes if no suffix)"`
		CPUs               int               `short:"c" long:"cpus" description:"Number of CPUs to use for build VM" default:"2"`
		Memory             string            `short:"m" long:"memory" description:"Amount of memory for build VM (parsed with human-readable suffix; assumed bytes if no suffix)" default:"2Gb"`
		ShowBoot           bool              `long:"show-boot" description:"Show boot/console messages from the fakemachine"`
		EnvironVars        map[string]string `short:"e" long:"environ-var" description:"Environment variables (use -e VARIABLE:VALUE syntax)"`
		Verbose            bool              `short:"v" long:"verbose" description:"Verbose output"`
		LogFile            string            `long:"log" optional:"yes" optional-value:"auto" value-name:"FILE" description:"Write log output to FILE (default: debos-<timestamp>.log in the artifact directory)"`
		PrintRecipe        bool              `long:"print-recipe" description:"Print the final recipe"`
		DryRun             bool              `long:"dry-run" description:"Check the final recipe and verify all actions without executing them"`
		Strict             bool              `long:"strict" description:"Treat recipe validation warnings as errors"`
		DisableFakeMachine bool              `long:"disable-fakemachine" description:"Do not use fakemachine"`
		Version            bool              `long:"version" description:"Print debos version"`
	}

	// These are the environment variables that will be detected on the
	// host and propagated to fakemachine. These are listed lower case, but
	// they are detected and configured in both lower case and upper case.
	environVars := [...]string{
		"http_proxy",
		"https_proxy",
		"ftp_proxy",
		"rsync_proxy",
		"all_proxy",
		"no_proxy",
	}

	// Allow to run all deferred calls prior to os.Exit()
	defer func(context debos.Context) {
		if context.State == debos.Failed {
			os.Exit(1)
		}
	}(context)

	parser := flags.NewParser(&options, flags.Default)
	fakemachineBackends := parser.FindOptionByLongName("fakemachine-backend")
	fakemachineBackends.Choices = fakemachine.BackendNames()

	args, err := parser.Parse()
	if err != nil {
		var flagsErr *flags.Error
		if errors.As(err, &flagsErr) && flagsErr.Type == flags.ErrHelp {
			return
		}
		context.State = debos.Failed

		return
	}

	if options.Version {
		// Use the injected Version from build system if set.
		// Otherwise try to determine the version from the debug info.
		if len(Version) == 0 {
			Version = determineVersionFromBuild()
		}
		fmt.Printf("debos %v\n", Version)

		return
	}

	var logFile string
	if options.LogFile != "" {
		logDir := options.ArtifactDir
		if logDir == "" {
			logDir, _ = os.Getwd()
		}

		var f *os.File
		logFile, f, err = openLogFile(options.LogFile, logDir)
		if err != nil {
			log.Printf("Couldn't open log file: %v\n", err)
			context.State = debos.Failed

			return
		}
		defer func() {
			if err := f.Close(); err != nil {
				log.Printf("Failed to close log file: %v\n", err)
			}
		}()

		// Announce the log file before duplicating the output to it, so
		// the log doesn't name itself
		if !fakemachine.InMachine() {
			log.Printf("Writing log to %s\n", logFile)
		}
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	}

	if len(args) != 1 {
		log.Println("No recipe given!")
		context.State = debos.Failed

		return
	}

	if options.DisableFakeMachine && options.Backend != "auto" {
		log.Println("--disable-fakemachine and --fakemachine-backend are mutually exclusive")
		context.State = debos.Failed

		return
	}

	// Set interactive shell binary only if '--debug-shell' options passed
	if options.DebugShell {
		context.DebugShell = options.Shell
	}

	if options.PrintRecipe {
		context.PrintRecipe = options.PrintRecipe
	}

	if options.Verbose {
		context.Verbose = options.Verbose
	}

	if options.Strict {
		context.Strict = options.Strict
	}

	file, err := debos.CleanPath(args[0])
	if err == nil {
		_, err = os.Stat(file)
	}

	r := actions.Recipe{}
	if err == nil {
		err = r.Parse(file, options.PrintRecipe, options.Verbose, options.Strict, options.TemplateVars)
	}
	if err != nil {
		actions.LogParseError(file, err)
		context.State = debos.Failed

		return
	}

	/* If fakemachine is used the outer fake machine will never use the
	 * scratchdir, so just set it to /scratch as a dummy to prevent the
	 * outer debos creating a temporary directory */
	context.Scratchdir = "/scratch"

	runInFakeMachine := !options.DisableFakeMachine && !fakemachine.InMachine()
	var m *fakemachine.Machine
	if runInFakeMachine {
		// attempt to create a fakemachine
		m, err = fakemachine.NewMachineWithBackend(options.Backend)
		if err != nil {
			log.Printf("Couldn't create fakemachine: %v", err)

			/* fallback to running on the host unless the user has chosen
			 * a specific backend */
			if options.Backend != "auto" {
				context.State = debos.Failed

				return
			}
			log.Printf("fakemachine not supported, running on the host!")
			runInFakeMachine = false
		}
	}

	// if running on the host create a scratchdir
	if !runInFakeMachine && !fakemachine.InMachine() {
		cwd, err := os.Getwd()
		if err == nil {
			context.Scratchdir, err = os.MkdirTemp(cwd, ".debos-")
		}
		if err != nil {
			log.Printf("Failed to create scratchdir: %v", err)
			context.State = debos.Failed

			return
		}
		defer func() {
			if err := os.RemoveAll(context.Scratchdir); err != nil {
				log.Printf("Failed to remove scratchdir %s: %v", context.Scratchdir, err)
				context.State = debos.Failed
			}
		}()
	}

	context.Rootdir = path.Join(context.Scratchdir, "root")
	context.Image = options.InternalImage
	context.RecipeDir = path.Dir(file)

	context.Artifactdir, err = debos.CleanPath(options.ArtifactDir)
	if err != nil {
		log.Println(err)
		context.State = debos.Failed

		return
	}
	if dirInfo, err := os.Stat(context.Artifactdir); err != nil || !dirInfo.IsDir() {
		log.Printf("Artifact Directory %s does not exist or is not a directory\n", context.Artifactdir)
		context.State = debos.Failed

		return
	}

	// Initialise origins map
	context.Origins = make(map[string]string)
	context.Origins["artifacts"] = context.Artifactdir
	context.Origins["filesystem"] = context.Rootdir
	context.Origins["recipe"] = context.RecipeDir

	context.Architecture = r.Architecture
	context.SectorSize = r.SectorSize

	context.State = debos.Success

	// Initialize environment variables map
	context.EnvironVars = make(map[string]string)

	// First add variables from host
	for _, e := range environVars {
		lowerVar := strings.ToLower(e) // lowercase not really needed
		lowerVal := os.Getenv(lowerVar)
		if lowerVal != "" {
			context.EnvironVars[lowerVar] = lowerVal
		}

		upperVar := strings.ToUpper(e)
		upperVal := os.Getenv(upperVar)
		if upperVal != "" {
			context.EnvironVars[upperVar] = upperVal
		}
	}

	// Then add/overwrite with variables from command line
	for k, v := range options.EnvironVars {
		// Allows the user to unset environ variables with -e
		if v == "" {
			delete(context.EnvironVars, k)
		} else {
			context.EnvironVars[k] = v
		}
	}

	for _, a := range r.Actions {
		err = a.Verify(&context)
		if handleError(&context, err, a, "Verify") {
			return
		}
	}

	if options.DryRun {
		log.Printf("==== Recipe done (Dry run) ====")

		return
	}

	// The deferred PostMachineCleanup calls must run when main returns.
	if runInFakeMachine { //nolint:nestif // splitting it out would move the defers
		var args []string

		memsize, err := units.RAMInBytes(options.Memory)
		if err != nil {
			log.Printf("Couldn't parse memory size: %v\n", err)
			context.State = debos.Failed

			return
		}

		memsizeMB := int(memsize / 1024 / 1024)
		if memsizeMB < 256 {
			log.Printf("WARNING: Memory size of %dMB is less than recommended minimum 256MB\n", memsizeMB)
		}
		m.SetMemory(memsizeMB)

		m.SetNumCPUs(options.CPUs)
		m.SetSectorSize(r.SectorSize)

		if options.ScratchSize != "" {
			size, err := units.FromHumanSize(options.ScratchSize)
			if err != nil {
				log.Printf("Couldn't parse scratch size: %v\n", err)
				context.State = debos.Failed

				return
			}

			scratchsizeMB := int(size / 1000 / 1000)
			if scratchsizeMB < 512 {
				log.Printf("WARNING: Scratch size of %dMB is less than recommended minimum 512MB\n", scratchsizeMB)
			}
			m.SetScratch(size, "")
		}

		m.SetShowBoot(options.ShowBoot)

		// Puts in a format that is compatible with output of os.Environ()
		if context.EnvironVars != nil {
			EnvironString := []string{}
			for k, v := range context.EnvironVars {
				warnLocalhost(k, v)
				EnvironString = append(EnvironString, fmt.Sprintf("%s=%s", k, v))
			}
			m.SetEnviron(EnvironString) // And save the resulting environ vars on m
		}

		m.AddVolume(context.Artifactdir)
		args = append(args, "--artifactdir", context.Artifactdir)

		for k, v := range options.TemplateVars {
			args = append(args, "--template-var", fmt.Sprintf("%s:%s", k, v))
		}

		for k, v := range options.EnvironVars {
			args = append(args, "--environ-var", fmt.Sprintf("%s:%s", k, v))
		}

		m.AddVolume(context.RecipeDir)
		args = append(args, file)

		if options.DebugShell {
			args = append(args, "--debug-shell")
			args = append(args, "--shell", options.Shell)
		}

		if options.Verbose {
			args = append(args, "--verbose")
		}

		if options.Strict {
			args = append(args, "--strict")
		}

		if logFile != "" {
			m.AddVolumeAt(path.Dir(logFile), machineLogDir)
			args = append(args, "--log="+path.Join(machineLogDir, path.Base(logFile)))
		}

		for _, a := range r.Actions {
			// Stack PostMachineCleanup methods
			defer func(action debos.Action) {
				err := action.PostMachineCleanup(&context)

				// Report errors but do not stop execution.
				handleError(&context, err, action, "PostMachineCleanup")
			}(a)

			err = a.PreMachine(&context, m, &args)
			if handleError(&context, err, a, "PreMachine") {
				return
			}
		}

		// Silence extra output from fakemachine unless the --verbose flag was passed.
		m.SetQuiet(!options.Verbose)

		exitcode, err := m.RunInMachineWithArgs(args)
		if err != nil {
			log.Printf("Couldn't start fakemachine: %v\n", err)
			context.State = debos.Failed

			return
		}

		if exitcode != 0 {
			log.Printf("fakemachine failed with non-zero exitcode: %d\n", exitcode)
			context.State = debos.Failed

			return
		}

		for _, a := range r.Actions {
			err = a.PostMachine(&context)
			if handleError(&context, err, a, "PostMachine") {
				return
			}
		}

		log.Printf("==== Recipe done ====")

		return
	}

	if !fakemachine.InMachine() {
		for _, a := range r.Actions {
			// Stack PostMachineCleanup methods
			defer func(action debos.Action) {
				err := action.PostMachineCleanup(&context)

				// Report errors but do not stop execution.
				handleError(&context, err, action, "PostMachineCleanup")
			}(a)

			err = a.PreNoMachine(&context)
			if handleError(&context, err, a, "PreNoMachine") {
				return
			}
		}
	}

	// Create Rootdir
	if err = os.Mkdir(context.Rootdir, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		log.Printf("Couldn't create rootdir: %v\n", err)
		context.State = debos.Failed

		return
	}

	if !doRun(r, &context) {
		return
	}

	if !fakemachine.InMachine() {
		for _, a := range r.Actions {
			err = a.PostMachine(&context)
			if handleError(&context, err, a, "PostMachine") {
				return
			}
		}
		log.Printf("==== Recipe done ====")
	}
}
