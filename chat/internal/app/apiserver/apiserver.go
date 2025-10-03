package apiserver

import (
	"messenger.com/chat/internal/app/authclient"
	"messenger.com/chat/internal/app/config"
	"messenger.com/chat/internal/app/kafka"
	"messenger.com/chat/internal/app/store/sqlstore"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func Start(cfg *config.Config, authc authclient.Client) error {
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})
	if _, err := redisClient.Ping(context.Background()).Result(); err != nil {
		log.Printf("ВНИМАНИЕ: не удалось подключиться к Redis: %v. Кеширование не будет работать.", err)
	}

	kafkaProducer := kafka.NewProducer(cfg.KafkaBrokers)
	defer kafkaProducer.Close()

	store := sqlstore.New(db, redisClient, cfg, kafkaProducer, authc)

	srv := NewServer(store, authc, cfg)

	httpServer := &http.Server{
		Addr:    cfg.BindAddr,
		Handler: srv.Router,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Chat API server started on %s", cfg.BindAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe error: %v", err)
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
