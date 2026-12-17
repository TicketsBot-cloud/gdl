package main

import (
	"encoding/json"
	"testing"

	"github.com/TicketsBot-cloud/gdl/objects/interaction"
	"github.com/TicketsBot-cloud/gdl/objects/interaction/component"
)

func intPtr(i int) *int    { return &i }
func boolPtr(b bool) *bool { return &b }

func TestColorPickerMarshal(t *testing.T) {
	tests := []struct {
		name string
		in   component.ColorPicker
		want string
	}{
		{
			name: "minimal",
			in:   component.ColorPicker{CustomId: "colour"},
			want: `{"type":28,"custom_id":"colour"}`,
		},
		{
			name: "all fields",
			in:   component.ColorPicker{Id: intPtr(2), CustomId: "colour", Required: boolPtr(true), Default: intPtr(0xFF0000)},
			want: `{"type":28,"id":2,"custom_id":"colour","required":true,"default":16711680}`,
		},
		{
			name: "black default is kept",
			in:   component.ColorPicker{CustomId: "colour", Default: intPtr(0)},
			want: `{"type":28,"custom_id":"colour","default":0}`,
		},
		{
			name: "required false is kept",
			in:   component.ColorPicker{CustomId: "colour", Required: boolPtr(false)},
			want: `{"type":28,"custom_id":"colour","required":false}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(component.BuildColorPicker(tt.in))
			if err != nil {
				t.Fatal(err)
			}
			MustMatch(t, "json", string(got), tt.want)
		})
	}
}

func TestColorPickerUnmarshal(t *testing.T) {
	tests := []struct {
		name        string
		in          string
		wantDefault *int
	}{
		{name: "with default", in: `{"type":28,"custom_id":"c","default":255}`, wantDefault: intPtr(255)},
		{name: "null default", in: `{"type":28,"custom_id":"c","default":null}`, wantDefault: nil},
		{name: "no default", in: `{"type":28,"custom_id":"c"}`, wantDefault: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c component.Component
			if err := json.Unmarshal([]byte(tt.in), &c); err != nil {
				t.Fatal(err)
			}
			MustMatch(t, "type", c.Type, component.ComponentColorPicker)
			cp, ok := c.ComponentData.(component.ColorPicker)
			if !ok {
				t.Fatalf("expected ColorPicker, got %T", c.ComponentData)
			}
			MustMatch(t, "custom_id", cp.CustomId, "c")
			if (cp.Default == nil) != (tt.wantDefault == nil) || (cp.Default != nil && *cp.Default != *tt.wantDefault) {
				t.Errorf("default mismatch - expected %v, got %v", tt.wantDefault, cp.Default)
			}
		})
	}
}

func TestColorPickerModalSubmitValue(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want *int
	}{
		{name: "colour", in: `{"type":28,"custom_id":"c","value":16711680}`, want: intPtr(0xFF0000)},
		{name: "black", in: `{"type":28,"custom_id":"c","value":0}`, want: intPtr(0)},
		{name: "null", in: `{"type":28,"custom_id":"c","value":null}`, want: nil},
		{name: "absent", in: `{"type":28,"custom_id":"c"}`, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d interaction.ModalSubmitInteractionComponentData
			if err := json.Unmarshal([]byte(tt.in), &d); err != nil {
				t.Fatal(err)
			}
			if (d.ValueInt == nil) != (tt.want == nil) || (d.ValueInt != nil && *d.ValueInt != *tt.want) {
				t.Errorf("value mismatch - expected %v, got %v", tt.want, d.ValueInt)
			}
			MustMatch(t, "string value", d.Value, "")
		})
	}
}
