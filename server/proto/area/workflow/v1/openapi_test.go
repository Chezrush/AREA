// Package workflowv1_test checks that the field names and enum values of the
// workflows in the gRPC contract and in the HTTP API stay the same.
package workflowv1_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/Chezrush/AREA/server/api"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

func schemas(t *testing.T) openapi3.Schemas {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatalf("load the API contract: %v", err)
	}
	return doc.Components.Schemas
}

func properties(t *testing.T, all openapi3.Schemas, schema string) openapi3.Schemas {
	t.Helper()
	ref := all[schema]
	if ref == nil {
		t.Fatalf("the API contract has no schema %q", schema)
	}
	return ref.Value.Properties
}

func TestMessagesHaveTheFieldsOfTheAPI(t *testing.T) {
	all := schemas(t)
	for _, tc := range []struct {
		schema  string
		message proto.Message
		// renamed gives the HTTP name of a field the services call otherwise.
		renamed map[string]string
		// internal lists the fields the HTTP API does not show.
		internal []string
		// added lists the fields that no message has: gateway writes them itself.
		added []string
	}{
		{schema: "Workflow", message: &workflowv1.Workflow{}, internal: []string{"versionId"}},
		{schema: "WorkflowBlocker", message: &workflowv1.Blocker{}, renamed: map[string]string{"providerId": "serviceId"}},
		{schema: "WorkflowSummary", message: &workflowv1.WorkflowSummary{}, renamed: map[string]string{"providerIds": "serviceIds"}},
		{schema: "WorkflowCounts", message: &workflowv1.ListCounts{}},
		{schema: "WorkflowRunningStep", message: &workflowv1.RunningStep{}},
		{schema: "Graph", message: &workflowv1.Graph{}},
		{schema: "Node", message: &workflowv1.Node{}, renamed: map[string]string{"providerId": "serviceId"}},
		{schema: "Edge", message: &workflowv1.Edge{}},
		{schema: "Condition", message: &workflowv1.Condition{}},
		{schema: "FieldError", message: &workflowv1.Violation{}, added: []string{"serviceId"}},
	} {
		t.Run(tc.schema, func(t *testing.T) {
			fields := tc.message.ProtoReflect().Descriptor().Fields()
			var got []string
			for i := range fields.Len() {
				name := fields.Get(i).JSONName()
				if slices.Contains(tc.internal, name) {
					continue
				}
				if httpName, ok := tc.renamed[name]; ok {
					name = httpName
				}
				got = append(got, name)
			}
			got = append(got, tc.added...)
			slices.Sort(got)
			want := slices.Sorted(maps.Keys(properties(t, all, tc.schema)))
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("fields differ from the API contract (-api +proto):\n%s", diff)
			}
		})
	}
}

func TestEnumsHaveTheValuesOfTheAPI(t *testing.T) {
	all := schemas(t)
	for _, tc := range []struct {
		schema, property string
		enum             protoreflect.EnumDescriptor
		prefix           string
	}{
		{"Node", "kind", workflowv1.NodeKind(0).Descriptor(), "NODE_KIND_"},
		{"Edge", "branch", workflowv1.Branch(0).Descriptor(), "BRANCH_"},
		{"WorkflowBlocker", "reason", workflowv1.BlockerReason(0).Descriptor(), "BLOCKER_REASON_"},
		{"WorkflowSummary", "attention", workflowv1.Attention(0).Descriptor(), "ATTENTION_"},
		{"Condition", "operator", workflowv1.Operator(0).Descriptor(), "OPERATOR_"},
	} {
		t.Run(tc.schema+"."+tc.property, func(t *testing.T) {
			property := properties(t, all, tc.schema)[tc.property]
			if property == nil {
				t.Fatalf("the schema %q has no property %q", tc.schema, tc.property)
			}
			var want []string
			for _, value := range property.Value.Enum {
				text, ok := value.(string)
				if !ok {
					t.Fatalf("enum value %v is not a string", value)
				}
				want = append(want, text)
			}
			values := tc.enum.Values()
			var got []string
			// The value 0 is UNSPECIFIED, which the API does not have.
			for i := 1; i < values.Len(); i++ {
				got = append(got, strings.ToLower(strings.TrimPrefix(string(values.Get(i).Name()), tc.prefix)))
			}
			slices.Sort(want)
			slices.Sort(got)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("values differ from the API contract (-api +proto):\n%s", diff)
			}
		})
	}
}
