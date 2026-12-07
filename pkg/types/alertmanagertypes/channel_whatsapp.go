package alertmanagertypes

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/prometheus/alertmanager/config"
	commoncfg "github.com/prometheus/common/config"
)

const (
	// WhatsAppProviderMeta is the Meta WhatsApp Business Cloud API provider.
	WhatsAppProviderMeta = "meta"
	// WhatsAppMessageTypeTemplate sends a pre-approved template; required for
	// business-initiated messages outside the 24h customer-service window.
	WhatsAppMessageTypeTemplate = "template"
	// WhatsAppMessageTypeText sends free-form text; only deliverable inside the
	// 24h customer-service window.
	WhatsAppMessageTypeText = "text"

	// DefaultWhatsAppAPIURL is the Meta Graph API base; override only in tests.
	DefaultWhatsAppAPIURL = "https://graph.facebook.com"
)

var whatsAppProviders = map[string]bool{WhatsAppProviderMeta: true}
var whatsAppMessageTypes = map[string]bool{WhatsAppMessageTypeTemplate: true, WhatsAppMessageTypeText: true}

// e164Pattern matches an optional + followed by up to 15 digits (E.164).
var e164Pattern = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)

type ChannelWhatsAppConfig struct {
	SendResolved *bool  `json:"sendResolved,omitempty"`
	Provider     string `json:"provider,omitempty"`
	// PhoneNumberID is the Meta Cloud API phone number id sending the messages.
	PhoneNumberID string `json:"phoneNumberId" required:"true"`
	// AccessToken is the Cloud API bearer token; masked on read-back.
	AccessToken string `json:"accessToken" required:"true" format:"password"`
	// Recipients are destination phone numbers in E.164 (+<countrycode><number>).
	Recipients []string `json:"recipients" required:"true"`
	// MessageType selects "template" (default) or "text".
	MessageType string `json:"messageType,omitempty"`
	// Template fields are used when MessageType is "template": the pre-approved
	// template name, its language code, and one body-param template per
	// positional parameter, each rendered from the alert data.
	TemplateName       string   `json:"templateName,omitempty"`
	TemplateLanguage   string   `json:"templateLanguage,omitempty"`
	TemplateBodyParams []string `json:"templateBodyParams,omitempty"`
	// Text fields are used when MessageType is "text".
	TextTitle valuer.UnsetOrNonEmptyString `json:"textTitle,omitzero"`
	TextBody  valuer.UnsetOrNonEmptyString `json:"textBody,omitzero"`
	// APIURL overrides the Graph API base URL (tests only).
	APIURL string `json:"apiUrl,omitempty"`
}

func (c *ChannelWhatsAppConfig) UnmarshalJSON(data []byte) error {
	type alias ChannelWhatsAppConfig
	if err := decodeStrict(data, (*alias)(c)); err != nil {
		return err
	}

	fillSendResolved(&c.SendResolved, DefaultWhatsAppReceiverConfig.VSendResolved)
	if c.Provider == "" {
		c.Provider = WhatsAppProviderMeta
	}
	if c.MessageType == "" {
		c.MessageType = WhatsAppMessageTypeTemplate
	}
	c.TextTitle.SetIfUnset(DefaultWhatsAppReceiverConfig.Title)
	c.TextBody.SetIfUnset(DefaultWhatsAppReceiverConfig.Description)

	return c.Validate()
}

func (c ChannelWhatsAppConfig) Validate() error {
	if !whatsAppProviders[c.Provider] {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.provider for a whatsapp channel must be %q", WhatsAppProviderMeta)
	}
	if c.PhoneNumberID == "" {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.phoneNumberId is required for a whatsapp channel")
	}
	if c.AccessToken == "" {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.accessToken is required for a whatsapp channel")
	}
	if len(c.Recipients) == 0 {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.recipients is required for a whatsapp channel")
	}
	for _, r := range c.Recipients {
		if !e164Pattern.MatchString(r) {
			return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.recipients entries for a whatsapp channel must be E.164 (+<countrycode><number>), got %q", r)
		}
	}
	if !whatsAppMessageTypes[c.MessageType] {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.messageType for a whatsapp channel must be %q or %q", WhatsAppMessageTypeTemplate, WhatsAppMessageTypeText)
	}
	if c.MessageType == WhatsAppMessageTypeTemplate && c.TemplateName == "" {
		return errors.NewInvalidInputf(ErrCodeAlertmanagerChannelInvalid, "config.spec.templateName is required for a whatsapp template message (business-initiated messages need a pre-approved template)")
	}
	return nil
}

func (c ChannelWhatsAppConfig) toUndefaultedReceiver(displayName string) (*Receiver, error) {
	apiURL := c.APIURL
	if apiURL == "" {
		apiURL = DefaultWhatsAppAPIURL
	}

	return &Receiver{
		Receiver: &config.Receiver{Name: displayName},
		WhatsAppConfigs: []*WhatsAppReceiverConfig{{
			NotifierConfig:     config.NotifierConfig{VSendResolved: resolveSendResolved(c.SendResolved, DefaultWhatsAppReceiverConfig.VSendResolved)},
			Provider:           c.Provider,
			PhoneNumberID:      c.PhoneNumberID,
			AccessToken:        config.Secret(c.AccessToken),
			Recipients:         c.Recipients,
			MessageType:        c.MessageType,
			TemplateName:       c.TemplateName,
			TemplateLanguage:   c.TemplateLanguage,
			TemplateBodyParams: c.TemplateBodyParams,
			Title:              c.TextTitle.StringValue(),
			Description:        c.TextBody.StringValue(),
			APIURL:             apiURL,
		}},
	}, nil
}

func newChannelWhatsAppConfigFromReceiver(name string, receiver *Receiver) (ChannelSpec, error) {
	whatsapp := receiver.WhatsAppConfigs[0]
	sendResolved := whatsapp.VSendResolved

	if err := rejectAnyHTTPAuth(name, whatsapp.HTTPConfig); err != nil {
		return nil, err
	}

	apiURL := whatsapp.APIURL
	if apiURL == DefaultWhatsAppAPIURL {
		apiURL = ""
	}

	return &ChannelWhatsAppConfig{
		SendResolved:       &sendResolved,
		Provider:           whatsapp.Provider,
		PhoneNumberID:      whatsapp.PhoneNumberID,
		AccessToken:        string(whatsapp.AccessToken),
		Recipients:         whatsapp.Recipients,
		MessageType:        whatsapp.MessageType,
		TemplateName:       whatsapp.TemplateName,
		TemplateLanguage:   whatsapp.TemplateLanguage,
		TemplateBodyParams: whatsapp.TemplateBodyParams,
		TextTitle:          valuer.UnsetIfEmpty(whatsapp.Title),
		TextBody:           valuer.UnsetIfEmpty(whatsapp.Description),
		APIURL:             apiURL,
	}, nil
}

var _ json.Unmarshaler = (*ChannelWhatsAppConfig)(nil)

// WhatsAppReceiverConfig is the SigNoz WhatsApp receiver, delivered by the
// custom whatsapp notifier through the standard alertmanager pipeline
// (grouping, repeat intervals, retries).
type WhatsAppReceiverConfig struct {
	config.NotifierConfig `yaml:",inline" json:",inline"`

	HTTPConfig *commoncfg.HTTPClientConfig `yaml:"http_config,omitempty" json:"http_config,omitempty"`

	Provider         string        `yaml:"provider,omitempty" json:"provider,omitempty"`
	PhoneNumberID    string        `yaml:"phone_number_id,omitempty" json:"phone_number_id,omitempty"`
	AccessToken      config.Secret `yaml:"access_token,omitempty" json:"access_token,omitempty"`
	Recipients       []string      `yaml:"recipients,omitempty" json:"recipients,omitempty"`
	MessageType      string        `yaml:"message_type,omitempty" json:"message_type,omitempty"`
	TemplateName     string        `yaml:"template_name,omitempty" json:"template_name,omitempty"`
	TemplateLanguage string        `yaml:"template_language,omitempty" json:"template_language,omitempty"`
	// TemplateBodyParams holds one template per positional body parameter; each
	// is rendered from the alert data at send time.
	TemplateBodyParams []string `yaml:"template_body_params,omitempty" json:"template_body_params,omitempty"`
	Title              string   `yaml:"title,omitempty" json:"title,omitempty"`
	Description        string   `yaml:"description,omitempty" json:"description,omitempty"`
	// APIURL overrides the provider API base URL (tests only).
	APIURL string `yaml:"api_url,omitempty" json:"api_url,omitempty"`
}

// Default templates mirror the Google Chat / incident.io defaults for a
// consistent message across channels. WhatsApp free-form text needs an
// explicit opt-in to the 24h window, hence template is the default type.
var DefaultWhatsAppReceiverConfig = WhatsAppReceiverConfig{
	NotifierConfig: config.NotifierConfig{
		VSendResolved: true,
	},
	Provider:    WhatsAppProviderMeta,
	MessageType: WhatsAppMessageTypeTemplate,
	Title:       `[{{ .Status | toUpper }}{{ if eq .Status "firing" }}:{{ .Alerts.Firing | len }}{{ end }}] {{ .CommonLabels.alertname }}`,
	Description: `{{ range .Alerts -}}{{ .Annotations.summary }}{{ if .Annotations.description }}: {{ .Annotations.description }}{{ end }}
{{ end }}`,
}

func (c *WhatsAppReceiverConfig) UnmarshalYAML(unmarshal func(any) error) error {
	*c = DefaultWhatsAppReceiverConfig
	type plain WhatsAppReceiverConfig
	if err := unmarshal((*plain)(c)); err != nil {
		return err
	}

	if c.Provider == "" {
		c.Provider = WhatsAppProviderMeta
	}
	if c.MessageType == "" {
		c.MessageType = WhatsAppMessageTypeTemplate
	}

	if c.PhoneNumberID == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp phone_number_id is required")
	}
	if string(c.AccessToken) == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp access_token is required")
	}
	if len(c.Recipients) == 0 {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp recipients is required")
	}
	for _, r := range c.Recipients {
		if !e164Pattern.MatchString(strings.TrimSpace(r)) {
			return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp recipients entries must be E.164 (+<countrycode><number>)")
		}
	}
	if c.MessageType == WhatsAppMessageTypeTemplate && c.TemplateName == "" {
		return errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp template_name is required for template messages")
	}
	return nil
}
