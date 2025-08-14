package handlers

import (
	"net/http"

	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/models"
	"github.com/GoodNewsRing/GoodNewsRingHttpPushGoat/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// MetricHandler 指标处理器
type MetricHandler struct {
	pusherService *services.PusherService
}

// NewMetricHandler 创建指标处理器
func NewMetricHandler(pusherService *services.PusherService) *MetricHandler {
	return &MetricHandler{
		pusherService: pusherService,
	}
}

// GetMetrics 获取所有指标
func (h *MetricHandler) GetMetrics(c *gin.Context) {
	metrics := h.pusherService.GetMetrics()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    metrics,
	})
}

// CreateMetric 创建指标
func (h *MetricHandler) CreateMetric(c *gin.Context) {
	var req models.CreateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 创建指标
	metric := &models.Metric{
		ID:           uuid.New().String(),
		Name:         req.Name,
		TargetURL:    req.TargetURL,
		Interval:     req.Interval,
		DataTemplate: req.DataTemplate,
		Headers:      req.Headers,
		IsActive:     true,
	}

	// 如果没有提供数据模板，使用默认模板
	if metric.DataTemplate == nil {
		metric.DataTemplate = map[string]interface{}{
			"metric_name": metric.Name,
			"source":      "GoodNewsRingHttpPushGoat",
		}
	}

	h.pusherService.AddMetric(metric)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "指标创建成功",
		"data":    metric,
	})
}

// UpdateMetric 更新指标
func (h *MetricHandler) UpdateMetric(c *gin.Context) {
	metricID := c.Param("id")
	if metricID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "指标ID不能为空",
		})
		return
	}

	var req models.UpdateMetricRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	if err := h.pusherService.UpdateMetric(metricID, &req); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "指标更新成功",
	})
}

// DeleteMetric 删除指标
func (h *MetricHandler) DeleteMetric(c *gin.Context) {
	metricID := c.Param("id")
	if metricID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "指标ID不能为空",
		})
		return
	}

	if err := h.pusherService.RemoveMetric(metricID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "删除指标失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "指标删除成功",
	})
}

// StartPush 启动推送
func (h *MetricHandler) StartPush(c *gin.Context) {
	if err := h.pusherService.StartAll(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "推送已启动",
	})
}

// StopPush 停止推送
func (h *MetricHandler) StopPush(c *gin.Context) {
	if err := h.pusherService.StopAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "推送已停止",
	})
}

// GetStatus 获取推送状态
func (h *MetricHandler) GetStatus(c *gin.Context) {
	status := h.pusherService.GetStatus()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

// GetMetricStatus 获取单个指标状态
func (h *MetricHandler) GetMetricStatus(c *gin.Context) {
	metricID := c.Param("id")
	if metricID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "指标ID不能为空",
		})
		return
	}

	status := h.pusherService.GetStatus()
	for _, metricStatus := range status.MetricStatuses {
		if metricStatus.MetricID == metricID {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    metricStatus,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"message": "指标不存在",
	})
}
