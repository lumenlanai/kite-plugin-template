package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/lumenlanai/kite/pluginsdk/devhost"
	"github.com/lumenlanai/kite/pluginsdk/server"
)

//go:embed plugin.json
var manifestJSON []byte

//go:embed data/notes.json
var notesJSON []byte

type noteSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type note struct {
	noteSummary
	Text string `json:"text"`
}

type localText struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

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
	plugin, err := newPlugin()
	if err != nil {
		return err
	}
	if dev {
		return devhost.Serve(ctx, addr, plugin)
	}
	return plugin.ServeStdio(ctx, os.Stdin, os.Stdout)
}

func newPlugin() (*server.Server, error) {
	var manifest struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifestJSON, &manifest); err != nil {
		return nil, err
	}
	var notes []note
	if err := json.Unmarshal(notesJSON, &notes); err != nil {
		return nil, err
	}

	return server.New(manifest.Name, manifest.Version, []server.Tool{
		{
			Name:        "list_notes",
			Description: "List sample note IDs and titles.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Call: func(_ context.Context, call server.Call) (server.Result, error) {
				var args map[string]json.RawMessage
				if err := json.Unmarshal(call.Arguments, &args); err != nil || len(args) != 0 {
					return server.Result{}, toolError("mcp_input_invalid")
				}
				summaries := make([]noteSummary, 0, len(notes))
				titles := make([]string, 0, len(notes))
				for _, entry := range notes {
					summaries = append(summaries, entry.noteSummary)
					titles = append(titles, entry.ID+": "+entry.Title)
				}
				// The status card uses the same tool and reads tone and label.
				data := struct {
					Notes []noteSummary `json:"notes"`
					Tone  string        `json:"tone"`
					Label localText     `json:"label"`
				}{summaries, "ok", localText{ZH: "示例笔记可读", EN: "Sample notes available"}}
				return textResult(data, strings.Join(titles, "\n")), nil
			},
		},
		{
			Name:        "get_note",
			Description: "Read the sample note with the given ID.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","minLength":1}},"required":["id"],"additionalProperties":false}`),
			Call: func(_ context.Context, call server.Call) (server.Result, error) {
				var args map[string]json.RawMessage
				if err := json.Unmarshal(call.Arguments, &args); err != nil || len(args) != 1 {
					return server.Result{}, toolError("mcp_input_invalid")
				}
				var id string
				if err := json.Unmarshal(args["id"], &id); err != nil || id == "" {
					return server.Result{}, toolError("mcp_input_invalid")
				}
				for _, entry := range notes {
					if entry.ID == id {
						return textResult(entry, entry.Text), nil
					}
				}
				return server.Result{}, toolError("not_found")
			},
		},
	})
}

func textResult(data any, text string) server.Result {
	content, _ := json.Marshal(map[string]string{"type": "text", "text": text})
	return server.Result{Content: []json.RawMessage{content}, StructuredContent: data}
}
