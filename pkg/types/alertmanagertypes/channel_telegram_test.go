package alertmanagertypes

import (
	"encoding/json"
	"testing"

	"github.com/SigNoz/signoz/pkg/valuer"

	"github.com/stretchr/testify/require"
)

func TestChannelTelegramValidate(t *testing.T) {
	cases := []struct {
		name    string
		spec    ChannelTelegramConfig
		wantErr bool
	}{
		{"valid group chat", ChannelTelegramConfig{BotToken: "123:abc", ChatID: -1001234}, false},
		{"valid no parse mode", ChannelTelegramConfig{BotToken: "123:abc", ChatID: 42}, false},
		{"missing token", ChannelTelegramConfig{ChatID: 42}, true},
		{"missing chat id", ChannelTelegramConfig{BotToken: "123:abc"}, true},
		{"bad parse mode", ChannelTelegramConfig{BotToken: "123:abc", ChatID: 1, ParseMode: "HTML5"}, true},
		{"markdown ok", ChannelTelegramConfig{BotToken: "123:abc", ChatID: 1, ParseMode: "MarkdownV2"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.spec.Validate()
			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestChannelTelegramRoundTrip(t *testing.T) {
	sendResolved := false
	spec := &ChannelTelegramConfig{
		SendResolved: &sendResolved,
		BotToken:     "123456:ABC-token",
		ChatID:       -100200300,
		ParseMode:    "HTML",
		Message:      valuer.MustNewUnsetOrNonEmptyString(`{{ .Annotations.summary }}`),
	}

	receiver, err := spec.toUndefaultedReceiver("telegram-test")
	require.NoError(t, err)
	require.Len(t, receiver.TelegramConfigs, 1)
	require.Equal(t, "telegram-test", receiver.Receiver.Name)
	require.False(t, receiver.TelegramConfigs[0].VSendResolved)
	require.Equal(t, int64(-100200300), receiver.TelegramConfigs[0].ChatID)

	decoded, err := newChannelTelegramConfigFromReceiver("telegram-test", receiver)
	require.NoError(t, err)
	require.Equal(t, spec, decoded)
}

func TestChannelTelegramConfigUnmarshalDefaults(t *testing.T) {
	var cfg ChannelConfig
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"telegram","spec":{"botToken":"1:a","chatId":7}}`), &cfg))

	spec, ok := cfg.Spec.(*ChannelTelegramConfig)
	require.True(t, ok)
	require.NotNil(t, spec.SendResolved)
	require.True(t, *spec.SendResolved, "upstream default send_resolved for telegram is true")
	require.Equal(t, "HTML", spec.ParseMode, "upstream default parse mode for telegram is HTML")
	require.NotEmpty(t, spec.Message.StringValue())
	require.NoError(t, cfg.Validate())
}

func TestChannelTelegramConfigRejectsOtherKindSpec(t *testing.T) {
	var cfg ChannelConfig
	err := json.Unmarshal([]byte(`{"kind":"telegram","spec":{"unknownField":1}}`), &cfg)
	require.Error(t, err, "strict decode must reject unknown spec fields")
}

func TestNewReceiverTelegram(t *testing.T) {
	// Receiver input is JSON-shaped; upstream TelegramConfig uses json tags
	// token/chat (yaml uses bot_token/chat_id).
	receiver, err := NewReceiver(`{"name":"telegram-receiver","telegram_configs":[{"token":"1:a","chat":-5}]}`)
	require.NoError(t, err)
	require.Len(t, receiver.TelegramConfigs, 1)

	spec, err := newChannelTelegramConfigFromReceiver("telegram-receiver", receiver)
	require.NoError(t, err)
	tg := spec.(*ChannelTelegramConfig)
	require.Equal(t, "1:a", tg.BotToken)
	require.Equal(t, int64(-5), tg.ChatID)
}
