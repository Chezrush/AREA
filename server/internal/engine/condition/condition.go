// Package condition evaluates the test of a condition node: one published
// value compared with a literal, by an operator from a closed list. Nothing the
// user writes is parsed beyond one reference, and nothing is evaluated.
//
//   - Equals, NotEquals: exact, case-sensitive comparison of the texts.
//   - Contains: case-sensitive substring; an empty literal is in any text.
//   - GreaterThan, LessThan: both texts must be finite decimal numbers,
//     otherwise CodeNotANumber.
//   - Exists: whether the value has one; an empty text exists.
//   - IsEmpty: whether the value is missing or an empty text.
//
// With any operator but Exists and IsEmpty, a value that is missing fails with
// template.missing_value, the rule of reaction parameters.
package condition

import (
	"math"
	"strconv"
	"strings"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

// Stable error codes of a test that cannot be decided.
const (
	// CodeNotANumber means a numeric comparison on a text that is not a
	// finite number.
	CodeNotANumber = "condition.not_a_number"
	// CodeInvalid means a test that the checks on save should have refused:
	// an unknown operator, a value that is not one reference, or no literal.
	CodeInvalid = "condition.invalid"
)

// Error is a test that cannot be decided, with a stable code.
type Error struct {
	Code string
}

func (e *Error) Error() string { return e.Code }

// Inputs are what the test compared, for the run history.
type Inputs struct {
	Value     string
	Present   bool
	CompareTo string
}

// Evaluate looks the value up in scope and compares it. It returns true for
// the TRUE branch.
func Evaluate(test remote.Test, scope template.Scope) (bool, Inputs, error) {
	ref, ok := onlyRef(test.Value)
	if !ok {
		return false, Inputs{}, &Error{Code: CodeInvalid}
	}
	var in Inputs
	in.Value, in.Present = scope.Lookup(ref)

	switch test.Operator {
	case remote.Exists:
		return in.Present, in, nil
	case remote.IsEmpty:
		return in.Value == "", in, nil
	case remote.Equals, remote.NotEquals, remote.Contains, remote.GreaterThan, remote.LessThan:
	default:
		return false, in, &Error{Code: CodeInvalid}
	}
	if test.CompareTo == nil {
		return false, in, &Error{Code: CodeInvalid}
	}
	in.CompareTo = *test.CompareTo
	if !in.Present {
		return false, in, &Error{Code: template.CodeMissingValue}
	}

	switch test.Operator {
	case remote.Equals:
		return in.Value == in.CompareTo, in, nil
	case remote.NotEquals:
		return in.Value != in.CompareTo, in, nil
	case remote.Contains:
		return strings.Contains(in.Value, in.CompareTo), in, nil
	default: // the ordering operators compare numbers, below
	}
	l, err := number(in.Value)
	if err != nil {
		return false, in, err
	}
	r, err := number(in.CompareTo)
	if err != nil {
		return false, in, err
	}
	if test.Operator == remote.GreaterThan {
		return l > r, in, nil
	}
	return l < r, in, nil
}

// onlyRef returns the reference of s when s is one reference and nothing
// else, spaces aside.
func onlyRef(s string) (template.Ref, bool) {
	t, err := template.Parse(strings.TrimSpace(s))
	if err != nil {
		return template.Ref{}, false
	}
	refs := t.Refs()
	if len(refs) != 1 {
		return template.Ref{}, false
	}
	// Rendered with an empty value, a lone reference leaves nothing behind.
	if rest, err := t.Render(blank{}); err != nil || rest != "" {
		return template.Ref{}, false
	}
	return refs[0], true
}

type blank struct{}

func (blank) Lookup(template.Ref) (string, bool) { return "", true }

// number parses a finite decimal number. Hexadecimal, NaN, infinities and
// digit separators are refused, so a comparison means the same to every reader.
func number(s string) (float64, error) {
	t := strings.TrimSpace(s)
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || strings.ContainsAny(t, "xXpP_") {
		return 0, &Error{Code: CodeNotANumber}
	}
	return f, nil
}
