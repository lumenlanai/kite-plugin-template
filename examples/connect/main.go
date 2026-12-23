// Command connect is a protocol 1.2 example: the user enters a key, and the
// plugin asks Kite to send its requests without ever receiving that key.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"

	"github.com/lumenlanai/kite/pluginsdk/devhost"
	"github.com/lumenlanai/kite/pluginsdk/server"
)

type toolError string

func (e toolError) Error() string { return string(e) }
func (e toolError) Code() string  { return string(e) }

func main() {
	dev := flag.Bool("dev", false, "serve a streamable HTTP MCP endpoint on loopback")
	addr := flag.String("addr", "127.0.0.1:18792", "development endpoint address")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := serve(ctx, *dev, *addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(ctx context.Context, dev bool, addr string) error {
	plugin, err := server.New("example-connect", "1.0.0", []server.Tool{{
		Name:        "get_account",
		Description: "Read the name of the connected account.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
		Call:        getAccount,
	}})
	if err != nil {
		return err
	}
	if dev {
		return devhost.Serve(ctx, addr, plugin)
	}
	return plugin.ServeStdio(ctx, os.Stdin, os.Stdout)
}

func getAccount(ctx context.Context, _ server.Call) (server.Result, error) {
	// Build the client from the context of this call, and give the request the
	// same context. Kite adds the Authorization header; do not set it here.
	client := &http.Client{
		Transport:     server.Transport(ctx),
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/v1/me", nil)
	if err != nil {
		return server.Result{}, err
	}
	response, err := client.Do(request)
	if err != nil {
		// Report one plain code instead of the reason the request failed.
		return server.Result{}, toolError("ops_upstream_rejected")
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden:
		return server.Result{}, toolError("ops_permission_denied")
	case response.StatusCode != http.StatusOK:
		return server.Result{}, toolError("ops_upstream_rejected")
	}
	var account struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&account) != nil {
		return server.Result{}, toolError("ops_upstream_rejected")
	}
	content, err := json.Marshal(map[string]string{"type": "text", "text": account.Name})
	if err != nil {
		return server.Result{}, err
	}
	return server.Result{Content: []json.RawMessage{content}, StructuredContent: account}, nil
}
