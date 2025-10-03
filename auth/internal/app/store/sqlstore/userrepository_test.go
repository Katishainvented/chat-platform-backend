package sqlstore_test

import (
	"testing"

	"messenger.com/auth/internal/app/config"
	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/store/sqlstore"

	"github.com/stretchr/testify/assert"
)

func TestUserRepository_Create_UniqueConstraints(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("users")
	cfg := config.NewConfig()
	s := sqlstore.New(db, cfg)

	u1 := &model.User{
		Login:       "user1",
		NumberPhone: "123456789",
		Password:    "password123",
	}
	err := s.User().Create(u1)
	assert.NoError(t, err)
	assert.NotZero(t, u1.ID)

	u2 := &model.User{
		Login:       "user1",
		NumberPhone: "987654321",
		Password:    "password123",
	}
	err = s.User().Create(u2)
	assert.Error(t, err)

	u3 := &model.User{
		Login:       "user3",
		NumberPhone: "123456789",
		Password:    "password123",
	}
	err = s.User().Create(u3)
	assert.Error(t, err)
}

func TestUserRepository_Find(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("users")

	cfg := config.NewConfig()
	s := sqlstore.New(db, cfg)
	u1 := model.TestUser(t)
	s.User().Create(u1)
	u2, err := s.User().Find(u1.ID)
	assert.NoError(t, err)
	assert.NotNil(t, u2)
}

func TestUserRepository_FindByLogin(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("users")
	cfg := config.NewConfig()
	s := sqlstore.New(db, cfg)

	u := &model.User{
		Login:       "trylogin1",
		NumberPhone: "79161234567",
		Password:    "password123",
	}
	err := s.User().Create(u)
	assert.NoError(t, err)
	assert.NotZero(t, u.ID)

	foundUser, err := s.User().FindByLogin(u.Login)
	assert.NoError(t, err)
	assert.NotNil(t, foundUser)
	assert.Equal(t, u.ID, foundUser.ID)
	assert.Equal(t, u.Login, foundUser.Login)
}

func TestUserRepository_FindByPhone(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("users")
	cfg := config.NewConfig()
	s := sqlstore.New(db, cfg)

	u := &model.User{
		Login:       "trylogin2",
		NumberPhone: "79161234577",
		Password:    "password123",
	}
	err := s.User().Create(u)
	assert.NoError(t, err)
	assert.NotZero(t, u.ID)

	normalized := model.NormalizePhone(u.NumberPhone)

	foundUser, err := s.User().FindByPhone(normalized)
	assert.NoError(t, err)
	assert.NotNil(t, foundUser)
	assert.Equal(t, u.ID, foundUser.ID)
	assert.Equal(t, normalized, foundUser.NumberPhone)
}
