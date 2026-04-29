# API 契约文档

Base URL: `http://127.0.0.1:18080`

## 1. POST /v1/capture/start

启动抓包会话。

### Request

```json
{
  "processFilters": ["chrome.exe"],
  "hostFilters": ["api.example.com"],
  "ports": [80, 443],
  "decryptHttps": true,
  "maxBodyBytes": 1048576
}
```

### Response

```json
{
  "captureId": "uuid",
  "startedAt": "2026-04-29T11:00:00Z"
}
```

## 2. POST /v1/capture/stop

停止抓包会话。

### Request

```json
{
  "captureId": "uuid"
}
```

### Response

```json
{
  "status": "stopped"
}
```

## 3. GET /v1/sessions

按条件分页查询会话。

### Query 参数

- `pid`：进程 ID
- `appName`：进程名模糊匹配
- `host`：Host 模糊匹配
- `statusCode`：响应状态码
- `keyword`：URL 关键字匹配
- `fromTs`：起始时间（RFC3339）
- `toTs`：结束时间（RFC3339）
- `page`：页码
- `pageSize`：页大小（建议 <= 200）

### Response

返回 `AggregatedSession[]`。

## 4. GET /v1/sessions/{id}

按 ID 获取单条会话详情。

## 5. GET /v1/metrics

获取运行时指标（当前来自事件总线快照）。

### Response Example

```json
{
  "queueLen": 0,
  "published": 123,
  "dropped": 0
}
```

## 6. GET /v1/stream/events

实时事件 SSE 推送接口。

### Response

- `Content-Type: text/event-stream`
- 每条消息格式：

```text
data: {"type":"response","streamKey":"...","timestamp":"..."}

```

- 服务端会定期发送心跳注释帧以保持连接。

## 错误模型

```json
{
  "code": "INTERNAL_ERROR",
  "message": "detail"
}
```

当前错误码：
- `INVALID_REQUEST`
- `CAPTURE_ALREADY_RUNNING`
- `CAPTURE_NOT_FOUND`
- `INTERNAL_ERROR`
