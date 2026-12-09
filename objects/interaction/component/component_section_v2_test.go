package component

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSectionV2Unmarshal(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		wantErr      error
		wantText     int
		wantLeading  *ComponentType
		wantTrailing *ComponentType
		wantId       *int
	}{
		{
			name:     "text only",
			input:    `{"type":29,"components":[{"type":10,"content":"hello"}]}`,
			wantText: 1,
		},
		{
			name:     "with id",
			input:    `{"type":29,"id":7,"components":[{"type":10,"content":"hello"}]}`,
			wantText: 1,
			wantId:   ptr(7),
		},
		{
			name:        "leading thumbnail only",
			input:       `{"type":29,"components":[{"type":10,"content":"a"}],"leading_accessory":{"type":11,"media":{"url":"https://example.com/a.png"}}}`,
			wantText:    1,
			wantLeading: ptr(ComponentThumbnail),
		},
		{
			name:         "trailing button only",
			input:        `{"type":29,"components":[{"type":10,"content":"a"}],"trailing_accessory":{"type":2,"style":1,"custom_id":"x"}}`,
			wantText:     1,
			wantTrailing: ptr(ComponentButton),
		},
		{
			name:         "both accessories",
			input:        `{"type":29,"components":[{"type":10,"content":"a"},{"type":10,"content":"b"}],"leading_accessory":{"type":11,"media":{"url":"https://example.com/a.png"}},"trailing_accessory":{"type":11,"media":{"url":"https://example.com/b.png"}}}`,
			wantText:     2,
			wantLeading:  ptr(ComponentThumbnail),
			wantTrailing: ptr(ComponentThumbnail),
		},
		{
			name:         "trailing overflow menu",
			input:        `{"type":29,"components":[{"type":10,"content":"a"}],"trailing_accessory":{"type":25,"groups":[{"label":"Ticket","components":[{"type":26,"custom_id":"close","label":"Close","style":2}]}]}}`,
			wantText:     1,
			wantTrailing: ptr(ComponentOverflowMenu),
		},
		{
			name:         "leading thumbnail with trailing overflow menu",
			input:        `{"type":29,"components":[{"type":10,"content":"a"}],"leading_accessory":{"type":11,"media":{"url":"https://example.com/a.png"}},"trailing_accessory":{"type":25,"groups":[]}}`,
			wantText:     1,
			wantLeading:  ptr(ComponentThumbnail),
			wantTrailing: ptr(ComponentOverflowMenu),
		},
		{
			name:     "null accessories",
			input:    `{"type":29,"components":[{"type":10,"content":"a"}],"leading_accessory":null,"trailing_accessory":null}`,
			wantText: 1,
		},
		{
			name:    "unknown accessory type",
			input:   `{"type":29,"components":[{"type":10,"content":"a"}],"trailing_accessory":{"type":250}}`,
			wantErr: ErrUnknownType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Component
			err := json.Unmarshal([]byte(tt.input), &c)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if c.Type != ComponentSectionV2 {
				t.Fatalf("expected type %d, got %d", ComponentSectionV2, c.Type)
			}

			s, ok := c.ComponentData.(SectionV2)
			if !ok {
				t.Fatalf("expected SectionV2, got %T", c.ComponentData)
			}

			if len(s.Components) != tt.wantText {
				t.Errorf("expected %d components, got %d", tt.wantText, len(s.Components))
			}
			assertIntPtr(t, "id", s.Id, tt.wantId)
			assertAccessory(t, "leading", s.LeadingAccessory, tt.wantLeading)
			assertAccessory(t, "trailing", s.TrailingAccessory, tt.wantTrailing)
		})
	}
}

func TestSectionV2MarshalRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		section  SectionV2
		wantKeys []string
		denyKeys []string
	}{
		{
			name: "no accessories omits both keys",
			section: SectionV2{
				Components: []Component{BuildTextDisplay(TextDisplay{Content: "a"})},
			},
			wantKeys: []string{"type", "components"},
			denyKeys: []string{"id", "leading_accessory", "trailing_accessory"},
		},
		{
			name: "both accessories and id",
			section: SectionV2{
				Id:                ptr(3),
				Components:        []Component{BuildTextDisplay(TextDisplay{Content: "a"})},
				LeadingAccessory:  ptr(BuildThumbnail(Thumbnail{Media: UnfurledMediaItem{Url: "https://example.com/a.png"}})),
				TrailingAccessory: ptr(BuildButton(Button{Label: "Go", CustomId: "go", Style: ButtonStylePrimary})),
			},
			wantKeys: []string{"type", "id", "components", "leading_accessory", "trailing_accessory"},
		},
		{
			name: "trailing overflow menu",
			section: SectionV2{
				Components: []Component{BuildTextDisplay(TextDisplay{Content: "a"})},
				TrailingAccessory: ptr(BuildOverflowMenu(OverflowMenu{
					Groups: []OverflowMenuGroup{{
						Components: []MenuActionItem{{CustomId: "close", Label: "Close", Style: MenuActionItemStyleDanger}},
					}},
				})),
			},
			wantKeys: []string{"type", "components", "trailing_accessory"},
			denyKeys: []string{"leading_accessory"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(BuildSectionV2(tt.section))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var raw map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &raw); err != nil {
				t.Fatalf("unmarshal raw: %v", err)
			}
			for _, k := range tt.wantKeys {
				if _, ok := raw[k]; !ok {
					t.Errorf("expected key %q in %s", k, encoded)
				}
			}
			for _, k := range tt.denyKeys {
				if _, ok := raw[k]; ok {
					t.Errorf("unexpected key %q in %s", k, encoded)
				}
			}
			if string(raw["type"]) != "29" {
				t.Errorf("expected type 29, got %s", raw["type"])
			}

			var decoded Component
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatalf("round trip: %v", err)
			}
			if _, ok := decoded.ComponentData.(SectionV2); !ok {
				t.Fatalf("round trip produced %T", decoded.ComponentData)
			}
		})
	}
}

func ptr[T any](v T) *T {
	return &v
}

func assertIntPtr(t *testing.T, name string, got, want *int) {
	t.Helper()
	switch {
	case got == nil && want == nil:
	case got == nil || want == nil || *got != *want:
		t.Errorf("%s: expected %v, got %v", name, want, got)
	}
}

func assertAccessory(t *testing.T, name string, got *Component, want *ComponentType) {
	t.Helper()
	if want == nil {
		if got != nil {
			t.Errorf("%s: expected nil accessory, got type %d", name, got.Type)
		}
		return
	}
	if got == nil {
		t.Fatalf("%s: expected accessory of type %d, got nil", name, *want)
	}
	if got.Type != *want {
		t.Errorf("%s: expected type %d, got %d", name, *want, got.Type)
	}
}
