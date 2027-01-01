package llm

import (
	"net/http"
	"testing"
)

func TestAIAPINetworkListsTextModels(t *testing.T) {
	const list = `{"data":[
		{"id":"glm-5.3-flash","name":"GLM 5.3 Flash","type":"text","context_length":1048576},
		{"id":"text-embedding-3-small","name":"Text Embedding 3 Small","type":"embeddings"}]}`
	answer := func(string) (int, string) { return http.StatusOK, list }

	client, seen := recordingClient(t, "https://api.aiapi.network/v1", answer)
	models, err := ModelsForKey(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != "glm-5.3-flash" || models[0].ContextWindow != 1_048_576 {
		t.Fatalf("models = %+v", models)
	}
	if got := urls(*seen); got != "https://api.aiapi.network/v1/models" {
		t.Fatalf("requests = %q", got)
	}
	if got := (*seen)[0].Header.Get("Authorization"); got != "Bearer test-key" {
		t.Fatalf("Authorization = %q", got)
	}

	other, _ := recordingClient(t, "https://api.groq.com/openai/v1", answer)
	if models, err := other.Models(t.Context()); err != nil || len(models) != 2 {
		t.Fatalf("another provider's list was filtered: %+v, err = %v", models, err)
	}
}

func TestAIAPINetworkTurnsThinkingOffForShortAnswers(t *testing.T) {
	const ours, other = "https://api.aiapi.network/v1", "https://api.groq.com/openai/v1"
	for _, tt := range []struct {
		baseURL, model, effort string
		maxTokens              int
		want                   any
	}{
		{ours, "deepseek-v4.1-flash", "", 24, "none"},
		{ours, "glm-5.3-flash", "", 300, "none"},
		{ours, "gpt-6.1-terra", "", 4000, "none"},
		{ours, "deepseek-v4.1-flash", "", 8192, nil},
		{ours, "deepseek-v4.1-flash", "", 0, nil},
		{ours, "deepseek-v4.1-flash", "high", 300, "high"},
		{ours, "another-model", "", 24, nil},
		{other, "deepseek-v4.1-flash", "", 24, nil},
	} {
		c := &openAIClient{opts: Options{Kind: "openai-compatible", BaseURL: tt.baseURL}}
		body := c.buildBody(Request{Model: tt.model, ReasoningEffort: tt.effort, MaxTokens: tt.maxTokens}, false)
		if got := body["reasoning_effort"]; got != tt.want {
			t.Errorf("%+v: reasoning_effort = %v", tt, got)
		}
	}
}
