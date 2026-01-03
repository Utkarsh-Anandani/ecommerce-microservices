package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/99designs/gqlgen/handler"
	"github.com/kelseyhightower/envconfig"
)

type AppConfig struct {
	AccountURL string `envconfig:"ACCOUNT_SERVICE_URL"`
	CatalogURL string `envconfig:"CATALOG_SERVICE_URL"`
	OrderURL   string `envconfig:"ORDER_SERVICE_URL"`
}

func mustNonEmpty(name, value string) {
	if value == "" {
		log.Printf("missing required env var: %s: %s", name, value)
	}
}

func main() {
	var cfg AppConfig
	err := envconfig.Process("", &cfg)
	if err != nil {
		log.Fatal(err)
	}

	mustNonEmpty("ACCOUNT_SERVICE_URL", cfg.AccountURL)
	mustNonEmpty("CATALOG_SERVICE_URL", cfg.CatalogURL)
	mustNonEmpty("ORDER_SERVICE_URL", cfg.OrderURL)

	s, err := NewGraphqlServer(cfg.AccountURL, cfg.CatalogURL, cfg.OrderURL)
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/graphql", handler.GraphQL(s.ToExecutableSchema()))
	http.Handle("/playground", playground.Handler("utkarsh", "/graphql"))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
