package workflow_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/workflow"
)

func TestDefaultsAreValid(t *testing.T) {
	cfg, err := config.Load[workflow.Config]("WORKFLOW_TEST_")
	if err != nil {
		t.Fatal(err)
	}
	want := workflow.Config{
		ConnectorAddr: "connector:50051", ConnectorTimeout: 5 * time.Second,
		EngineAddr: "engine-api:50051", EngineTimeout: 5 * time.Second,
		MaxPerUser: 100,
	}
	if cfg != want {
		t.Errorf("configuration = %+v, want %+v", cfg, want)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("the defaults are refused: %v", err)
	}
}

func TestValidateNamesEveryBadVariable(t *testing.T) {
	err := workflow.Config{ConnectorTimeout: -time.Second, EngineTimeout: -time.Second}.Validate()
	if err == nil {
		t.Fatal("an unusable configuration is accepted")
	}
	for _, variable := range []string{
		"WORKFLOW_CONNECTOR_ADDR", "WORKFLOW_CONNECTOR_TIMEOUT", "WORKFLOW_ENGINE_ADDR", "WORKFLOW_ENGINE_TIMEOUT",
		"WORKFLOW_MAX_PER_USER",
	} {
		if !strings.Contains(err.Error(), variable) {
			t.Errorf("%q does not name %s", err, variable)
		}
	}
}
