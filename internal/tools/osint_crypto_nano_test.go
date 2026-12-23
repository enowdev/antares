package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRawToXNO(t *testing.T) {
	for raw, want := range map[string]string{
		"0":                               "0",
		"1000000000000000000000000000000": "1",
		"325586539664609129644855132177":  "0.325586539664609129644855132177",
		"2500000000000000000000000000000": "2.5",
		"1":                               "0.000000000000000000000000000001",
	} {
		if got := rawToXNO(raw); got != want {
			t.Errorf("rawToXNO(%s) = %s, want %s", raw, got, want)
		}
	}
}

func TestOsintCryptoNanoAddress(t *testing.T) {
	const genesis = "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if r.Method != "POST" || req["action"] != "account_info" {
			t.Errorf("unexpected request %s %v", r.Method, req)
		}
		if req["account"] != genesis {
			_, _ = w.Write([]byte(`{"error":"Account not found"}`))
			return
		}
		_, _ = w.Write([]byte(`{"balance":"2500000000000000000000000000000","block_count":"44",` +
			`"modified_timestamp":"1598514077","open_block":"991CF190094C00F0B68E2E5F75F6BEE95A2E0BD93CEAA4A6734DB9F19B728948"}`))
	}))
	defer srv.Close()
	old := nanoRPCURL
	nanoRPCURL = srv.URL
	defer func() { nanoRPCURL = old }()

	run := func(addr string) Result {
		args, _ := json.Marshal(map[string]string{"address": addr})
		return osintCryptoTool{}.Execute(context.Background(), Input{Args: args})
	}
	res := run(genesis)
	if res.IsError {
		t.Fatalf("unexpected error: %s", res.Content)
	}
	for _, want := range []string{"Nano (XNO) address " + genesis, "Balance: 2.5 XNO", "Blocks: 44", "Last activity: 2020-08-27T07:41:17Z"} {
		if !strings.Contains(res.Content, want) {
			t.Errorf("missing %q in:\n%s", want, res.Content)
		}
	}
	res = run("nano_1111111111111111111111111111111111111111111111111111hifc8npp")
	if res.IsError || !strings.Contains(res.Content, "Not opened yet") {
		t.Errorf("unopened account: %+v", res)
	}
}
