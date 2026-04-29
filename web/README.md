# Beehive Web Console

React + Vite + TypeScript front-end console for controlling and observing Beehive Proxy backend.

## Features

- Capture control (start/stop)
- Session query and detail viewer
- Realtime monitoring (SSE first, polling fallback)
- Backend metrics display

## Development

1. Start backend service at `http://127.0.0.1:18080`.
2. Start frontend:

```bash
cd web
npm install
npm run dev
```

Vite dev server proxies `/v1` and `/healthz` to backend.

## Build and Test

```bash
npm run build
npm run test
```

## Notes

- Realtime page attempts `/v1/stream/events` via SSE.
- If SSE is unavailable, it automatically falls back to polling.
# Beehive Proxy Frontend Console

前端控制台基于 React + Vite + TypeScript，提供：
- 抓包启动与停止控制（`/v1/capture/start`、`/v1/capture/stop`）
- 会话查询与详情查看（`/v1/sessions`、`/v1/sessions/{id}`）
- 实时事件页（优先 SSE ` /v1/stream/events`，失败自动回退轮询）

## Local Development

```bash
npm install
npm run dev
```

默认开发地址 `http://127.0.0.1:5173`，Vite 代理已配置：
- `/v1/*` -> `http://127.0.0.1:18080`
- `/healthz` -> `http://127.0.0.1:18080`

## Build & Lint

```bash
npm run lint
npm run build
```

## Backend Contract Notes

- 当前后端 `GET /v1/stream/events` 仍可能返回 `501` 占位响应。
- 前端在 SSE 失败后自动切换到轮询模式，每 2 秒拉取一次指标和最新会话。
