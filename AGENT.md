当前我上一版给你的任务后端方案用的是：

```text
Node.js + TypeScript + Fastify + SQLite
```

你要换成 Go 后端是可以的，而且更适合这个任务后端：

| 项     | Go 后端优势                   |
| ----- | ------------------------- |
| 长任务处理 | goroutine 天然适合            |
| 部署    | 单二进制，Docker 镜像更小          |
| 性能    | 比 Node 更稳                 |
| 内存占用  | 通常更低                      |
| 任务队列  | channel + worker pool 很直接 |
| 维护    | 后端逻辑清晰，不依赖复杂 JS 生态        |

下面是 **Go 版本完整开发文档**，可以直接给 Codex。

---

````md
# AGENTS.md — Go 版 NewAPI / OpenRouter Image2 异步任务后端开发说明

## 0. 项目目标

开发一个 Go 语言实现的异步生图任务后端，用于解决 HTML 面板直连 NewAPI 时，长时间生图请求被浏览器、反代、CDN 或网关中断的问题。

当前使用模式：**模式 A**

链路：

```txt
客户浏览器 HTML
  ↓
Go Task Backend，部署在我的服务器
  ↓
客户在 HTML 中填写的 NewAPI URL + NewAPI Key
  ↓
我的 NewAPI
  ↓
OpenRouter
  ↓
openai/gpt-5.4-image-2
````

客户只需要使用一个 HTML 页面，不需要部署任何东西。

HTML 页面仍然让客户填写：

```txt
任务后端地址
NewAPI URL
NewAPI API Key
模型名，例如 openai/gpt-5.4-image-2
Prompt
生图参数
```

HTML 不再直接请求 NewAPI 的：

```txt
/v1/chat/completions
/v1/images/generations
/v1/images/edits
```

而是请求 Go 任务后端：

```txt
POST /api/tasks
GET  /api/tasks/{taskId}
GET  /api/tasks/{taskId}/images/{index}
POST /api/models
```

---

## 1. 技术栈要求

使用 Go 后端。

推荐技术栈：

```txt
Go 1.22+
Gin 或 net/http
SQLite
modernc.org/sqlite 或 github.com/mattn/go-sqlite3
zerolog 或 zap
Docker Compose
```

优先建议：

```txt
Gin + modernc.org/sqlite + zerolog
```

原因：

1. Gin 开发快。
2. modernc.org/sqlite 不依赖 CGO，Docker 构建更简单。
3. zerolog 日志结构清晰。
4. Go 可以单二进制部署，适合任务后端。

如果使用 `github.com/mattn/go-sqlite3`，需要 CGO，Dockerfile 会更复杂，不推荐第一版使用。

---

## 2. 核心问题说明

不要让浏览器直接等待 NewAPI 的同步长响应。

错误链路：

```txt
HTML 直接请求 NewAPI /v1/chat/completions
  ↓
NewAPI 等 OpenRouter 120–180 秒
  ↓
浏览器到 API 的连接被 Nginx / CDN / Cloudflare / 网关断开
  ↓
HTML 显示 Failed to fetch 或网络中断
  ↓
但 NewAPI 后台实际已经成功生成图片
```

正确链路：

```txt
HTML 提交任务
  ↓
Go 后端立即返回 task_id
  ↓
Go worker 后台请求 NewAPI
  ↓
HTML 每 2 秒轮询任务状态
  ↓
任务完成后 HTML 获取图片 URL
```

---

## 3. 部署要求

项目必须支持：

```bash
docker compose up -d --build
```

启动后：

```txt
任务后端 API: http://localhost:18080
HTML 页面: http://localhost:18080/
健康检查: http://localhost:18080/health
```

单容器即可，不要额外依赖 Redis、PostgreSQL、RabbitMQ。

---

## 4. 项目目录结构

生成如下结构：

```txt
newapi-image-task-go/
  AGENTS.md
  README.md
  Dockerfile
  docker-compose.yml
  .env.example
  .gitignore
  go.mod
  go.sum

  data/
    db/
      .gitkeep
    images/
      .gitkeep
    logs/
      .gitkeep

  public/
    index.html

  cmd/
    server/
      main.go

  internal/
    app/
      app.go
      router.go

    config/
      config.go

    db/
      db.go
      migrate.go

    model/
      task.go
      api.go

    repository/
      task_repository.go

    service/
      task_service.go
      newapi_client.go
      image_normalizer.go
      image_storage.go
      crypto_service.go
      validator.go
      cleanup_service.go

    queue/
      queue.go
      worker.go

    handler/
      health_handler.go
      task_handler.go
      model_handler.go
      static_handler.go

    middleware/
      cors.go
      rate_limit.go
      recover.go
      logger.go

    util/
      id.go
      time.go
      redact.go
      data_url.go
      safe_json.go
      network.go
      response.go
```

---

## 5. 环境变量

创建 `.env.example`：

```env
APP_ENV=production

HOST=0.0.0.0
PORT=18080

DATA_DIR=/app/data
DB_PATH=/app/data/db/tasks.sqlite
IMAGES_DIR=/app/data/images
LOG_DIR=/app/data/logs

CORS_ALLOW_ALL=true
CORS_ALLOWED_ORIGINS=https://your-panel-domain.com,http://localhost:18080

# 生产环境建议只允许你的 NewAPI 域名，防止 SSRF。
ALLOWED_NEWAPI_HOSTS=api2.opcl.cloud
ALLOW_ANY_NEWAPI_HOST=false

# 必须至少 32 字符，用于 AES-256-GCM 加密客户 NewAPI Key。
APP_SECRET=change-this-to-a-long-random-secret-32chars

TASK_TIMEOUT_SECONDS=900
TASK_TTL_SECONDS=86400
IMAGE_TTL_SECONDS=86400

WORKER_CONCURRENCY=2

RATE_LIMIT_TASKS_PER_MINUTE=20

MAX_INPUT_IMAGES=8
MAX_IMAGE_MB=15
MAX_BODY_MB=80

DEFAULT_MAX_TOKENS=12000
MAX_MAX_TOKENS=65536

SAVE_UPSTREAM_RESPONSE=false
```

---

## 6. docker-compose.yml

```yaml
services:
  image-task-go:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: newapi-image-task-go
    restart: unless-stopped
    ports:
      - "18080:18080"
    env_file:
      - .env
    volumes:
      - ./data:/app/data
```

---

## 7. Dockerfile

要求使用多阶段构建。

```dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    mkdir -p /app/data/db /app/data/images /app/data/logs /app/public

COPY --from=builder /out/server /app/server
COPY public /app/public

EXPOSE 18080

CMD ["/app/server"]
```

如果使用 `modernc.org/sqlite`，保持 `CGO_ENABLED=0`。

---

## 8. API 设计

### 8.1 健康检查

```http
GET /health
```

返回：

```json
{
  "ok": true,
  "version": "1.0.0",
  "time": "2026-05-16T00:00:00Z"
}
```

---

### 8.2 创建任务

```http
POST /api/tasks
Content-Type: application/json
```

请求：

```json
{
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
    "aspect_ratio": "1:1",
    "background": "auto",
    "output_format": "png",
    "output_compression": 100,
    "moderation": "low"
  },
  "images": [],
  "user": "optional-user-id"
}
```

立即返回：

```json
{
  "task_id": "task_xxx",
  "status": "queued",
  "poll_url": "/api/tasks/task_xxx"
}
```

要求：

1. 创建任务接口必须快速返回。
2. 不等待 NewAPI 生图完成。
3. 不自动重试。
4. 不自动 fallback。
5. `apiKey` 必须加密后保存。
6. 日志中禁止明文记录 `apiKey`。
7. `images` 可以为空。
8. `mode=txt2img` 时不需要图片。
9. `mode=img2img` 或 `mode=edit` 时必须至少一张图片。

---

### 8.3 查询任务

```http
GET /api/tasks/{taskId}
```

处理中返回：

```json
{
  "task_id": "task_xxx",
  "status": "processing",
  "message": "正在生成图片...",
  "created_at": "2026-05-16T00:00:00Z",
  "updated_at": "2026-05-16T00:01:20Z",
  "elapsed_ms": 80000
}
```

成功返回：

```json
{
  "task_id": "task_xxx",
  "status": "success",
  "created_at": "2026-05-16T00:00:00Z",
  "updated_at": "2026-05-16T00:02:45Z",
  "elapsed_ms": 165000,
  "model": "openai/gpt-5.4-image-2",
  "data": [
    {
      "url": "/api/tasks/task_xxx/images/0",
      "b64_json": null,
      "mime_type": "image/png"
    }
  ],
  "usage": {
    "input_tokens": 1649,
    "output_tokens": 7085,
    "total_tokens": 8734
  },
  "raw_usage": {
    "prompt_tokens": 1649,
    "completion_tokens": 7085,
    "total_tokens": 8734
  },
  "usage_missing": false
}
```

失败返回：

```json
{
  "task_id": "task_xxx",
  "status": "failed",
  "error": {
    "message": "NewAPI 请求失败",
    "code": "UPSTREAM_ERROR",
    "detail": "HTTP 402: This request requires more credits..."
  },
  "created_at": "2026-05-16T00:00:00Z",
  "updated_at": "2026-05-16T00:00:10Z",
  "elapsed_ms": 10000
}
```

---

### 8.4 获取图片

```http
GET /api/tasks/{taskId}/images/{index}
```

返回图片二进制。

要求：

```txt
Content-Type: image/png 或 image/jpeg 或 image/webp
Cache-Control: public, max-age=86400
```

如果图片不存在：

```json
{
  "error": {
    "message": "image not found",
    "code": "IMAGE_NOT_FOUND"
  }
}
```

---

### 8.5 代理拉取模型

```http
POST /api/models
Content-Type: application/json
```

请求：

```json
{
  "apiBase": "https://api2.opcl.cloud/v1",
  "apiKey": "sk-xxx"
}
```

Go 后端请求：

```txt
GET {normalizedApiBase}/models
```

例如：

```txt
https://api2.opcl.cloud/v1/models
```

返回 NewAPI 的模型列表：

```json
{
  "object": "list",
  "data": [
    {
      "id": "openai/gpt-5.4-image-2",
      "object": "model"
    }
  ]
}
```

要求：

1. HTML 不再直接请求 NewAPI `/v1/models`。
2. Go 后端代请求，避免浏览器 CORS。
3. `apiKey` 不写日志。
4. `apiBase` 做白名单和 SSRF 防护。

---

## 9. SQLite 数据库设计

启动时自动创建表。

```sql
CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY,
  status TEXT NOT NULL,
  mode TEXT NOT NULL,
  model TEXT NOT NULL,

  api_base TEXT NOT NULL,
  encrypted_api_key TEXT,

  prompt_preview TEXT,
  prompt_full TEXT,

  request_json TEXT,
  image_config_json TEXT,

  result_json TEXT,
  raw_usage_json TEXT,
  error_json TEXT,

  input_tokens INTEGER DEFAULT 0,
  output_tokens INTEGER DEFAULT 0,
  total_tokens INTEGER DEFAULT 0,

  image_paths_json TEXT,

  client_ip TEXT,
  user_agent TEXT,
  user_id TEXT,

  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  started_at TEXT,
  finished_at TEXT,
  expires_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_tasks_expires_at ON tasks(expires_at);
```

---

## 10. Go 数据结构

### 10.1 CreateTaskRequest

```go
type CreateTaskRequest struct {
    APIBase        string                 `json:"apiBase"`
    APIKey         string                 `json:"apiKey"`
    Model          string                 `json:"model"`
    Mode           string                 `json:"mode"`
    Prompt         string                 `json:"prompt"`
    N              int                    `json:"n"`
    MaxTokens      int                    `json:"max_tokens"`
    ResponseFormat string                 `json:"response_format"`
    ImageConfig    map[string]interface{} `json:"image_config"`
    Images         []string               `json:"images"`
    User           string                 `json:"user"`
}
```

### 10.2 TaskStatus

```go
const (
    TaskQueued     = "queued"
    TaskProcessing = "processing"
    TaskSuccess    = "success"
    TaskFailed     = "failed"
    TaskExpired    = "expired"
)
```

### 10.3 Task

```go
type Task struct {
    ID              string
    Status          string
    Mode            string
    Model           string
    APIBase         string
    EncryptedAPIKey string

    PromptPreview   string
    PromptFull      string

    RequestJSON     string
    ImageConfigJSON string

    ResultJSON      string
    RawUsageJSON    string
    ErrorJSON       string

    InputTokens     int
    OutputTokens    int
    TotalTokens     int

    ImagePathsJSON  string

    ClientIP        string
    UserAgent       string
    UserID          string

    CreatedAt       time.Time
    UpdatedAt       time.Time
    StartedAt       *time.Time
    FinishedAt      *time.Time
    ExpiresAt       time.Time
}
```

---

## 11. 任务队列设计

使用 Go channel + worker pool。

### 11.1 Queue

```go
type Queue struct {
    jobs chan string
    workerCount int
    taskService *TaskService
    logger zerolog.Logger
}

func (q *Queue) Enqueue(taskID string)
func (q *Queue) Start(ctx context.Context)
```

要求：

1. `WORKER_CONCURRENCY` 控制 worker 数量。
2. 创建任务后入队。
3. 服务启动时扫描 SQLite 中 `queued` 和 `processing` 的未过期任务。
4. 启动时把旧的 `processing` 重置为 `queued`。
5. 不自动重试。
6. 一个任务失败就直接 failed。
7. 服务关闭时尽量等待当前 worker 结束，但不强制。

---

## 12. Worker 处理流程

```txt
1. 从 channel 取 task_id
2. 查数据库任务
3. 更新 status=processing
4. 解密 apiKey
5. 根据 mode 构造 NewAPI /v1/chat/completions 请求
6. 如果 n > 1，顺序请求 n 次
7. 标准化 NewAPI 返回图片和 usage
8. 保存图片到 data/images
9. 累加 usage
10. 更新任务 status=success
11. 清空 encrypted_api_key
```

失败流程：

```txt
1. 捕获错误
2. 写 error_json
3. 更新 status=failed
4. 清空 encrypted_api_key
```

---

## 13. NewAPI 请求构造

### 13.1 apiBase 规范化

实现：

```go
func NormalizeAPIBase(input string) (string, error)
```

规则：

```txt
输入 https://api2.opcl.cloud      → https://api2.opcl.cloud/v1
输入 https://api2.opcl.cloud/     → https://api2.opcl.cloud/v1
输入 https://api2.opcl.cloud/v1   → https://api2.opcl.cloud/v1
输入 https://api2.opcl.cloud/v1/  → https://api2.opcl.cloud/v1
```

最终 Chat Completions URL：

```txt
{normalizedApiBase}/chat/completions
```

即：

```txt
https://api2.opcl.cloud/v1/chat/completions
```

---

### 13.2 文生图请求体

```json
{
  "model": "openai/gpt-5.4-image-2",
  "messages": [
    {
      "role": "user",
      "content": "画一个小狗"
    }
  ],
  "modalities": ["image", "text"],
  "stream": false,
  "max_tokens": 12000,
  "image_config": {
    "size": "1024x1024",
    "quality": "low",
    "image_size": "1K",
    "aspect_ratio": "1:1",
    "background": "auto",
    "output_format": "png",
    "output_compression": 100,
    "moderation": "low"
  }
}
```

---

### 13.3 图生图 / 图片编辑请求体

```json
{
  "model": "openai/gpt-5.4-image-2",
  "messages": [
    {
      "role": "user",
      "content": [
        {
          "type": "text",
          "text": "把这张图改成电影海报风格"
        },
        {
          "type": "image_url",
          "image_url": {
            "url": "data:image/png;base64,..."
          }
        }
      ]
    }
  ],
  "modalities": ["image", "text"],
  "stream": false,
  "max_tokens": 12000,
  "image_config": {
    "size": "1024x1024",
    "quality": "low",
    "image_size": "1K",
    "output_format": "png"
  }
}
```

要求：

1. 图生图和图片编辑都走 Chat Completions 多模态输入。
2. 不支持 mask。
3. `images` 必须是 data URL 或纯 base64。
4. 如果是纯 base64，后端自动补：

```txt
data:image/png;base64,<base64>
```

---

## 14. n 参数处理

要求：

```txt
n 默认 1
n 最大 4
```

如果 `n=3`：

```txt
同一个任务顺序请求 NewAPI 3 次
每次请求生成 1 张图
最后合并图片结果
usage 累加
```

注意：

1. 不要并发请求同一任务的多张图。
2. 不要自动重试。
3. 任意一次失败，整个任务 failed。
4. 每次子请求的耗时可以记录到 result_json 中。

---

## 15. NewAPI HTTP Client

使用标准库 `net/http`。

要求：

```go
client := &http.Client{
    Timeout: taskTimeout,
}
```

任务超时时间来自：

```txt
TASK_TIMEOUT_SECONDS
```

默认 900 秒。

请求头：

```txt
Authorization: Bearer <客户填写的 apiKey>
Content-Type: application/json
```

不要转发客户浏览器 Cookie。

---

## 16. 结果解析与标准化

必须兼容两类返回。

### 16.1 OpenRouter Chat Completions 图像格式

```json
{
  "choices": [
    {
      "message": {
        "images": [
          {
            "type": "image_url",
            "image_url": {
              "url": "data:image/png;base64,..."
            }
          }
        ]
      }
    }
  ],
  "usage": {
    "prompt_tokens": 1649,
    "completion_tokens": 7085,
    "total_tokens": 8734
  }
}
```

也兼容：

```json
{
  "choices": [
    {
      "message": {
        "images": [
          {
            "imageUrl": {
              "url": "data:image/png;base64,..."
            }
          }
        ]
      }
    }
  ]
}
```

### 16.2 OpenAI Images 风格

```json
{
  "data": [
    {
      "b64_json": "...",
      "url": "..."
    }
  ],
  "usage": {
    "input_tokens": 1649,
    "output_tokens": 7085,
    "total_tokens": 8734
  }
}
```

### 16.3 标准化结构

```go
type NormalizedImage struct {
    B64      string `json:"b64,omitempty"`
    DataURL  string `json:"data_url,omitempty"`
    URL      string `json:"url,omitempty"`
    MimeType string `json:"mime_type"`
}

type NormalizedUsage struct {
    InputTokens  int `json:"input_tokens"`
    OutputTokens int `json:"output_tokens"`
    TotalTokens  int `json:"total_tokens"`
}

type NormalizedResult struct {
    Images       []NormalizedImage `json:"images"`
    Usage        NormalizedUsage   `json:"usage"`
    RawUsage     any               `json:"raw_usage"`
    UsageMissing bool              `json:"usage_missing"`
}
```

usage 映射：

```txt
usage.input_tokens      → input_tokens
usage.output_tokens     → output_tokens
usage.total_tokens      → total_tokens

usage.prompt_tokens     → input_tokens
usage.completion_tokens → output_tokens
usage.total_tokens      → total_tokens
```

如果没有 usage：

```txt
input_tokens = 0
output_tokens = 0
total_tokens = 0
usage_missing = true
```

---

## 17. 图片存储

不要把巨大 base64 长期塞 SQLite。

流程：

```txt
1. NewAPI 返回 data URL / b64_json / url
2. 如果是 data URL 或 b64_json，保存为本地文件
3. 如果是远程 url，可以直接下载后保存，也可以原样返回。第一版建议下载保存。
4. 文件路径：data/images/{taskId}_{index}.{ext}
5. DB 中只保存 image_paths_json
6. 查询任务时返回 /api/tasks/{taskId}/images/{index}
```

图片格式识别：

```txt
data:image/png;base64,...  → png
data:image/jpeg;base64,... → jpg
data:image/webp;base64,... → webp
无 mime 时默认 png
```

---

## 18. API Key 加密

模式 A 中客户把 NewAPI Key 发给任务后端，所以必须加密保存。

使用 AES-256-GCM。

要求：

```go
func EncryptSecret(plain string, appSecret string) (string, error)
func DecryptSecret(cipherText string, appSecret string) (string, error)
func RedactKey(key string) string
```

规则：

1. `APP_SECRET` 至少 32 字符。
2. 使用 SHA-256 派生 32 字节 key。
3. 每次加密生成随机 nonce。
4. 存储格式：

```txt
base64(nonce):base64(ciphertext)
```

5. 任务完成或失败后，把 `encrypted_api_key` 置空。
6. 日志中只显示：

```txt
sk-abc...xyz
```

---

## 19. SSRF 防护

因为客户可以填写 `apiBase`，必须防止 SSRF。

要求：

1. 只允许 `http` 和 `https`。
2. 默认只允许 `ALLOWED_NEWAPI_HOSTS` 中的 host。
3. 如果 `ALLOW_ANY_NEWAPI_HOST=false`，不在白名单内直接拒绝。
4. 即使 `ALLOW_ANY_NEWAPI_HOST=true`，也必须拒绝：

   * `localhost`
   * `127.0.0.1`
   * `0.0.0.0`
   * `::1`
   * `10.0.0.0/8`
   * `172.16.0.0/12`
   * `192.168.0.0/16`
   * `169.254.0.0/16`
   * `169.254.169.254`

错误：

```json
{
  "error": {
    "message": "apiBase host is not allowed",
    "code": "API_BASE_NOT_ALLOWED"
  }
}
```

---

## 20. CORS

必须允许客户浏览器访问任务后端。

`CORS_ALLOW_ALL=true` 时：

```txt
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: GET,POST,OPTIONS
Access-Control-Allow-Headers: Content-Type,Authorization
```

要求：

1. 正确处理 OPTIONS。
2. 不使用 Cookie 鉴权。
3. 支持本地 file:// 打开的 HTML。
4. 因为不使用 Cookie，`Allow-Origin: *` 可以接受。

---

## 21. 请求体限制

根据环境变量限制：

```txt
MAX_BODY_MB 默认 80
MAX_INPUT_IMAGES 默认 8
MAX_IMAGE_MB 默认 15
```

验证规则：

1. `prompt` 不能为空。
2. `apiBase` 不能为空。
3. `apiKey` 不能为空。
4. `model` 不能为空。
5. `mode` 只能是 `txt2img`、`img2img`、`edit`。
6. `n` 在 1–4。
7. `max_tokens` 在 1–65536。
8. `image_config` 必须是对象。
9. `images` 数量不超过 `MAX_INPUT_IMAGES`。
10. 单张图片不超过 `MAX_IMAGE_MB`。

---

## 22. 错误格式

所有错误统一：

```json
{
  "error": {
    "message": "错误说明",
    "code": "ERROR_CODE"
  }
}
```

常见错误码：

```txt
INVALID_REQUEST
API_BASE_NOT_ALLOWED
TASK_NOT_FOUND
TASK_TIMEOUT
UPSTREAM_ERROR
UPSTREAM_NETWORK_ERROR
UPSTREAM_NO_IMAGE
RATE_LIMITED
SERVER_ERROR
IMAGE_NOT_FOUND
```

---

## 23. 日志

使用 zerolog。

日志文件：

```txt
data/logs/app.log
```

每个任务记录：

```txt
task_id
status
mode
model
api_base
prompt_preview
input_image_count
n
max_tokens
elapsed_ms
input_tokens
output_tokens
total_tokens
error_code
error_message
client_ip
user_agent
```

禁止记录：

```txt
完整 apiKey
完整 Authorization header
完整图片 base64
```

prompt 最多记录 200 字 preview。

---

## 24. 清理任务

启动定时清理 goroutine，每小时执行一次。

清理逻辑：

```txt
1. 查询 expires_at < now 的任务
2. 删除对应图片文件
3. 删除任务记录，或者保留任务但清空 image_paths_json
```

第一版建议直接删除过期任务和图片。

默认：

```txt
TASK_TTL_SECONDS=86400
IMAGE_TTL_SECONDS=86400
```

---

## 25. HTML 页面要求

在 `public/index.html` 中实现完整 AI Image Studio 面板。

### 25.1 顶部配置

必须包含：

```txt
任务后端地址
NewAPI 地址
NewAPI 密钥
模型名
拉取模型按钮
```

默认：

```js
taskApiBase = window.location.origin
model = "openai/gpt-5.4-image-2"
```

客户打开页面后，只需要填写：

```txt
NewAPI 地址
NewAPI 密钥
模型名
```

也可以允许客户修改任务后端地址。

---

### 25.2 模型拉取

旧逻辑不要直接请求 NewAPI。

新逻辑：

```txt
POST {taskApiBase}/api/models
```

请求：

```json
{
  "apiBase": "https://api2.opcl.cloud/v1",
  "apiKey": "sk-xxx"
}
```

---

### 25.3 创建任务

```txt
POST {taskApiBase}/api/tasks
```

拿到：

```json
{
  "task_id": "task_xxx"
}
```

---

### 25.4 轮询任务

每隔一段时间请求：

```txt
GET {taskApiBase}/api/tasks/{task_id}
```

轮询策略：

```txt
0–60 秒：每 2 秒
60–180 秒：每 3 秒
180 秒后：每 5 秒
```

页面显示：

```txt
任务 ID
当前状态
已等待时间
输入 token
输出 token
总 token
图片结果
错误信息
```

---

### 25.5 功能页

保留三个 tab：

```txt
文生图
图生图
图片编辑
```

不要 mask。

图片编辑逻辑：

```txt
上传原图 + 编辑提示词
```

---

### 25.6 支持参数

前端必须支持：

```txt
aspect_ratio
image_size
size
quality
background
output_format
output_compression
moderation
max_tokens
n
user
自定义 image_config JSON
```

默认：

```txt
size = 1024x1024
quality = low
image_size = 1K
output_format = png
moderation = low
max_tokens = 12000
n = 1
```

---

## 26. 前端请求示例

### 文生图

```json
{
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
  },
  "images": []
}
```

### 图生图

```json
{
  "apiBase": "https://api2.opcl.cloud/v1",
  "apiKey": "sk-xxx",
  "model": "openai/gpt-5.4-image-2",
  "mode": "img2img",
  "prompt": "把这张图改成电影海报风格",
  "n": 1,
  "max_tokens": 12000,
  "response_format": "url",
  "image_config": {
    "size": "1024x1024",
    "quality": "low",
    "image_size": "1K",
    "output_format": "png"
  },
  "images": [
    "data:image/png;base64,..."
  ]
}
```

---

## 27. README 要求

README 必须包含：

1. 项目介绍。
2. 为什么需要任务后端。
3. Go 后端架构说明。
4. 快速部署：

```bash
cp .env.example .env
docker compose up -d --build
```

5. 访问地址：

```txt
http://localhost:18080
```

6. 如何配置：

```txt
ALLOWED_NEWAPI_HOSTS
APP_SECRET
WORKER_CONCURRENCY
TASK_TIMEOUT_SECONDS
```

7. HTML 使用方法。
8. curl 创建任务示例。
9. curl 查询任务示例。
10. 常见错误：

    * NewAPI 额度不足
    * 模型不存在
    * apiBase 不允许
    * 上游没有返回图片
    * 任务超时
11. 安全说明：

    * API Key 加密保存
    * 日志脱敏
    * SSRF 防护
    * 不建议开启 ALLOW_ANY_NEWAPI_HOST

---

## 28. curl 示例

### 创建任务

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

返回：

```json
{
  "task_id": "task_xxx",
  "status": "queued",
  "poll_url": "/api/tasks/task_xxx"
}
```

### 查询任务

```bash
curl "http://localhost:18080/api/tasks/task_xxx"
```

---

## 29. 不要做的事情

第一版不要做：

```txt
不要自动重试
不要自动 fallback
不要接支付系统
不要接用户余额系统
不要接 Redis
不要接 PostgreSQL
不要做复杂后台管理系统
不要做 mask
不要让 HTML 直接请求 NewAPI 生图接口
不要明文保存 API Key
不要记录完整 base64 图片到日志
```

---

## 30. 验收标准

### 30.1 部署验收

执行：

```bash
docker compose up -d --build
```

访问：

```txt
http://localhost:18080/health
```

返回：

```json
{
  "ok": true
}
```

访问：

```txt
http://localhost:18080/
```

能打开 HTML 面板。

---

### 30.2 文生图验收

HTML 填写：

```txt
任务后端地址：http://localhost:18080
NewAPI 地址：https://api2.opcl.cloud/v1
NewAPI Key：有效 key
模型：openai/gpt-5.4-image-2
Prompt：画一个小狗
质量：low
尺寸：1024x1024
max_tokens：12000
```

点击生成后：

1. 页面立即显示 task_id。
2. 页面开始轮询。
3. 不再等待一个 165 秒长连接。
4. NewAPI 后台完成后，HTML 显示图片。
5. 页面显示 usage。

---

### 30.3 长任务验收

模拟 NewAPI 165 秒后返回。

要求：

```txt
HTML 不报网络中断
任务后端 status=processing
最终 status=success
HTML 通过轮询拿到图片
```

---

### 30.4 安全验收

1. 日志里不能出现完整 API Key。
2. SQLite 中不能出现明文 API Key。
3. `apiBase=http://127.0.0.1:8080` 必须被拒绝。
4. `apiBase=http://169.254.169.254` 必须被拒绝。
5. 如果 `ALLOW_ANY_NEWAPI_HOST=false`，未在 `ALLOWED_NEWAPI_HOSTS` 的域名必须被拒绝。
6. OPTIONS 请求正常返回。
7. 图片 base64 不进入日志。

---

## 31. 最终交付物

Codex 完成后必须交付：

```txt
完整 Go 后端
public/index.html
Dockerfile
docker-compose.yml
.env.example
README.md
SQLite 初始化逻辑
AES-GCM API Key 加密
任务队列 worker pool
图片保存逻辑
任务轮询接口
模型代理接口
```

并确保：

```bash
docker compose up -d --build
```

可以直接运行。

````

---

## 给 Codex 的简短开发指令

你可以把下面这段放在 `AGENTS.md` 前面或直接发给 Codex：

```text
请把当前任务后端方案改成 Go 语言实现。

不要使用 Node.js、TypeScript、Fastify。后端必须使用 Go，实现一个单容器可部署的异步任务服务。

核心链路：
HTML → Go Task Backend → 客户填写的 NewAPI URL + API Key → NewAPI → OpenRouter。

要求：
1. docker compose up -d --build 可直接运行；
2. Go 后端同时提供 API 和静态 HTML；
3. HTML 不再直接请求 NewAPI；
4. HTML 只请求 /api/tasks、/api/tasks/:id、/api/models；
5. Go 后端后台请求 NewAPI /v1/chat/completions；
6. 请求必须带 modalities:["image","text"]；
7. 支持 image_config 透传；
8. 支持文生图、图生图、图片编辑；
9. 不要 mask；
10. 不要自动重试；
11. 不要自动 fallback；
12. SQLite 保存任务；
13. 图片保存到 data/images；
14. API Key 必须 AES-GCM 加密保存；
15. 日志必须脱敏；
16. apiBase 必须做白名单和 SSRF 防护；
17. worker pool 支持并发；
18. 前端轮询任务状态，成功后显示图片。
````

最终一句话：
**上一版是 Node.js 后端；改成 Go 后端更合适，直接按上面的 Go 版 `AGENTS.md` 让 Codex 开发即可。**
