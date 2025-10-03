package sqlstore

import (
	"messenger.com/chat/internal/app/authclient"
	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/kafka"
	"messenger.com/chat/internal/app/store"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type Store struct {
	db                 *sqlx.DB
	redis              *redis.Client
	config             *config.Config
	kafkaProducer      *kafka.Producer
	authClient         authclient.Client
	dialogueRepository *DialogueRepository
	messageRepository  *MessageRepository
}

func New(db *sqlx.DB, redisClient *redis.Client, cfg *config.Config, producer *kafka.Producer, authc authclient.Client) *Store {
	return &Store{
		db:            db,
		redis:         redisClient,
		config:        cfg,
		kafkaProducer: producer,
		authClient:    authc,
	}
}

func (s *Store) Dialogue() store.DialogueRepository {
	if s.dialogueRepository == nil {
		s.dialogueRepository = &DialogueRepository{
			store: s,
		}
	}
	return s.dialogueRepository
}

func (s *Store) Message() store.MessageRepository {
	if s.messageRepository == nil {
		s.messageRepository = NewMessageRepository(s)
	}
	return s.messageRepository
}
