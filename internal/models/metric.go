package models

import (
	"encoding/json"
	"time"
)

// Metric 指标配置模型
type Metric struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	TargetURL    string                 `json:"target_url"`
	Interval     int                    `json:"interval"`      // 推送间隔（秒）
	DataTemplate map[string]interface{} `json:"data_template"` // 数据模板
	Headers      map[string]string      `json:"headers"`       // 自定义HTTP头部
	IsActive     bool                   `json:"is_active"`     // 是否激活
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// PushStatus 推送状态
type PushStatus struct {
	MetricID   string    `json:"metric_id"`
	MetricName string    `json:"metric_name"`
	IsRunning  bool      `json:"is_running"`
	LastPushAt time.Time `json:"last_push_at"`
	PushCount  int64     `json:"push_count"`
	ErrorCount int64     `json:"error_count"`
	LastError  string    `json:"last_error,omitempty"`
}

// SystemStatus 系统状态
type SystemStatus struct {
	IsRunning      bool         `json:"is_running"`
	ActiveMetrics  int          `json:"active_metrics"`
	TotalPushes    int64        `json:"total_pushes"`
	TotalErrors    int64        `json:"total_errors"`
	StartedAt      *time.Time   `json:"started_at,omitempty"`
	MetricStatuses []PushStatus `json:"metric_statuses"`
}

// CreateMetricRequest 创建指标请求
type CreateMetricRequest struct {
	Name         string                 `json:"name" binding:"required"`
	TargetURL    string                 `json:"target_url" binding:"required,url"`
	Interval     int                    `json:"interval" binding:"required,min=1"`
	DataTemplate map[string]interface{} `json:"data_template"`
	Headers      map[string]string      `json:"headers"`
}

// UpdateMetricRequest 更新指标请求
//
// 各字段都是指针：只更新请求里出现的字段，未出现的保持原值。Interval 用
// min=1 校验，若它不是指针，只改名字的局部更新会因为 Interval 缺省为 0 被拒。
type UpdateMetricRequest struct {
	Name         string                 `json:"name"`
	TargetURL    string                 `json:"target_url"`
	Interval     *int                   `json:"interval" binding:"omitempty,min=1"`
	DataTemplate map[string]interface{} `json:"data_template"`
	Headers      map[string]string      `json:"headers"`
	IsActive     *bool                  `json:"is_active"`
}

// PushData 推送数据结构
type PushData struct {
	MetricName string                 `json:"metric_name"`
	Timestamp  time.Time              `json:"timestamp"`
	Value      float64                `json:"value"`
	Data       map[string]interface{} `json:"data"`
}

// ToJSON 转换为JSON字符串
func (m *Metric) ToJSON() (string, error) {
	data, err := json.Marshal(m)
	return string(data), err
}

// FromJSON 从JSON字符串解析
func (m *Metric) FromJSON(jsonStr string) error {
	return json.Unmarshal([]byte(jsonStr), m)
}

// GeneratePushData 生成推送数据
func (m *Metric) GeneratePushData() *PushData {
	// 生成模拟数据
	value := float64(time.Now().Unix()%1000) + float64(time.Now().Nanosecond())/1e9

	data := make(map[string]interface{})
	for k, v := range m.DataTemplate {
		data[k] = v
	}

	// 添加动态值
	data["value"] = value
	data["timestamp"] = time.Now().Unix()

	return &PushData{
		MetricName: m.Name,
		Timestamp:  time.Now(),
		Value:      value,
		Data:       data,
	}
}
