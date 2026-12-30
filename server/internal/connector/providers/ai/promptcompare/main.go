// Command promptcompare measures two versions of a prompt on the same labeled
// inputs, through the classify reaction that workflows run (prompts/README.md).
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/connector/providers/ai"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "prompt-compare:", err)
		os.Exit(1)
	}
}

// input is a message with the category that a person gives it.
type input struct {
	ID       string `yaml:"id"`
	Text     string `yaml:"text"`
	Expected string `yaml:"expected"`
}

func run(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("prompt-compare", flag.ContinueOnError)
	dir := flags.String("dir", "../prompts", "folder of the prompts")
	name := flags.String("name", "sort_messages", "prompt to compare")
	model := flags.String("model", "deterministic", "model implementation")
	a := flags.String("a", "", "first version")
	b := flags.String("b", "", "second version")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("read the arguments: %w", err)
	}

	library, err := ai.ReadLibrary(os.DirFS(*dir))
	if err != nil {
		return err
	}
	for _, version := range []string{*a, *b} {
		if _, err := library.Prompt(*name, version); err != nil {
			return fmt.Errorf("%w, expected one of: %s", err, strings.Join(library.Versions(*name), ", "))
		}
	}
	inputs, err := readInputs(filepath.Join(*dir, *name, "inputs", "messages.yaml"))
	if err != nil {
		return err
	}
	module, err := ai.Load(*dir, *model)
	if err != nil {
		return err
	}
	answersA, err := classify(ctx, module, *name, *a, inputs)
	if err != nil {
		return err
	}
	answersB, err := classify(ctx, module, *name, *b, inputs)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(out, report(*name, *a, *b, inputs, answersA, answersB)); err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	return nil
}

func readInputs(file string) ([]input, error) {
	content, err := os.ReadFile(file) //nolint:gosec // the developer chooses the folder
	if err != nil {
		return nil, fmt.Errorf("read the inputs: %w", err)
	}
	var inputs []input
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(&inputs); err != nil {
		return nil, fmt.Errorf("read the inputs of %s: %w", file, err)
	}
	for i, in := range inputs {
		if in.ID == "" || in.Text == "" || in.Expected == "" {
			return nil, fmt.Errorf("%s: input %d needs an id, a text and an expected category", file, i+1)
		}
	}
	if len(inputs) == 0 {
		return nil, errors.New(file + " holds no input")
	}
	return inputs, nil
}

// classify returns the answer to each input, in their order.
func classify(ctx context.Context, module catalog.Module, name, version string, inputs []input) ([]string, error) {
	answers := make([]string, len(inputs))
	for i, in := range inputs {
		outputs, err := module.Reactions["classify"](ctx, catalog.Call{Params: map[string]any{
			"text": in.Text, "prompt_name": name, "prompt_version": version,
		}}, "")
		if err != nil {
			return nil, fmt.Errorf("%s on %s: %w", version, in.ID, err)
		}
		answers[i], _ = outputs["category"].(string)
	}
	return answers, nil
}

// report is Markdown, ready to be committed as a dated comparison.
func report(name, a, b string, inputs []input, answersA, answersB []string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "%s, %d inputs\n\n", name, len(inputs))
	fmt.Fprintf(&text, "| Measure | %s | %s |\n| --- | --- | --- |\n", a, b)
	fmt.Fprintf(&text, "| accuracy | %s | %s |\n", accuracy(inputs, answersA), accuracy(inputs, answersB))
	fmt.Fprintf(&text, "\n| Input | Expected | %s | %s |\n| --- | --- | --- | --- |\n", a, b)
	for i, in := range inputs {
		fmt.Fprintf(&text, "| %s | %s | %s | %s |\n", in.ID, in.Expected, answersA[i], answersB[i])
	}
	return text.String()
}

// accuracy is the share of the answers that are the expected category.
func accuracy(inputs []input, answers []string) string {
	right := 0
	for i, in := range inputs {
		if answers[i] == in.Expected {
			right++
		}
	}
	return fmt.Sprintf("%.1f %% (%d/%d)", 100*float64(right)/float64(len(inputs)), right, len(inputs))
}
