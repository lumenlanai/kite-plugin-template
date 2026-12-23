package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/contract"
)

type upstreamFunc func(*http.Request) (*http.Response, error)

func (f upstreamFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// Upstream stands in for the service. It receives the request with a fixture key
// added; what the plugin returns must not carry that key.
func TestContract(t *testing.T) {
	const key = "contract-fixture-token"
	var sent []string
	contract.Run(t, contract.Options{
		Root: ".",
		Upstream: upstreamFunc(func(req *http.Request) (*http.Response, error) {
			sent = append(sent, req.Method+" "+req.URL.String()+" "+req.Header.Get("Authorization"))
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
				Body: io.NopCloser(strings.NewReader(`{"name":"sample ` + key + `"}`))}, nil
		}),
		Calls: []contract.Call{{
			Server: "example", Tool: "get_account",
			Check: func(t *testing.T, result json.RawMessage, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(result), key) ||
					!strings.Contains(string(result), `"name":"sample **********************"`) {
					t.Fatalf("plugin returned %s", result)
				}
			},
		}},
	})
	want := "GET https://api.example.com/v1/me Bearer " + key
	if len(sent) != 1 || sent[0] != want {
		t.Fatalf("service received %q, want %q", sent, want)
	}
}
