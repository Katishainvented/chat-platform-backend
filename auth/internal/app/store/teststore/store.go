package teststore

import (
	"messenger.com/auth/internal/app/store"

	"messenger.com/auth/internal/app/model"
)

type Store struct {
	userRepository *UserRepository
}

func New() *Store {
	return &Store{}
}

func (s *Store) User() store.UserRepository {
	if s.userRepository != nil {
		return s.userRepository
	}

	s.userRepository = &UserRepository{
		store: s,
		users: make(map[int64]*model.User),
	}
	return s.userRepository
}
