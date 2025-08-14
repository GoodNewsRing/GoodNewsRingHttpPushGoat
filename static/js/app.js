// HTTP推送指标模拟器前端应用
class MetricPusherApp {
    constructor() {
        this.baseURL = '';
        this.refreshInterval = null;
        this.logs = [];
        this.init();
    }

    // 初始化应用
    init() {
        this.bindEvents();
        this.loadMetrics();
        this.loadStatus();
        this.startAutoRefresh();
    }

    // 绑定事件
    bindEvents() {
        // 按钮事件
        document.getElementById('startAllBtn').addEventListener('click', () => this.startAll());
        document.getElementById('stopAllBtn').addEventListener('click', () => this.stopAll());
        document.getElementById('refreshBtn').addEventListener('click', () => this.refresh());
        document.getElementById('addMetricBtn').addEventListener('click', () => this.showAddMetricModal());
        document.getElementById('clearLogsBtn').addEventListener('click', () => this.clearLogs());

        // 模态框事件
        document.getElementById('addMetricForm').addEventListener('submit', (e) => this.handleAddMetric(e));
        document.querySelector('.close').addEventListener('click', () => this.closeModal());
        
        // 点击模态框外部关闭
        window.addEventListener('click', (e) => {
            const modal = document.getElementById('addMetricModal');
            if (e.target === modal) {
                this.closeModal();
            }
        });
    }

    // API请求封装
    async apiRequest(endpoint, options = {}) {
        try {
            const response = await fetch(this.baseURL + endpoint, {
                headers: {
                    'Content-Type': 'application/json',
                    ...options.headers
                },
                ...options
            });
            
            const data = await response.json();
            
            if (!response.ok) {
                throw new Error(data.message || `HTTP ${response.status}`);
            }
            
            return data;
        } catch (error) {
            this.addLog(`API请求失败: ${error.message}`, 'error');
            throw error;
        }
    }

    // 加载指标列表
    async loadMetrics() {
        try {
            const result = await this.apiRequest('/api/metrics');
            this.renderMetrics(result.data || []);
        } catch (error) {
            console.error('加载指标失败:', error);
        }
    }

    // 加载系统状态
    async loadStatus() {
        try {
            const result = await this.apiRequest('/api/status');
            this.renderStatus(result.data);
        } catch (error) {
            console.error('加载状态失败:', error);
        }
    }

    // 渲染指标列表
    renderMetrics(metrics) {
        const container = document.getElementById('metricsContainer');
        
        if (metrics.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <i class="fas fa-chart-line" style="font-size: 3em; color: #d1d5db; margin-bottom: 16px;"></i>
                    <p style="color: #6b7280; font-size: 1.1em;">暂无指标配置</p>
                    <p style="color: #9ca3af;">点击"添加指标"开始配置</p>
                </div>
            `;
            return;
        }

        container.innerHTML = metrics.map(metric => this.createMetricCard(metric)).join('');
    }

    // 创建指标卡片
    createMetricCard(metric) {
        const isActive = metric.is_active ? 'active' : 'inactive';
        const statusClass = metric.is_active ? 'status-running' : 'status-stopped';
        
        return `
            <div class="metric-card ${isActive}" data-metric-id="${metric.id}">
                <div class="metric-header">
                    <div class="metric-title">
                        <span class="status-indicator ${statusClass}"></span>
                        ${metric.name}
                    </div>
                    <div class="metric-actions">
                        <button class="btn btn-warning btn-sm" onclick="app.editMetric('${metric.id}')">
                            <i class="fas fa-edit"></i> 编辑
                        </button>
                        <button class="btn btn-danger btn-sm" onclick="app.deleteMetric('${metric.id}')">
                            <i class="fas fa-trash"></i> 删除
                        </button>
                    </div>
                </div>
                <div class="metric-info">
                    <div class="metric-info-item">
                        <span class="metric-info-label">目标URL</span>
                        <span class="metric-info-value">${metric.target_url}</span>
                    </div>
                    <div class="metric-info-item">
                        <span class="metric-info-label">推送间隔</span>
                        <span class="metric-info-value">${metric.interval}秒</span>
                    </div>
                    <div class="metric-info-item">
                        <span class="metric-info-label">状态</span>
                        <span class="metric-info-value">${metric.is_active ? '激活' : '未激活'}</span>
                    </div>
                    <div class="metric-info-item">
                        <span class="metric-info-label">创建时间</span>
                        <span class="metric-info-value">${new Date(metric.created_at).toLocaleString()}</span>
                    </div>
                </div>
                <div class="metric-status" id="status-${metric.id}">
                    <span>等待状态更新...</span>
                </div>
            </div>
        `;
    }

    // 渲染系统状态
    renderStatus(status) {
        document.getElementById('systemStatus').textContent = status.is_running ? '运行中' : '已停止';
        document.getElementById('activeMetrics').textContent = status.active_metrics;
        document.getElementById('totalPushes').textContent = status.total_pushes;
        document.getElementById('totalErrors').textContent = status.total_errors;

        // 更新指标状态
        status.metric_statuses.forEach(metricStatus => {
            const statusElement = document.getElementById(`status-${metricStatus.metric_id}`);
            if (statusElement) {
                statusElement.innerHTML = `
                    <div>
                        <span class="status-indicator ${metricStatus.is_running ? 'status-running' : 'status-stopped'}"></span>
                        ${metricStatus.is_running ? '推送中' : '已停止'}
                    </div>
                    <div>
                        推送: ${metricStatus.push_count} | 错误: ${metricStatus.error_count}
                        ${metricStatus.last_error ? `<br><span style="color: #ef4444;">错误: ${metricStatus.last_error}</span>` : ''}
                    </div>
                `;
            }
        });
    }

    // 启动所有推送
    async startAll() {
        try {
            await this.apiRequest('/api/start', { method: 'POST' });
            this.addLog('所有指标推送已启动', 'success');
            this.refresh();
        } catch (error) {
            this.addLog(`启动失败: ${error.message}`, 'error');
        }
    }

    // 停止所有推送
    async stopAll() {
        try {
            await this.apiRequest('/api/stop', { method: 'POST' });
            this.addLog('所有指标推送已停止', 'info');
            this.refresh();
        } catch (error) {
            this.addLog(`停止失败: ${error.message}`, 'error');
        }
    }

    // 刷新数据
    async refresh() {
        await Promise.all([
            this.loadMetrics(),
            this.loadStatus()
        ]);
    }

    // 显示添加指标模态框
    showAddMetricModal() {
        document.getElementById('addMetricModal').style.display = 'block';
        document.getElementById('metricName').focus();
    }

    // 关闭模态框
    closeModal() {
        document.getElementById('addMetricModal').style.display = 'none';
        document.getElementById('addMetricForm').reset();
    }

    // 处理添加指标
    async handleAddMetric(e) {
        e.preventDefault();
        
        const formData = new FormData(e.target);
        const data = {
            name: formData.get('name'),
            target_url: formData.get('target_url'),
            interval: parseInt(formData.get('interval')),
            data_template: {},
            headers: {}
        };

        // 解析数据模板
        const templateStr = formData.get('data_template');
        if (templateStr.trim()) {
            try {
                data.data_template = JSON.parse(templateStr);
            } catch (error) {
                this.addLog('数据模板JSON格式错误', 'error');
                return;
            }
        }

        // 解析HTTP头部
        const headersStr = formData.get('headers');
        if (headersStr.trim()) {
            try {
                data.headers = JSON.parse(headersStr);
            } catch (error) {
                this.addLog('HTTP头部JSON格式错误', 'error');
                return;
            }
        }

        try {
            await this.apiRequest('/api/metrics', {
                method: 'POST',
                body: JSON.stringify(data)
            });
            
            this.addLog(`指标 "${data.name}" 创建成功`, 'success');
            this.closeModal();
            this.refresh();
        } catch (error) {
            this.addLog(`创建指标失败: ${error.message}`, 'error');
        }
    }

    // 删除指标
    async deleteMetric(metricId) {
        if (!confirm('确定要删除这个指标吗？')) {
            return;
        }

        try {
            await this.apiRequest(`/api/metrics/${metricId}`, { method: 'DELETE' });
            this.addLog('指标删除成功', 'success');
            this.refresh();
        } catch (error) {
            this.addLog(`删除指标失败: ${error.message}`, 'error');
        }
    }

    // 编辑指标（暂时只是提示）
    editMetric(metricId) {
        this.addLog('编辑功能开发中...', 'info');
    }

    // 添加日志
    addLog(message, type = 'info') {
        const timestamp = new Date().toLocaleTimeString();
        const log = { timestamp, message, type };
        this.logs.unshift(log);
        
        // 限制日志数量
        if (this.logs.length > 100) {
            this.logs = this.logs.slice(0, 100);
        }
        
        this.renderLogs();
    }

    // 渲染日志
    renderLogs() {
        const container = document.getElementById('logsContainer');
        if (this.logs.length === 0) {
            container.innerHTML = '<div class="log-entry">暂无日志</div>';
            return;
        }

        container.innerHTML = this.logs.map(log => `
            <div class="log-entry log-${log.type}">
                <span class="log-timestamp">[${log.timestamp}]</span>
                ${log.message}
            </div>
        `).join('');
    }

    // 清空日志
    clearLogs() {
        this.logs = [];
        this.renderLogs();
    }

    // 开始自动刷新
    startAutoRefresh() {
        this.refreshInterval = setInterval(() => {
            this.loadStatus();
        }, 2000); // 每2秒刷新状态
    }

    // 停止自动刷新
    stopAutoRefresh() {
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
            this.refreshInterval = null;
        }
    }
}

// 全局应用实例
let app;

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    app = new MetricPusherApp();
    
    // 添加初始日志
    app.addLog('HTTP推送指标模拟器已启动', 'success');
});

// 页面卸载时清理
window.addEventListener('beforeunload', () => {
    if (app) {
        app.stopAutoRefresh();
    }
});
