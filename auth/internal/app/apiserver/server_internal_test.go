package apiserver

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"messenger.com/auth/internal/app/config"
	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/s3"

	"messenger.com/auth/internal/app/store/teststore"

	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
	"github.com/stretchr/testify/assert"
)

type mockS3Service struct{}

func (m *mockS3Service) UploadFile(bucket, key string, file io.Reader) (string, error) {
	return "https://example.com/" + key, nil
}
func (m *mockS3Service) GeneratePresignedUploadURL(key string, ttlSec int64) (string, error) {
	return "http://presigned/" + key, nil
}
func (m *mockS3Service) GeneratePresignedDownloadURL(key string, ttlSec int64) (string, error) {
	return "http://download/" + key, nil
}
func (m *mockS3Service) PublicURL(key string) string { return "http://public/" + key }

func TestMockS3(t *testing.T) {
	var _ s3.Service = (*mockS3Service)(nil)
}

func TestServer_HandleAddPhoto(t *testing.T) {
	store := teststore.New()
	sessionStore := sessions.NewCookieStore([]byte("secret"))
	mockS3 := &mockS3Service{}

	srv := NewServer(store, sessionStore, mockS3, &config.Config{})

	u := &model.User{
		Login:             "testuser",
		NumberPhone:       "+70000000000",
		EncryptedPassword: "pass",
	}
	if err := store.User().Create(u); err != nil {
		t.Fatal(err)
	}

	body := map[string]string{"photo": "https://new.photo/url.jpg"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest("PATCH", "/private/me/photo", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	sc := securecookie.New([]byte("secret"), nil)
	cookieValue := map[interface{}]interface{}{"user_id": u.ID}
	cookieStr, _ := sc.Encode(SessionName, cookieValue)
	req.AddCookie(&http.Cookie{
		Name:  SessionName,
		Value: cookieStr,
		Path:  "/",
	})

	rr := httptest.NewRecorder()
	srv.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code, "ожидали 200 OK")

	var resp model.User
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal("не удалось распарсить ответ:", err)
	}

	assert.Equal(t, "https://new.photo/url.jpg", resp.Photo, "photo не совпадает")
}

func TestServer_AuthenticateUser(t *testing.T) {
	store := teststore.New()
	u := model.TestUser(t)
	store.User().Create(u)

	testCases := []struct {
		name         string
		cookieValue  map[interface{}]interface{}
		expectedCode int
	}{
		{"authenticated", map[interface{}]interface{}{"user_id": u.ID}, http.StatusOK},
		{"not authenticated", nil, http.StatusUnauthorized},
	}

	secretKey := []byte("secret")
	s := NewServer(store, sessions.NewCookieStore(secretKey), nil, nil)
	sc := securecookie.New(secretKey, nil)
	mw := s.AuthenticateUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/", nil)
			if tc.cookieValue != nil {
				cookieStr, _ := sc.Encode(SessionName, tc.cookieValue)
				req.Header.Set("Cookie", SessionName+"="+cookieStr)
			}
			mw.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
		})
	}
}

func TestServer_HandleLogin(t *testing.T) {
	u := model.TestUser(t)
	store := teststore.New()
	store.User().Create(u)
	sessionStore := sessions.NewCookieStore([]byte("testkey"))

	s := NewServer(store, sessionStore, nil, nil)

	testCases := []struct {
		name         string
		payload      interface{}
		expectedCode int
	}{
		{"valid", map[string]string{"number_phone": u.NumberPhone, "password": u.Password}, http.StatusOK},
		{"invalid payload", "invalid", http.StatusBadRequest},
		{"invalid phone number", map[string]string{"number_phone": "2586", "password": u.Password}, http.StatusUnauthorized},
		{"invalid password", map[string]string{"number_phone": u.NumberPhone, "password": "wrong"}, http.StatusUnauthorized},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			b := &bytes.Buffer{}
			json.NewEncoder(b).Encode(tc.payload)
			req, _ := http.NewRequest(http.MethodPost, "/login", b)
			s.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
		})
	}
}

func TestServer_HandleGetUserByLogin(t *testing.T) {
	u := model.TestUser(t)
	store := teststore.New()
	store.User().Create(u)
	sessionStore := sessions.NewCookieStore([]byte("testkey"))

	s := NewServer(store, sessionStore, nil, nil)

	testCases := []struct {
		name         string
		url          string
		expectedCode int
	}{
		{"valid", "/users/" + u.Login, http.StatusOK},
		{"user not found", "/users/unknown", http.StatusNotFound},
		{"empty login", "/users/", http.StatusNotFound},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, tc.url, nil)
			s.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
		})
	}
}
