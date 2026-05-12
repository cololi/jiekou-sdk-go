// Package llm 提供对 OpenAI 兼容大语言模型端点的强类型访问,接口挂在
// https://api.jiekou.ai/openai/v1 下。
//
// 支持以下五类操作:
//
//	ChatCompletion / ChatCompletionStream   POST /chat/completions
//	Completion     / CompletionStream       POST /completions
//	Embeddings                              POST /embeddings
//	Rerank                                  POST /rerank
//	ListModels     / GetModel               GET  /models, GET /models/{id}
//
// OpenAI 兼容性声明见 https://docs.jiekou.ai/docs/model/llm,各端点的参数
// 语义请参考对应端点的官方文档。
package llm
