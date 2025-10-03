package grpcserver

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"messenger.com/auth/internal/app/model"
	"messenger.com/auth/internal/app/store"

	pb "messenger.com/messproto/protos/auth"

	"github.com/gorilla/sessions"
	"google.golang.org/grpc"
)

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
	store        store.Store
	sessionStore *sessions.CookieStore
}

func NewAuthServer(store store.Store, sessionStore *sessions.CookieStore) *AuthServer {
	return &AuthServer{store: store, sessionStore: sessionStore}
}

func (s *AuthServer) WhoAmI(ctx context.Context, req *pb.WhoAmIRequest) (*pb.WhoAmIResponse, error) {
	r := &http.Request{Header: make(http.Header)}
	r.AddCookie(&http.Cookie{Name: SessionName, Value: req.SessionId})

	session, err := s.sessionStore.Get(r, SessionName)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	idVal, ok := session.Values["user_id"]
	if !ok {
		return nil, fmt.Errorf("no user_id in session")
	}

	var id int64
	switch v := idVal.(type) {
	case int64:
		id = v
	case int:
		id = int64(v)
	case float64:
		id = int64(v)
	case string:
		var parsed int64
		_, err := fmt.Sscan(v, &parsed)
		if err != nil {
			return nil, fmt.Errorf("invalid id in session: %w", err)
		}
		id = parsed
	default:
		return nil, fmt.Errorf("unknown user_id type in session")
	}

	u, err := s.store.User().Find(id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, fmt.Errorf("user not found")
	}

	return &pb.WhoAmIResponse{
		User: userToPB(u),
	}, nil
}

func (s *AuthServer) FindUserByID(ctx context.Context, req *pb.FindUserByIDRequest) (*pb.FindUserByIDResponse, error) {
	u, err := s.store.User().Find(req.Id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return &pb.FindUserByIDResponse{User: nil}, nil
	}
	return &pb.FindUserByIDResponse{User: userToPB(u)}, nil
}

func (s *AuthServer) FindUserByLogin(ctx context.Context, req *pb.FindUserByLoginRequest) (*pb.FindUserByLoginResponse, error) {
	u, err := s.store.User().FindByLogin(req.Login)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return &pb.FindUserByLoginResponse{User: nil}, nil
	}
	return &pb.FindUserByLoginResponse{User: userToPB(u)}, nil
}

func userToPB(u *model.User) *pb.User {
	if u == nil {
		return nil
	}
	return &pb.User{
		Id:          u.ID,
		Login:       u.Login,
		Photo:       u.Photo,
		Description: u.Description,
		IsAdmin:     u.IsAdmin,
	}
}

const SessionName = "iminside"

func RunGRPC(store store.Store, sessionStore *sessions.CookieStore, port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, NewAuthServer(store, sessionStore))
	return grpcServer.Serve(lis)
}
