package validation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

func TestTriggerValues(t *testing.T) {
	published := map[string]connectorv1.OutputType{
		"text": connectorv1.OutputType_OUTPUT_TYPE_STRING, "count": connectorv1.OutputType_OUTPUT_TYPE_NUMBER,
		"open": connectorv1.OutputType_OUTPUT_TYPE_BOOLEAN, "at": connectorv1.OutputType_OUTPUT_TYPE_DATETIME,
		"tags": connectorv1.OutputType_OUTPUT_TYPE_ARRAY, "author": connectorv1.OutputType_OUTPUT_TYPE_OBJECT,
	}
	catalogue := &connectorv1.GetCatalogResponse{Providers: []*connectorv1.Provider{{
		Id: "p", Actions: []*connectorv1.Action{{Id: "a", Outputs: published}},
	}}}
	graph := &workflowv1.Graph{Nodes: []*workflowv1.Node{{Id: "trigger", Kind: workflowv1.NodeKind_NODE_KIND_TRIGGER, ProviderId: "p", ComponentId: "a"}}}

	for name, tt := range map[string]struct {
		values map[string]any
		wrong  []string
	}{
		"nothing": {map[string]any{}, nil},
		"every type": {map[string]any{
			"text": "a", "count": 1.5, "open": false, "at": "2026-12-27T10:00:00+01:00", "tags": []any{"x"}, "author": map[string]any{"name": "b"},
		}, nil},
		"undeclared key": {map[string]any{"text": "a", "a/b": "x"}, []string{"/triggerValues/a~1b"}},
		"null characters": {
			map[string]any{
				"text": "a\x00", "a\x00": "x", "count": 1, "tags": []any{"x", []any{"\x00"}}, "author": map[string]any{"pet": map[string]any{"\x00": 1}},
			},
			[]string{"/triggerValues/a\x00", "/triggerValues/author", "/triggerValues/tags", "/triggerValues/text"},
		},
		"other types": {
			map[string]any{"text": 1, "count": "1", "open": "true", "at": "tomorrow", "tags": "x", "author": nil},
			[]string{"/triggerValues/at", "/triggerValues/author", "/triggerValues/count", "/triggerValues/open", "/triggerValues/tags", "/triggerValues/text"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			fields, err := validation.New(fakeCatalog{response: catalogue}, time.Second).TriggerValues(context.Background(), graph, object(t, tt.values))
			if err != nil {
				t.Fatal(err)
			}
			var wrong []string
			for _, f := range fields {
				wrong = append(wrong, f.Pointer)
			}
			if diff := cmp.Diff(tt.wrong, wrong); diff != "" {
				t.Errorf("fields (-want +got):\n%s", diff)
			}
		})
	}

	_, err := validation.New(fakeCatalog{err: errors.New("down")}, time.Second).TriggerValues(context.Background(), graph, object(t, map[string]any{"text": "a"}))
	if apperr.From(err).Code != apperr.ServerUnavailable {
		t.Errorf("without a catalogue: %v", err)
	}
}
