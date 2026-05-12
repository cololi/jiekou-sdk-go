# 更新日志

本项目所有的重要变更都记录在本文件中。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/),版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/spec/v2.0.0.html)。

## [0.3.0] - 2026-05-12

修复包。整套集成测试(`-tags=integration`)对 `api.jiekou.ai` 实跑,失败用例从 16 个降到 0(74 PASS / 12 SKIP)。

### 修复 (Fixed)
- **transport 层 context 提前取消。** `doRaw` 里的 `defer cancel()` 在函数返回那一刻就取消了请求 context,导致 `Do()` 解 JSON 或 `DoStream` 调用方读 SSE 时被打断。表现为所有体积稍大的 GET(如 `llm.ListModels`)和所有 SSE 流式 chat 失败。修复:把 timeout/cancel 上移到 `Do()`,`DoStream` 不再自动 timeout,流的生命周期完全由调用方 context 决定。
- **错误码解析忽略 `reason` 字段。** 平台错误响应实际形态为 `{"code":404,"reason":"MODEL_NOT_FOUND","message":"..."}` —— `code` 是 HTTP 数字状态,真正的错误码字符串在 `reason`。SDK 之前把 `code` 当 string 解析,Unmarshal 失败,`APIError.Code` 一直为空,`IsCode` / `SkipIfModelMissing` 全部失效。修复:`code` 改 `json.RawMessage`(兼容数字/字符串),优先用 `reason`。
- **Seedream 4.5 响应解码失败。** 该端点返回 `{"images":["url1","url2"]}`(裸 URL 数组),SDK 旧版期望 `[]ImageOutput` 结构体导致 `cannot unmarshal string into Go struct field`。修复:`ImageOutput.UnmarshalJSON` 同时接受 bare URL 字符串和 object 两种形态。
- **图像 helper 测试仅认 `images` 字段。** Gemini Flash Image 返回 `image_urls`,Nano Banana 返回 OpenAI 风格 `data[]`。helper 扩展为三种 key 都识别。

### 变更 (Changed) — BREAKING
- **`audio.ElevenLabsTTSResponse.Audio` / `audio.GLMTTSResponse.Audio` 改为 `[]byte`。** 平台对这两类端点直接返回原始 `audio/mpeg` / `audio/pcm` 字节流,没有 JSON 包装。旧的 `Audio string` 字段一直为空,旧 API 实际不可用,本次切换不会让任何能工作的代码失效。
- **`audio.GeminiTTSRequest` 重写为 Vertex AI `generateContent` 形态。** 旧 `Text` 字段一直被服务端 VALIDATION_ERROR 拒绝。新结构:`Contents` + `GenerationConfig` + `SpeechConfig`(`language_code` 必填),响应里加 `(*GeminiTTSResponse).FirstAudio()` 便捷读取。

### 新增 (Added)
- 三个回归单元测试锁死 transport / 错误解析修复:`TestAPIError_ParsedFromNumericCodeReasonShape`、`TestClient_DoDecodeBeyondBufferedFrame`、`TestClient_DoStreamBodyOutlivesReturn`。
- 两个 `ImageOutput` 形态测试:`TestImageOutput_UnmarshalJSON_BareString` / `_ObjectShape`。
- `testutil.SkipIfModelMissing` 增加对 `{"error":"route not found"}` 404 的识别,平台路径下线不再 fail suite。

### 测试覆盖率
- 单元测试:38.8%(模块整体)。集成测试覆盖了运行时大头(74 个 live API 用例),用 `-tags=integration` 隔离,默认 `go test ./...` 不计入。
- **未达 100%** —— 大量 `popular.go` 里的薄包装(`Veo31Text2Video` 等几十个函数,每个只是 `return s.Async(...)` 一行)和 `Slug` 元数据这类不值得专门写假 server 重复测试。整体策略:核心 transport / 错误处理 / SSE 走单元 + httptest,业务端点走集成。

## [0.2.0] - 2026-05-10
### 变更
- BREAKING:所有公开包搬迁到 `pkg/`。导入路径从 `github.com/cololi/jiekou-go` → `github.com/cololi/jiekou-go/pkg/jiekou`(`llm/`、`image/`、`video/`、`audio/`、`tasks/`、`billing/` 同理)。
- 未传 `WithHTTPClient` 时,默认 `http.Transport` 现已为生产负载调优(空闲连接池、dial / TLS 超时、HTTP/2)。覆盖请传 `WithHTTPClient`。

### 新增
- `Makefile`、`.golangci.yml`、`.github/workflows/ci.yml`。
- `internal/transport` 包统一管 HTTP 底盘。
- `internal/testutil`(从根 `/testutil` 迁入)。
- `pkg/{audio,billing,image,tasks,video}` 单元测试,基于 `httptest`。
- 预留 `api/` 与 `cmd/` 目录适配标准布局。

### 性能
- 基于 `sync.Pool` 的 JSON 编码器减少热路径上的每次分配。

## [0.1.0] - 2026-05-08
### 新增
- 首次公开发布。
- 核心 Client,带重试、错误分类、结构化日志。
- LLM、image、video、audio、billing 与 async-tasks 子包。
- 零依赖 SSE 流式。
- 六个可运行 example。
