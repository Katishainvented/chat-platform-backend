package apiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"messenger.com/chat/internal/app/authclient"
	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/store/sqlstore"

	pb "messenger.com/messproto/protos/auth"

	"github.com/stretchr/testify/assert"
)

var _ authclient.Client = (*mockAuthClient)(nil)

type mockAuthClient struct {
	usersBySession map[string]*pb.User
	usersByLogin   map[string]*pb.User
	usersByID      map[int64]*pb.User
}

func (m *mockAuthClient) WhoAmI(sessionID string) (*pb.User, error) {
	user, ok := m.usersBySession[sessionID]
	if !ok {
		return nil, errors.New("пользователь не найден по сессии")
	}
	return user, nil
}
func (m *mockAuthClient) FindUserByLogin(ctx context.Context, login string) (*pb.User, error) {
	user, ok := m.usersByLogin[login]
	if !ok {
		return nil, errors.New("пользователь не найден по логину")
	}
	return user, nil
}
func (m *mockAuthClient) FindUserByID(ctx context.Context, id int64) (*pb.User, error) {
	user, ok := m.usersByID[id]
	if !ok {
		return nil, errors.New("пользователь не найден по ID")
	}
	return user, nil
}
func (m *mockAuthClient) Close() error { return nil }

var databaseURL string

func TestMain(m *testing.M) {
	databaseURL = os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:randomTry6@localhost:5432/messenger_chat_test?sslmode=disable"
	}
	os.Exit(m.Run())
}

func TestServer_HandleNewMessage(t *testing.T) {
	db, teardown := sqlstore.TestDB(t, databaseURL)
	defer teardown("dialogues", "messages")

	cfg, err := config.NewConfig("../../../configs/apiserver.toml")
	if err != nil {
		t.Fatalf("не удалось прочитать тестовый конфиг: %v", err)
	}

	mockClient := &mockAuthClient{
		usersBySession: make(map[string]*pb.User),
		usersByLogin:   make(map[string]*pb.User),
		usersByID:      make(map[int64]*pb.User),
	}
	user1 := &pb.User{Id: 1, Login: "user1"}
	user2 := &pb.User{Id: 2, Login: "user2"}
	mockClient.usersBySession["session_for_user1"] = user1
	mockClient.usersByLogin[user2.Login] = user2
	mockClient.usersByID[user1.Id] = user1
	mockClient.usersByID[user2.Id] = user2

	store := sqlstore.New(db, nil, cfg, nil, mockClient)
	srv := NewServer(store, mockClient, cfg)

	t.Run("successful message", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := map[string]string{"to_login": "user2", "text": "Hello user2!"}
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, "/messages", bytes.NewReader(b))
		req.AddCookie(&http.Cookie{Name: "iminside", Value: "session_for_user1"})

		srv.Router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		dialog, _ := store.Dialogue().FindByUsers(1, 2)
		assert.NotNil(t, dialog)
	})
}
