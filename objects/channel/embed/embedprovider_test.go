package embed

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmbedProviderJson(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		provider EmbedProvider
	}{
		{"both fields", `{"name":"YouTube","url":"https://www.youtube.com"}`, EmbedProvider{Name: "YouTube", Url: "https://www.youtube.com"}},
		{"name only", `{"name":"YouTube","url":""}`, EmbedProvider{Name: "YouTube"}},
		{"empty", `{"name":"","url":""}`, EmbedProvider{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var parsed EmbedProvider
			require.NoError(t, json.Unmarshal([]byte(tt.raw), &parsed))
			require.Equal(t, tt.provider, parsed)

			encoded, err := json.Marshal(tt.provider)
			require.NoError(t, err)
			require.JSONEq(t, tt.raw, string(encoded))
		})
	}
}
