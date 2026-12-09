package component

import (
	"encoding/json"
)

// SectionV2 is a section that can carry an accessory on either side of its text.
// LeadingAccessory may only be a Thumbnail. TrailingAccessory may be a Button,
// Thumbnail or OverflowMenu.
type SectionV2 struct {
	Id                *int        `json:"id,omitempty"`
	Components        []Component `json:"components"`
	LeadingAccessory  *Component  `json:"leading_accessory,omitempty"`
	TrailingAccessory *Component  `json:"trailing_accessory,omitempty"`
}

func (i SectionV2) Type() ComponentType {
	return ComponentSectionV2
}

func (i SectionV2) MarshalJSON() ([]byte, error) {
	type WrappedSectionV2 SectionV2

	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		WrappedSectionV2
	}{
		Type:             ComponentSectionV2,
		WrappedSectionV2: WrappedSectionV2(i),
	})
}

func BuildSectionV2(data SectionV2) Component {
	return Component{
		Type:          ComponentSectionV2,
		ComponentData: data,
	}
}
