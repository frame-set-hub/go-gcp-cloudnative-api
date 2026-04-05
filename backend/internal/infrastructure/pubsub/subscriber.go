package pubsubinfra

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"cloud.google.com/go/pubsub"
)

type Subscriber struct {
	client         *pubsub.Client
	subscriptionID string
	logger         *slog.Logger
	projectID      string
	disabled       bool
}

func NewSubscriber(ctx context.Context, projectID, subscriptionID string, disabled bool, logger *slog.Logger) (*Subscriber, error) {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Subscriber{subscriptionID: subscriptionID, logger: logger, projectID: projectID, disabled: disabled || projectID == ""}
	if s.disabled {
		return s, nil
	}
	c, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, err
	}
	s.client = c
	return s, nil
}

func (s *Subscriber) Close() error {
	if s.client == nil {
		return nil
	}
	return s.client.Close()
}

func (s *Subscriber) Run(ctx context.Context, wg *sync.WaitGroup) {
	if s.disabled {
		s.logger.Info("pubsub subscriber disabled (no GCP project or DISABLE_PUBSUB)")
		return
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		sub := s.client.Subscription(s.subscriptionID)
		sub.ReceiveSettings.MaxOutstandingMessages = 8
		err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
			var raw map[string]any
			_ = json.Unmarshal(msg.Data, &raw)
			s.logger.Info("pubsub message received",
				"message_id", msg.ID,
				"attributes", msg.Attributes,
				"payload_keys", keysOf(raw),
			)
			msg.Ack()
		})
		if err != nil && ctx.Err() == nil {
			s.logger.Error("pubsub subscriber stopped", "err", err)
		}
	}()
}

func keysOf(m map[string]any) []string {
	if m == nil {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
