package pubsubinfra

import (
	"context"
	"encoding/json"
	"log/slog"

	"cloud.google.com/go/pubsub"

	"github.com/framest/go-gcp-cloudnative-api/backend/internal/usecase"
)

type Publisher struct {
	client    *pubsub.Client
	topicID   string
	disabled  bool
	logger    *slog.Logger
	projectID string
}

func NewPublisher(ctx context.Context, projectID, topicID string, disabled bool, logger *slog.Logger) (*Publisher, error) {
	if logger == nil {
		logger = slog.Default()
	}
	p := &Publisher{topicID: topicID, disabled: disabled, logger: logger, projectID: projectID}
	if disabled || projectID == "" {
		p.disabled = true
		return p, nil
	}
	c, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}
	p.client = c
	return p, nil
}

func (p *Publisher) Close() error {
	if p.client == nil {
		return nil
	}
	return p.client.Close()
}

var _ usecase.EventPublisher = (*Publisher)(nil)

func (p *Publisher) TopicID() string {
	return p.topicID
}

func (p *Publisher) Publish(ctx context.Context, eventType string, payload any) (string, error) {
	body, err := jsonPayloadWithTopic(payload, p.topicID)
	if err != nil {
		return "", err
	}
	if p.disabled {
		p.logger.Info("pubsub disabled — would publish", "event", eventType, "bytes", len(body))
		return "local-noop", nil
	}
	t := p.client.Topic(p.topicID)
	res := t.Publish(ctx, &pubsub.Message{
		Data: body,
		Attributes: map[string]string{
			"event_type": eventType,
		},
	})
	id, err := res.Get(ctx)
	if err != nil {
		return "", err
	}
	return id, nil
}

func jsonPayloadWithTopic(payload any, topic string) ([]byte, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	m["topic"] = topic
	return json.Marshal(m)
}
