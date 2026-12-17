package component

import "encoding/json"

// ColorPicker is a modal-only component that lets the user choose a colour.
// Default is an RGB integer in the range 0x000000 to 0xFFFFFF (e.g. 0xFF0000);
// nil leaves the picker empty.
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
