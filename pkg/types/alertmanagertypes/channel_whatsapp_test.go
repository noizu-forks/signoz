package alertmanagertypes

import (
	"encoding/json"
	"testing"

	"github.com/SigNoz/signoz/pkg/valuer"

	"github.com/stretchr/testify/require"
)

func validWhatsApp() ChannelWhatsAppConfig {
	return ChannelWhatsAppConfig{
		Provider:           WhatsAppProviderMeta,
		PhoneNumberID:      "1234567890",
		AccessToken:        "eaag-token",
		Recipients:         []string{"+15551234567"},
		MessageType:        WhatsAppMessageTypeTemplate,
		TemplateName:       "alert_notification",
		TemplateLanguage:   "en_US",
		TemplateBodyParams: []string{`{{ .CommonLabels.alertname }}`},
	}
}

func TestChannelWhatsAppValidate(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*ChannelWhatsAppConfig)
		wantErr bool
	}{
		{"valid template", func(*ChannelWhatsAppConfig) {}, false},
		{"valid text", func(c *ChannelWhatsAppConfig) { c.MessageType = WhatsAppMessageTypeText; c.TemplateName = "" }, false},
		{"missing phone number id", func(c *ChannelWhatsAppConfig) { c.PhoneNumberID = "" }, true},
		{"missing token", func(c *ChannelWhatsAppConfig) { c.AccessToken = "" }, true},
		{"no recipients", func(c *ChannelWhatsAppConfig) { c.Recipients = nil }, true},
		{"bad e164", func(c *ChannelWhatsAppConfig) { c.Recipients = []string{"5551234567"} }, true},
		{"bad provider", func(c *ChannelWhatsAppConfig) { c.Provider = "twilio" }, true},
		{"bad message type", func(c *ChannelWhatsAppConfig) { c.MessageType = "audio" }, true},
		{"template without name", func(c *ChannelWhatsAppConfig) { c.TemplateName = "" }, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spec := validWhatsApp()
			c.mutate(&spec)
			err := spec.Validate()
			if c.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestChannelWhatsAppRoundTrip(t *testing.T) {
	sendResolved := false
	spec := &ChannelWhatsAppConfig{
		SendResolved:  &sendResolved,
		Provider:      WhatsAppProviderMeta,
		PhoneNumberID: "1234567890",
		AccessToken:   "eaag-token",
		Recipients:    []string{"+15551234567", "+447700900123"},
		MessageType:   WhatsAppMessageTypeText,
		TextTitle:     valuer.MustNewUnsetOrNonEmptyString(`alert: {{ .CommonLabels.alertname }}`),
		TextBody:      valuer.MustNewUnsetOrNonEmptyString(`{{ .Annotations.summary }}`),
		APIURL:        "http://localhost:8080",
	}

	receiver, err := spec.toUndefaultedReceiver("whatsapp-test")
	require.NoError(t, err)
	require.Len(t, receiver.WhatsAppConfigs, 1)
	require.Equal(t, "whatsapp-test", receiver.Receiver.Name)
	require.False(t, receiver.WhatsAppConfigs[0].VSendResolved)
	require.Equal(t, "http://localhost:8080", receiver.WhatsAppConfigs[0].APIURL)

	decoded, err := newChannelWhatsAppConfigFromReceiver("whatsapp-test", receiver)
	require.NoError(t, err)
	require.Equal(t, spec, decoded)
}

func TestChannelWhatsAppConfigUnmarshalDefaults(t *testing.T) {
	var cfg ChannelConfig
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"whatsapp","spec":{"phoneNumberId":"1","accessToken":"t","recipients":["+15551234567"],"templateName":"alert_notification"}}`), &cfg))

	spec, ok := cfg.Spec.(*ChannelWhatsAppConfig)
	require.True(t, ok)
	require.NotNil(t, spec.SendResolved)
	require.True(t, *spec.SendResolved)
	require.Equal(t, WhatsAppProviderMeta, spec.Provider)
	require.Equal(t, WhatsAppMessageTypeTemplate, spec.MessageType, "template is the default message type")
	require.NotEmpty(t, spec.TextTitle.StringValue())
	require.NotEmpty(t, spec.TextBody.StringValue())
	require.NoError(t, cfg.Validate())
}

func TestChannelWhatsAppConfigRejectsOtherKindSpec(t *testing.T) {
	var cfg ChannelConfig
	err := json.Unmarshal([]byte(`{"kind":"whatsapp","spec":{"unknownField":1}}`), &cfg)
	require.Error(t, err, "strict decode must reject unknown spec fields")
}

func TestNewReceiverWhatsApp(t *testing.T) {
	receiver, err := NewReceiver(`{"name":"whatsapp-receiver","whatsapp_configs":[{"phone_number_id":"1","access_token":"t","recipients":["+15551234567"],"template_name":"alert_notification","template_language":"en_US","api_url":"http://localhost:8080"}]}`)
	require.NoError(t, err)
	require.Len(t, receiver.WhatsAppConfigs, 1)

	spec, err := newChannelWhatsAppConfigFromReceiver("whatsapp-receiver", receiver)
	require.NoError(t, err)
	wa := spec.(*ChannelWhatsAppConfig)
	require.Equal(t, "1", wa.PhoneNumberID)
	require.Equal(t, "t", wa.AccessToken)
	require.Equal(t, WhatsAppMessageTypeTemplate, wa.MessageType)
	require.Equal(t, "http://localhost:8080", wa.APIURL)
}
