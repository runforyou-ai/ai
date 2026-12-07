# ai

[English](README.md) | 简体中文

与框架无关的纯 Go AI 模型能力接口、多厂商适配器与智能模型路由库。

## 包含包

- `ai`：核心能力接口（`Completer`、`Imager`、`Speaker`、`Transcriber`、`Embedder`、`Reranker`、`Decider`）、`ModelConfig`、`Content`、`Media`、`CompleteJSON` 与 `RoundTripper` 观测钩子。
- `ai/openai`：OpenAI 兼容接口适配器，覆盖文本/结构化补全、图像、语音合成与转写、向量、重排及决策（专用 `/decisions` 与对话模型 `ChatDecider`）。
- `ai/systemone`：TypeSafe System One 决策协议客户端（`POST /systemone`）。
- `ai/gemini`：Google Gemini Decisions 协议客户端（`POST /v1beta/decisions`）。
- `ai/dashscope`：阿里云百炼多模态向量、重排与 System One 决策适配器。
- `ai/openrouter`：OpenRouter 图像生成（`/images`）与 System One 决策适配器。
- `ai/router`：无状态智能路由引擎，结合模型能力画像、确定性短路规则、会话粘性策略与 `ai.Decider` 分类器给出有序候选模型列表。
- `ai/aitest`：覆盖全套 `ai` 能力接口的内存测试替身。

## 安装

```shell
go get github.com/runforyou-ai/ai
```

## 快速示例

```go
client := openai.New(ai.ModelConfig{
	BaseURL: "https://api.openai.com/v1",
	APIKey:  os.Getenv("OPENAI_API_KEY"),
	Model:   "gpt-4.1-mini",
})

reply, err := client.Complete(ctx, ai.CompleteRequest{
	Messages: []ai.Message{
		{Role: ai.RoleUser, Content: "用三点说明统一 AI 网关的价值"},
	},
})
```
