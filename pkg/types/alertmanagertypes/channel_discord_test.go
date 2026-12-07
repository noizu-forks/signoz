package alertmanagertypes

import (
	"encoding/json"
	"testing"

	"github.com/SigNoz/signoz/pkg/valuer"

	"github.com/stretchr/testify/require"
)

func TestChannelDiscordValidate(t *testing.T) {
	cases := []struct {
		name    string
		webhook string
		wantErr bool
	}{
		{"valid discord.com", "https://discord.com/api/webhooks/12345/abcdef", false},
		{"valid discordapp.com", "https://discordapp.com/api/webhooks/12345/abcdef", false},
		{"valid canary", "https://canary.discord.com/api/webhooks/12345/abcdef", false},
		{"missing", "", true},
		{"not https", "http://discord.com/api/webhooks/12345/abcdef", true},
		{"wrong host", "https://example.com/api/webhooks/12345/abcdef", true},
		{"wrong path", "https://discord.com/api/other", true},
		{"unparsable", "https://discord.com/api/webhooks/12345/abcdef\x7f", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spec := &ChannelDiscordConfig{WebhookURL: c.webhook}
			err := spec.Validate()
			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestChannelDiscordRoundTrip(t *testing.T) {
	sendResolved := false
	spec := &ChannelDiscordConfig{
		SendResolved: &sendResolved,
		WebhookURL:   "https://discord.com/api/webhooks/12345/abcdef",
		Title:        valuer.MustNewUnsetOrNonEmptyString(`[{{ .Status | toUpper }}] {{ .CommonLabels.alertname }}`),
		Message:      valuer.MustNewUnsetOrNonEmptyString(`{{ .Annotations.summary }}`),
	}

	receiver, err := spec.toUndefaultedReceiver("discord-test")
	require.NoError(t, err)
	require.Len(t, receiver.DiscordConfigs, 1)
	require.Equal(t, "discord-test", receiver.Receiver.Name)
	require.False(t, receiver.DiscordConfigs[0].VSendResolved)
	require.Equal(t, spec.Title.StringValue(), receiver.DiscordConfigs[0].Title)

	decoded, err := newChannelDiscordConfigFromReceiver("discord-test", receiver)
	require.NoError(t, err)
	require.Equal(t, spec, decoded)
}

func TestChannelDiscordConfigUnmarshalDefaults(t *testing.T) {
	var cfg ChannelConfig
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"discord","spec":{"webhookUrl":"https://discord.com/api/webhooks/1/x"}}`), &cfg))

	spec, ok := cfg.Spec.(*ChannelDiscordConfig)
	require.True(t, ok)
	require.NotNil(t, spec.SendResolved)
	require.True(t, *spec.SendResolved, "upstream default send_resolved for discord is true")
	require.NotEmpty(t, spec.Title.StringValue())
	require.NotEmpty(t, spec.Message.StringValue())
	require.NoError(t, cfg.Validate())
}

func TestChannelDiscordConfigRejectsOtherKindSpec(t *testing.T) {
	var cfg ChannelConfig
	err := json.Unmarshal([]byte(`{"kind":"discord","spec":{"unknownField":1}}`), &cfg)
	require.Error(t, err, "strict decode must reject unknown spec fields")
}

func TestNewReceiverDiscord(t *testing.T) {
	receiver, err := NewReceiver(`{"name":"discord-receiver","discord_configs":[{"webhook_url":"https://discord.com/api/webhooks/1/x"}]}`)
	require.NoError(t, err)
	require.Len(t, receiver.DiscordConfigs, 1)

	spec, err := newChannelDiscordConfigFromReceiver("discord-receiver", receiver)
	require.NoError(t, err)
	require.Equal(t, "https://discord.com/api/webhooks/1/x", spec.(*ChannelDiscordConfig).WebhookURL)
	require.True(t, ChannelKindDiscord.IsValid())
	require.Equal(t, "discord", ChannelKindDiscord.StringValue())
}
