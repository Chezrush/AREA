package ai

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// Request is what a model receives. The instruction and the text of a third
// party stay in two fields, so that the second one is never read as the first.
type Request struct {
	// Instruction is the text of a prompt version.
	Instruction string
	// Input is the text to work on.
	Input string
}

// Model answers a request.
type Model interface {
	Complete(ctx context.Context, request Request) (string, error)
}

// Deterministic answers by applying the rules written in the instruction, the
// lines "- <category>: word, word": the first rule with a word of the input
// wins, and the last one takes every other input. The same request always has
// the same answer, and nothing leaves the process.
type Deterministic struct{}

var rule = regexp.MustCompile(`(?m)^- ([a-z][a-z0-9_]*): (.+)$`)

var errNoRule = errors.New("the instruction holds no rule")

// Complete implements Model.
func (Deterministic) Complete(_ context.Context, request Request) (string, error) {
	rules := rule.FindAllStringSubmatch(request.Instruction, -1)
	if len(rules) == 0 {
		return "", errNoRule
	}
	input := words(request.Input)
	last := len(rules) - 1
	for _, r := range rules[:last] {
		for expression := range strings.SplitSeq(r[2], ",") {
			if expression = words(expression); expression != noWords && strings.Contains(input, expression) {
				return r[1], nil
			}
		}
	}
	return rules[last][1], nil
}

// noWords is what words returns for a text without letter nor digit.
const noWords = "  "

// words puts one space around each word of a text, in lower case: a search for
// " down " then finds the word "down" and not "download".
func words(text string) string {
	separator := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(text), separator), " ") + " "
}
