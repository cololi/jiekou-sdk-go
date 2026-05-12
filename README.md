# jiekou-go

[![Go Reference](https://pkg.go.dev/badge/github.com/cololi/jiekou-go.svg)](https://pkg.go.dev/github.com/cololi/jiekou-go)
[![Go 1.26+](https://img.shields.io/badge/go-%3E%3D1.26-00ADD8.svg)](https://go.dev/dl/)

[接口（JieKou）AI](https://docs.jiekou.ai) 聚合平台的生产级 Go SDK,覆盖 LLM、图像、视频、音频、账单与异步任务的全部 200+ 端点。最低 Go 1.26,零外部依赖,可直接 vendor 进生产服务。

## 亮点

- **全端点覆盖。** 平台文档 [docs.jiekou.ai](https://docs.jiekou.ai) 列出的每一个端点均可调用 —— chat / completion / embeddings / rerank、全部图像家族(Seedream、Flux、Gemini、Nano Banana、Midjourney、GPT-Image、Qwen、Hunyuan、Z-Image、GLM、Grok)、全部视频家族(Wan、Kling、MiniMax / Hailuo、Vidu、PixVerse、Seedance、Sora 2、Veo 3.1、Grok、Heygen)、全部音频家族(MiniMax Speech / Music、ElevenLabs、GLM、Fish Audio、Gemini TTS),以及账单查询与统一视频端点。
- **两层接口,一套模型。** 常用端点提供强类型 helper;其余端点通过 `Sync` / `Async` / `Submit` 通用分发器 + `Slug` 常量调用,平台增量更新时无需等 SDK 跟进。
- **零依赖。** 纯 `net/http` + `encoding/json` + 内置 SSE reader,整个模块只 import 标准库。
- **生产级默认值。** 可配置的超时、带抖动的指数退避重试、重试感知的错误分类、结构化 `*APIError`(含官方 `ErrorCode` 常量)、可选 debug 日志。
- **流式优先。** `ChatCompletionStream` 与 `CompletionStream` 完整支持 SSE 切片,包含 `reasoning_content` 与 `tool_calls` 的增量。
- **异步优先。** `tasks.Service.Wait` 自动以退避策略轮询任务结果端点,失败/超时通过类型化 sentinel(`ErrTaskFailed`、`ErrTaskTimeout`)暴露。

## 安装

```bash
go get github.com/cololi/jiekou-go@latest
```

要求 Go 1.26 及以上。

### 从 v0.1.x 迁移

v0.2.0 将所有公开包统一搬到 `pkg/` 下,导入路径变更:

| 旧 | 新 |
|---|---|
| `github.com/cololi/jiekou-go` | `github.com/cololi/jiekou-go/pkg/jiekou` |
| `github.com/cololi/jiekou-go/llm` | `github.com/cololi/jiekou-go/pkg/llm` |
| `github.com/cololi/jiekou-go/image` | `github.com/cololi/jiekou-go/pkg/image` |
| `github.com/cololi/jiekou-go/video` | `github.com/cololi/jiekou-go/pkg/video` |
| `github.com/cololi/jiekou-go/audio` | `github.com/cololi/jiekou-go/pkg/audio` |
| `github.com/cololi/jiekou-go/tasks` | `github.com/cololi/jiekou-go/pkg/tasks` |
| `github.com/cololi/jiekou-go/billing` | `github.com/cololi/jiekou-go/pkg/billing` |

公开 API 签名未变,行为也保持一致,唯一例外:未传 `WithHTTPClient` 时,SDK 现在会装一份调优过的 `http.Transport`(HTTP/2、MaxIdleConnsPerHost=100)。需要旧行为传入自己的 `*http.Client` 即可。

### 从 v0.2.x 升级到 v0.3.0(本次修复包)

v0.3.0 是修复包,**仅有两处源码层 breaking change**(老版本本身就用不起来):
- `audio.ElevenLabsTTSResponse.Audio` / `audio.GLMTTSResponse.Audio` 从 `string` 改为 `[]byte`,平台对这两类端点返回原始 `audio/mpeg` / `audio/pcm` 流,旧字段一直为空。
- `audio.GeminiTTSRequest` 重写为 Vertex AI `generateContent` 形态(`Contents` + `GenerationConfig`),旧 `Text` 字段一直返回 VALIDATION_ERROR。

其余全部是 bug 修复(transport context 提前取消、错误码字段名 `reason` 解析、Seedream 4.5 `images:[]string` 形态),无需改用户代码。详见 `CHANGELOG.md`。

## 配置

`jiekou.New` 接受函数式选项:

| 选项 | 默认值 | 说明 |
|---|---|---|
| `WithAPIKey(string)` | (必填) | `Authorization: Bearer …` |
| `WithBaseURL(string)` | `https://api.jiekou.ai` | 覆盖网关(代理 / 镜像) |
| `WithHTTPClient(*http.Client)` | `&http.Client{Timeout: 60s}` | 注入自定义 transport / 监控 |
| `WithTimeout(time.Duration)` | 60s | 单次请求超时 |
| `WithMaxRetries(int)` | 2 | 429 和 5xx 的重试次数 |
| `WithRetryBackoff(min, max)` | 500ms / 8s | 带抖动的指数退避 |
| `WithUserAgent(string)` | `jiekou-go/<version>` | 标识调用方服务 |
| `WithLogger(*slog.Logger)` | discard | 结构化请求 / 重试日志 |
| `WithDebug(bool)` | false | 详细日志(含请求/响应体) |
| `WithHeader(k, v)` | — | 额外的静态 header |

`WithAPIKey` 未提供时会自动从 `JIEKOU_API_KEY` 环境变量读取。

## 包结构

```
github.com/cololi/jiekou-go              模块根
├── pkg/jiekou/                          核心:Client、Options、Errors、共享类型
├── pkg/llm/                             chat / completion / embeddings / rerank / models
├── pkg/image/                           ~30 个图像 slug + 强类型 helper
├── pkg/video/                           ~80 个视频 slug + 统一创建 + 强类型 helper
├── pkg/audio/                           TTS / STT / 声音克隆 / 音乐
├── pkg/tasks/                           异步任务结果轮询与 Wait
├── pkg/billing/                         按次计费账单查询
└── internal/
    ├── sse/                             零依赖 SSE 解析器
    ├── transport/                       HTTP 底盘(重试、错误解析)
    └── testutil/                        集成测试辅助
```

## 用法

### 快速开始

```go
package main

import (
	"context"
	"fmt"

	jiekou "github.com/cololi/jiekou-go/pkg/jiekou"
	"github.com/cololi/jiekou-go/pkg/llm"
)

func main() {
	client, _ := jiekou.New(jiekou.WithAPIKey("sk-..."))

	resp, err := llm.New(client).ChatCompletion(context.Background(), &llm.ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []llm.Message{
			{Role: llm.RoleUser, Content: llm.NewTextContent("你好,介绍一下东京。")},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.FirstText())
}
```

### 流式 Chat

```go
stream, _ := llm.New(client).ChatCompletionStream(ctx, &llm.ChatCompletionRequest{
	Model:  "gpt-4o-mini",
	Stream: true,
	Messages: []llm.Message{{Role: llm.RoleUser, Content: llm.NewTextContent("你好")}},
})
defer stream.Close()
for {
	chunk, err := stream.Recv()
	if errors.Is(err, io.EOF) {
		break
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(chunk.Choices[0].Delta.Content)
}
```

### 同步图像生成

```go
resp, _ := image.New(client).Seedream45(ctx, &image.Seedream45Request{
	Prompt: "葛饰北斋风格的水墨山水。",
	Size:   "2048x2048",
})
fmt.Println(resp.Images[0].URL)
```

### 异步视频(提交 + 轮询)

```go
submit, _ := video.New(client).Veo31FastText2Video(ctx, &video.Veo31Text2VideoRequest{
	Prompt:          "黄昏时分的帆船,缓慢推镜。",
	AspectRatio:     "16:9",
	DurationSeconds: 6,
	GenerateAudio:   true,
})

result, err := tasks.New(client).Wait(ctx, submit.TaskID, &tasks.WaitOptions{
	OnPoll: func(r *jiekou.TaskResult) {
		fmt.Printf("status=%s progress=%.0f%%\n", r.Task.Status, r.Task.ProgressPercent)
	},
})
switch {
case errors.Is(err, jiekou.ErrTaskFailed):
	log.Fatalf("任务失败: %s", result.Task.Reason)
case errors.Is(err, jiekou.ErrTaskTimeout):
	log.Fatal("轮询超时")
case err != nil:
	log.Fatal(err)
}
fmt.Println(result.Videos[0].URL)
```

### 同步 TTS(以 MiniMax Speech 为例)

```go
resp, _ := audio.New(client).MinimaxSpeech28HD(ctx, &audio.MinimaxSpeechRequest{
	Text:         "你好,这段语音由 JieKou Go SDK 合成。",
	OutputFormat: "hex",
	VoiceSetting: &audio.MinimaxVoiceSetting{VoiceID: "Wise_Woman"},
	AudioSetting: &audio.MinimaxAudioSetting{Format: "mp3", SampleRate: 32000, Bitrate: 128000, Channel: 2},
})
audioBytes, _ := hex.DecodeString(resp.Data.Audio)
os.WriteFile("tts.mp3", audioBytes, 0o644)
```

### 二进制响应类 TTS(ElevenLabs / GLM)

平台对这两类端点直接返回原始音频字节,SDK 在 v0.3.0 起改为读取 `[]byte`:

```go
resp, _ := audio.New(client).ElevenLabsTTSMultilingualV2(ctx, &audio.ElevenLabsTTSRequest{
	Text:    "Hello.",
	VoiceID: "21m00Tcm4TlvDq8ikWAM",
})
os.WriteFile("eleven.mp3", resp.Audio, 0o644) // 直接是 MP3 字节流
```

### Gemini 2.5 Flash TTS(Vertex AI generateContent 格式)

```go
resp, _ := audio.New(client).Gemini25FlashTTS(ctx, &audio.GeminiTTSRequest{
	Contents: &audio.GeminiContent{
		Role:  "user",
		Parts: &audio.GeminiPart{Text: "你好"},
	},
	GenerationConfig: &audio.GeminiGenerationConfig{
		ResponseModalities: []string{"AUDIO"},
		SpeechConfig: &audio.GeminiSpeechConfig{
			LanguageCode: "zh-CN",
			VoiceConfig: &audio.GeminiVoiceConfig{
				PrebuiltVoiceConfig: &audio.GeminiPrebuiltVoiceConfig{VoiceName: "Kore"},
			},
		},
	},
})
chunk := resp.FirstAudio() // *GeminiInlineData{MimeType, Data(base64 PCM)}
```

### 通用 slug 分发器

强类型 helper 覆盖最常用的端点,其余通过 slug 调用。`Slug` 自带 `IsAsync` / `Path` 元数据,误用(用 `Sync` 调用异步 slug,反之亦然)会立刻返回 `ErrCodeInvalidRequestBody` 而不发请求。

```go
// 任意视频 slug(约 80 个)
submit, _ := video.New(client).Submit(ctx, video.SlugKlingV30StdT2V, map[string]any{
	"prompt":       "霓虹灯下的新宿巷子,深夜,动画风格。",
	"aspect_ratio": "16:9",
	"duration":     "5",
	"cfg_scale":    0.5,
})
```

```go
// 任意图像 slug;不需要强类型响应时传 map[string]any。
var out map[string]any
_ = image.New(client).Sync(ctx, image.SlugFlux1KontextMax, map[string]any{
	"prompt": "...",
}, &out)
```

### Rerank

```go
resp, _ := llm.New(client).Rerank(ctx, &llm.RerankRequest{
	Model:     "bge-reranker-v2-m3",
	Query:     "日本的首都是哪里?",
	Documents: []string{"东京是日本的首都。", "巴黎是法国的首都。"},
})
for _, r := range resp.Results {
	fmt.Printf("idx=%d score=%.4f\n", r.Index, r.RelevanceScore)
}
```

### Embeddings

```go
emb, _ := llm.New(client).Embeddings(ctx, &llm.EmbeddingRequest{
	Model: "bge-m3",
	Input: []string{"你好,世界", "Hello world"},
})
fmt.Println(len(emb.Data[0].Embedding))
```

### 账单查询

```go
bills, _ := billing.New(client).List(ctx, &billing.ListBillsOptions{
	StartDate: "2026-01-01",
	EndDate:   "2026-01-31",
	PageSize:  50,
})
for _, b := range bills.Data {
	fmt.Printf("%s  %s  $%.4f\n", b.CreatedAt, b.Model, b.RequestPrice)
}
```

### 轮询别处提交的任务

```go
result, err := tasks.New(client).Get(ctx, taskID)
```

## 错误处理

非 2xx 响应统一返回 `*jiekou.APIError`,包含 `StatusCode`、`Code`(官方 `ErrCode...` 常量)、`Message`、`RequestID`,以及原始响应体便于调试。

```go
var apiErr *jiekou.APIError
if errors.As(err, &apiErr) {
	switch apiErr.Code {
	case jiekou.ErrCodeNotEnoughBalance:
		// 余额不足,提示充值
	case jiekou.ErrCodeRateLimitExceeded, jiekou.ErrCodeTokenLimitExceeded:
		// 已触发限流,SDK 已自动重试过,需要进一步退避
	case jiekou.ErrCodeModelNotFound:
		// 模型不存在,触发回退
	}
}
```

文档化的 sentinel:

| 常量 | HTTP | 含义 |
|---|---|---|
| `ErrCodeInvalidAPIKey` | 403 | API key 缺失或错误 |
| `ErrCodeFailedToAuth` | 401 | 鉴权失败 |
| `ErrCodeAccessDeny` | 403 | 已鉴权但无权访问该资源 |
| `ErrCodeNotEnoughBalance` | 403 | 需要充值 |
| `ErrCodeModelNotFound` | 404 | slug 拼写错误或模型已下线 |
| `ErrCodeInvalidRequestBody` | 400 | 请求体校验失败 |
| `ErrCodeRateLimitExceeded` | 429 | RPS 超限 |
| `ErrCodeTokenLimitExceeded` | 429 | TPM 超限 |
| `ErrCodeServiceNotAvailable` | 503 | 上游临时不可用 |

`apiErr.IsRetryable()` 对 429 + 5xx 返回 `true`(SDK 内部已经按此重试)。

## Examples

`examples/` 下的可运行程序:

```bash
export JIEKOU_API_KEY=sk-...
go run ./examples/chat        # 非流式 chat completion
go run ./examples/stream      # SSE 流式 chat
go run ./examples/rerank      # bge-reranker 重排序
go run ./examples/seedream    # 同步图像生成
go run ./examples/veo         # 异步视频 + Wait 轮询
go run ./examples/tts         # 同步音频合成
```

## 端点覆盖矩阵

| 家族 | 同步 | 异步 | Slug 数 |
|---|---|---|---|
| LLM(OpenAI 兼容) | chat、completion、embeddings、rerank、models | — | (模型 id 在 body 内传) |
| 图像 | Seedream / Flux / Gemini / Nano Banana / Qwen / Hunyuan / Z-Image / GLM / Grok / GPT-Image | Midjourney 家族、图像工具 | ~30 |
| 视频 | — | Wan / Kling / MiniMax / Vidu / PixVerse / Seedance / Sora 2 / Veo / Grok / Heygen | ~80 |
| 音频 | MiniMax Speech 0.2–2.8、ElevenLabs、GLM、Fish Audio、Gemini TTS | 各家族 -async 变体、声音克隆、音乐 | ~30 |
| 账单 | bill list | — | — |
| 任务 | task-result 查询 + Wait | — | — |

## 设计说明

**子包隔离。** 每个子包声明小颗粒的 `Doer` 接口,由 `*jiekou.Client` 实现,避免循环引用且便于用假实现做单测。

**强类型 slug 分发器。** `image` / `video` / `audio` 里的 `Slug` 类型自带 `IsAsync` / `Path` 方法。错用(用 `Sync` 调异步 slug,反之亦然)立即合成 `ErrCodeInvalidRequestBody` 返回,不发请求。

**零依赖 SSE。** `internal/sse/reader.go` 是小型流式 SSE 解析器,兼容 CR / LF / CRLF 行尾,把 `[DONE]` 当作 EOF sentinel。

**重试策略。** 幂等 GET 自动重试;POST 仅在响应表明可安全重试(429、5xx)时重试。退避使用 `math/rand/v2` 抖动(Go 1.22+)。

## 测试

```bash
make test                       # 单元测试(httptest 假服务)
JIEKOU_API_KEY=sk-... \
make test-integration           # 集成测试(打真实 api.jiekou.ai)
```

集成测试用 `-tags=integration` 隔离,默认 `go test ./...` 不会跑。

部分用例需要按需开启的开销很大的端点:

```bash
JIEKOU_TEST_VIDEO=1            # Wan 2.6 端到端视频生成测试
JIEKOU_TEST_MIDJOURNEY=1       # Midjourney 异步提交测试
```

## 参考

- API 文档: <https://docs.jiekou.ai>
- 鉴权: <https://docs.jiekou.ai/docs/models/reference-authentication>
- 错误码: <https://docs.jiekou.ai/docs/models/error-code>
- 异步任务结果: <https://docs.jiekou.ai/docs/models/get-async-task-result>

## 许可证

MIT —— 详见 [LICENSE](./LICENSE)。
