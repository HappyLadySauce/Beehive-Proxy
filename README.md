# Beehive Proxy (Windows Capture MVP)

Beehive Proxy 是一个面向 Windows 的应用流量抓包系统，目标是按进程维度关联请求与响应，并支持 HTTPS MITM 可观测能力。

## 当前状态

- 已完成：Golang 服务骨架、MITM 代理、会话聚合、SQLite 存储、REST API、基础可观测
- 当前阶段：MVP（显式代理链路）
- 下阶段重点：WinDivert/WFP 透明重定向、证书安装管理、实时事件流

## 项目结构

- `cmd/beehive-proxy`：程序入口
- `internal/app`：应用生命周期与组件装配
- `internal/api`：HTTP API
- `internal/mitm`：HTTPS MITM 代理
- `internal/capture`：抓包服务与重定向抽象
- `internal/process`：进程关联解析
- `internal/session`：事件总线与会话组装
- `internal/storage`：SQLite 持久化
- `docs`：后续开发文档

## 快速启动（开发环境）

1. 安装 Go（建议 `1.22+`）
2. 在项目根目录执行：

```bash
go mod tidy
go run ./cmd/beehive-proxy
```

默认监听：
- API: `:18080`
- Proxy: `127.0.0.1:18081`

## API 快速验证

### 健康检查

```bash
curl http://127.0.0.1:18080/healthz
```

### 启动抓包

```bash
curl -X POST http://127.0.0.1:18080/v1/capture/start ^
  -H "Content-Type: application/json" ^
  -d "{\"processFilters\": [\"chrome.exe\"], \"decryptHttps\": true, \"maxBodyBytes\": 1048576}"
```

### 查询会话

```bash
curl "http://127.0.0.1:18080/v1/sessions?page=1&pageSize=20"
```

## 配置项（环境变量）

- `BEEHIVE_API_BIND`（默认 `:18080`）
- `BEEHIVE_PROXY_BIND`（默认 `127.0.0.1:18081`）
- `BEEHIVE_MAX_BODY_BYTES`（默认 `1048576`）
- `BEEHIVE_EVENT_QUEUE_SIZE`（默认 `8192`）
- `BEEHIVE_STORAGE_PATH`（默认 `./beehive.db`）
- `BEEHIVE_READ_TIMEOUT`（默认 `15s`）
- `BEEHIVE_WRITE_TIMEOUT`（默认 `15s`）
- `BEEHIVE_UPSTREAM_TIMEOUT`（默认 `20s`）
- `BEEHIVE_ENABLE_TLS_DECRYPT`（默认 `true`）
- `BEEHIVE_MASK_HEADERS`（默认 `authorization,cookie,set-cookie`）

## 文档导航

- 架构总览：`docs/architecture.md`
- API 契约：`docs/api-contract.md`
- 开发指南：`docs/development-guide.md`
- 安全与合规：`docs/security-compliance.md`
- 里程碑路线：`docs/roadmap.md`
- Windows 重定向落地：`docs/windows-redirector.md`

## 说明

- 本项目仅用于授权调试、测试与可观测，不用于规避安全机制或非法用途。
- 证书锁定（Certificate Pinning）场景不会被绕过，应按降级策略只展示元数据。
