package sqlstore

import (
	"database/sql"
	"fmt"

	"messenger.com/auth/internal/app/model"
)

type UserRepository struct {
	store *Store
}

func (r *UserRepository) Create(u *model.User) error {
	u.NumberPhone = model.NormalizePhone(u.NumberPhone)
	if err := u.Validate(); err != nil {
		return err
	}
	if err := u.BeforeCreate(); err != nil {
		return err
	}
	existingUser, err := r.FindByLogin(u.Login)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return fmt.Errorf("login %s is already taken", u.Login)
	}

	existingUser, err = r.FindByPhone(u.NumberPhone)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return fmt.Errorf("phone number %s is already taken", u.NumberPhone)
	}

	query := `
        INSERT INTO users (number_phone, login, encrypted_password, photo, description, is_admin)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `
	return r.store.db.QueryRow(
		query,
		u.NumberPhone,
		u.Login,
		u.EncryptedPassword,
		u.Photo,
		u.Description,
		u.IsAdmin,
	).Scan(&u.ID)
}

func (r *UserRepository) Find(id int64) (*model.User, error) {
	u := &model.User{}
	err := r.store.db.Get(
		u,
		`SELECT id, number_phone, login, encrypted_password, photo, description, is_admin
		 FROM users WHERE id = $1`,
		id,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) FindByLogin(login string) (*model.User, error) {
	var user model.User
	err := r.store.db.Get(&user, "SELECT * FROM users WHERE login=$1", login)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByPhone(phone string) (*model.User, error) {
	var user model.User
	err := r.store.db.Get(&user, "SELECT * FROM users WHERE number_phone=$1", phone)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdatePhoto(id int64, photo string) (*model.User, error) {
	query := `UPDATE users SET photo = $1 WHERE id = $2 RETURNING id, number_phone, login, encrypted_password, photo, description, is_admin`
	u := &model.User{}
	if err := r.store.db.Get(u, query, photo, id); err != nil {
		return nil, err
	}
	return u, nil
}
