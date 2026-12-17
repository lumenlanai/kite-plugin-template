package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/contract"
)

func TestContract(t *testing.T) {
	contract.Run(t, contract.Options{
		Root: ".",
		Calls: []contract.Call{
			{
				Server: "peeknote",
				Tool:   "list_notes",
				Check: func(t *testing.T, result json.RawMessage, err error) {
					if err != nil {
						t.Fatal(err)
					}
					var reply struct {
						IsError           bool `json:"isError"`
						StructuredContent struct {
							Notes []noteSummary `json:"notes"`
						} `json:"structuredContent"`
					}
					want := []noteSummary{
						{ID: "welcome", Title: "Welcome to Peeknote"},
						{ID: "packing-list", Title: "Day hike packing list"},
					}
					if err := json.Unmarshal(result, &reply); err != nil || reply.IsError ||
						!slices.Equal(reply.StructuredContent.Notes, want) {
						t.Fatalf("peeknote/list_notes: got %s, want %+v (decode error: %v)", result, want, err)
					}
				},
			},
			{
				Server:    "peeknote",
				Tool:      "get_note",
				Arguments: json.RawMessage(`{"id":"packing-list"}`),
				Check: func(t *testing.T, result json.RawMessage, err error) {
					if err != nil {
						t.Fatal(err)
					}
					var reply struct {
						IsError           bool `json:"isError"`
						StructuredContent note `json:"structuredContent"`
					}
					want := note{
						noteSummary: noteSummary{ID: "packing-list", Title: "Day hike packing list"},
						Text:        "Bring water, a map, a rain jacket, and a snack.",
					}
					if err := json.Unmarshal(result, &reply); err != nil || reply.IsError ||
						reply.StructuredContent != want {
						t.Fatalf("peeknote/get_note: got %s, want %+v (decode error: %v)", result, want, err)
					}
				},
			},
		},
	})
}
