# 架构总览

## 1. 目标

系统需要在 Windows 环境下提供：
- 应用请求/响应抓取
- HTTPS MITM 可观测
- 按进程维度会话关联
- 可扩展、可观测、可审计

## 2. 逻辑架构

```mermaid
flowchart LR
  targetProcess[TargetProcess] --> redirectorLayer[RedirectorLayer]
  redirectorLayer --> localMitm[LocalMitmProxy]
  localMitm --> upstreamService[UpstreamService]
  localMitm --> eventBus[AsyncEventBus]
  eventBus --> sessionAssembler[SessionAssembler]
  sessionAssembler --> sqliteStore[SQLiteStore]
  redirectorLayer --> processResolver[ProcessResolver]
  processResolver --> sessionAssembler
  sqliteStore --> queryApi[QueryApi]
```

## 3. 模块职责

- `internal/capture`
  - 抓包生命周期管理（start/stop）
  - 重定向模块抽象（Windows 可替换实现）
- `internal/mitm`
  - 请求/响应拦截
  - HTTPS CONNECT + MITM
  - 上游转发与超时控制
- `internal/session`
  - 有界事件队列（背压）
  - 请求响应聚合、敏感头脱敏、TTL 回收
- `internal/process`
  - 本地连接到 PID/进程名映射
- `internal/storage`
  - 会话持久化与多维查询
- `internal/api`
  - 控制接口、查询接口、指标接口

## 4. 并发模型

- `goroutine + channel` 作为基础并发模型
- 关键流程异步化：
  - MITM 采集 -> EventBus
  - EventBus -> SessionAssembler
  - SessionAssembler flush -> Storage
- 背压策略：
  - 队列满则丢弃事件并记录 dropped 指标
  - 大 body 截断，优先保留元数据

## 5. 扩展点

- 重定向层：
  - 当前：显式代理 MVP
  - 后续：WinDivert/WFP 透明重定向
- 事件流：
  - 当前：HTTP 占位
  - 后续：SSE/WebSocket 实时推送
- 存储层：
  - 当前：SQLite WAL
  - 后续：冷热分层与离线归档
