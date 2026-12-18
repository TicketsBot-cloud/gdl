package component

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComponentUnmarshalUnknownType(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType ComponentType
		wantErr  error
	}{
		{
			name:     "undocumented top-level type",
			input:    `{"type":20,"id":1,"content_inventory_entry":{"foo":"bar"}}`,
			wantType: 20,
		},
		{
			name:     "future type past known range",
			input:    `{"type":99}`,
			wantType: 99,
		},
		{
			name:     "known type still decodes",
			input:    `{"type":10,"content":"hi"}`,
			wantType: ComponentTextDisplay,
		},
		{
			name:    "missing type",
			input:   `{"content":"hi"}`,
			wantErr: ErrMissingType,
		},
		{
			name:    "non-integer type",
			input:   `{"type":1.5}`,
			wantErr: ErrUnknownType,
		},
		{
			name:    "type overflows uint8",
			input:   `{"type":300}`,
			wantErr: ErrUnknownType,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var c Component
			err := json.Unmarshal([]byte(tc.input), &c)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.wantType, c.Type)
			require.Equal(t, tc.wantType, c.ComponentData.Type())
		})
	}
}

func TestComponentUnknownRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "top level",
			input: `[{"type":20,"id":7,"data":{"nested":[1,2,3]}},{"type":10,"content":"hi"}]`,
		},
		{
			name:  "nested in container",
			input: `[{"type":17,"components":[{"type":20,"id":3},{"type":10,"content":"after"}]}]`,
		},
		{
			name:  "nested in action row",
			input: `[{"type":1,"components":[{"type":20,"custom_id":"x"}]}]`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var components []Component
			require.NoError(t, json.Unmarshal([]byte(tc.input), &components))

			out, err := json.Marshal(components)
			require.NoError(t, err)

			var again []Component
			require.NoError(t, json.Unmarshal(out, &again))
			require.Len(t, again, len(components))
		})
	}
}

func TestComponentUnknownCopiesInput(t *testing.T) {
	data := []byte(`{"type":20,"id":1}`)

	var c Component
	require.NoError(t, json.Unmarshal(data, &c))

	for i := range data {
		data[i] = 'x'
	}

	unknown, ok := c.ComponentData.(Unknown)
	require.True(t, ok)
	require.JSONEq(t, `{"type":20,"id":1}`, string(unknown.Raw))
}
