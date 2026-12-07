// Package ai 描述模型的几种能力，以及调用它们所需的配置。
//
// ModelConfig 是 OpenAI 兼容接口上的一个模型，是普通的值。Completer、Imager、Speaker、Transcriber、Embedder、
// Reranker 和 Decider 描述单次补全、生成图片、合成语音、识别语音、计算向量、重排和决策，由 ai/openai、
// ai/openrouter、ai/systemone、ai/gemini、ai/dashscope 等子包实现，测试时使用 ai/aitest 中的替身。
package ai
