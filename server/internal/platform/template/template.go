// Package template parses and renders the references `{{ trigger.<key> }}` and
// `{{ node_<id>.<key> }}` written in node parameters.
//
// It is shared by two services, so both use one grammar: workflow calls Refs at
// save time to refuse a reference the graph does not declare, and engine calls
// Render at run time to replace each reference with the value an earlier node
// published.
//
// Substitution replaces data only. It never evaluates anything: there are no
// functions, no expressions and no filters. A value inserted by Render is never
// scanned again, so a third-party value that itself contains `{{ ... }}` stays
// literal text. There is no escape for a literal `{{`: an unclosed or malformed
// reference is a syntax error.
//
// A reference whose value is missing at run time makes Render fail with
// CodeMissingValue: the step fails, deterministically, instead of sending an
// empty or partial value to a third party. In the same way, a result over
// MaxBytes makes it fail with CodeTooLarge.
package template

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	// CodeSyntax means a malformed `{{ ... }}` reference.
	CodeSyntax = "template.syntax"
	// CodeMissingValue means a reference that has no value at run time.
	CodeMissingValue = "template.missing_value"
	// CodeTooLarge means a rendered text over MaxBytes.
	CodeTooLarge = "template.too_large"
)

// MaxBytes bounds one rendered text: it holds the longest parameter of the
// catalogue, 65,536 characters of up to 4 bytes.
const MaxBytes = 256 << 10

// TriggerNode is the Ref.Node value of a `{{ trigger.<key> }}` reference.
const TriggerNode = "trigger"

const (
	openDelim  = "{{"
	closeDelim = "}}"
	nodePrefix = "node_"
)

var refPattern = regexp.MustCompile(`^(trigger|node_[a-z0-9_]{1,32})\.([a-z][a-z0-9_]{0,63})$`)

// Ref is one reference to a published value.
type Ref struct {
	Node string
	Key  string
}

// String returns the reference as written in a template, without spaces.
func (r Ref) String() string {
	if r.Node == TriggerNode {
		return TriggerNode + "." + r.Key
	}
	return nodePrefix + r.Node + "." + r.Key
}

// Error is a parsing or rendering failure with a stable code.
type Error struct {
	Code string
	Ref  Ref
	// Offset is the byte position of the opening delimiter.
	Offset int
}

func (e *Error) Error() string {
	if e.Ref != (Ref{}) {
		return fmt.Sprintf("%s: %s at offset %d", e.Code, e.Ref, e.Offset)
	}
	return fmt.Sprintf("%s at offset %d", e.Code, e.Offset)
}

type segment struct {
	text   string
	ref    Ref
	isRef  bool
	offset int
}

// Template is a parsed parameter value.
type Template struct {
	segments []segment
}

// Parse splits s into text and references, rejecting malformed references.
func Parse(s string) (Template, error) {
	var t Template
	for offset := 0; offset < len(s); {
		start := strings.Index(s[offset:], openDelim)
		if start == -1 {
			t.segments = append(t.segments, segment{text: s[offset:]})
			break
		}
		start += offset
		if start > offset {
			t.segments = append(t.segments, segment{text: s[offset:start]})
		}
		innerStart := start + len(openDelim)
		end := strings.Index(s[innerStart:], closeDelim)
		if end == -1 {
			return Template{}, &Error{Code: CodeSyntax, Offset: start}
		}
		end += innerStart
		ref, ok := parseRef(strings.TrimSpace(s[innerStart:end]))
		if !ok {
			return Template{}, &Error{Code: CodeSyntax, Offset: start}
		}
		t.segments = append(t.segments, segment{ref: ref, isRef: true, offset: start})
		offset = end + len(closeDelim)
	}
	return t, nil
}

func parseRef(inner string) (Ref, bool) {
	match := refPattern.FindStringSubmatch(inner)
	if match == nil {
		return Ref{}, false
	}
	return Ref{Node: strings.TrimPrefix(match[1], nodePrefix), Key: match[2]}, true
}

// Refs returns the references of the template, in order, duplicates included.
func (t Template) Refs() []Ref {
	var refs []Ref
	for _, s := range t.segments {
		if s.isRef {
			refs = append(refs, s.ref)
		}
	}
	return refs
}

// Refs parses s and returns its references, in order, duplicates included.
func Refs(s string) ([]Ref, error) {
	t, err := Parse(s)
	if err != nil {
		return nil, err
	}
	return t.Refs(), nil
}

// Scope gives the values published by earlier nodes.
type Scope interface {
	// Lookup returns the value of ref as text, and false when it has none.
	Lookup(ref Ref) (string, bool)
}

// Render replaces every reference with its value. It fails with
// CodeMissingValue on the first reference that has no value, and with
// CodeTooLarge before the result exceeds MaxBytes.
func (t Template) Render(scope Scope) (string, error) {
	var result strings.Builder
	for _, s := range t.segments {
		value := s.text
		if s.isRef {
			if scope == nil {
				return "", &Error{Code: CodeMissingValue, Ref: s.ref, Offset: s.offset}
			}
			var ok bool
			if value, ok = scope.Lookup(s.ref); !ok {
				return "", &Error{Code: CodeMissingValue, Ref: s.ref, Offset: s.offset}
			}
		}
		if result.Len()+len(value) > MaxBytes {
			return "", &Error{Code: CodeTooLarge, Ref: s.ref, Offset: s.offset}
		}
		result.WriteString(value)
	}
	return result.String(), nil
}

// Render parses and renders s in one call.
func Render(s string, scope Scope) (string, error) {
	t, err := Parse(s)
	if err != nil {
		return "", err
	}
	return t.Render(scope)
}

// Outputs holds decoded Struct values, indexed by TriggerNode or node id, then key.
type Outputs map[string]map[string]any

// Lookup returns false for missing, null or unsupported values.
func (o Outputs) Lookup(ref Ref) (string, bool) {
	v, ok := o[ref.Node][ref.Key]
	if !ok {
		return "", false
	}
	return FormatValue(v)
}

// FormatValue formats decoded Struct values as text, or compact JSON for collections.
// Null, non-finite numbers and unsupported types have no text form.
func FormatValue(v any) (string, bool) {
	switch value := v.(type) {
	case string:
		return value, true
	case bool:
		return strconv.FormatBool(value), true
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return "", false
		}
		return strconv.FormatFloat(value, 'f', -1, 64), true
	case []any, map[string]any:
		data, err := json.Marshal(value)
		if err != nil {
			return "", false
		}
		return string(data), true
	default:
		return "", false
	}
}
