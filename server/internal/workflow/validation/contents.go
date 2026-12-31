package validation

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

// schema is the subset of JSON Schema that describes parameters (ParamsSchema
// of the API contract).
type schema struct {
	Required   []string            `json:"required"`
	Properties map[string]property `json:"properties"`
}

// maxInteger is the largest integer that a JSON number carries exactly, as for
// the bounds of a manifest.
const maxInteger = 1 << 53

type property struct {
	Type      string   `json:"type"`
	Enum      []string `json:"enum"`
	Format    string   `json:"format"`
	MinLength *int     `json:"minLength"`
	MaxLength *int     `json:"maxLength"`
	Minimum   *float64 `json:"minimum"`
	Maximum   *float64 `json:"maximum"`
	Pattern   string   `json:"pattern"`
	// pattern is Pattern compiled; nil when it cannot be read, and then no
	// value matches.
	pattern *regexp.Regexp
}

func parseSchema(s *structpb.Struct) (schema, error) {
	var parsed schema
	encoded, err := s.MarshalJSON()
	if err == nil {
		err = json.Unmarshal(encoded, &parsed)
	}
	if err != nil {
		return schema{}, fmt.Errorf("read a params schema of the catalogue: %w", err)
	}
	for name, p := range parsed.Properties {
		if p.Pattern != "" {
			p.pattern, _ = regexp.Compile(p.Pattern)
			parsed.Properties[name] = p
		}
	}
	return parsed, nil
}

// schema reads the params schema of a component, once.
func (c *checker) schema(of component) (schema, error) {
	if read, ok := c.schemas[of]; ok {
		return read, nil
	}
	read, err := parseSchema(of.GetParamsSchema())
	if err != nil {
		return schema{}, err
	}
	c.schemas[of] = read
	return read, nil
}

// checkContents checks what each node holds: its component and parameters, its
// condition or its review.
func (c *checker) checkContents() error {
	for i, node := range c.nodes {
		switch node.GetKind() {
		case workflowv1.NodeKind_NODE_KIND_TRIGGER, workflowv1.NodeKind_NODE_KIND_REACTION:
			if err := c.checkComponent(i, node); err != nil {
				return err
			}
		case workflowv1.NodeKind_NODE_KIND_CONDITION:
			c.checkCondition(i, node.GetCondition())
		case workflowv1.NodeKind_NODE_KIND_REVIEW:
			c.checkReview(i, node.GetReview())
		default: // an unknown kind is already reported
		}
	}
	return nil
}

func (c *checker) checkComponent(i int, node *workflowv1.Node) error {
	if node.GetProviderId() == "" {
		c.report(apperr.ValidationRequired, i, nodePointer(i, "serviceId"), "A service is required.")
	}
	if node.GetComponentId() == "" {
		c.report(apperr.ValidationRequired, i, nodePointer(i, "componentId"), "A component is required.")
	}
	if node.GetProviderId() == "" || node.GetComponentId() == "" {
		return nil
	}
	found, ok := c.catalogue.lookup(node)
	if !ok {
		field := "componentId"
		if !c.catalogue.providers[node.GetProviderId()] {
			field = "serviceId"
		}
		c.report(apperr.WorkflowUnknownComponent, i, nodePointer(i, field), "The catalogue has no such action for a trigger, or reaction for a reaction node.")
		return nil
	}
	declared, err := c.schema(found)
	if err != nil {
		return err
	}
	params := node.GetParams().GetFields()
	for _, name := range declared.Required {
		if _, given := params[name]; given {
			continue
		}
		pointer := nodePointer(i, "params", name)
		if c.isOpen != nil && c.isOpen(node.GetId(), name) {
			c.empty = append(c.empty, c.violation(apperr.ValidationRequired, i, pointer, "The parameter is required."))
		} else {
			c.report(apperr.WorkflowInvalidParam, i, pointer, "The parameter is required.")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(params)) {
		pointer := nodePointer(i, "params", name)
		if p, ok := declared.Properties[name]; ok {
			c.checkParam(i, pointer, p, params[name])
		} else {
			c.report(apperr.WorkflowInvalidParam, i, pointer, "The component has no such parameter.")
		}
	}
	return nil
}

func (c *checker) checkParam(i int, pointer string, p property, value *structpb.Value) {
	var problem string
	switch v := value.GetKind().(type) {
	case *structpb.Value_StringValue:
		if p.Type != "string" {
			problem = "The value does not have the type of the parameter; a reference gives text."
			break
		}
		c.checkText(i, pointer, p, v.StringValue)
		return
	case *structpb.Value_NumberValue:
		problem = p.numberProblem(v.NumberValue)
	case *structpb.Value_BoolValue:
		if p.Type != "boolean" {
			problem = "The value does not have the type of the parameter."
		}
	default:
		problem = "The value does not have the type of the parameter."
	}
	if problem != "" {
		c.report(apperr.WorkflowInvalidParam, i, pointer, problem)
	}
}

// checkText checks a string parameter. A value holding references is only known
// at run time, where connector checks it against the schema again.
func (c *checker) checkText(i int, pointer string, p property, text string) {
	// PostgreSQL stores U+0000 neither in jsonb nor in text.
	if strings.ContainsRune(text, 0) {
		c.report(apperr.ValidationInvalid, i, pointer, "The value holds a null character.")
		return
	}
	refs, err := template.Refs(text)
	switch {
	case err != nil:
		c.report(apperr.TemplateSyntax, i, pointer, "A reference is written {{ trigger.key }} or {{ node_id.key }}.")
	case len(refs) == 0:
		if problem := p.textProblem(text); problem != "" {
			c.report(apperr.WorkflowInvalidParam, i, pointer, problem)
		}
	case c.nodes[i].GetKind() == workflowv1.NodeKind_NODE_KIND_TRIGGER:
		c.report(apperr.WorkflowInvalidReference, i, pointer, "The trigger runs first: its parameters take no reference.")
	case len(refs) > maxReferences:
		c.report(apperr.ValidationTooLong, i, pointer, "A value holds at most 50 references.")
	default:
		for _, ref := range refs {
			if !c.checkReference(i, pointer, ref) {
				break
			}
		}
	}
}

func (p property) textProblem(text string) string {
	length := utf8.RuneCountInString(text)
	switch {
	case p.Enum != nil && !slices.Contains(p.Enum, text):
		return "The value is not one of the allowed values."
	case p.MinLength != nil && length < *p.MinLength:
		return "The value is too short."
	case p.MaxLength != nil && length > *p.MaxLength:
		return "The value is too long."
	case p.Pattern != "" && (p.pattern == nil || !p.pattern.MatchString(text)):
		return "The value does not match the expected pattern."
	case !hasFormat(p.Format, text):
		return "The value does not have the expected format."
	}
	return ""
}

func (p property) numberProblem(n float64) string {
	switch {
	case p.Type != "integer" && p.Type != "number":
		return "The value does not have the type of the parameter."
	case math.IsNaN(n) || math.IsInf(n, 0):
		return "The value is not a finite number."
	case p.Type == "integer" && n != math.Trunc(n):
		return "The value is not an integer."
	case p.Type == "integer" && math.Abs(n) > maxInteger:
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

func (c *checker) checkCondition(i int, condition *workflowv1.Condition) {
	if condition == nil {
		c.report(apperr.ValidationRequired, i, nodePointer(i, "condition"), "A condition node needs its condition.")
		return
	}
	c.checkOneReference(i, nodePointer(i, "condition", "value"), condition.GetValue())

	compareTo := nodePointer(i, "condition", "compareTo")
	switch condition.GetOperator() {
	case workflowv1.Operator_OPERATOR_EQUALS, workflowv1.Operator_OPERATOR_NOT_EQUALS, workflowv1.Operator_OPERATOR_CONTAINS,
		workflowv1.Operator_OPERATOR_GT, workflowv1.Operator_OPERATOR_LT:
		switch {
		case condition.CompareTo == nil:
			c.report(apperr.ValidationRequired, i, compareTo, "This operator compares to a value.")
		case strings.ContainsRune(condition.GetCompareTo(), 0):
			c.report(apperr.ValidationInvalid, i, compareTo, "The value holds a null character.")
		}
	case workflowv1.Operator_OPERATOR_EXISTS, workflowv1.Operator_OPERATOR_IS_EMPTY:
		if condition.CompareTo != nil {
			c.report(apperr.ValidationInvalid, i, compareTo, "This operator takes no value to compare to.")
		}
	default:
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "condition", "operator"), "The operator is equals, not_equals, contains, gt, lt, exists or is_empty.")
	}
}

func (c *checker) checkReview(i int, review *workflowv1.ReviewSettings) {
	if review == nil {
		c.report(apperr.ValidationRequired, i, nodePointer(i, "review"), "A review node needs its review.")
		return
	}
	c.checkOneReference(i, nodePointer(i, "review", "value"), review.GetValue())
	if delay := review.GetDelayMinutes(); delay < MinReviewMinutes || delay > MaxReviewMinutes {
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "review", "delayMinutes"), "A review waits from 1 minute to 30 days (43200 minutes).")
	}
	switch review.GetOnTimeout() {
	case workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED, workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED,
		workflowv1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED:
	default:
		c.report(apperr.ValidationInvalid, i, nodePointer(i, "review", "onTimeout"), "Without an answer, a review is expired, rejected or approved.")
	}
}

// checkOneReference checks that the value is one reference and nothing else:
// it is looked up, not rendered.
func (c *checker) checkOneReference(i int, pointer, value string) {
	if value == "" {
		c.report(apperr.ValidationRequired, i, pointer, "A value is required.")
		return
	}
	refs, err := template.Refs(value)
	switch {
	case err != nil:
		c.report(apperr.TemplateSyntax, i, pointer, "A reference is written {{ trigger.key }} or {{ node_id.key }}.")
	case len(refs) != 1 || !strings.HasPrefix(value, "{{") || strings.Index(value, "}}") != len(value)-len("}}"):
		c.report(apperr.WorkflowInvalidReference, i, pointer, "The value is exactly one reference.")
	default:
		c.checkReference(i, pointer, refs[0])
	}
}

// checkReference reports whether ref, written in node i, names a key published
// by a node that runs before it. The trigger runs before every other node: one
// that it does not reach is already reported as such, not for this reference.
func (c *checker) checkReference(i int, pointer string, ref template.Ref) bool {
	source, known := c.index[ref.Node]
	if ref.Node == template.TriggerNode {
		source, known = c.trigger, c.trigger >= 0
	}
	var problem string
	switch {
	case !known:
		problem = "names no node of the graph"
	case source != c.trigger && !c.precedes(source, i):
		problem = "names a node that does not run before this one"
	case !c.publishes(c.nodes[source], ref.Key):
		problem = "names a key that its node does not publish"
	default:
		return true
	}
	c.report(apperr.WorkflowInvalidReference, i, pointer, fmt.Sprintf("{{ %s }} %s.", ref, problem))
	return false
}

// reviewKeys are the keys that a review publishes (ReviewSettings of the API contract).
var reviewKeys = []string{"value", "decision", "decided_by", "decided_at"}

// publishes is true too for a node whose component is unknown, which is already
// reported: its keys cannot be told.
func (c *checker) publishes(node *workflowv1.Node, key string) bool {
	switch node.GetKind() {
	case workflowv1.NodeKind_NODE_KIND_CONDITION:
		return false
	case workflowv1.NodeKind_NODE_KIND_REVIEW:
		return slices.Contains(reviewKeys, key)
	default:
	}
	found, ok := c.catalogue.lookup(node)
	if !ok {
		return true
	}
	_, declared := found.GetOutputs()[key]
	return declared
}
