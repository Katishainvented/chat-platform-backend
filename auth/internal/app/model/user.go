package model

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/go-ozzo/ozzo-validation/is"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID                int64  `json:"id" db:"id"`
	NumberPhone       string `json:"number_phone" db:"number_phone"`
	Login             string `json:"login" db:"login"`
	Password          string `json:"password,omitempty" db:"-"`
	EncryptedPassword string `json:"-" db:"encrypted_password"`
	Photo             string `json:"photo,omitempty" db:"photo"`
	Description       string `json:"description,omitempty" db:"description"`
	IsAdmin           bool   `json:"is_admin,omitempty" db:"is_admin"`
}

func (u *User) Validate() error {
	return validation.ValidateStruct(
		u,
		validation.Field(&u.Login, validation.Required, validation.Length(1, 30), validation.Match(regexp.MustCompile(`^[a-zA-Z0-9_]+$`)).Error("логин может содержать только буквы, цифры и _")),
		validation.Field(&u.Password, validation.By(requiredIf(u.EncryptedPassword == "")), validation.RuneLength(6, 100).Error("пароль должен содержать минимум 6 символов")),
		validation.Field(&u.NumberPhone, validation.Required, validation.Match(regexp.MustCompile(`^\+?[0-9]+$`)).Error("телефон может содержать только цифры")),
		validation.Field(&u.Photo, validation.When(u.Photo != "", is.URL)),
		validation.Field(&u.Description, validation.When(u.Description != "", validation.RuneLength(1, 140))),
	)
}

func NormalizePhone(phone string) string {
	var digits []rune
	for _, r := range phone {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		}
	}

	if len(digits) == 11 && digits[0] == '8' {
		digits[0] = '7'
	} else if len(digits) == 12 && digits[0] == '7' && digits[1] == '9' && strings.HasPrefix(phone, "+") {
		digits = digits[0:]
	}

	return string(digits)
}

func (u *User) BeforeCreate() error {
	if len(u.Password) > 0 {
		enc, err := encryptString(u.Password)
		if err != nil {
			return err
		}
		u.EncryptedPassword = enc
	}
	return nil
}

func (u *User) Sanitize() {
	u.Password = ""
}

func (u *User) ComparePassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.EncryptedPassword), []byte(password)) == nil
}

func encryptString(s string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.MinCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
