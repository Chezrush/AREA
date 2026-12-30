package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/providers/ai"
)

const promptsDir = "../../../../../../prompts"

func compare(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(t.Context(), append([]string{"-dir", promptsDir}, args...), &out)
	return out.String(), err
}

func TestTheSameMeasureIsPrintedForBothVersions(t *testing.T) {
	first, err := compare(t, "-a", "v1", "-b", "v2")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`\| Measure \| v1 \| v2 \|`,
		`\| accuracy \| [0-9.]+ % \([0-9]+/[0-9]+\) \| [0-9.]+ % \([0-9]+/[0-9]+\) \|`,
		`\| site-en-panne \| urgent \| other \| urgent \|`,
	} {
		if !regexp.MustCompile(`(?m)^` + line + `$`).MatchString(first) {
			t.Errorf("no line %s in:\n%s", line, first)
		}
	}
	if again, err := compare(t, "-a", "v1", "-b", "v2"); err != nil || again != first {
		t.Errorf("a second comparison differs (%v):\n%s", err, again)
	}
}

func TestAccuracyIsTheShareOfRightAnswers(t *testing.T) {
	inputs := []input{{Expected: "urgent"}, {Expected: "billing"}, {Expected: "other"}}
	if got := accuracy(inputs, []string{"urgent", "other", "other"}); got != "66.7 % (2/3)" {
		t.Errorf("accuracy: %s", got)
	}
}

func TestAnUnknownVersionOrPromptIsNamed(t *testing.T) {
	for problem, args := range map[string][]string{
		`no version "v99", expected one of: v1`: {"-a", "v1", "-b", "v99"},
		`no version ""`:                         {"-a", "v1"},
		`prompt "nothing"`:                      {"-name", "nothing", "-a", "v1", "-b", "v2"},
		`implementation "magic"`:                {"-model", "magic", "-a", "v1", "-b", "v2"},
	} {
		if out, err := compare(t, args...); err == nil || !strings.Contains(err.Error(), problem) || out != "" {
			t.Errorf("%v: error %v with the output %q, want %s", args, err, out, problem)
		}
	}
}

// The catalogue asks for at least ten inputs; each has its own id and a label
// that the prompt can give.
func TestEveryPromptHasLabelledInputs(t *testing.T) {
	library, err := ai.ReadLibrary(os.DirFS(promptsDir))
	if err != nil {
		t.Fatal(err)
	}
	for name, versions := range library {
		inputs, err := readInputs(filepath.Join(promptsDir, name, "inputs", "messages.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if len(inputs) < 10 {
			t.Errorf("%s has %d inputs, want at least 10", name, len(inputs))
		}
		seen := map[string]bool{}
		for _, in := range inputs {
			if seen[in.ID] {
				t.Errorf("%s: two inputs are named %s", name, in.ID)
			}
			seen[in.ID] = true
			for version, prompt := range versions {
				if !slices.Contains(prompt.Categories, in.Expected) {
					t.Errorf("%s: %s cannot answer %q to %s", name, version, in.Expected, in.ID)
				}
			}
		}
	}
}

func TestUnusableInputsAreRefused(t *testing.T) {
	for name, content := range map[string]string{
		"empty":         "",
		"no input":      "[]",
		"no label":      "- { id: a, text: Hello }",
		"unknown field": "- { id: a, text: Hello, expected: other, note: x }",
	} {
		file := filepath.Join(t.TempDir(), "messages.yaml")
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := readInputs(file); err == nil || !strings.Contains(err.Error(), "messages.yaml") {
			t.Errorf("%s: error %v, want one that names the file", name, err)
		}
	}
}
