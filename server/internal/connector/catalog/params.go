package catalog

import (
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// Params checks the parameters of one component, with the rules that workflow
// applies when a workflow is saved.
type Params struct {
	required   []string
	properties map[string]property
}

type property struct {
	param
	// pattern is nil without pattern.
	pattern *regexp.Regexp
}

// compile prepares the schema of a validated manifest.
func (p params) compile() Params {
	compiled := Params{required: p.Required, properties: make(map[string]property, len(p.Properties))}
	for name, declared := range p.Properties {
		prop := property{param: declared}
		if declared.Pattern != "" {
			// The manifest was refused if the pattern did not compile.
			prop.pattern = regexp.MustCompile(declared.Pattern)
		}
		compiled.properties[name] = prop
	}
	return compiled
}

// Check returns one field per invalid value, at /params/<name>, and nil when
// the values are valid. A message never quotes a value.
func (p Params) Check(values map[string]any) []apperr.Field {
	var fields []apperr.Field
	report := func(name, problem string) {
		fields = append(fields, apperr.Field{Pointer: "/params/" + name, Code: apperr.WorkflowInvalidParam, Message: problem})
	}
	for _, name := range p.required {
		if _, given := values[name]; !given {
			report(name, "The parameter is required.")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		prop, declared := p.properties[name]
		if !declared {
			report(name, "The component has no such parameter.")
			continue
		}
		if problem := prop.problem(values[name]); problem != "" {
			report(name, problem)
		}
	}
	return fields
}

func (p property) problem(value any) string {
	switch v := value.(type) {
	case string:
		if p.Type == "string" {
			return p.textProblem(v)
		}
	case float64:
		if p.Type == "number" || p.Type == "integer" {
			return p.numberProblem(v)
		}
	case bool:
		if p.Type == "boolean" {
			return ""
		}
	}
	return "The value does not have the type of the parameter."
}

func (p property) textProblem(text string) string {
	length := utf8.RuneCountInString(text)
	switch {
	case strings.ContainsRune(text, 0):
		return "The value holds a null character."
	case p.Enum != nil && !slices.Contains(p.Enum, text):
		return "The value is not one of the allowed values."
	case p.MinLength != nil && length < *p.MinLength:
		return "The value is too short."
	case p.MaxLength != nil && length > *p.MaxLength:
		return "The value is too long."
	case p.pattern != nil && !p.pattern.MatchString(text):
		return "The value does not match the expected pattern."
	case !hasFormat(p.Format, text):
		return "The value does not have the expected format."
	}
	return ""
}

func (p property) numberProblem(n float64) string {
	switch {
	case math.IsNaN(n) || math.IsInf(n, 0):
		return "The value is not a finite number."
	case p.Type == "integer" && n != math.Trunc(n):
		return "The value is not an integer."
	case p.Type == "integer" && math.Abs(n) > maxNumber:
		return "The integer is too large to be kept exactly."
	case p.Minimum != nil && n < *p.Minimum:
		return "The value is below the minimum."
	case p.Maximum != nil && n > *p.Maximum:
		return "The value is above the maximum."
	}
	return ""
}

var (
	emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)
	uuidPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
)

// hasFormat checks the formats below; as in JSON Schema, any other one is only
// an annotation.
func hasFormat(format, text string) bool {
	var err error
	switch format {
	case "email":
		return emailPattern.MatchString(text)
	case "uuid":
		return uuidPattern.MatchString(text)
	case "uri":
		u, parseErr := url.Parse(text)
		return parseErr == nil && u.IsAbs()
	case "date":
		_, err = time.Parse(time.DateOnly, text)
	case "date-time":
		_, err = time.Parse(time.RFC3339, text)
	}
	return err == nil
}
