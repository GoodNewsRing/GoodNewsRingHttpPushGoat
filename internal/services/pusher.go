package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/models"
)

// PusherService 推送服务
type PusherService struct {
	metrics     map[string]*models.Metric
	statuses    map[string]*models.PushStatus
	cancelFuncs map[string]context.CancelFunc
	isRunning   bool
	startedAt   *time.Time
	mu          sync.RWMutex
	httpClient  *http.Client
}

// NewPusherService 创建推送服务实例
func NewPusherService() *PusherService {
	return &PusherService{
		metrics:     make(map[string]*models.Metric),
		statuses:    make(map[string]*models.PushStatus),
		cancelFuncs: make(map[string]context.CancelFunc),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// AddMetric 添加指标
func (ps *PusherService) AddMetric(metric *models.Metric) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	metric.CreatedAt = time.Now()
	metric.UpdatedAt = time.Now()
	ps.metrics[metric.ID] = metric

	// 初始化状态
	ps.statuses[metric.ID] = &models.PushStatus{
		MetricID:   metric.ID,
		MetricName: metric.Name,
		IsRunning:  false,
	}
}

// RemoveMetric 删除指标
func (ps *PusherService) RemoveMetric(metricID string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	// 如果正在运行，先停止
	if cancelFunc, exists := ps.cancelFuncs[metricID]; exists {
		cancelFunc()
		delete(ps.cancelFuncs, metricID)
	}

	delete(ps.metrics, metricID)
	delete(ps.statuses, metricID)
	return nil
}

// GetMetrics 获取所有指标
func (ps *PusherService) GetMetrics() []*models.Metric {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	metrics := make([]*models.Metric, 0, len(ps.metrics))
	for _, metric := range ps.metrics {
		metrics = append(metrics, metric)
	}
	return metrics
}

// GetStatus 获取系统状态
func (ps *PusherService) GetStatus() *models.SystemStatus {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	statuses := make([]models.PushStatus, 0, len(ps.statuses))
	var totalPushes, totalErrors int64
	activeMetrics := 0

	for _, status := range ps.statuses {
		statuses = append(statuses, *status)
		totalPushes += status.PushCount
		totalErrors += status.ErrorCount
		if status.IsRunning {
			activeMetrics++
		}
	}

	return &models.SystemStatus{
		IsRunning:      ps.isRunning,
		ActiveMetrics:  activeMetrics,
		TotalPushes:    totalPushes,
		TotalErrors:    totalErrors,
		StartedAt:      ps.startedAt,
		MetricStatuses: statuses,
	}
}

// StartAll 启动所有指标推送
func (ps *PusherService) StartAll() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if ps.isRunning {
		return fmt.Errorf("推送服务已在运行中")
	}

	ps.isRunning = true
	now := time.Now()
	ps.startedAt = &now

	// 启动所有激活的指标
	for _, metric := range ps.metrics {
		if metric.IsActive {
			ps.startMetricPush(metric)
		}
	}

	log.Println("所有指标推送已启动")
	return nil
}

// StopAll 停止所有指标推送
func (ps *PusherService) StopAll() error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	ps.isRunning = false
	ps.startedAt = nil

	// 停止所有推送
	for metricID, cancelFunc := range ps.cancelFuncs {
		cancelFunc()
		if status, exists := ps.statuses[metricID]; exists {
			status.IsRunning = false
		}
	}

	// 清空取消函数
	ps.cancelFuncs = make(map[string]context.CancelFunc)

	log.Println("所有指标推送已停止")
	return nil
}

// UpdateMetric 更新指标
func (ps *PusherService) UpdateMetric(metricID string, req *models.UpdateMetricRequest) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	metric, exists := ps.metrics[metricID]
	if !exists {
		return fmt.Errorf("指标不存在")
	}

	// 更新字段
	if req.Name != "" {
		metric.Name = req.Name
	}
	if req.TargetURL != "" {
		metric.TargetURL = req.TargetURL
	}
	if req.Interval != nil && *req.Interval > 0 {
		metric.Interval = *req.Interval
	}
	if req.DataTemplate != nil {
		metric.DataTemplate = req.DataTemplate
	}
	if req.Headers != nil {
		metric.Headers = req.Headers
	}
	if req.IsActive != nil {
		metric.IsActive = *req.IsActive
	}

	metric.UpdatedAt = time.Now()
	return nil
}

// startMetricPush 启动单个指标推送
func (ps *PusherService) startMetricPush(metric *models.Metric) {
	ctx, cancel := context.WithCancel(context.Background())
	ps.cancelFuncs[metric.ID] = cancel

	// 更新状态
	if status, exists := ps.statuses[metric.ID]; exists {
		status.IsRunning = true
	}

	// 启动推送协程
	go ps.pushLoop(ctx, metric)
}

// pushLoop 推送循环
func (ps *PusherService) pushLoop(ctx context.Context, metric *models.Metric) {
	ticker := time.NewTicker(time.Duration(metric.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ps.pushMetric(metric)
		}
	}
}

// pushMetric 推送单个指标
func (ps *PusherService) pushMetric(metric *models.Metric) {
	ps.mu.Lock()
	status := ps.statuses[metric.ID]
	ps.mu.Unlock()

	// 生成推送数据
	pushData := metric.GeneratePushData()

	// 转换为JSON
	jsonData, err := json.Marshal(pushData)
	if err != nil {
		ps.updateError(metric.ID, fmt.Sprintf("JSON序列化失败: %v", err))
		return
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", metric.TargetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		ps.updateError(metric.ID, fmt.Sprintf("创建HTTP请求失败: %v", err))
		return
	}

	// 设置默认头部
	req.Header.Set("Content-Type", "application/json")

	// 设置自定义头部
	for key, value := range metric.Headers {
		req.Header.Set(key, value)
	}

	// 发送HTTP请求
	resp, err := ps.httpClient.Do(req)
	if err != nil {
		ps.updateError(metric.ID, fmt.Sprintf("HTTP请求失败: %v", err))
		return
	}
	defer resp.Body.Close()

	// 更新状态
	ps.mu.Lock()
	status.LastPushAt = time.Now()
	status.PushCount++
	if resp.StatusCode >= 400 {
		status.ErrorCount++
		status.LastError = fmt.Sprintf("HTTP错误: %d", resp.StatusCode)
	} else {
		status.LastError = ""
	}
	ps.mu.Unlock()

	log.Printf("推送指标 %s 到 %s，状态码: %d", metric.Name, metric.TargetURL, resp.StatusCode)
}

// updateError 更新错误信息
func (ps *PusherService) updateError(metricID, errorMsg string) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if status, exists := ps.statuses[metricID]; exists {
		status.ErrorCount++
		status.LastError = errorMsg
	}
	log.Printf("指标 %s 推送错误: %s", metricID, errorMsg)
}
