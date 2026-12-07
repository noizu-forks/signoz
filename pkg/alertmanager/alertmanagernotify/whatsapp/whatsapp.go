package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/SigNoz/signoz/pkg/alertmanager/alertmanagertemplate"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/alertmanagertypes"
	"github.com/prometheus/alertmanager/notify"
	"github.com/prometheus/alertmanager/template"
	"github.com/prometheus/alertmanager/types"
)

const Integration = "whatsapp"

type Notifier struct {
	conf      *alertmanagertypes.WhatsAppReceiverConfig
	tmpl      *template.Template
	logger    *slog.Logger
	client    *http.Client
	retrier   *notify.Retrier
	templater alertmanagertypes.Templater
}

func New(conf *alertmanagertypes.WhatsAppReceiverConfig, t *template.Template, l *slog.Logger, templater alertmanagertypes.Templater) (*Notifier, error) {
	if conf.HTTPConfig == nil {
		return nil, errors.New(errors.TypeInvalidInput, errors.CodeInvalidInput, "whatsapp http_config is nil")
	}
	client, err := notify.NewClientWithTracing(*conf.HTTPConfig, Integration)
	if err != nil {
		return nil, err
	}
	return &Notifier{
		conf:      conf,
		tmpl:      t,
		logger:    l,
		client:    client,
		retrier:   &notify.Retrier{RetryCodes: []int{http.StatusTooManyRequests}},
		templater: templater,
	}, nil
}

// message is the Meta WhatsApp Business Cloud API message payload
// (POST {api_url}/{phone_number_id}/messages).
type message struct {
	MessagingProduct string `json:"messaging_product"`
	RecipientType    string `json:"recipient_type"`
	To               string `json:"to"`
	Type             string `json:"type"`
	// Template is set when Type is "template".
	Template *templateMessage `json:"template,omitempty"`
	// Text is set when Type is "text".
	Text *textMessage `json:"text,omitempty"`
}

type templateMessage struct {
	Name     string           `json:"name"`
	Language language        `json:"language"`
	Components []component    `json:"components,omitempty"`
}

type language struct {
	Code string `json:"code"`
}

type component struct {
	Type       string       `json:"type"`
	Parameters []parameter  `json:"parameters"`
}

type parameter struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type textMessage struct {
	PreviewURL bool   `json:"preview_url,omitempty"`
	Body       string `json:"body"`
}

func (n *Notifier) Notify(ctx context.Context, as ...*types.Alert) (bool, error) {
	firing := types.Alerts(as...).HasFiring()
	n.logger.DebugContext(ctx, "sending whatsapp notification", slog.Bool("firing", firing))

	body, templateParams, err := n.renderText(ctx, as)
	if err != nil {
		return false, err
	}

	var lastErr error
	for _, to := range n.conf.Recipients {
		payload := n.buildMessage(to, firing, body, templateParams)
		retry, err := n.send(ctx, payload)
		if err != nil {
			n.logger.ErrorContext(ctx, "failed to send whatsapp message", slog.String("recipient", to), slog.String("error", err.Error()))
			lastErr = err
		}
		if retry && err != nil {
			return true, err
		}
	}
	return false, lastErr
}

func (n *Notifier) buildMessage(to string, firing bool, body string, templateParams []string) message {
	if n.conf.MessageType == alertmanagertypes.WhatsAppMessageTypeText {
		if !firing {
			body = "RESOLVED: " + body
		}
		return message{
			MessagingProduct: "whatsapp",
			RecipientType:    "individual",
			To:               to,
			Type:             "text",
			Text:             &textMessage{Body: body},
		}
	}

	params := make([]parameter, 0, len(templateParams))
	for _, p := range templateParams {
		params = append(params, parameter{Type: "text", Text: p})
	}
	tmpl := templateMessage{
		Name:     n.conf.TemplateName,
		Language: language{Code: n.conf.TemplateLanguage},
	}
	if len(params) > 0 {
		tmpl.Components = []component{{Type: "body", Parameters: params}}
	}
	return message{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "template",
		Template:         &tmpl,
	}
}

// renderText expands the text body (for text messages) and the positional
// template body params (for template messages) from the alert data.
func (n *Notifier) renderText(ctx context.Context, as []*types.Alert) (string, []string, error) {
	customTitle, customBody := alertmanagertemplate.ExtractTemplatesFromAnnotations(as)
	result, err := n.templater.Expand(ctx, alertmanagertypes.ExpandRequest{
		TitleTemplate:        customTitle,
		BodyTemplate:         customBody,
		DefaultTitleTemplate: n.conf.Title,
		DefaultBodyTemplate:  n.conf.Description,
	}, as)
	if err != nil {
		return "", nil, err
	}

	var parts []string
	if strings.TrimSpace(result.Title) != "" {
		parts = append(parts, result.Title)
	}
	parts = append(parts, result.Body...)

	return strings.Join(parts, "\n"), n.expandParams(ctx, as), nil
}

// expandParams renders each positional template body param from the alert
// data; a param that fails to expand is sent raw so delivery never breaks on it.
func (n *Notifier) expandParams(ctx context.Context, as []*types.Alert) []string {
	if len(n.conf.TemplateBodyParams) == 0 {
		return nil
	}
	data := notify.GetTemplateData(ctx, n.tmpl, as, n.logger)
	params := make([]string, 0, len(n.conf.TemplateBodyParams))
	for i, p := range n.conf.TemplateBodyParams {
		expanded, err := n.tmpl.ExecuteTextString(p, data)
		if err != nil {
			n.logger.WarnContext(ctx, "failed to expand whatsapp template body param, sending it raw", slog.Int("param_index", i))
			expanded = p
		}
		params = append(params, expanded)
	}
	return params
}

func (n *Notifier) send(ctx context.Context, payload message) (bool, error) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		return false, err
	}

	url := fmt.Sprintf("%s/%s/messages", strings.TrimRight(n.conf.APIURL, "/"), n.conf.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &buf)
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+string(n.conf.AccessToken))

	resp, err := n.client.Do(req) //nolint:bodyclose // notify.Drain closes the body
	if err != nil {
		return true, notify.RedactURL(err)
	}
	defer notify.Drain(resp)

	shouldRetry, err := n.retrier.Check(resp.StatusCode, resp.Body)
	if err != nil {
		return shouldRetry, notify.NewErrorWithReason(notify.GetFailureReasonFromStatusCode(resp.StatusCode), err)
	}
	return shouldRetry, nil
}
