package services

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/models"
)

func TestAddAndGetMetric(t *testing.T) {
	ps := NewPusherService()
	metric := &models.Metric{ID: "m1", Name: "测试指标", TargetURL: "http://example.com", Interval: 1, IsActive: true}
	ps.AddMetric(metric)

	metrics := ps.GetMetrics()
	if len(metrics) != 1 {
		t.Fatalf("GetMetrics() len = %d, want 1", len(metrics))
	}
	if metrics[0].ID != "m1" {
		t.Errorf("metric ID = %q, want m1", metrics[0].ID)
	}
	if metrics[0].CreatedAt.IsZero() {
		t.Error("AddMetric should set CreatedAt")
	}

	status := ps.GetStatus()
	if len(status.MetricStatuses) != 1 {
		t.Fatalf("statuses len = %d, want 1", len(status.MetricStatuses))
	}
	if status.MetricStatuses[0].MetricName != "测试指标" {
		t.Errorf("status name = %q, want 测试指标", status.MetricStatuses[0].MetricName)
	}
}

func TestRemoveMetric(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "m1", Name: "a", Interval: 1})

	if err := ps.RemoveMetric("m1"); err != nil {
		t.Fatalf("RemoveMetric() error = %v", err)
	}
	if len(ps.GetMetrics()) != 0 {
		t.Errorf("metrics should be empty after removal")
	}
	if len(ps.GetStatus().MetricStatuses) != 0 {
		t.Errorf("statuses should be empty after removal")
	}

	// 删除不存在的指标不报错（幂等）。
	if err := ps.RemoveMetric("missing"); err != nil {
		t.Fatalf("RemoveMetric(missing) error = %v", err)
	}
}

func TestUpdateMetric(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "m1", Name: "old", TargetURL: "http://old", Interval: 1})

	active := false
	req := &models.UpdateMetricRequest{
		Name:      "new",
		TargetURL: "http://new",
		Interval:  intPtr(5),
		Headers:   map[string]string{"X-A": "1"},
		IsActive:  &active,
	}
	if err := ps.UpdateMetric("m1", req); err != nil {
		t.Fatalf("UpdateMetric() error = %v", err)
	}

	metric := ps.GetMetrics()[0]
	if metric.Name != "new" {
		t.Errorf("Name = %q, want new", metric.Name)
	}
	if metric.TargetURL != "http://new" {
		t.Errorf("TargetURL = %q, want http://new", metric.TargetURL)
	}
	if metric.Interval != 5 {
		t.Errorf("Interval = %d, want 5", metric.Interval)
	}
	if metric.IsActive {
		t.Error("IsActive should be false")
	}
	if metric.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set")
	}

	if err := ps.UpdateMetric("missing", req); err == nil {
		t.Error("UpdateMetric on missing metric should error")
	}
}

func TestUpdateMetricIgnoresZeroValues(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "m1", Name: "keep", TargetURL: "http://keep", Interval: 3})

	// 空字符串/0 应保留原值，nil 指针不动。
	req := &models.UpdateMetricRequest{Name: "", TargetURL: ""}
	if err := ps.UpdateMetric("m1", req); err != nil {
		t.Fatalf("UpdateMetric() error = %v", err)
	}

	metric := ps.GetMetrics()[0]
	if metric.Name != "keep" || metric.TargetURL != "http://keep" || metric.Interval != 3 {
		t.Errorf("zero-value update should keep originals, got %+v", metric)
	}
}

func TestStartAllTwiceErrors(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "idle", Name: "idle", Interval: 3600, IsActive: false})

	if err := ps.StartAll(); err != nil {
		t.Fatalf("StartAll() error = %v", err)
	}
	if err := ps.StartAll(); err == nil {
		t.Error("second StartAll should error")
	}
	status := ps.GetStatus()
	if !status.IsRunning {
		t.Error("status.IsRunning should be true")
	}
	if status.StartedAt == nil {
		t.Error("StartedAt should be set")
	}

	if err := ps.StopAll(); err != nil {
		t.Fatalf("StopAll() error = %v", err)
	}
	if ps.GetStatus().IsRunning {
		t.Error("IsRunning should be false after StopAll")
	}
}

func TestPushLoopDeliversData(t *testing.T) {
	var mu sync.Mutex
	var received []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, []byte(r.Header.Get("X-Custom"))...)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ps := NewPusherService()
	ps.AddMetric(&models.Metric{
		ID:           "m1",
		Name:         "push",
		TargetURL:    srv.URL,
		Interval:     1,
		Headers:      map[string]string{"X-Custom": "x"},
		DataTemplate: map[string]interface{}{"metric_name": "push"},
		IsActive:     true,
	})

	if err := ps.StartAll(); err != nil {
		t.Fatalf("StartAll() error = %v", err)
	}
	defer func() { _ = ps.StopAll() }()

	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("push did not happen within timeout")
		default:
		}

		ps.mu.RLock()
		count := ps.statuses["m1"].PushCount
		ps.mu.RUnlock()
		if count > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	status := ps.GetStatus()
	if status.TotalPushes == 0 {
		t.Error("TotalPushes should increase")
	}
	if status.ActiveMetrics != 1 {
		t.Errorf("ActiveMetrics = %d, want 1", status.ActiveMetrics)
	}
}

func TestPushMetricErrorPaths(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "m1", Name: "bad", TargetURL: "://bad url", Interval: 1})

	// URL 非法时创建请求失败，应累计错误。
	ps.pushMetric(ps.metrics["m1"])
	status := ps.GetStatus()
	if status.TotalErrors != 1 {
		t.Errorf("TotalErrors = %d, want 1", status.TotalErrors)
	}

	// 目标不可达时 HTTP 请求失败。
	ps.AddMetric(&models.Metric{ID: "m2", Name: "unreachable", TargetURL: "http://127.0.0.1:1", Interval: 1})
	ps.pushMetric(ps.metrics["m2"])
	if got := ps.GetStatus().TotalErrors; got != 2 {
		t.Errorf("TotalErrors = %d, want 2", got)
	}
}

func TestPushMetricServerErrorCounts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "m1", Name: "500", TargetURL: srv.URL, Interval: 1})
	ps.pushMetric(ps.metrics["m1"])

	status := ps.GetStatus()
	if status.TotalPushes != 1 {
		t.Errorf("TotalPushes = %d, want 1", status.TotalPushes)
	}
	if status.TotalErrors != 1 {
		t.Errorf("TotalErrors = %d, want 1", status.TotalErrors)
	}
	if status.MetricStatuses[0].LastError == "" {
		t.Error("LastError should be set on 5xx")
	}
}

func TestGetMetricStatusValue(t *testing.T) {
	ps := NewPusherService()
	ps.AddMetric(&models.Metric{ID: "a", Name: "a", Interval: 1})

	status := ps.GetStatus()
	if status.MetricStatuses[0].MetricID != "a" {
		t.Errorf("MetricID = %q, want a", status.MetricStatuses[0].MetricID)
	}
	if status.IsRunning {
		t.Error("IsRunning should be false before StartAll")
	}
	if status.TotalPushes != 0 || status.TotalErrors != 0 {
		t.Errorf("counters should start at zero, got pushes=%d errors=%d", status.TotalPushes, status.TotalErrors)
	}
}

func intPtr(v int) *int { return &v }
