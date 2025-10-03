package apiserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"messenger.com/chat/internal/app/authclient"
	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/model"
	"messenger.com/chat/internal/app/store"

	pb "messenger.com/messproto/protos/auth"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/sirupsen/logrus"
)

type ctxKey int8

const CtxKeyUser ctxKey = 0

type InterlocutorInfo struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatar_url"`
}

type DialogHistoryResponse struct {
	Interlocutor *InterlocutorInfo `json:"interlocutor"`
	Messages     []*model.Messages `json:"messages"`
}

type Server struct {
	Logger     *logrus.Logger
	Config     *config.Config
	Router     chi.Router
	Store      store.Store
	AuthClient authclient.Client
}

type DialogPreview struct {
	DialogID  int64     `json:"dialog_id"`
	Login     string    `json:"login"`
	AvatarURL string    `json:"avatar_url"`
	LastMsg   string    `json:"last_message"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewServer(store store.Store, authClient authclient.Client, cfg *config.Config) *Server {
	logger := logrus.New()
	logger.SetLevel(logrus.DebugLevel)

	s := &Server{
		Logger:     logger,
		Config:     cfg,
		Router:     chi.NewRouter(),
		Store:      store,
		AuthClient: authClient,
	}

	s.configureRouter()
	return s
}

func (s *Server) AuthenticateUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("iminside")
		if err != nil {
			http.Error(w, "unauthorized: no session cookie", http.StatusUnauthorized)
			return
		}

		u, err := s.AuthClient.WhoAmI(cookie.Value)
		if err != nil || u == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), CtxKeyUser, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) configureRouter() {
	s.Router.Use(middleware.RequestID)
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.Recoverer)
	s.Router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	s.Router.Group(func(r chi.Router) {
		r.Use(s.AuthenticateUser)

		r.Post("/messages", s.HandleNewMessage)
		r.Get("/dialogs/{login}", s.HandleGetDialogHistory)
		r.Get("/dialogs", s.HandleGetAllDialogs)
		r.Delete("/messages/{id_message}", s.HandleDeleteMessage)
		r.Delete("/dialogs/{login}", s.HandleDeleteDialog)
		r.Get("/whoami", s.HandleWhoami)
	})
}

func (s *Server) HandleWhoami(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(CtxKeyUser).(*pb.User)
	if !ok || user == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.respond(w, r, http.StatusOK, user)
}

func (s *Server) HandleNewMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ToLogin string `json:"to_login"`
		Text    string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.error(w, r, http.StatusBadRequest, err)
		return
	}

	user, _ := r.Context().Value(CtxKeyUser).(*pb.User)

	otherUser, err := s.AuthClient.FindUserByLogin(r.Context(), req.ToLogin)
	if err != nil || otherUser == nil {
		s.error(w, r, http.StatusNotFound, errors.New("user not found"))
		return
	}

	msg := &model.Messages{
		FromUserID: user.Id,
		ToUserID:   otherUser.Id,
		Text:       req.Text,
	}
	if err := s.Store.Message().Create(msg); err != nil {
		s.error(w, r, http.StatusInternalServerError, err)
		return
	}

	s.respond(w, r, http.StatusCreated, msg)
}

func (s *Server) HandleGetDialogHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, _ := ctx.Value(CtxKeyUser).(*pb.User)

	login := chi.URLParam(r, "login")
	otherUser, err := s.AuthClient.FindUserByLogin(ctx, login)
	if err != nil || otherUser == nil {
		s.error(w, r, http.StatusNotFound, errors.New("user not found"))
		return
	}

	response := &DialogHistoryResponse{
		Interlocutor: &InterlocutorInfo{
			Login:     otherUser.Login,
			AvatarURL: otherUser.Photo,
		},
		Messages: []*model.Messages{},
	}

	dialog, err := s.Store.Dialogue().FindByUsers(user.Id, otherUser.Id)
	if err != nil {
		s.error(w, r, http.StatusInternalServerError, err)
		return
	}

	if dialog == nil {
		s.respond(w, r, http.StatusOK, response)
		return
	}

	page, limit := getPagination(r)
	offset := page * limit

	messages, err := s.Store.Message().GetLastMessages(ctx, dialog.ID, limit, offset)
	if err != nil {
		s.error(w, r, http.StatusInternalServerError, err)
		return
	}

	response.Messages = messages
	s.respond(w, r, http.StatusOK, response)
}

func (s *Server) HandleGetAllDialogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, _ := ctx.Value(CtxKeyUser).(*pb.User)

	dialogs, err := s.Store.Dialogue().GetUserDialogs(user.Id)
	if err != nil {
		s.error(w, r, http.StatusInternalServerError, err)
		return
	}

	previews := make([]DialogPreview, 0, len(dialogs))
	for _, d := range dialogs {
		var otherUserID int64
		if d.Sender1ID == user.Id {
			otherUserID = d.Getter2ID
		} else {
			otherUserID = d.Sender1ID
		}

		otherUser, err := s.AuthClient.FindUserByID(ctx, otherUserID)
		if err != nil || otherUser == nil {
			s.Logger.Warnf("failed to fetch user %d: %v", otherUserID, err)
			continue
		}

		lastMsgText := ""
		if d.LastMessageID.Valid {
			msg, err := s.Store.Message().Find(d.LastMessageID.Int64)
			if err == nil && msg != nil {
				lastMsgText = msg.Text
			}
		}

		previews = append(previews, DialogPreview{
			DialogID:  d.ID,
			Login:     otherUser.Login,
			AvatarURL: otherUser.Photo,
			LastMsg:   truncateString(lastMsgText, 30),
			UpdatedAt: d.UpdatedAt,
		})
	}

	s.respond(w, r, http.StatusOK, previews)
}

func (s *Server) HandleDeleteMessage(w http.ResponseWriter, r *http.Request) {
	user, _ := r.Context().Value(CtxKeyUser).(*pb.User)
	msgIDStr := chi.URLParam(r, "id_message")
	msgID, err := strconv.ParseInt(msgIDStr, 10, 64)
	if err != nil {
		s.error(w, r, http.StatusBadRequest, errors.New("invalid id"))
		return
	}

	if err := s.Store.Message().Delete(msgID, user.Id); err != nil {
		s.error(w, r, http.StatusForbidden, err)
		return
	}

	s.respond(w, r, http.StatusNoContent, nil)
}

func (s *Server) HandleDeleteDialog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user, _ := ctx.Value(CtxKeyUser).(*pb.User)

	login := chi.URLParam(r, "login")
	otherUser, err := s.AuthClient.FindUserByLogin(ctx, login)
	if err != nil || otherUser == nil {
		s.error(w, r, http.StatusNotFound, errors.New("user not found"))
		return
	}

	dialog, err := s.Store.Dialogue().FindByUsers(user.Id, otherUser.Id)
	if err != nil {
		s.error(w, r, http.StatusInternalServerError, err)
		return
	}
	if dialog == nil {
		s.error(w, r, http.StatusNotFound, errors.New("dialog not found"))
		return
	}

	if err := s.Store.Dialogue().Delete(dialog.ID, user.Id); err != nil {
		s.error(w, r, http.StatusForbidden, err)
		return
	}

	s.respond(w, r, http.StatusNoContent, nil)
}

func (s *Server) error(w http.ResponseWriter, r *http.Request, code int, err error) {
	s.respond(w, r, code, map[string]string{"error": err.Error()})
}

func (s *Server) respond(w http.ResponseWriter, _ *http.Request, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func truncateString(s string, max int) string {
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}

func getPagination(r *http.Request) (page, limit int) {
	pageStr := r.URL.Query().Get("page")
	page = 0
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p - 1
	}

	limitStr := r.URL.Query().Get("limit")
	limit = 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}

	return page, limit
}
