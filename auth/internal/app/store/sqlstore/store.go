package sqlstore

import (
	"messenger.com/auth/internal/app/config"
	"messenger.com/auth/internal/app/store"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Store struct {
	db             *sqlx.DB
	userRepository *UserRepository
	Config         *config.Config
}

func New(db *sqlx.DB, cfg *config.Config) *Store {
	return &Store{
		db:     db,
		Config: cfg,
	}
}

func (s *Store) User() store.UserRepository {
	if s.userRepository != nil {
		return s.userRepository
	}

	s.userRepository = &UserRepository{
		store: s,
	}
	return s.userRepository
}
