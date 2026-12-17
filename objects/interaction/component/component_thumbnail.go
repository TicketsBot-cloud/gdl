package component

import (
	"encoding/json"
)

type Thumbnail struct {
	Media       UnfurledMediaItem `json:"media,omitempty"`
	Description *string           `json:"description,omitempty"`
	Spoiler     *bool             `json:"spoiler,omitempty"`
	// Pointer so an explicit 0 isn't dropped by omitempty.
	Size *ThumbnailSize `json:"size,omitempty"`
}

type ThumbnailSize uint8

const (
	// Discord's default. Large, or medium when the message has less room.
	ThumbnailSizeLargeResponsive ThumbnailSize = iota
	// Fixed 85px.
	ThumbnailSizeLarge
	// Medium, or small when the message has less room.
	ThumbnailSizeMediumResponsive
	// Fixed 60px.
	ThumbnailSizeMedium
	// Fixed 40px.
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
