package main

import (
	"log"
	"time"

	"github.com/Utkarsh-Anandani/microservice-go/account"
	"github.com/kelseyhightower/envconfig"
	"github.com/tinrab/retry"
)

type Config struct {
	DatabaseURL string `envconfig:"DATABASE_URL"`
}

func main() {
	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("DATABASE_URL =", cfg.DatabaseURL)

	var r account.Repository
	retry.ForeverSleep(2*time.Second, func(_ int) (err error) {
		log.Println(cfg.DatabaseURL)
		r, err = account.NewPostgresRepository(cfg.DatabaseURL)
		if err != nil {
			log.Println(err)
		}
		return
	})
	defer r.Close()
	log.Println("Listening on PORT 8080...")
	s := account.NewAccountService(r)
	log.Fatal(account.ListenGRPC(s, 8080))
}
