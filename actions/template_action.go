/*
Template Action

Render a text template from the recipe directory into the target filesystem.
The template is processed using Go's standard text/template package.
Alternatively, write content given inline in the recipe.

	# Yaml syntax:
	- action: template
	  source: path/to/template.in
	  destination: /absolute/path/inside/rootfs
	  mode: 0644
	  variables:
	    key1: value1
	    key2: value2

	# Yaml syntax for inline content:
	- action: template
	  content: |
	    file content
	  destination: /absolute/path/inside/rootfs

Mandatory properties:

- source -- path to the template file, relative to the recipe directory.
Mandatory unless content is set; source and content are mutually exclusive.

- content -- content to write, given inline in the recipe. Mandatory unless
source is set. The content is written as is: it isn't rendered again by this
action, but as the recipe itself is a template, it can use recipe variables
and the same template functions, e.g. `{{ $hostname }}`.

- destination -- absolute path of the file inside the target rootfs where the
rendered template will be written. Any missing parent directories will be
created.

Optional properties:

- variables -- map of string keys to values passed to the Go template
renderer. Values are referenced from the template as `{{ .key }}`. Only
supported with source.

- mode -- permissions of the written file in octal, e.g. 0755. Defaults to
0644.

The same template functions as in recipes are available, see the recipe
action documentation.

The template is parsed and rendered while the recipe is verified, so syntax
errors and references to undefined variables are reported before the build
starts.

The written file is owned by the user debos runs as, i.e. root; use a run
action with `chroot: true` and `chown` to give it another owner.

An existing destination is replaced; if it is a symlink, the symlink itself is
replaced rather than the file it points to.

Example: render an apt sources file from a template file shipped alongside
the recipe, passing recipe variables through to the template:

	# recipe.yaml
	- action: template
	  source: files/debian.sources.in
	  destination: /etc/apt/sources.list.d/debian.sources
	  variables:
	    mirror: {{ $mirror }}
	    suite: {{ $suite }}
	    components: main contrib

With `files/debian.sources.in` containing:

	Types: deb
	URIs: {{ .mirror | trimSuffix "/" }}
	Suites: {{ .suite }} {{ .suite }}-updates
	Components: {{ .components }}
	Signed-By: /usr/share/keyrings/debian-archive-keyring.gpg
*/
package actions

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"strings"
	"text/template"

	"github.com/go-debos/debos"
)

// TemplateAction implements the template action.
type TemplateAction struct {
	debos.BaseAction `yaml:",inline"`

	Source      string            // path to the template file, relative to recipe dir
	Content     string            // inline content, instead of source
	Destination string            // absolute path inside the target rootfs
	Variables   map[string]string // variables passed to the template engine
	Mode        octalMode         // permissions of the written file
}

// octalMode is a file mode written in octal, e.g. 0755. It is kept as the text
// from the recipe rather than the decoded value, as YAML reads an unquoted
// 0644 as the decimal number 420.
type octalMode string

// UnmarshalYAML keeps the text of the mode, without any quotes.
func (m *octalMode) UnmarshalYAML(data []byte) error {
	*m = octalMode(strings.Trim(strings.TrimSpace(string(data)), `"'`))

	return nil
}

// fileMode returns the mode of the written file: 0644, unless set with the
// mode property.
func (t *TemplateAction) fileMode() (os.FileMode, error) {
	if t.Mode == "" {
		return 0o644, nil
	}

	bits, err := strconv.ParseUint(strings.TrimPrefix(string(t.Mode), "0o"), 8, 32)
	if err != nil || bits > 0o7777 {
		return 0, fmt.Errorf("invalid mode '%s': must be an octal number from 0 to 7777", t.Mode)
	}

	// The setuid, setgid and sticky bits are separate flags in os.FileMode
	mode := os.FileMode(bits) & os.ModePerm
	if bits&0o4000 != 0 {
		mode |= os.ModeSetuid
	}
	if bits&0o2000 != 0 {
		mode |= os.ModeSetgid
	}
	if bits&0o1000 != 0 {
		mode |= os.ModeSticky
	}

	return mode, nil
}

// render parses and executes the source template, returning the rendered
// content. Inline content is returned as is.
func (t *TemplateAction) render(context *debos.Context) (*bytes.Buffer, error) {
	if t.Content != "" {
		return bytes.NewBufferString(t.Content), nil
	}

	source := debos.CleanPathAt(t.Source, context.RecipeDir)

	if _, err := os.Stat(source); err != nil {
		return nil, fmt.Errorf("template source '%s': %w", t.Source, err)
	}

	tmpl := addTemplateFuncs(template.New(path.Base(source)).Option("missingkey=error"))
	if _, err := tmpl.ParseFiles(source); err != nil {
		return nil, fmt.Errorf("failed to parse template '%s': %w", t.Source, err)
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, t.Variables); err != nil {
		return nil, fmt.Errorf("failed to render template '%s': %w", t.Source, err)
	}

	return &rendered, nil
}

// Verify checks the properties of the template action and that the
// template renders.
func (t *TemplateAction) Verify(context *debos.Context) error {
	if len(t.Source) == 0 && len(t.Content) == 0 {
		return errors.New("property 'source' or 'content' is mandatory for template action")
	}
	if len(t.Source) != 0 && len(t.Content) != 0 {
		return errors.New("properties 'source' and 'content' are mutually exclusive for template action")
	}
	if len(t.Content) != 0 && len(t.Variables) != 0 {
		return errors.New("property 'variables' is only supported with 'source' for template action")
	}
	if len(t.Destination) == 0 {
		return errors.New("property 'destination' is mandatory for template action")
	}

	if _, err := debos.RestrictedPath(context.Rootdir, t.Destination); err != nil {
		return fmt.Errorf("invalid destination %s: %w", t.Destination, err)
	}

	if _, err := t.fileMode(); err != nil {
		return err
	}

	_, err := t.render(context)

	return err
}

// Run renders the template into the target filesystem.
func (t *TemplateAction) Run(context *debos.Context) error {
	destination, err := debos.RestrictedPath(context.Rootdir, t.Destination)
	if err != nil {
		return fmt.Errorf("invalid destination %s: %w", t.Destination, err)
	}

	rendered, err := t.render(context)
	if err != nil {
		return err
	}

	mode, err := t.fileMode()
	if err != nil {
		return err
	}

	destinationParent := path.Dir(destination)
	if err := os.MkdirAll(destinationParent, 0o755); err != nil {
		return fmt.Errorf("could not create parent destination path '%s': %w", destinationParent, err)
	}

	if t.Content != "" {
		log.Printf("Writing inline content to %s", destination)
	} else {
		log.Printf("Rendering template %s to %s", t.Source, destination)
	}
	if err := debos.WriteFile(destination, rendered, mode); err != nil {
		return fmt.Errorf("failed to write rendered template to '%s': %w", destination, err)
	}

	return nil
}
