package kafka

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
)

const (
	NewMessagesTopic = "new_messages"
)

type Notification struct {
	MessageID     int64  `json:"message_id"`
	FromUserID    int64  `json:"from_user_id"`
	FromUserLogin string `json:"from_user_login"`
	ToUserID      int64  `json:"to_user_id"`
	Text          string `json:"text"`
}

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        NewMessagesTopic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
		Async:        true,
	}
	return &Producer{writer: writer}
}

func (p *Producer) SendNotification(ctx context.Context, notification *Notification) error {
	msgBytes, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Value: msgBytes,
	})
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
