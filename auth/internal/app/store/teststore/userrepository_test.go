package teststore_test

import (
	"testing"

	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/store"
	"messenger.com/auth/internal/app/store/teststore"

	"github.com/stretchr/testify/assert"
)

func TestUserRepository_Create(t *testing.T) {
	s := teststore.New()
	u := model.TestUser(t)
	assert.NoError(t, s.User().Create(u))
	assert.NotNil(t, u.ID)
}

func TestUserRepository_Find(t *testing.T) {
	s := teststore.New()
	u1 := model.TestUser(t)
	s.User().Create(u1)
	u2, err := s.User().Find(u1.ID)
	assert.NoError(t, err)
	assert.NotNil(t, u2)
}

func TestUserRepository_FindByLogin(t *testing.T) {
	s := teststore.New()
	u1 := model.TestUser(t)

	_, err := s.User().FindByLogin(u1.Login)
	assert.EqualError(t, err, store.ErrRecordNotFound.Error())

	assert.NoError(t, s.User().Create(u1))

	u2, err := s.User().FindByLogin(u1.Login)
	assert.NoError(t, err)
	if assert.NotNil(t, u2) {
		assert.Equal(t, u1.ID, u2.ID)
		assert.Equal(t, u1.Login, u2.Login)
	}
}

func TestUserRepository_FindByPhone(t *testing.T) {
	s := teststore.New()
	u1 := model.TestUser(t)
	normalized := model.NormalizePhone(u1.NumberPhone)

	_, err := s.User().FindByPhone(normalized)
	assert.EqualError(t, err, store.ErrRecordNotFound.Error())

	assert.NoError(t, s.User().Create(u1))

	u2, err := s.User().FindByPhone(normalized)
	assert.NoError(t, err)
	if assert.NotNil(t, u2) {
		assert.Equal(t, u1.ID, u2.ID)
		assert.Equal(t, normalized, u2.NumberPhone)
	}
}
