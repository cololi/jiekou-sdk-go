// Package jiekou 是 JieKou AI 平台(https://jiekou.ai)的 Go SDK。
//
// 它提供对 OpenAI 兼容 LLM 端点(chat、completion、embeddings、rerank、models)
// 的类型化访问,接口挂在 https://api.jiekou.ai/openai 之下;并提供对平台
// 媒体生成端点(图像、视频、音频)的访问,挂在 https://api.jiekou.ai/v3 与
// https://api.jiekou.ai/v3/async 之下。
//
// 鉴权通过 Authorization header 携带 Bearer token,详见
// https://docs.jiekou.ai/docs/models/reference-authentication。
package jiekou
