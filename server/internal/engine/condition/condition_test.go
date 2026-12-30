package condition_test

import (
	"errors"
	"testing"

	"github.com/Chezrush/AREA/server/internal/engine/condition"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/platform/template"
)

// scope publishes trigger.v when v is not nil.
func scope(v any) template.Outputs {
	if v == nil {
		return template.Outputs{template.TriggerNode: {}}
	}
	return template.Outputs{template.TriggerNode: {"v": v}}
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name  string
		value any
		op    remote.Operator
		to    *string
		want  bool
	}{
		{"equals same", "bug", remote.Equals, new("bug"), true},
		{"equals is case-sensitive", "Bug", remote.Equals, new("bug"), false},
		{"equals empty texts", "", remote.Equals, new(""), true},
		{"equals a number as text", 7.0, remote.Equals, new("7"), true},
		{"not equals", "bug", remote.NotEquals, new("ui"), true},
		{"not equals same", false, remote.NotEquals, new("false"), false},
		{"not equals is case-sensitive", "Bug", remote.NotEquals, new("bug"), true},
		{"contains", "bug,ui", remote.Contains, new("ui"), true},
		{"contains is case-sensitive", "BUG", remote.Contains, new("bug"), false},
		{"contains empty literal", "x", remote.Contains, new(""), true},
		{"greater than", "10", remote.GreaterThan, new("9"), true},
		{"greater than is numeric, not lexical", 10.0, remote.GreaterThan, new("9.5"), true},
		{"greater than equal values", "3", remote.GreaterThan, new("3.0"), false},
		{"greater than with spaces and sign", " -1 ", remote.GreaterThan, new("-2"), true},
		{"less than", "1e2", remote.LessThan, new("101"), true},
		{"less than false", "5", remote.LessThan, new("4"), false},
		{"exists", "", remote.Exists, nil, true},
		{"exists missing", nil, remote.Exists, nil, false},
		{"is empty missing", nil, remote.IsEmpty, nil, true},
		{"is empty text", "", remote.IsEmpty, nil, true},
		{"is empty with a space", " ", remote.IsEmpty, nil, false},
		{"is empty false", false, remote.IsEmpty, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, in, err := condition.Evaluate(remote.Test{Value: "{{ trigger.v }}", Operator: tt.op, CompareTo: tt.to}, scope(tt.value))
			if err != nil {
				t.Fatalf("Evaluate error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("Evaluate = %v, want %v", got, tt.want)
			}
			if in.Present != (tt.value != nil) {
				t.Fatalf("inputs = %+v", in)
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	tests := []struct {
		name  string
		test  remote.Test
		value any
		code  string
	}{
		{"missing value", remote.Test{Value: "{{ trigger.v }}", Operator: remote.Equals, CompareTo: new("a")}, nil, template.CodeMissingValue},
		{"not equals with a missing value", remote.Test{Value: "{{ trigger.v }}", Operator: remote.NotEquals, CompareTo: new("a")}, nil, template.CodeMissingValue},
		{"text in numeric comparison", remote.Test{Value: "{{ trigger.v }}", Operator: remote.GreaterThan, CompareTo: new("9")}, "ten", condition.CodeNotANumber},
		{"empty literal in numeric comparison", remote.Test{Value: "{{ trigger.v }}", Operator: remote.LessThan, CompareTo: new("")}, "1", condition.CodeNotANumber},
		{"NaN refused", remote.Test{Value: "{{ trigger.v }}", Operator: remote.GreaterThan, CompareTo: new("1")}, "NaN", condition.CodeNotANumber},
		{"infinity refused", remote.Test{Value: "{{ trigger.v }}", Operator: remote.LessThan, CompareTo: new("Inf")}, "1", condition.CodeNotANumber},
		{"hexadecimal refused", remote.Test{Value: "{{ trigger.v }}", Operator: remote.GreaterThan, CompareTo: new("1")}, "0x10", condition.CodeNotANumber},
		{"underscores refused", remote.Test{Value: "{{ trigger.v }}", Operator: remote.GreaterThan, CompareTo: new("1")}, "1_000", condition.CodeNotANumber},
		{"unknown operator", remote.Test{Value: "{{ trigger.v }}", Operator: remote.Operator(99), CompareTo: new("a")}, "a", condition.CodeInvalid},
		{"no literal", remote.Test{Value: "{{ trigger.v }}", Operator: remote.Equals}, "a", condition.CodeInvalid},
		{"text around the reference", remote.Test{Value: "x {{ trigger.v }}", Operator: remote.Exists}, "a", condition.CodeInvalid},
		{"two references", remote.Test{Value: "{{ trigger.v }}{{ trigger.v }}", Operator: remote.Exists}, "a", condition.CodeInvalid},
		{"no reference", remote.Test{Value: "plain", Operator: remote.Exists}, "a", condition.CodeInvalid},
		{"malformed reference", remote.Test{Value: "{{ trigger.v", Operator: remote.Exists}, "a", condition.CodeInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := condition.Evaluate(tt.test, scope(tt.value))
			var e *condition.Error
			if !errors.As(err, &e) || e.Code != tt.code {
				t.Fatalf("Evaluate error = %v, want %s", err, tt.code)
			}
			if e.Error() != tt.code {
				t.Fatalf("message = %q", e.Error())
			}
		})
	}
}
