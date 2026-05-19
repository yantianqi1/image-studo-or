# NewAPI Image Task Go

Go 实现的异步生图任务后端。它让 HTML 面板先提交任务，再轮询任务状态，避免浏览器、反代、CDN 或网关在 120 秒以上的同步生图请求中断连接。

## 架构

链路：

```txt
HTML 面板 -> Go Task Backend -> 客户填写的 NewAPI URL + API Key -> NewAPI -> OpenRouter
```

后端提供静态页面和 API。任务进入 SQLite 后立即返回 `task_id`，worker pool 在后台顺序请求 `/v1/chat/completions`，图片保存到 `data/images`，任务状态由 HTML 轮询获取。

核心组件：

- `cmd/server`: 服务入口和优雅关闭。
- `internal/handler`: HTTP API 和静态页面。
- `internal/service`: 任务编排、NewAPI 客户端、AES-GCM、图片落盘、清理任务。
- `internal/repository`: SQLite 持久化。
- `internal/queue`: channel + worker pool。

## 快速部署

```bash
cp .env.example .env
docker compose up -d --build
```

访问：

```txt
HTML 页面: http://localhost:18080
健康检查: http://localhost:18080/health
```

`docker-compose.yml` 也带默认环境变量，可以直接 `docker compose up -d --build`；生产环境必须改掉 `APP_SECRET`。

## 关键配置

- `ALLOWED_NEWAPI_HOSTS`: 允许访问的 NewAPI host，默认 `api2.opcl.cloud`。
- `ALLOW_ANY_NEWAPI_HOST`: 不建议开启。即使开启，也会拒绝 localhost、私网和元数据地址。
- `APP_SECRET`: 至少 32 字符，用于 AES-256-GCM 加密客户 NewAPI Key。
- `WORKER_CONCURRENCY`: 后台 worker 并发数。
- `TASK_TIMEOUT_SECONDS`: 单次上游请求超时时间。

## HTML 使用

打开 `http://localhost:18080`，填写 NewAPI 地址、NewAPI Key、模型名和提示词。后端服务地址由页面自动使用当前站点地址，不暴露给用户配置。

```txt
POST /api/models
POST /api/tasks
GET  /api/tasks/{taskId}
GET  /api/tasks/{taskId}/images/{index}
```

支持文生图、图生图和图片编辑，图片编辑不支持 mask。

## curl 示例

创建任务：

```bash
curl -X POST "http://localhost:18080/api/tasks" \
  -H "Content-Type: application/json" \
  -d '{
    "apiBase": "https://api2.opcl.cloud/v1",
    "apiKey": "sk-xxx",
    "model": "openai/gpt-5.4-image-2",
    "mode": "txt2img",
    "prompt": "画一个小狗",
    "n": 1,
    "max_tokens": 12000,
    "response_format": "url",
    "image_config": {
      "size": "1024x1024",
      "quality": "low",
      "image_size": "1K",
      "output_format": "png",
      "moderation": "low"
    }
  }'
```

查询任务：

```bash
curl "http://localhost:18080/api/tasks/task_xxx"
```

## 常见错误

- `UPSTREAM_ERROR`: NewAPI 额度不足、模型不存在或上游返回 HTTP 错误。
- `API_BASE_NOT_ALLOWED`: `apiBase` 不在白名单或命中 SSRF 拒绝规则。
- `UPSTREAM_NO_IMAGE`: 上游没有返回可识别图片。
- `TASK_TIMEOUT`: 上游请求超过 `TASK_TIMEOUT_SECONDS`。
- `RATE_LIMITED`: 单 IP 每分钟创建任务超过限制。

## 安全说明

- API Key 使用 AES-256-GCM 加密保存，任务成功或失败后会清空密文字段。
- 日志不记录完整 API Key、Authorization header 或完整 base64 图片。
- `apiBase` 有白名单和 SSRF 防护。
- 生产环境不建议开启 `ALLOW_ANY_NEWAPI_HOST`。
