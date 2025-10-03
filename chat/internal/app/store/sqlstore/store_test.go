package sqlstore_test

import (
	"os"
	"testing"
)

var databaseURL string

func TestMain(m *testing.M) {
	databaseURL = os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:randomTry6@localhost:5432/messenger_chat_test?sslmode=disable"
	}
	os.Exit(m.Run())
}
