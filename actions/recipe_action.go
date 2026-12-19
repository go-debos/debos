/*
Recipe Action

This action includes the recipe at the given path, and can optionally
override or set template variables.

To ensure compatibility, both the parent recipe and all included recipes have
to be for the same architecture. For convenience the parent architecture is
passed in the "architecture" template variable.

Limitations of combined recipes are equivalent to limitations within a
single recipe (e.g. there can only be one image partition action).

	# Yaml syntax:
	- action: recipe
	  recipe: path to recipe
	  variables:
	    key: value

Mandatory properties:

- recipe -- includes the recipe actions at the given path.

Optional properties:

- variables -- overrides or adds new template variables.
*/
package actions

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/go-debos/debos"
	"github.com/go-debos/fakemachine"
)

// RecipeAction implements the recipe action.
type RecipeAction struct {
	debos.BaseAction `yaml:",inline"`

	Recipe       string
	Variables    map[string]string
	Actions      Recipe `yaml:"-"`
	templateVars map[string]string
	context      debos.Context

	cleanupActions            []YamlAction
	postMachineCleanupActions []YamlAction
}

// Verify checks the properties of the recipe action.
func (recipe *RecipeAction) Verify(context *debos.Context) error {
	if len(recipe.Recipe) == 0 {
		return errors.New("'recipe' property can't be empty")
	}

	recipe.context = *context

	file := recipe.Recipe
	if !filepath.IsAbs(file) {
		file = filepath.Clean(context.RecipeDir + "/" + recipe.Recipe)
	}
	recipe.context.RecipeDir = filepath.Dir(file)

	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("failed to find recipe: %w", err)
	}

	// Initialise template vars
	recipe.templateVars = make(map[string]string)
	recipe.templateVars["architecture"] = context.Architecture

	// Add Variables to template vars
	maps.Copy(recipe.templateVars, recipe.Variables)

	if err := recipe.Actions.Parse(file, context.PrintRecipe, context.Verbose, context.Strict, recipe.templateVars); err != nil {
		LogParseError(file, err)

		return fmt.Errorf("failed to parse recipe %s", file)
	}

	if recipe.context.Architecture != recipe.Actions.Architecture {
		return fmt.Errorf("expected architecture '%s' but got '%s'", context.Architecture, recipe.Actions.Architecture)
	}

	for _, a := range recipe.Actions.Actions {
		if err := a.Verify(&recipe.context); err != nil {
			return fmt.Errorf("failed to verify action (%s): %w", a, err)
		}
	}

	return nil
}

// CheckEnvironment checks the environment of each action in the included
// recipe.
func (recipe *RecipeAction) CheckEnvironment(_ *debos.Context) error {
	for _, a := range recipe.Actions.Actions {
		if err := a.CheckEnvironment(&recipe.context); err != nil {
			return fmt.Errorf("failed to check environment for action (%s): %w", a, err)
		}
	}

	return nil
}

// PreMachine prepares the recipe action to run in the fake machine.
func (recipe *RecipeAction) PreMachine(_ *debos.Context, m *fakemachine.Machine, args *[]string) error {
	// TODO: check args?

	m.AddVolume(recipe.context.RecipeDir)

	for _, a := range recipe.Actions.Actions {
		recipe.postMachineCleanupActions = append(recipe.postMachineCleanupActions, a)

		if err := a.PreMachine(&recipe.context, m, args); err != nil {
			return fmt.Errorf("failed to run pre-machine action (%s): %w", a, err)
		}
	}

	return nil
}

// PreNoMachine prepares the recipe action to run without a fake machine.
func (recipe *RecipeAction) PreNoMachine(_ *debos.Context) error {
	for _, a := range recipe.Actions.Actions {
		recipe.postMachineCleanupActions = append(recipe.postMachineCleanupActions, a)

		if err := a.PreNoMachine(&recipe.context); err != nil {
			return fmt.Errorf("failed to run pre-no-machine action (%s): %w", a, err)
		}
	}

	return nil
}

// Run runs the recipe action.
func (recipe *RecipeAction) Run(_ *debos.Context) error {
	for _, a := range recipe.Actions.Actions {
		recipe.cleanupActions = append(recipe.cleanupActions, a)

		log.Printf("==== %s ====\n", a)
		if err := a.Run(&recipe.context); err != nil {
			return fmt.Errorf("failed to run action (%s): %w", a, err)
		}
	}

	return nil
}

// Cleanup cleans up after the recipe action.
func (recipe *RecipeAction) Cleanup(_ *debos.Context) error {
	// Only run Cleanup if Run was attempted.
	var errs []error
	for _, a := range slices.Backward(recipe.cleanupActions) {
		if err := a.Cleanup(&recipe.context); err != nil {
			errs = append(errs, fmt.Errorf("failed to clean up action (%s): %w", a, err))
		}
	}

	return errors.Join(errs...)
}

// PostMachine finishes the recipe action after the fake machine has run.
func (recipe *RecipeAction) PostMachine(_ *debos.Context) error {
	for _, a := range recipe.Actions.Actions {
		if err := a.PostMachine(&recipe.context); err != nil {
			return fmt.Errorf("failed to run post-machine action (%s): %w", a, err)
		}
	}

	return nil
}

// PostMachineCleanup cleans up the recipe action on the host after the fake
// machine has run.
func (recipe *RecipeAction) PostMachineCleanup(_ *debos.Context) error {
	// Only run PostMachineCleanup if PreNoMachine or PreMachine was attempted.
	var errs []error
	for _, a := range slices.Backward(recipe.postMachineCleanupActions) {
		if err := a.PostMachineCleanup(&recipe.context); err != nil {
			errs = append(errs, fmt.Errorf("failed to run post-machine cleanup action (%s): %w", a, err))
		}
	}

	return errors.Join(errs...)
}
