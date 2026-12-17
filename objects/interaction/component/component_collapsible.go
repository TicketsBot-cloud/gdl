package component

import (
	"encoding/json"
)

type Collapsible struct {
	Id    *int              `json:"id,omitempty"`
	Items []CollapsibleItem `json:"items"`
}

type CollapsibleItem struct {
	Label       string  `json:"label"`
	Description *string `json:"description,omitempty"`
	// Discord only accepts action rows, text displays, sections, media galleries, separators and files here
	Components []Component `json:"components"`
	Expanded   *bool       `json:"expanded,omitempty"`
}

func (i Collapsible) Type() ComponentType {
	return ComponentCollapsible
}

func (i Collapsible) MarshalJSON() ([]byte, error) {
	type WrappedCollapsible Collapsible

	return json.Marshal(struct {
		Type ComponentType `json:"type"`
		WrappedCollapsible
	}{
		Type:               ComponentCollapsible,
		WrappedCollapsible: WrappedCollapsible(i),
	})
}

func BuildCollapsible(data Collapsible) Component {
	return Component{
		Type:          ComponentCollapsible,
		ComponentData: data,
	}
}
