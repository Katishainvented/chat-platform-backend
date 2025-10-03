package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"messenger.com/notif/internal/app/apiserver/store/sqlstore"

	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
)

type Notifier interface {
	SendToUser(userID int64, message []byte) bool
}

type Notification struct {
	MessageID     int64  `json:"message_id"`
	FromUserID    int64  `json:"from_user_id"`
	FromUserLogin string `json:"from_user_login"`
	ToUserID      int64  `json:"to_user_id"`
	Text          string `json:"text"`
}

type Consumer struct {
	reader   *kafka.Reader
	redis    *redis.Client
	notifier Notifier
	store    *sqlstore.Store
}

func NewConsumer(kafkaBrokers []string, redisClient *redis.Client, notifier Notifier, store *sqlstore.Store) (*Consumer, error) {
	if _, err := redisClient.Ping(context.Background()).Result(); err != nil {
		return nil, fmt.Errorf("не удалось подключиться к redis: %w", err)
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        kafkaBrokers,
		Topic:          "new_messages",
		GroupID:        "notification-group-1",
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})

	return &Consumer{
		reader:   reader,
		redis:    redisClient,
		notifier: notifier,
		store:    store,
	}, nil
}

func (c *Consumer) Run() {
	log.Println("Starting Kafka consumer...")
	ctx := context.Background()
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("could not read message: %v", err)
			continue
		}

		var notification Notification
		if err := json.Unmarshal(msg.Value, &notification); err != nil {
			log.Printf("could not unmarshal message: %v", err)
			continue
		}

		redisKey := "notification_sent:" + strconv.FormatInt(notification.MessageID, 10)
		isMember, err := c.redis.SetNX(ctx, redisKey, 1, 24*time.Hour).Result()
		if err != nil {
			log.Printf("redis error on SetNX: %v", err)
			continue
		}
		if !isMember {
			log.Printf("Notification for message %d already sent, skipping.", notification.MessageID)
			continue
		}

		log.Printf("Received notification for user %d from %s", notification.ToUserID, notification.FromUserLogin)
		sent := c.notifier.SendToUser(notification.ToUserID, msg.Value)
		if !sent {
			log.Printf("User %d not connected, saving notification to DB", notification.ToUserID)
			if err := c.store.Notification().Create(notification.ToUserID, msg.Value); err != nil {
				log.Printf("ERROR: failed to save missed notification: %v", err)
			}
		}
	}
}
