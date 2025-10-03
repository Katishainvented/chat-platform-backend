package main

import (
	"flag"
	"log"

	"messenger.com/chat/internal/app/apiserver"
	"messenger.com/chat/internal/app/authclient"
	"messenger.com/chat/internal/app/config"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config-path", "configs/apiserver.toml", "path to config file")
}

func main() {
	flag.Parse()

	cfg, err := config.NewConfig(configPath)
	if err != nil {
		log.Fatalf("failed to read config: %v", err)
	}

	authc, err := authclient.NewAuthClient(cfg.AuthAddr, cfg.GRPC.Timeout)
	if err != nil {
		log.Fatalf("cannot connect to auth grpc: %v", err)
	}
	defer authc.Close()

	if err := apiserver.Start(cfg, authc); err != nil {
		log.Fatal(err)
	}
}
