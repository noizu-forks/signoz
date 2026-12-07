package alertmanagertypes

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/prometheus/alertmanager/config"
)

type ChannelDiscordConfig struct {
	SendResolved *bool                        `json:"sendResolved,omitempty"`
	WebhookURL   string                       `json:"webhookUrl" required:"true" format:"password"`
	Title        valuer.UnsetOrNonEmptyString `json:"title,omitzero"`
	Message      valuer.UnsetOrNonEmptyString `json:"message,omitzero"`
	AvatarURL    string                       `json:"avatarUrl,omitempty"`
}

func (c *ChannelDiscordConfig) UnmarshalJSON(data []byte) error {
	type alias ChannelDiscordConfig
	if err := decodeStrict(data, (*alias)(c)); err != nil {
		return err
	}

	fillSendResolved(&c.SendResolved, config.DefaultDiscordConfig.VSendResolved)
	c.Title.SetIfUnset(config.DefaultDiscordConfig.Title)
	c.Message.SetIfUnset(config.DefaultDiscordConfig.Message)

	return c.Validate()
}

func (c ChannelDiscordConfig) Validate() error {
	if c.WebhookURL == "" {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.webhookUrl is required for a discord channel")
	}

	parsed, err := url.Parse(c.WebhookURL)
	if err != nil {
		return errors.WrapInvalidInputf(err, ErrCodeAlertmanagerChannelInvalid, "parse discord webhookUrl %q", c.WebhookURL)
	}

	host := strings.ToLower(parsed.Hostname())
	if parsed.Scheme != "https" || (host != "discord.com" && host != "discordapp.com" && host != "ptb.discord.com" && host != "canary.discord.com") || !strings.HasPrefix(parsed.EscapedPath(), "/api/webhooks/") {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.webhookUrl for a discord channel must be an https discord webhook (https://discord.com/api/webhooks/...)")
	}

	return nil
}

func (c ChannelDiscordConfig) toUndefaultedReceiver(displayName string) (*Receiver, error) {
	webhookURL, err := parseSecretURL(c.WebhookURL)
	if err != nil {
		return nil, err
	}

	return &Receiver{Receiver: &config.Receiver{
		Name: displayName,
		DiscordConfigs: []*config.DiscordConfig{{
			NotifierConfig: config.NotifierConfig{VSendResolved: resolveSendResolved(c.SendResolved, config.DefaultDiscordConfig.VSendResolved)},
			WebhookURL:     webhookURL,
			Title:          c.Title.StringValue(),
			Message:        c.Message.StringValue(),
			AvatarURL:      c.AvatarURL,
		}},
	}}, nil
}

func newChannelDiscordConfigFromReceiver(name string, receiver *Receiver) (ChannelSpec, error) {
	discord := receiver.DiscordConfigs[0]
	sendResolved := discord.VSendResolved

	if err := rejectAnyHTTPAuth(name, discord.HTTPConfig); err != nil {
		return nil, err
	}

	return &ChannelDiscordConfig{
		SendResolved: &sendResolved,
		WebhookURL:   formatSecretURL(discord.WebhookURL),
		Title:        valuer.UnsetIfEmpty(discord.Title),
		Message:      valuer.UnsetIfEmpty(discord.Message),
		AvatarURL:    discord.AvatarURL,
	}, nil
}

var _ json.Unmarshaler = (*ChannelDiscordConfig)(nil)
