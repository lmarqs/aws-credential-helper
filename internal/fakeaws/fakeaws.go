// Package fakeaws stands in for AWS in tests. Its passwords name the access key and region of the request.
package fakeaws

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

var signature = regexp.MustCompile(`Credential=([^/]+)/\d+/([^/]+)/`)

// New returns the URL of a server that closes with the test.
func New(t testing.TB) string {
	t.Helper()
	routes := http.NewServeMux()
	routes.HandleFunc("POST /{$}", answer(func(_ *http.Request, key, region string) any {
		token := base64.StdEncoding.EncodeToString([]byte("AWS:" + key + ":" + region))
		return map[string]any{"authorizationData": []any{map[string]any{"authorizationToken": token}}}
	}))
	routes.HandleFunc("POST /v1/authorization-token", answer(func(r *http.Request, key, region string) any {
		query := r.URL.Query()
		token := key + ":" + region + ":" + query.Get("domain") + ":" + query.Get("domain-owner") + ":" + query.Get("duration")
		return map[string]any{"authorizationToken": token}
	}))
	routes.HandleFunc("GET /clusters/{name}", answer(func(r *http.Request, _, region string) any {
		name := r.PathValue("name")
		return map[string]any{"cluster": map[string]any{
			"arn":                  "arn:aws:eks:" + region + ":123456789012:cluster/" + name,
			"endpoint":             "https://" + name + ".example",
			"certificateAuthority": map[string]any{"data": "Q0E="},
		}}
	}))
	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)
	return server.URL
}

func answer(body func(r *http.Request, key, region string) any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		signed := signature.FindStringSubmatch(r.Header.Get("Authorization"))
		if signed == nil || signed[1] == "DENIED" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"__type": "AccessDeniedException"})
			return
		}
		_ = json.NewEncoder(w).Encode(body(r, signed[1], signed[2]))
	}
}
