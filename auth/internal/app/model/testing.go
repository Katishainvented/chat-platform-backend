package model

import (
	"fmt"
	"testing"
)

var counter = 0

func TestUser(t *testing.T) *User {
	counter++
	return &User{
		NumberPhone: fmt.Sprintf("+7911000000%d", counter),
		Login:       fmt.Sprintf("loginexample%d", counter),
		Password:    "passwordexample",
		Photo:       "http://example.com/photo.png",
		Description: "description example",
	}
}
