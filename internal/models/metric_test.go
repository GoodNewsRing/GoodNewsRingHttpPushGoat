package models

import (
	"encoding/json"
	"testing"
)

func TestGeneratePushData(t *testing.T) {
	m := &Metric{
		Name:         "svc",
		DataTemplate: map[string]interface{}{"source": "test", "metric_name": "svc"},
	}
	got := m.GeneratePushData()

	if got.MetricName != "svc" {
		t.Errorf("MetricName = %q, want svc", got.MetricName)
	}
	if got.Timestamp.IsZero() {
		t.Error("Timestamp should be set")
	}
	if got.Data["source"] != "test" || got.Data["metric_name"] != "svc" {
		t.Errorf("template fields lost: %+v", got.Data)
	}
	if _, ok := got.Data["value"]; !ok {
		t.Error("value should be injected")
	}
	if _, ok := got.Data["timestamp"]; !ok {
		t.Error("timestamp should be injected")
	}
}

func TestGeneratePushDataNilTemplate(t *testing.T) {
	m := &Metric{Name: "empty"}
	got := m.GeneratePushData()
	if got.Data == nil {
		t.Error("Data should not be nil even without template")
	}
	if len(got.Data) != 2 {
		t.Errorf("Data len = %d, want 2 (value+timestamp)", len(got.Data))
	}
}

func TestToJSONAndFromJSON(t *testing.T) {
	m := &Metric{ID: "a1", Name: "n", TargetURL: "http://x", Interval: 2, IsActive: true}

	raw, err := m.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error = %v", err)
	}

	var parsed Metric
	if err := parsed.FromJSON(raw); err != nil {
		t.Fatalf("FromJSON error = %v", err)
	}
	if parsed.ID != m.ID || parsed.Name != m.Name || parsed.Interval != m.Interval || !parsed.IsActive {
		t.Errorf("round-trip mismatch: got %+v, want %+v", parsed, *m)
	}

	if err := parsed.FromJSON("{not json"); err == nil {
		t.Error("FromJSON should error on malformed input")
	}
}

func TestPushStatusJSONOmitsEmptyError(t *testing.T) {
	raw, _ := json.Marshal(PushStatus{MetricID: "m", PushCount: 1})
	if string(raw) == "" {
		t.Fatal("marshal failed")
	}
	var back map[string]interface{}
	_ = json.Unmarshal(raw, &back)
	if _, ok := back["last_error"]; ok {
		t.Error("last_error should be omitted when empty")
	}
}
