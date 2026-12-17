package component

import (
	"encoding/json"
	"testing"
)

func TestThumbnailSizeMarshal(t *testing.T) {
	size := func(s ThumbnailSize) *ThumbnailSize { return &s }

	tests := []struct {
		name     string
		size     *ThumbnailSize
		wantKey  bool
		wantSize float64
	}{
		{name: "nil omits size", size: nil, wantKey: false},
		{name: "large responsive is sent despite being zero", size: size(ThumbnailSizeLargeResponsive), wantKey: true, wantSize: 0},
		{name: "large", size: size(ThumbnailSizeLarge), wantKey: true, wantSize: 1},
		{name: "medium responsive", size: size(ThumbnailSizeMediumResponsive), wantKey: true, wantSize: 2},
		{name: "medium", size: size(ThumbnailSizeMedium), wantKey: true, wantSize: 3},
		{name: "small", size: size(ThumbnailSizeSmall), wantKey: true, wantSize: 4},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(BuildThumbnail(Thumbnail{
				Media: UnfurledMediaItem{Url: "https://example.com/a.png"},
				Size:  tc.size,
			}))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var out map[string]any
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			got, ok := out["size"]
			if ok != tc.wantKey {
				t.Fatalf("size key present = %v, want %v (json: %s)", ok, tc.wantKey, raw)
			}
			if ok && got.(float64) != tc.wantSize {
				t.Fatalf("size = %v, want %v", got, tc.wantSize)
			}
		})
	}
}

func TestThumbnailSizeUnmarshal(t *testing.T) {
	tests := []struct {
		name string
		json string
		want *ThumbnailSize
	}{
		{name: "absent", json: `{"media":{"url":"x"}}`, want: nil},
		{name: "zero", json: `{"media":{"url":"x"},"size":0}`, want: func() *ThumbnailSize { s := ThumbnailSizeLargeResponsive; return &s }()},
		{name: "small", json: `{"media":{"url":"x"},"size":4}`, want: func() *ThumbnailSize { s := ThumbnailSizeSmall; return &s }()},
		{name: "unknown future value", json: `{"media":{"url":"x"},"size":9}`, want: func() *ThumbnailSize { s := ThumbnailSize(9); return &s }()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var th Thumbnail
			if err := json.Unmarshal([]byte(tc.json), &th); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if (th.Size == nil) != (tc.want == nil) {
				t.Fatalf("size = %v, want %v", th.Size, tc.want)
			}
			if th.Size != nil && *th.Size != *tc.want {
				t.Fatalf("size = %d, want %d", *th.Size, *tc.want)
			}
		})
	}
}
