package model_test

import (
	"testing"

	"messenger.com/auth/internal/app/model"

	"github.com/stretchr/testify/assert"
)

func TestUser_Validate(t *testing.T) {
	testCases := []struct {
		name    string
		u       func() *model.User
		isValid bool
	}{
		{
			name: "valid",
			u: func() *model.User {
				return model.TestUser(t)
			},
			isValid: true,
		},
		{
			name: "with encrypt password",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Password = ""
				u.EncryptedPassword = "encryptedpassword"
				return u
			},
			isValid: true,
		},
		{
			name: "empty login",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Login = ""
				return u
			},
			isValid: false,
		},
		{
			name: "invalid login",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Login = "тестирую логин"
				return u
			},
			isValid: false,
		},
		{
			name: "empty password",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Password = ""
				return u
			},
			isValid: false,
		},
		{
			name: "short password",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Password = "тест"
				return u
			},
			isValid: false,
		},
		{
			name: "empty phone number",
			u: func() *model.User {
				u := model.TestUser(t)
				u.NumberPhone = ""
				return u
			},
			isValid: false,
		},
		{
			name: "invalid phone number",
			u: func() *model.User {
				u := model.TestUser(t)
				u.NumberPhone = "тестирую номер телефона"
				return u
			},
			isValid: false,
		},
		{
			name: "valid phone number (start +7)",
			u: func() *model.User {
				u := model.TestUser(t)
				u.NumberPhone = "+71111111111"
				return u
			},
			isValid: true,
		},
		{
			name: "valid phone number (start 8)",
			u: func() *model.User {
				u := model.TestUser(t)
				u.NumberPhone = "81111111111"
				return u
			},
			isValid: true,
		},
		{
			name: "invalid photo URL",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Photo = "not-a-url"
				return u
			},
			isValid: false,
		},
		{
			name: "empty photo (optional)",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Photo = ""
				return u
			},
			isValid: true,
		},
		{
			name: "valid description",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Description = "Просто короткое описание"
				return u
			},
			isValid: true,
		},
		{
			name: "too long description",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Description = string(make([]rune, 200))
				return u
			},
			isValid: false,
		},
		{
			name: "empty description (optional)",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Description = ""
				return u
			},
			isValid: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.isValid {
				assert.NoError(t, tc.u().Validate())
			} else {
				assert.Error(t, tc.u().Validate())
			}
		})
	}
}

func TestUser_BeforeCreate(t *testing.T) {
	u := model.TestUser(t)
	assert.NoError(t, u.BeforeCreate())
	assert.NotEmpty(t, u.EncryptedPassword)
}
