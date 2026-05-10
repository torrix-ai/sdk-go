package main

import (
	"context"
	"fmt"
	"os"

	torrix "torrix.ai/sdk/go"

	openai "github.com/sashabaranov/go-openai"
)

func ptr[T any](v T) *T { return &v }

func main() {
	// 1. Initialise once at startup.
	torrix.Init(os.Getenv("TORRIX_API_KEY"),
		torrix.WithBaseURL("http://localhost:8088"),
	)

	client := openai.NewClient(os.Getenv("OPENAI_API_KEY"))

	userMsg := "What is the capital of France?"

	var resp openai.ChatCompletionResponse
	latency, err := torrix.Measure(func() error {
		var e error
		resp, e = client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
			Model:    openai.GPT4oMini,
			Messages: []openai.ChatCompletionMessage{{Role: openai.ChatMessageRoleUser, Content: userMsg}},
		})
		return e
	})

	if err != nil {
		errStr := err.Error()
		torrix.Ingest(torrix.IngestPayload{
			Model:     ptr(string(openai.GPT4oMini)),
			LatencyMs: ptr(latency.Milliseconds()),
			Status:    ptr(500),
			Prompt:    &userMsg,
			Error:     &errStr,
		})
		fmt.Fprintln(os.Stderr, "openai error:", err)
		os.Exit(1)
	}

	reply := resp.Choices[0].Message.Content
	fmt.Println(reply)

	// 2. Fire-and-forget ingest — never blocks.
	torrix.Ingest(torrix.IngestPayload{
		Model:        ptr(resp.Model),
		InputTokens:  ptr(int(resp.Usage.PromptTokens)),
		OutputTokens: ptr(int(resp.Usage.CompletionTokens)),
		LatencyMs:    ptr(latency.Milliseconds()),
		Status:       ptr(200),
		FinishReason: ptr(string(resp.Choices[0].FinishReason)),
		Prompt:       &userMsg,
		Response:     &reply,
	})
}
