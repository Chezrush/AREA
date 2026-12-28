package validation

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/structpb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// TriggerValues returns the values that the trigger of graph could not publish:
// an undeclared key, a value of another type, or one with a null character,
// which PostgreSQL cannot store. A key left out is accepted, as
// an event may lack it too.
func (v *Validator) TriggerValues(ctx context.Context, graph *workflowv1.Graph, values *structpb.Struct) ([]apperr.Field, error) {
	if len(values.GetFields()) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, v.timeout)
	defer cancel()
	response, err := v.catalog.GetCatalog(ctx, &connectorv1.GetCatalogRequest{})
	if err != nil {
		return nil, apperr.Wrap(apperr.ServerUnavailable, err, "The service catalogue cannot be read.")
	}
	var declared map[string]connectorv1.OutputType
	for _, node := range graph.GetNodes() {
		if node.GetKind() != workflowv1.NodeKind_NODE_KIND_TRIGGER {
			continue
		}
		if action, known := indexCatalog(response).lookup(node); known {
			declared = action.GetOutputs()
		}
	}

	var fields []apperr.Field
	for _, key := range slices.Sorted(maps.Keys(values.GetFields())) {
		if len(fields) == MaxViolations {
			break
		}
		field := apperr.Field{Pointer: "/triggerValues/" + pointerEscaper.Replace(key), Code: apperr.ValidationInvalid}
		if kind, ok := declared[key]; !ok {
			field.Message = "The trigger does not publish this key."
			fields = append(fields, field)
		} else if !holds(kind, values.GetFields()[key]) {
			field.Message = "The value does not have the type of this key."
			fields = append(fields, field)
		} else if hasNull(values.GetFields()[key]) {
			field.Message = "The value contains a null character."
			fields = append(fields, field)
		}
	}
	return fields, nil
}

// holds tells whether value is one of kind.
func holds(kind connectorv1.OutputType, value *structpb.Value) bool {
	var ok bool
	switch kind {
	case connectorv1.OutputType_OUTPUT_TYPE_STRING:
		_, ok = value.GetKind().(*structpb.Value_StringValue)
	case connectorv1.OutputType_OUTPUT_TYPE_NUMBER:
		_, ok = value.GetKind().(*structpb.Value_NumberValue)
	case connectorv1.OutputType_OUTPUT_TYPE_BOOLEAN:
		_, ok = value.GetKind().(*structpb.Value_BoolValue)
	case connectorv1.OutputType_OUTPUT_TYPE_DATETIME:
		_, err := time.Parse(time.RFC3339, value.GetStringValue())
		ok = err == nil
	case connectorv1.OutputType_OUTPUT_TYPE_ARRAY:
		_, ok = value.GetKind().(*structpb.Value_ListValue)
	case connectorv1.OutputType_OUTPUT_TYPE_OBJECT:
		_, ok = value.GetKind().(*structpb.Value_StructValue)
	default:
	}
	return ok
}

// hasNull tells whether a text of value, at any depth, holds U+0000.
func hasNull(value *structpb.Value) bool {
	switch kind := value.GetKind().(type) {
	case *structpb.Value_StringValue:
		return strings.ContainsRune(kind.StringValue, 0)
	case *structpb.Value_ListValue:
		return slices.ContainsFunc(kind.ListValue.GetValues(), hasNull)
	case *structpb.Value_StructValue:
		for key, field := range kind.StructValue.GetFields() {
			if strings.ContainsRune(key, 0) || hasNull(field) {
				return true
			}
		}
	}
	return false
}
