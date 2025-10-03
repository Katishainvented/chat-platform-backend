package apiserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"messenger.com/auth/internal/app/config"
	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/s3"
	"messenger.com/auth/internal/app/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/gorilla/sessions"
	"github.com/sirupsen/logrus"
)

const SessionName = "iminside"

type ctxKey int8

const (
	CtxKeyUser ctxKey = iota
)

var (
	ErrIncorrectEmailOrPassword = errors.New("incorrect email or password")
	ErrNotAuthenticated         = errors.New("not authenticated")
	ErrUserNotExists            = errors.New("user not exists")
)

type Server struct {
	Logger       *logrus.Logger
	Router       chi.Router
	SessionStore *sessions.CookieStore
	Store        store.Store
	S3Service    s3.Service
	Config       *config.Config
}

type PresignResponse struct {
	URL       string `json:"url"`
	PublicURL string `json:"public_url"`
	Key       string `json:"key"`
}

func NewServer(store store.Store, sessionStore *sessions.CookieStore, s3Service s3.Service, cfg *config.Config) *Server {
	s := &Server{
		Logger:       logrus.New(),
		Store:        store,
		SessionStore: sessionStore,
		Router:       chi.NewRouter(),
		S3Service:    s3Service,
		Config:       cfg,
	}
	s.configureRouter()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Router.ServeHTTP(w, r)
}

func (s *Server) configureRouter() {
	s.Router.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	s.Router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	s.Router.Post("/signup", s.HandleNewUser)
	s.Router.Post("/login", s.HandleLogin)
	s.Router.Get("/users/{login}", s.HandleGetUserByLogin)

	s.Router.Route("/private", func(r chi.Router) {
		r.Use(s.AuthenticateUser)
		r.Get("/whoami", s.HandleWhoami())
		r.Patch("/me/photo", s.HandleAddPhoto)
		r.Post("/me/photo/presign", s.HandleGetPhotoUploadURL)
	})
}

func (s *Server) AuthenticateUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := s.SessionStore.Get(r, SessionName)
		if err != nil {
			s.Error(w, r, http.StatusInternalServerError, err)
			return
		}
		id, ok := session.Values["user_id"]
		if !ok {
			s.Error(w, r, http.StatusUnauthorized, ErrNotAuthenticated)
			return
		}
		u, err := s.Store.User().Find(id.(int64))
		if err != nil {
			s.Error(w, r, http.StatusUnauthorized, ErrNotAuthenticated)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), CtxKeyUser, u)))
	})
}

func (s *Server) HandleNewUser(w http.ResponseWriter, r *http.Request) {
	type request struct {
		NumberPhone string `json:"number_phone"`
		Login       string `json:"login"`
		Password    string `json:"password"`
		Description string `json:"description,omitempty"`
	}

	req := &request{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		s.Error(w, r, http.StatusBadRequest, err)
		return
	}

	u := &model.User{
		NumberPhone: req.NumberPhone,
		Login:       req.Login,
		Password:    req.Password,
		Description: req.Description,
	}

	if err := s.Store.User().Create(u); err != nil {
		s.Error(w, r, http.StatusUnprocessableEntity, err)
		return
	}

	u.Sanitize()
	s.Respond(w, r, http.StatusCreated, u)
}

func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	type request struct {
		NumberPhone string `json:"number_phone"`
		Password    string `json:"password"`
	}

	req := &request{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		s.Error(w, r, http.StatusBadRequest, err)
		return
	}

	normalizedPhone := model.NormalizePhone(req.NumberPhone)
	u, err := s.Store.User().FindByPhone(normalizedPhone)

	if err != nil || u == nil || !u.ComparePassword(req.Password) {
		s.Error(w, r, http.StatusUnauthorized, ErrIncorrectEmailOrPassword)
		return
	}

	session, err := s.SessionStore.Get(r, SessionName)
	if err != nil {
		s.Error(w, r, http.StatusInternalServerError, err)
		return
	}

	session.Values["user_id"] = u.ID
	if err := s.SessionStore.Save(r, w, session); err != nil {
		s.Error(w, r, http.StatusInternalServerError, err)
		return
	}

	u.Sanitize()
	s.Respond(w, r, http.StatusOK, u)
}

func (s *Server) HandleGetUserByLogin(w http.ResponseWriter, r *http.Request) {
	login := chi.URLParam(r, "login")
	if login == "" {
		s.Error(w, r, http.StatusBadRequest, errors.New("login is required"))
		return
	}

	u, err := s.Store.User().FindByLogin(login)
	if err != nil {
		if errors.Is(err, store.ErrRecordNotFound) {
			s.Error(w, r, http.StatusNotFound, ErrUserNotExists)
			return
		}
		s.Error(w, r, http.StatusInternalServerError, err)
		return
	}
	if u == nil {
		s.Error(w, r, http.StatusNotFound, ErrUserNotExists)
		return
	}

	u.Sanitize()
	s.Respond(w, r, http.StatusOK, u)
}

func (s *Server) HandleGetPhotoUploadURL(w http.ResponseWriter, r *http.Request) {
	u := r.Context().Value(CtxKeyUser).(*model.User)
	key := fmt.Sprintf("photos/%s/%d.jpg", u.Login, time.Now().Unix())

	url, err := s.S3Service.GeneratePresignedUploadURL(key, int64((15 * time.Minute).Seconds()))
	if err != nil {
		s.Error(w, r, http.StatusInternalServerError, err)
		return
	}

	publicURL := s.S3Service.PublicURL(key)

	resp := PresignResponse{
		URL:       url,
		PublicURL: publicURL,
		Key:       key,
	}

	s.Respond(w, r, http.StatusOK, resp)
}

func (s *Server) HandleAddPhoto(w http.ResponseWriter, r *http.Request) {
	u := r.Context().Value(CtxKeyUser).(*model.User)

	type request struct {
		Photo string `json:"photo"`
	}
	req := &request{}
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		s.Error(w, r, http.StatusBadRequest, err)
		return
	}

	updatedUser, err := s.Store.User().UpdatePhoto(u.ID, req.Photo)
	if err != nil {
		s.Error(w, r, http.StatusInternalServerError, err)
		return
	}

	updatedUser.Sanitize()
	s.Respond(w, r, http.StatusOK, updatedUser)
}

func (s *Server) HandleWhoami() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := r.Context().Value(CtxKeyUser).(*model.User)
		u.Sanitize()
		s.Respond(w, r, http.StatusOK, u)
	}
}

func (s *Server) Error(w http.ResponseWriter, r *http.Request, code int, err error) {
	s.Respond(w, r, code, map[string]string{"error": err.Error()})
}

func (s *Server) Respond(w http.ResponseWriter, _ *http.Request, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}
