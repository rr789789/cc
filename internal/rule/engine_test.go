package rule

import (
	"testing"

	"github.com/example/mpv-platform/internal/device"
)

func TestEvaluate(t *testing.T) {
	e := NewEngine([]Rule{{ID: "r1", Metric: "temp", Operator: OpGT, Threshold: 50}})
	msg := device.Message{DeviceID: "d1", Metrics: map[string]float64{"temp": 60}}
	events := e.Evaluate(msg)
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
}

func TestAddRuleValidation(t *testing.T) {
	e := NewEngine(nil)
	if err := e.AddRule(Rule{ID: "", Metric: "temp", Operator: OpGT, Threshold: 10}); err == nil {
		t.Fatal("expected error")
	}
}
