package template

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func scope() Outputs {
	return Outputs{
		TriggerNode: {
			"subject":   "Build failed",
			"count":     float64(3),
			"ratio":     0.5,
			"big":       float64(1e21),
			"draft":     false,
			"labels":    []any{"bug", "ui"},
			"author":    map[string]any{"login": "octo"},
			"nothing":   nil,
			"nan":       math.NaN(),
			"injection": "{{ node_2.secret }}",
		},
		"2": {"file_id": "1234567890123456789"},
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"no reference", "hello", "hello"},
		{"empty", "", ""},
		{"trigger key", "{{ trigger.subject }}", "Build failed"},
		{"no spaces", "{{trigger.subject}}", "Build failed"},
		{"extra spaces", "{{   trigger.subject \t}}", "Build failed"},
		{"node key", "id={{ node_2.file_id }}", "id=1234567890123456789"},
		{"several", "[{{ trigger.subject }}] {{ trigger.count }}/{{ node_2.file_id }}", "[Build failed] 3/1234567890123456789"},
		{"integral number", "{{ trigger.count }}", "3"},
		{"fraction", "{{ trigger.ratio }}", "0.5"},
		{"large number without exponent", "{{ trigger.big }}", "1000000000000000000000"},
		{"bool", "{{ trigger.draft }}", "false"},
		{"list as json", "{{ trigger.labels }}", `["bug","ui"]`},
		{"object as json", "{{ trigger.author }}", `{"login":"octo"}`},
		{"lone closing braces stay literal", "a }} b", "a }} b"},
		{"single brace stays literal", "{ trigger.subject }", "{ trigger.subject }"},
		{"inserted value is not scanned again", "{{ trigger.injection }}", "{{ node_2.secret }}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Render(tt.in, scope())
			if err != nil {
				t.Fatalf("Render(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("Render(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRenderMissingValue(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		ref    Ref
		offset int
	}{
		{"unknown key", "x {{ trigger.unknown }}", Ref{Node: TriggerNode, Key: "unknown"}, 2},
		{"unknown node", "{{ node_9.file_id }}", Ref{Node: "9", Key: "file_id"}, 0},
		{"null value", "{{ trigger.nothing }}", Ref{Node: TriggerNode, Key: "nothing"}, 0},
		{"value without text form", "{{ trigger.nan }}", Ref{Node: TriggerNode, Key: "nan"}, 0},
		{"first missing reported", "{{ trigger.a }}{{ trigger.b }}", Ref{Node: TriggerNode, Key: "a"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Render(tt.in, scope())
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Render(%q) error = %v, want *Error", tt.in, err)
			}
			if e.Code != CodeMissingValue || e.Ref != tt.ref || e.Offset != tt.offset {
				t.Fatalf("Render(%q) = %+v, want code %s ref %v offset %d", tt.in, e, CodeMissingValue, tt.ref, tt.offset)
			}
			if e.Error() == "" {
				t.Fatal("empty error message")
			}
		})
	}
}

func TestRenderNilScope(t *testing.T) {
	if got, err := Render("hello", nil); err != nil || got != "hello" {
		t.Fatalf("Render with nil scope = %q, %v", got, err)
	}
	got, err := Render("hello {{ trigger.subject }}", nil)
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("Render with nil scope error = %v, want *Error", err)
	}
	if got != "" || e.Code != CodeMissingValue || e.Ref != (Ref{Node: TriggerNode, Key: "subject"}) || e.Offset != 6 {
		t.Fatalf("Render with nil scope = %q, %+v", got, e)
	}
}

func TestParseSyntaxError(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		offset int
	}{
		{"unclosed", "a {{ trigger.subject", 2},
		{"byte offset after unicode", "é {{ trigger.subject", 3},
		{"nested opening delimiter", "{{ {{ trigger.subject }}", 0},
		{"empty reference", "{{ }}", 0},
		{"unknown root", "{{ env.HOME }}", 0},
		{"node without prefix", "{{ 2.file_id }}", 0},
		{"missing key", "{{ trigger }}", 0},
		{"nested path", "{{ trigger.author.login }}", 0},
		{"uppercase key", "{{ trigger.Subject }}", 0},
		{"expression", "{{ trigger.count + 1 }}", 0},
		{"function call", "{{ printf \"%s\" trigger.subject }}", 0},
		{"node id too long", "{{ node_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.k }}", 0},
		{"second reference broken", "{{ trigger.subject }} {{ oops", 22},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.in)
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Parse(%q) error = %v, want *Error", tt.in, err)
			}
			if e.Code != CodeSyntax || e.Offset != tt.offset {
				t.Fatalf("Parse(%q) = %+v, want code %s offset %d", tt.in, e, CodeSyntax, tt.offset)
			}
			if e.Error() == "" {
				t.Fatal("empty error message")
			}
			if _, err := Render(tt.in, scope()); !errors.As(err, &e) || e.Code != CodeSyntax {
				t.Fatalf("Render(%q) error = %v, want %s", tt.in, err, CodeSyntax)
			}
		})
	}
}

func TestRefs(t *testing.T) {
	tpl, err := Parse("{{ trigger.subject }} {{ node_a_1.url }} {{ trigger.subject }}")
	if err != nil {
		t.Fatal(err)
	}
	want := []Ref{
		{Node: TriggerNode, Key: "subject"},
		{Node: "a_1", Key: "url"},
		{Node: TriggerNode, Key: "subject"},
	}
	if got := tpl.Refs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Refs() = %v, want %v", got, want)
	}
	if got := want[1].String(); got != "node_a_1.url" {
		t.Fatalf("String() = %q", got)
	}
	if got := want[0].String(); got != "trigger.subject" {
		t.Fatalf("String() = %q", got)
	}
	plain, err := Parse("no refs")
	if err != nil {
		t.Fatal(err)
	}
	if refs := plain.Refs(); refs != nil {
		t.Fatalf("Refs() = %v, want nil", refs)
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		in     any
		want   string
		wantOK bool
	}{
		{"x", "x", true},
		{true, "true", true},
		{float64(-2), "-2", true},
		{1.25, "1.25", true},
		{math.Inf(1), "", false},
		{nil, "", false},
		{int(3), "", false}, // not a Struct value
		{[]any{}, "[]", true},
		{map[string]any{"a": math.NaN()}, "", false}, // json cannot encode NaN
	}
	for _, tt := range tests {
		got, ok := FormatValue(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("FormatValue(%#v) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestRefsFunction(t *testing.T) {
	got, err := Refs("Issue {{ trigger.title }} by {{ node_2.login }}")
	if err != nil {
		t.Fatal(err)
	}
	want := []Ref{{Node: TriggerNode, Key: "title"}, {Node: "2", Key: "login"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Refs() = %v, want %v", got, want)
	}
	var e *Error
	if _, err := Refs("{{ trigger.count + 1 }}"); !errors.As(err, &e) || e.Code != CodeSyntax {
		t.Fatalf("Refs() error = %v, want %s", err, CodeSyntax)
	}
}

func TestRenderIsBounded(t *testing.T) {
	values := Outputs{TriggerNode: {"half": strings.Repeat("x", MaxBytes/2)}}
	full := "{{ trigger.half }}{{ trigger.half }}"
	if got, err := Render(full, values); err != nil || len(got) != MaxBytes {
		t.Fatalf("Render at the limit = %d bytes, %v", len(got), err)
	}
	for _, in := range []string{full + "x", full + "{{ trigger.half }}", strings.Repeat("x", MaxBytes+1)} {
		got, err := Render(in, values)
		var e *Error
		if !errors.As(err, &e) || e.Code != CodeTooLarge || got != "" {
			t.Errorf("Render over the limit = %d bytes, %v, want %s", len(got), err, CodeTooLarge)
		}
	}
}
