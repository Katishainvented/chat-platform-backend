package authclient

import (
	"context"
	"fmt"
	"time"

	pb "messenger.com/messproto/protos/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client interface {
	WhoAmI(sessionID string) (*pb.User, error)
	FindUserByLogin(ctx context.Context, login string) (*pb.User, error)
	FindUserByID(ctx context.Context, id int64) (*pb.User, error)
	Close() error
}

type AuthClient struct {
	client pb.AuthServiceClient
	conn   *grpc.ClientConn
}

var _ Client = (*AuthClient)(nil)

func NewAuthClient(addr string, dialTimeout time.Duration) (*AuthClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, addr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("dial auth grpc: %w", err)
	}
	return &AuthClient{
		client: pb.NewAuthServiceClient(conn),
		conn:   conn,
	}, nil
}

func (a *AuthClient) Close() error {
	if a.conn != nil {
		return a.conn.Close()
	}
	return nil
}

func (a *AuthClient) WhoAmI(sessionID string) (*pb.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp, err := a.client.WhoAmI(ctx, &pb.WhoAmIRequest{SessionId: sessionID})
	if err != nil {
		return nil, err
	}
	return resp.User, nil
}

func (a *AuthClient) FindUserByLogin(ctx context.Context, login string) (*pb.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	resp, err := a.client.FindUserByLogin(ctx, &pb.FindUserByLoginRequest{Login: login})
	if err != nil {
		return nil, err
	}
	return resp.User, nil
}

func (a *AuthClient) FindUserByID(ctx context.Context, id int64) (*pb.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	resp, err := a.client.FindUserByID(ctx, &pb.FindUserByIDRequest{Id: id})
	if err != nil {
		return nil, err
	}
	return resp.User, nil
}
