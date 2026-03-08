package main

import (
	"log"
	"net/http"

	"github.com/kkazantsevrv/department-api/internal/config"
	"github.com/kkazantsevrv/department-api/internal/handler"
	"github.com/kkazantsevrv/department-api/internal/repository"
	"github.com/kkazantsevrv/department-api/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	repo := repository.New(db)
	svc := service.New(repo)
	hndlr := handler.New(svc)

	mux := http.NewServeMux()
	hndlr.Register(mux)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
