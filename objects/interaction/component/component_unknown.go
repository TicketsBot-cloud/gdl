package component

import "encoding/json"

type Unknown struct {
	ComponentType ComponentType
	Raw           json.RawMessage
}

func (u Unknown) Type() ComponentType {
	return u.ComponentType
}

func (u Unknown) MarshalJSON() ([]byte, error) {
	return u.Raw, nil
}
