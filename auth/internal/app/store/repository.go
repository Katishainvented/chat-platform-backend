package store

import "messenger.com/auth/internal/app/model"

type UserRepository interface {
	Create(*model.User) error
	Find(id int64) (*model.User, error)
	FindByLogin(string) (*model.User, error)
	FindByPhone(string) (*model.User, error)
	UpdatePhoto(id int64, photo string) (*model.User, error)
}
