package sqlstore

import (
	"messenger.com/notif/internal/app/apiserver/config"

	"github.com/jmoiron/sqlx"
)

type Store struct {
	db                     *sqlx.DB
	config                 *config.Config
	notificationRepository *NotificationRepository
}

func New(db *sqlx.DB, cfg *config.Config) *Store {
	return &Store{
		db:     db,
		config: cfg,
	}
}

func (s *Store) Notification() *NotificationRepository {
	if s.notificationRepository == nil {
		s.notificationRepository = &NotificationRepository{
			store: s,
		}
	}
	return s.notificationRepository
}
