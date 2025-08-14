# GoodNewsRingHttpPushGoat

HTTP推送指标变化模拟器 - 用于模拟产品增长指标的HTTP推送功能

## 项目概述

GoodNewsRingHttpPushGoat是一个Golang实现的HTTP推送模拟器，用于模拟产品增长指标的变化推送。它提供了一个简洁的Web界面来配置和控制多个指标的同时推送。

## 核心功能

- 🔧 **多指标配置** - 支持配置多个指标的推送参数
- 📊 **实时推送模拟** - 按指定频率模拟指标变化推送
- 🎛️ **图形化界面** - 提供简洁的Web界面进行操作
- ⚡ **并发推送** - 支持多个指标同时推送
- 📈 **状态监控** - 实时显示推送状态和统计信息

## 技术架构

- **语言**: Golang 1.21+
- **框架**: Gin
- **端口**: 62570 (禁止修改)
- **前端**: 静态HTML/CSS/JavaScript

## 项目结构

```
GoodNewsRingHttpPushGoat/
├── cmd/
│   └── server/
│       └── main.go          # 服务器入口
├── internal/
│   ├── handlers/            # HTTP处理器
│   ├── models/              # 数据模型
│   ├── services/            # 业务逻辑
│   └── config/              # 配置管理
├── static/                  # 静态文件（前端界面）
│   ├── index.html
│   ├── css/
│   └── js/
├── go.mod
├── go.sum
└── README.md
```

## 快速开始

### 1. 启动服务

```bash
go run cmd/server/main.go
```

### 2. 访问界面

打开浏览器访问：http://localhost:62570

### 3. 配置指标

在Web界面中：
1. 添加指标配置（名称、目标URL、推送频率）
2. 点击"启动推送"开始模拟
3. 实时查看推送状态

## API接口

### 指标管理
- `GET /api/metrics` - 获取所有指标配置
- `POST /api/metrics` - 添加指标配置
- `DELETE /api/metrics/:id` - 删除指标配置

### 推送控制
- `POST /api/start` - 启动所有指标推送
- `POST /api/stop` - 停止所有指标推送
- `GET /api/status` - 获取推送状态

## 配置说明

指标配置包含以下字段：
- `name`: 指标名称
- `target_url`: 目标推送URL
- `interval`: 推送间隔（秒）
- `data_template`: 数据模板（JSON格式）

## 注意事项

- 端口62570为固定端口，禁止修改
- 支持同时推送多个指标
- 所有推送都是模拟数据，用于测试目的
