package component

import (
	"encoding/json"
	"reflect"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestCollapsibleRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   Collapsible
		want string
	}{
		{
			name: "no items",
			in:   Collapsible{Items: []CollapsibleItem{}},
			want: `{"type":24,"items":[]}`,
		},
		{
			name: "optional fields omitted",
			in: Collapsible{Items: []CollapsibleItem{{
				Label:      "FAQ",
				Components: []Component{},
			}}},
			want: `{"type":24,"items":[{"label":"FAQ","components":[]}]}`,
		},
		{
			name: "all fields set with nested components",
			in: Collapsible{
				Id: ptr(7),
				Items: []CollapsibleItem{
					{
						Label:       "Rules",
						Description: ptr("Read before opening a ticket"),
						Expanded:    ptr(true),
						Components: []Component{
							BuildTextDisplay(TextDisplay{Content: "Be nice"}),
							BuildSeparator(Separator{}),
						},
					},
					{
						Label:    "Closed",
						Expanded: ptr(false),
						Components: []Component{
							BuildActionRow(BuildButton(Button{Label: "Go", CustomId: "go", Style: ButtonStylePrimary})),
						},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := json.Marshal(BuildCollapsible(tc.in))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			if tc.want != "" && string(encoded) != tc.want {
				t.Fatalf("marshal mismatch\n got: %s\nwant: %s", encoded, tc.want)
			}

			var decoded Component
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if decoded.Type != ComponentCollapsible {
				t.Fatalf("type: got %d, want %d", decoded.Type, ComponentCollapsible)
			}

			reencoded, err := json.Marshal(decoded)
			if err != nil {
				t.Fatalf("re-marshal: %v", err)
			}

			var a, b any
			_ = json.Unmarshal(encoded, &a)
			_ = json.Unmarshal(reencoded, &b)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("round trip mismatch\nfirst:  %s\nsecond: %s", encoded, reencoded)
			}
		})
	}
}

func TestCollapsibleUnmarshalFromDiscord(t *testing.T) {
	raw := `{
		"type": 24,
		"id": 3,
		"items": [{
			"label": "Section A",
			"expanded": true,
			"components": [{"type": 10, "content": "hello"}]
		}]
	}`

	var c Component
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	col, ok := c.ComponentData.(Collapsible)
	if !ok {
		t.Fatalf("expected Collapsible, got %T", c.ComponentData)
	}

	if col.Id == nil || *col.Id != 3 {
		t.Fatalf("id: got %v, want 3", col.Id)
	}

	if len(col.Items) != 1 {
		t.Fatalf("items: got %d, want 1", len(col.Items))
	}

	item := col.Items[0]
	if item.Label != "Section A" || item.Description != nil || item.Expanded == nil || !*item.Expanded {
		t.Fatalf("unexpected item: %+v", item)
	}

	td, ok := item.Components[0].ComponentData.(TextDisplay)
	if !ok || td.Content != "hello" {
		t.Fatalf("unexpected child component: %+v", item.Components[0])
	}
}
