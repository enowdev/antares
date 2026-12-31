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
