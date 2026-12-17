package component

import "encoding/json"

// ColorPicker only works in modals. Default is an RGB integer, 0x000000 to 0xFFFFFF.
type ColorPicker struct {
	Id       *int   `json:"id,omitempty"`
	CustomId string `json:"custom_id"`
	Required *bool  `json:"required,omitempty"`
	Default  *int   `json:"default,omitempty"`
}

func (c ColorPicker) Type() ComponentType {
	return ComponentColorPicker
}

func (c ColorPicker) MarshalJSON() ([]byte, error) {
	type WrappedColorPicker ColorPicker

	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		WrappedColorPicker
	}{
		Type:               ComponentColorPicker,
		WrappedColorPicker: WrappedColorPicker(c),
	})
}

func BuildColorPicker(data ColorPicker) Component {
	return Component{
		Type:          ComponentColorPicker,
		ComponentData: data,
	}
}
