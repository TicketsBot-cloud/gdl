package interaction

import (
	"encoding/json"

	"github.com/TicketsBot-cloud/gdl/objects"
	"github.com/TicketsBot-cloud/gdl/objects/channel"
	"github.com/TicketsBot-cloud/gdl/objects/channel/message"
	"github.com/TicketsBot-cloud/gdl/objects/entitlement"
	"github.com/TicketsBot-cloud/gdl/objects/interaction/component"
	"github.com/TicketsBot-cloud/gdl/objects/member"
	"github.com/TicketsBot-cloud/gdl/objects/user"
)

type Interaction struct {
	Version uint8           `json:"version"`
	Type    InteractionType `json:"type"`
}

type InteractionMetadata struct {
	Interaction
	Id             uint64                    `json:"id,string"`
	ApplicationId  uint64                    `json:"application_id,string"`
	GuildId        objects.NullableSnowflake `json:"guild_id"`
	ChannelId      uint64                    `json:"channel_id,string"`
	Channel        channel.PartialChannel    `json:"channel"`
	Member         *member.Member            `json:"member"`
	User           *user.User                `json:"user"`
	Token          string                    `json:"token"`
	AppPermissions uint64                    `json:"app_permissions,string"`
	Locale         string                    `json:"locale"`
	GuildLocale    string                    `json:"guild_locale"`
	Entitlements   []entitlement.Entitlement `json:"entitlements"`
}

type InteractionType uint8

const (
	InteractionTypePing InteractionType = iota + 1
	InteractionTypeApplicationCommand
	InteractionTypeMessageComponent
	InteractionTypeApplicationCommandAutoComplete
	InteractionTypeModalSubmit
)

type PingInteraction struct {
	Interaction
}

// If GuildId is not null, Member will be present and User will not.
// If GuildId is null, Member will not be present, and User will.
type ApplicationCommandInteraction struct {
	InteractionMetadata
	Data *ApplicationCommandInteractionData `json:"data"`
}

type ApplicationCommandInteractionData struct {
	Id       uint64                                    `json:"id,string"`
	Name     string                                    `json:"name"`
	Type     ApplicationCommandType                    `json:"type"`
	Resolved ResolvedData                              `json:"resolved"`
	Options  []ApplicationCommandInteractionDataOption `json:"options"`
	TargetId uint64                                    `json:"target_id,string"`
}

type MessageComponentInteraction struct {
	InteractionMetadata
	Data    MessageComponentInteractionData `json:"data"`
	Message message.Message                 `json:"message"`
}

type ApplicationCommandAutoCompleteInteraction struct {
	InteractionMetadata
	Data ApplicationCommandAutoCompleteInteractionData `json:"data"`
}

type ApplicationCommandAutoCompleteInteractionData struct {
	Id      uint64                                    `json:"id,string"`
	Name    string                                    `json:"name"`
	Options []ApplicationCommandInteractionDataOption `json:"options"`
	Type    ApplicationCommandType                    `json:"type"`
}

type ModalSubmitInteraction struct {
	InteractionMetadata
	Data ModalSubmitInteractionData `json:"data"`
}

type ModalSubmitInteractionData struct {
	CustomId   string                                `json:"custom_id"`
	Components []ModalSubmitInteractionActionRowData `json:"components"`
	Component  *ModalSubmitInteractionComponentData  `json:"component,omitempty"` // For single component
	Resolved   ResolvedData                          `json:"resolved"`
}

type ModalSubmitInteractionActionRowData struct {
	Id         int                                   `json:"id"`
	Type       component.ComponentType               `json:"type"`
	Components []ModalSubmitInteractionComponentData `json:"components"`
	Component  *ModalSubmitInteractionComponentData  `json:"component,omitempty"` // For single component rows
}

type ModalSubmitInteractionComponentData struct {
	Id        int                     `json:"id"`
	Type      component.ComponentType `json:"type"`
	CustomId  string                  `json:"custom_id"`
	Values    []string                `json:"values,omitempty"` // For multi-selects, checkbox groups and file uploads
	Value     string                  `json:"-"`                // For text inputs and radio groups
	ValueBool bool                    `json:"-"`                // For boolean values (checkboxes, etc.)
	ValueInt  *int                    `json:"-"`                // For colour pickers: RGB integer 0x000000 to 0xFFFFFF; nil if no value was submitted
}

func (d *ModalSubmitInteractionComponentData) UnmarshalJSON(data []byte) error {
	type Alias ModalSubmitInteractionComponentData
	aux := &struct {
		Value interface{} `json:"value"`
		*Alias
	}{
		Alias: (*Alias)(d),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	switch v := aux.Value.(type) {
	case string:
		d.Value = v
	case bool:
		d.ValueBool = v
	case float64:
		i := int(v)
		d.ValueInt = &i
	}

	return nil
}
