package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/manifest"
	"github.com/lumenlanai/kite/pluginsdk/server"
)

func TestPluginManifest(t *testing.T) {
	// The v0.1.0 SDK requires its legacy command syntax. Use a fixture to
	// validate plugin.json independently of the packaged server config.
	config := []byte(`{
	  "$schema": "https://agent-plugins.org/schemas/1.0.0/mcp.schema.json",
	  "mcpServers": {
	    "peeknote": {
	      "type": "stdio",
	      "command": "${PLUGIN_ROOT}/bin/server"
	    }
	  }
	}`)
	parsed, err := manifest.Parse(manifestJSON, config)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Name != "peeknote" || parsed.ToolPrefix != "peeknote" || len(parsed.Tools) != 2 ||
		parsed.Tools["list_notes"].Risk != "read" || parsed.Tools["get_note"].Risk != "read" ||
		len(parsed.Hosts) != 0 || parsed.Credentials != nil {
		t.Fatalf("unexpected Peeknote manifest: %+v", parsed)
	}
	if len(parsed.Cards) != 1 || parsed.Cards[0].Position != "plugin_detail" ||
		parsed.Cards[0].Kind != "status" || parsed.Cards[0].Tool != "list_notes" {
		t.Fatalf("unexpected status card: %+v", parsed.Cards)
	}
}

func TestPeeknoteReadsBundledNotes(t *testing.T) {
	plugin, err := newPlugin()
	if err != nil {
		t.Fatal(err)
	}
	list := callTool(t, plugin, "list_notes", `{}`)
	var collection struct {
		Notes []noteSummary `json:"notes"`
		Tone  string        `json:"tone"`
		Label localText     `json:"label"`
	}
	if err := json.Unmarshal(list, &collection); err != nil {
		t.Fatal(err)
	}
	if len(collection.Notes) != 2 || collection.Notes[0].ID != "welcome" ||
		collection.Tone != "ok" || collection.Label.ZH == "" || collection.Label.EN == "" {
		t.Fatalf("unexpected note list and status: %s", list)
	}

	result := callTool(t, plugin, "get_note", `{"id":"welcome"}`)
	var entry note
	if err := json.Unmarshal(result, &entry); err != nil {
		t.Fatal(err)
	}
	if entry.ID != "welcome" || entry.Title != collection.Notes[0].Title ||
		entry.Text != "Use Peeknote to browse the sample notes included with the plugin." {
		t.Fatalf("unexpected note: %s", result)
	}
}

func callTool(t *testing.T, plugin *server.Server, name, arguments string) json.RawMessage {
	t.Helper()
	request := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":` + arguments + `,"_meta":{"com.lumenlan.kite/callId":"example","com.lumenlan.kite/locale":"en"}}}`
	body := plugin.Handle(context.Background(), []byte(request))
	var reply struct {
		Result struct {
			IsError           bool            `json:"isError"`
			StructuredContent json.RawMessage `json:"structuredContent"`
		} `json:"result"`
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Result.IsError || reply.Error != nil || len(reply.Result.StructuredContent) == 0 {
		t.Fatalf("tool %s returned %s", name, body)
	}
	return reply.Result.StructuredContent
}
