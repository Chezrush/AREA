package ai

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const extension = ".yaml"

var (
	versionPattern  = regexp.MustCompile(`^v[1-9][0-9]*$`)
	categoryPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// Prompt is one version of an instruction.
type Prompt struct {
	// ID is the version, as "v1".
	ID string `yaml:"id"`
	// Date is the day the version was written, as "2026-12-28".
	Date string `yaml:"date"`
	// Categories are the accepted answers.
	Categories []string `yaml:"categories"`
	// Text is the instruction, sent as it is.
	Text string `yaml:"text"`
}

// Library holds the prompts, by name then by version.
type Library map[string]map[string]Prompt

// ReadLibrary reads every <name>/<version>.yaml of a folder. The error names the
// file that cannot be used.
func ReadLibrary(folder fs.FS) (Library, error) {
	files, err := fs.Glob(folder, "*/*"+extension)
	if err != nil {
		return nil, fmt.Errorf("list the prompts: %w", err)
	}
	library := Library{}
	for _, file := range files {
		prompt, err := readPrompt(folder, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		name := path.Dir(file)
		if library[name] == nil {
			library[name] = map[string]Prompt{}
		}
		library[name][prompt.ID] = prompt
	}
	return library, nil
}

// Versions lists the versions of a prompt, oldest first.
func (l Library) Versions(name string) []string {
	return slices.SortedFunc(maps.Keys(l[name]), func(a, b string) int {
		// v10 comes after v9.
		return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
	})
}

// Prompt returns one version of a prompt.
func (l Library) Prompt(name, version string) (Prompt, error) {
	prompt, known := l[name][version]
	if !known {
		return Prompt{}, fmt.Errorf("the prompt %q has no version %q", name, version)
	}
	return prompt, nil
}

func readPrompt(folder fs.FS, file string) (Prompt, error) {
	content, err := fs.ReadFile(folder, file)
	if err != nil {
		return Prompt{}, fmt.Errorf("read the prompt: %w", err)
	}
	var prompt Prompt
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&prompt); err != nil {
		return Prompt{}, fmt.Errorf("read the prompt: %w", err)
	}
	return prompt, prompt.validate(strings.TrimSuffix(path.Base(file), extension))
}

func (p Prompt) validate(version string) error {
	switch {
	case p.ID == "":
		return errors.New("id is missing")
	case p.ID != version || !versionPattern.MatchString(p.ID):
		return fmt.Errorf("id %q must be the name of the file, as v1", p.ID)
	case p.Date == "":
		return errors.New("date is missing")
	case strings.TrimSpace(p.Text) == "":
		return errors.New("text is missing")
	case len(p.Categories) == 0:
		return errors.New("categories is missing")
	}
	if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
		return fmt.Errorf("date %q is not written YYYY-MM-DD", p.Date)
	}
	for _, category := range p.Categories {
		if !categoryPattern.MatchString(category) {
			return fmt.Errorf("category %q does not match %s", category, categoryPattern)
		}
	}
	return nil
}
