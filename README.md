# ai

English | [简体中文](README.zh-CN.md)

Framework-agnostic Go AI capability interfaces, provider adapters, and smart model router.

## Packages

- `ai`: core capability interfaces (`Completer`, `Imager`, `Speaker`, `Transcriber`, `Embedder`, `Reranker`, `Decider`), `ModelConfig`, `Content`, `Media`, `CompleteJSON`, and `RoundTripper` observer hooks.
- `ai/openai`: OpenAI-compatible adapter for completions, images, speech, transcription, embeddings, rerank, and decisions (`POST /decisions` and `ChatDecider`).
- `ai/systemone`: TypeSafe System One decision format (`POST /systemone`).
- `ai/gemini`: Google Gemini Decisions client (`POST /v1beta/decisions`).
- `ai/dashscope`: Alibaba DashScope adapter for multimodal embeddings, reranking, and System One decisions.
- `ai/openrouter`: OpenRouter adapter for image generation (`/images`) and System One decisions.
- `ai/router`: stateless smart model routing engine combining model capability profiles, deterministic rules, session stickiness, and `ai.Decider`.
- `ai/aitest`: in-memory test doubles for all `ai` capability interfaces.

## Installation

```shell
go get github.com/runforyou-ai/ai
```

## Quick Start

```go
client := openai.New(ai.ModelConfig{
	BaseURL: "https://api.openai.com/v1",
	APIKey:  os.Getenv("OPENAI_API_KEY"),
	Model:   "gpt-4.1-mini",
})

reply, err := client.Complete(ctx, ai.CompleteRequest{
	Messages: []ai.Message{
		{Role: ai.RoleUser, Content: "Summarize unified AI gateways in three points."},
	},
})
```
