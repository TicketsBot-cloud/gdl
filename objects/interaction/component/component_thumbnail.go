package component

import (
	"encoding/json"
)

type Thumbnail struct {
	Media       UnfurledMediaItem `json:"media,omitempty"`
	Description *string           `json:"description,omitempty"`
	Spoiler     *bool             `json:"spoiler,omitempty"`
	// Size is a pointer so that LARGE_RESPONSIVE (0) can be sent explicitly
	// rather than being dropped by omitempty. Nil leaves Discord's default.
	Size *ThumbnailSize `json:"size,omitempty"`
}

type ThumbnailSize uint8

const (
	// ThumbnailSizeLargeResponsive is Discord's default: large on larger
	// screens, medium on small screens.
	ThumbnailSizeLargeResponsive ThumbnailSize = iota
	// ThumbnailSizeLarge is a fixed 85px.
	ThumbnailSizeLarge
	// ThumbnailSizeMediumResponsive is medium on larger screens, small on
	// small screens.
	ThumbnailSizeMediumResponsive
	// ThumbnailSizeMedium is a fixed 60px.
	ThumbnailSizeMedium
	// ThumbnailSizeSmall is a fixed 40px.
	ThumbnailSizeSmall
)

type UnfurledMediaItem struct {
	Url         string `json:"url"`
	ProxyUrl    string `json:"proxy_url"`
	Height      int    `json:"height"`
	Width       int    `json:"width"`
	ContentType string `json:"content_type"`
}

func (i Thumbnail) Type() ComponentType {
	return ComponentThumbnail
}

func (i Thumbnail) MarshalJSON() ([]byte, error) {
	type WrappedThumbnail Thumbnail

	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		WrappedThumbnail
	}{
		Type:             ComponentThumbnail,
		WrappedThumbnail: WrappedThumbnail(i),
	})
}

func BuildThumbnail(data Thumbnail) Component {
	return Component{
		Type:          ComponentThumbnail,
		ComponentData: data,
	}
}
