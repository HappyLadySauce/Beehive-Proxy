# Beehive Proxy

Beehive Proxy 是一个基于 Golang 的 Windows 抓包服务，面向应用调试与故障排查场景，支持抓取请求与响应、按进程关联会话，并提供 HTTPS MITM 可观测能力。

## 项目介绍

- 抓包目标：采集应用发出的请求与对应响应，并按进程维度归档。
- 核心能力：HTTP/HTTPS 代理抓取、会话聚合、SQLite 持久化、REST 查询接口。
- 当前阶段：MVP（显式代理模式），已具备后续演进到 WinDivert/WFP 的架构扩展点。

## 主要特性

- 按进程维度关联请求/响应
- HTTPS MITM 抓取链路（用于授权调试）
- 异步事件总线与会话组装
- SQLite(WAL) 持久化与分页查询
- 基础运行指标与健康检查接口

## 快速使用

### 1) 环境要求

- Windows 10/11
- Go `1.22+`
- 建议使用 PowerShell

### 2) 启动服务

在项目根目录执行：

```bash
go mod tidy
go run ./cmd/beehive-proxy/main.go
```

默认监听地址：

- API：`http://127.0.0.1:18080`
- Proxy：`127.0.0.1:18081`

### 2.1) 启动前端控制台（React）

```bash
cd web
npm install
npm run dev
```

默认访问：`http://127.0.0.1:5173`

前端开发代理已配置到后端 API（`/v1` 与 `/healthz`）。

### 3) 抓包操作流程

1. 启动服务进程。
2. 将目标应用或系统代理指向 `127.0.0.1:18081`。
3. 调用 `start` 接口开启抓包。
4. 产生业务请求流量。
5. 调用 `sessions` 接口查询会话结果。
6. 调用 `stop` 接口结束抓包。

### 4) API 示例

健康检查：

```bash
curl http://127.0.0.1:18080/healthz
```

开启抓包：

```bash
curl -X POST http://127.0.0.1:18080/v1/capture/start ^
  -H "Content-Type: application/json" ^
  -d "{\"processFilters\":[\"chrome.exe\"],\"decryptHttps\":true,\"maxBodyBytes\":1048576}"
```

查询会话：

```bash
curl "http://127.0.0.1:18080/v1/sessions?page=1&pageSize=20"
```

停止抓包：

```bash
curl -X POST http://127.0.0.1:18080/v1/capture/stop ^
  -H "Content-Type: application/json" ^
  -d "{\"captureId\":\"<capture-id>\"}"
```

## 配置说明（环境变量）

- `BEEHIVE_API_BIND`：API 监听地址（默认 `:18080`）
- `BEEHIVE_PROXY_BIND`：代理监听地址（默认 `127.0.0.1:18081`）
- `BEEHIVE_MAX_BODY_BYTES`：单次请求/响应 body 最大采集字节（默认 `1048576`）
- `BEEHIVE_EVENT_QUEUE_SIZE`：事件队列大小（默认 `8192`）
- `BEEHIVE_STORAGE_PATH`：SQLite 路径（默认 `./beehive.db`）
- `BEEHIVE_READ_TIMEOUT`：API 读超时（默认 `15s`）
- `BEEHIVE_WRITE_TIMEOUT`：API 写超时（默认 `15s`）
- `BEEHIVE_UPSTREAM_TIMEOUT`：上游请求超时（默认 `20s`）
- `BEEHIVE_ENABLE_TLS_DECRYPT`：是否启用 HTTPS MITM（默认 `true`）
- `BEEHIVE_MASK_HEADERS`：脱敏头列表（默认 `authorization,cookie,set-cookie`）

## 目录结构

- `cmd/beehive-proxy`：程序入口
- `internal/app`：应用生命周期与组件装配
- `internal/api`：HTTP API 层
- `internal/capture`：抓包控制与重定向抽象
- `internal/mitm`：MITM 代理实现
- `internal/process`：进程关联解析
- `internal/session`：事件总线与会话聚合
- `internal/storage`：SQLite 存储
- `docs`：架构与后续开发文档
- `web`：React + Vite 前端控制台

## 文档导航

- `docs/architecture.md`：架构总览
- `docs/api-contract.md`：接口契约
- `docs/development-guide.md`：开发指南
- `docs/security-compliance.md`：安全与合规
- `docs/roadmap.md`：迭代路线
- `docs/windows-redirector.md`：Windows 重定向落地方案
- `web/README.md`：前端联调与测试说明

## 合规说明

- 本项目仅用于授权调试、测试与可观测场景。
- 不用于绕过证书锁定或任何未授权行为。
