package apiserver

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"messenger.com/auth/internal/app/config"
	grpcserver "messenger.com/auth/internal/app/grpcserver"
	"messenger.com/auth/internal/app/s3"
	"messenger.com/auth/internal/app/store/sqlstore"

	"github.com/gorilla/sessions"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Start(cfg *config.Config) error {
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	store := sqlstore.New(db, cfg)
	sessionStore := sessions.NewCookieStore([]byte(cfg.SessionKey))

	s3svc, err := s3.NewS3Service(cfg.S3.Bucket, cfg.S3.Region, cfg.S3.Endpoint, cfg.S3.AccessKey, cfg.S3.SecretKey)
	if err != nil {
		return err
	}

	srv := NewServer(store, sessionStore, s3svc, cfg)

	go func() {
		if err := grpcserver.RunGRPC(store, sessionStore, cfg.GRPC.Port); err != nil {
			log.Fatalf("failed to run gRPC server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	httpServer := &http.Server{
		Addr:    cfg.BindAddr,
		Handler: srv,
	}

	go func() {
		log.Printf("API server started on %s", cfg.BindAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
	return nil
}
