package command

import (
	"testing"
	"time"

	"github.com/TicketsBot-cloud/gdl/gateway/payloads/events"
	"github.com/TicketsBot-cloud/gdl/objects/channel/message"
	"github.com/stretchr/testify/require"
)

func TestCommandListenerMatching(t *testing.T) {
	tests := []struct {
		name    string
		content string
		matches bool
	}{
		{"name", "!avatar", true},
		{"name in another case", "!AVATAR", true},
		{"alias", "!a", true},
		{"alias in another case", "!A", true},
		{"alias with arguments", "!a someone", true},
		{"unknown command", "!other", false},
		{"no prefix", "a", false},
		{"prefix only", "!", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := make(chan struct{}, 1)
			h := &CommandHandler{prefixes: []string{"!"}}
			h.RegisterCommand(NewCommand("avatar", []string{"a"}, func(CommandContext) { called <- struct{}{} }))

			h.commandListener(nil, &events.MessageCreate{Message: message.Message{Content: tt.content}})

			if tt.matches {
				select {
				case <-called:
				case <-time.After(time.Second):
					require.Fail(t, "handler was not called")
				}
				return
			}

			select {
			case <-called:
				require.Fail(t, "handler was called")
			case <-time.After(50 * time.Millisecond):
			}
		})
	}
}
