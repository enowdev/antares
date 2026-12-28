package llm

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// recordingClient answers requests by path and keeps them, so tests can look at
// real provider hosts without a network.
func recordingClient(t *testing.T, baseURL string, answer func(path string) (int, string)) (Client, *[]*http.Request) {
	t.Helper()
	var seen []*http.Request
	client, err := New(Options{
		Kind: "openai-compatible", BaseURL: baseURL, APIKey: "test-key",
		HTTPClient: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			seen = append(seen, r)
			status, body := answer(r.URL.Path)
			return &http.Response{
				StatusCode: status, Header: http.Header{}, Request: r,
				Body: io.NopCloser(strings.NewReader(body)),
			}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	return client, &seen
}

func urls(seen []*http.Request) string {
	var out []string
	for _, r := range seen {
		out = append(out, r.URL.String())
	}
	return strings.Join(out, " ")
}

const (
	trustedRouterKeyURL    = "https://api.trustedrouter.com/v1/key"
	trustedRouterModelsURL = "https://api.trustedrouter.com/v1/models?output_modalities=text&view=compact"
)

func TestTrustedRouterListsTextModels(t *testing.T) {
	client, seen := recordingClient(t, "https://api.trustedrouter.com/v1", func(string) (int, string) {
		return http.StatusOK, `{"data":[
			{"id":"anthropic/claude-sonnet-5.6","name":"Anthropic: Claude Sonnet 5.6","context_length":1000000,
			 "architecture":{"input_modalities":["text","image"]},"pricing":{"prompt":"0.000002","completion":"0.00001"},
			 "top_provider":{"max_completion_tokens":128000}},
			{"id":"example/bare","context_length":null,"top_provider":{"max_completion_tokens":null},"pricing":null}]}`
	})
	models, err := client.Models(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := urls(*seen); got != trustedRouterModelsURL {
		t.Fatalf("requests = %q, want %q", got, trustedRouterModelsURL)
	}
	if got := (*seen)[0].Header.Get("X-Title"); got != "Antares" {
		t.Fatalf("X-Title = %q", got)
	}
	if got := (*seen)[0].Header.Get("Authorization"); got != "" {
		t.Fatalf("the public list was asked with a key: %q", got)
	}
	if len(models) != 2 || models[0].ContextWindow != 1_000_000 || !models[0].Vision || models[1].ID != "example/bare" {
		t.Fatalf("models = %+v", models)
	}
}

func TestModelsForKeyChecksTrustedRouterKey(t *testing.T) {
	keyStatus := http.StatusUnauthorized
	client, seen := recordingClient(t, "https://api.trustedrouter.com/v1", func(path string) (int, string) {
		if path == "/v1/key" {
			return keyStatus, `{}`
		}
		return http.StatusOK, `{"data":[{"id":"openai/gpt-6.2-sol"}]}`
	})
	if _, err := ModelsForKey(t.Context(), client); !IsAuthError(err) {
		t.Fatalf("err = %v, want an auth error", err)
	}
	if got := urls(*seen); got != trustedRouterKeyURL {
		t.Fatalf("requests = %q, want only %q", got, trustedRouterKeyURL)
	}
	if got := (*seen)[0].Header.Get("Authorization"); got != "Bearer test-key" {
		t.Fatalf("Authorization = %q", got)
	}

	*seen, keyStatus = nil, http.StatusOK
	models, err := ModelsForKey(t.Context(), client)
	if err != nil || len(models) != 1 {
		t.Fatalf("models = %+v, err = %v", models, err)
	}
	if got, want := urls(*seen), trustedRouterKeyURL+" "+trustedRouterModelsURL; got != want {
		t.Fatalf("requests = %q, want %q", got, want)
	}
}

func TestOtherProvidersKeepTheirModelRequest(t *testing.T) {
	client, seen := recordingClient(t, "https://api.groq.com/openai/v1", func(string) (int, string) {
		return http.StatusOK, `{"data":[]}`
	})
	if _, err := ModelsForKey(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	if got := urls(*seen); got != "https://api.groq.com/openai/v1/models" {
		t.Fatalf("requests = %q", got)
	}
	if got := (*seen)[0].Header.Get("X-Title"); got != "" {
		t.Fatalf("X-Title = %q, want none", got)
	}
}
