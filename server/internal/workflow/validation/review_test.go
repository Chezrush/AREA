package validation_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Chezrush/AREA/server/api"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/validation"
)

// review is a valid review node, changed by each function.
func review(id string, changes ...func(*workflowv1.ReviewSettings)) *workflowv1.Node {
	settings := &workflowv1.ReviewSettings{
		Value: "{{ trigger.subject }}", DelayMinutes: 1, OnTimeout: workflowv1.ReviewTimeout_REVIEW_TIMEOUT_EXPIRED,
	}
	for _, change := range changes {
		change(settings)
	}
	return &workflowv1.Node{Id: id, Kind: workflowv1.NodeKind_NODE_KIND_REVIEW, Review: settings}
}

func TestReviewNodes(t *testing.T) {
	type settings = *workflowv1.ReviewSettings
	body := func(reference string) map[string]any { return map[string]any{"body": reference} }
	refused := func(name string, change func(settings), code, field string) testCase {
		return testCase{
			name: name, graph: chain(trigger(t), review("r", change), send(t, "1")),
			want: []string{code + " /graph/nodes/1/review/" + field + " r"},
		}
	}
	value := func(v string) func(settings) { return func(s settings) { s.Value = v } }
	delay := func(minutes int32) func(settings) { return func(s settings) { s.DelayMinutes = minutes } }
	onTimeout := func(o workflowv1.ReviewTimeout) func(settings) { return func(s settings) { s.OnTimeout = o } }

	noSettings := review("r")
	noSettings.Review = nil
	withComponent := review("r")
	withComponent.ProviderId, withComponent.ComponentId, withComponent.Params = "mail", "send", object(t, map[string]any{"to": "a"})
	withCondition := review("r")
	withCondition.Condition = &workflowv1.Condition{}
	reactionWithReview := send(t, "1")
	reactionWithReview.Review = &workflowv1.ReviewSettings{}
	conditionWithReview := exists("c")
	conditionWithReview.Review = &workflowv1.ReviewSettings{}

	run(t, []testCase{
		{name: "its keys are published", graph: chain(trigger(t), review("r"), send(t, "1",
			body("{{ node_r.value }} {{ node_r.decision }} {{ node_r.decided_by }} {{ node_r.decided_at }}")))},
		{name: "a value of an earlier node, for 30 days", graph: chain(trigger(t), send(t, "1"), review("r", value("{{ node_1.message_id }}"), delay(43200)), send(t, "2"))},
		{name: "ends as rejected", graph: chain(trigger(t), review("r", onTimeout(workflowv1.ReviewTimeout_REVIEW_TIMEOUT_REJECTED)), send(t, "1"))},
		{name: "goes on", graph: chain(trigger(t), review("r", onTimeout(workflowv1.ReviewTimeout_REVIEW_TIMEOUT_APPROVED)), send(t, "1"))},
		{name: "two reviews around a condition", graph: graph(
			nodes{trigger(t), review("a"), exists("c"), review("b"), send(t, "1")},
			next("trigger", "a"), next("a", "c"), yes("c", "b"), next("b", "1"))},

		refused("no value", value(""), "validation.required", "value"),
		refused("a text", value("hello"), "workflow.invalid_reference", "value"),
		refused("a text around a reference", value("Hi {{ trigger.subject }}"), "workflow.invalid_reference", "value"),
		refused("two references", value("{{ trigger.subject }}{{ trigger.sender }}"), "workflow.invalid_reference", "value"),
		refused("malformed reference", value("{{ trigger.subject"), "template.syntax", "value"),
		refused("undeclared key", value("{{ trigger.body }}"), "workflow.invalid_reference", "value"),
		refused("a node that runs after", value("{{ node_1.message_id }}"), "workflow.invalid_reference", "value"),
		refused("its own value", value("{{ node_r.value }}"), "workflow.invalid_reference", "value"),
		refused("no delay", delay(0), "validation.invalid", "delayMinutes"),
		refused("negative delay", delay(-1), "validation.invalid", "delayMinutes"),
		refused("more than 30 days", delay(43201), "validation.invalid", "delayMinutes"),
		refused("no end", onTimeout(workflowv1.ReviewTimeout_REVIEW_TIMEOUT_UNSPECIFIED), "validation.invalid", "onTimeout"),
		refused("unknown end", onTimeout(99), "validation.invalid", "onTimeout"),

		{name: "a key that it does not publish", graph: chain(trigger(t), review("r"), send(t, "1", body("{{ node_r.reviewer }}"))), want: []string{
			"workflow.invalid_reference /graph/nodes/2/params/body 1",
		}},
		{name: "no settings", graph: chain(trigger(t), noSettings, send(t, "1")), want: []string{"validation.required /graph/nodes/1/review r"}},
		{name: "with a component", graph: chain(trigger(t), withComponent, send(t, "1")), want: []string{
			"validation.invalid /graph/nodes/1/serviceId r", "validation.invalid /graph/nodes/1/componentId r",
			"validation.invalid /graph/nodes/1/params r",
		}},
		{name: "with a condition", graph: chain(trigger(t), withCondition, send(t, "1")), want: []string{"validation.invalid /graph/nodes/1/condition r"}},
		{name: "reaction with a review", graph: chain(trigger(t), reactionWithReview), want: []string{"validation.invalid /graph/nodes/1/review 1"}},
		{name: "condition with a review", graph: chain(trigger(t), send(t, "1"), conditionWithReview), want: []string{"validation.invalid /graph/nodes/2/review c"}},
		{name: "nothing to resume", graph: chain(trigger(t), send(t, "1"), review("r")), want: []string{"workflow.invalid_edge /graph/nodes/2 r"}},
		{name: "a branch of a condition", graph: graph(
			nodes{trigger(t), review("r"), send(t, "1")}, next("trigger", "r"), yes("r", "1")), want: []string{
			"workflow.invalid_edge /graph/edges/1/branch r",
		}},
		{name: "a review is no reaction", graph: chain(trigger(t), review("a"), exists("c")), want: []string{"validation.required /graph/nodes"}},
	})
}

// gateway refuses with the bounds of the contract, workflow with its own.
func TestTheContractHasTheBoundsOfTheDelay(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	delay := doc.Components.Schemas["ReviewSettings"].Value.Properties["delayMinutes"].Value
	if delay.Min == nil || *delay.Min != validation.MinReviewMinutes || delay.Max == nil || *delay.Max != validation.MaxReviewMinutes {
		t.Errorf("delayMinutes goes from %v to %v in the contract", delay.Min, delay.Max)
	}
}
