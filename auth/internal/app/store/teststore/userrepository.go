package teststore

import (
	"fmt"

	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/store"
)

type UserRepository struct {
	store *Store
	users map[int64]*model.User
}

func (r *UserRepository) Create(u *model.User) error {
	if err := u.Validate(); err != nil {
		return err
	}

	if err := u.BeforeCreate(); err != nil {
		return err
	}
	u.NumberPhone = model.NormalizePhone(u.NumberPhone)

	u.ID = int64(len(r.users) + 1)
	r.users[u.ID] = u

	return nil
}

func (r *UserRepository) Find(id int64) (*model.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, store.ErrRecordNotFound
	}

	return u, nil
}

func (r *UserRepository) FindByLogin(login string) (*model.User, error) {
	for _, u := range r.users {
		if u.Login == login {
			return u, nil
		}
	}
	return nil, store.ErrRecordNotFound
}

func (r *UserRepository) FindByPhone(numberPhone string) (*model.User, error) {
	for _, u := range r.users {
		if u.NumberPhone == numberPhone {
			return u, nil
		}
	}
	return nil, store.ErrRecordNotFound
}

func (r *UserRepository) UpdatePhoto(id int64, photo string) (*model.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	u.Photo = photo
	return u, nil
}
