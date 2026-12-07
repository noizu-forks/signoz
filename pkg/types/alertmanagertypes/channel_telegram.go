package alertmanagertypes

import (
	"encoding/json"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/prometheus/alertmanager/config"
)

// Telegram parse modes accepted by the Bot API.
var telegramParseModes = map[string]bool{"": true, "HTML": true, "Markdown": true, "MarkdownV2": true}

type ChannelTelegramConfig struct {
	SendResolved *bool `json:"sendResolved,omitempty"`
	// BotToken is the Telegram bot token from @BotFather. It is a secret and is
	// masked on read-back like other password-format channel fields.
	BotToken string `json:"botToken" required:"true" format:"password"`
	// ChatID is the target chat; groups and channels use negative ids.
	ChatID int64 `json:"chatId" required:"true"`
	// ParseMode is "" (plain), HTML (upstream default), Markdown or MarkdownV2.
	ParseMode string                       `json:"parseMode,omitempty"`
	Message   valuer.UnsetOrNonEmptyString `json:"message,omitzero"`
}

func (c *ChannelTelegramConfig) UnmarshalJSON(data []byte) error {
	type alias ChannelTelegramConfig
	if err := decodeStrict(data, (*alias)(c)); err != nil {
		return err
	}

	fillSendResolved(&c.SendResolved, config.DefaultTelegramConfig.VSendResolved)
	if c.ParseMode == "" {
		c.ParseMode = config.DefaultTelegramConfig.ParseMode
	}
	c.Message.SetIfUnset(config.DefaultTelegramConfig.Message)

	return c.Validate()
}

func (c ChannelTelegramConfig) Validate() error {
	if c.BotToken == "" {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.botToken is required for a telegram channel")
	}
	if c.ChatID == 0 {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.chatId is required for a telegram channel (negative for groups/channels)")
	}
	if !telegramParseModes[c.ParseMode] {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.parseMode for a telegram channel must be one of HTML, Markdown, MarkdownV2 or empty")
	}
	return nil
}

func (c ChannelTelegramConfig) toUndefaultedReceiver(displayName string) (*Receiver, error) {
	return &Receiver{Receiver: &config.Receiver{
		Name: displayName,
		TelegramConfigs: []*config.TelegramConfig{{
			NotifierConfig: config.NotifierConfig{VSendResolved: resolveSendResolved(c.SendResolved, config.DefaultTelegramConfig.VSendResolved)},
			BotToken:       config.Secret(c.BotToken),
			ChatID:         c.ChatID,
			ParseMode:      c.ParseMode,
			Message:        c.Message.StringValue(),
		}},
	}}, nil
}

func newChannelTelegramConfigFromReceiver(name string, receiver *Receiver) (ChannelSpec, error) {
	telegram := receiver.TelegramConfigs[0]
	sendResolved := telegram.VSendResolved

	if err := rejectAnyHTTPAuth(name, telegram.HTTPConfig); err != nil {
		return nil, err
	}

	return &ChannelTelegramConfig{
		SendResolved: &sendResolved,
		BotToken:     string(telegram.BotToken),
		ChatID:       telegram.ChatID,
		ParseMode:    telegram.ParseMode,
		Message:      valuer.UnsetIfEmpty(telegram.Message),
	}, nil
}

var _ json.Unmarshaler = (*ChannelTelegramConfig)(nil)
