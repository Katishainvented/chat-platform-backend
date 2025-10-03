package apiserver

import (
	"log"
	"net/http"

	"messenger.com/notif/internal/app/apiserver/config"
	"messenger.com/notif/internal/app/apiserver/consumer"
	"messenger.com/notif/internal/app/apiserver/store/sqlstore"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func Start(cfg *config.Config) error {
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	store := sqlstore.New(db, cfg)

	hub := NewHub(store)
	go hub.Run()

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
		DB:   0,
	})

	kafkaConsumer, err := consumer.NewConsumer(cfg.KafkaBrokers, redisClient, hub, store)
	if err != nil {
		return err
	}
	go kafkaConsumer.Run()

	http.HandleFunc("/ws", hub.handleConnections)
	log.Printf("Notification server started on %s", cfg.BindAddr)
	return http.ListenAndServe(cfg.BindAddr, nil)
}
