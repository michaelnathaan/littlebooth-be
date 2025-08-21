package main

import (
	"context"
	"log"
	"time"

	"booth_backend/internal/config"
	"booth_backend/internal/db"
	"booth_backend/internal/repository"
	"booth_backend/internal/services"
	http "booth_backend/internal/http"

	"github.com/google/uuid"
)

func main() {
	cfg := config.Load()
	dbConn := db.Open(cfg.DatabaseURL)

	// repos
	booths := repository.NewBoothRepo(dbConn)
	frames := repository.NewFrameRepo(dbConn)
	sessions := repository.NewSessionRepo(dbConn)
	shots := repository.NewShotRepo(dbConn)
	payments := repository.NewPaymentRepo(dbConn)
	prints := repository.NewPrintJobRepo(dbConn)

	// events hub & workers
	hub := services.NewEventsHub()
	render := services.NewRenderWorker(cfg.RenderBaseURL)
	render.OnDone = func(sessionID uuid.UUID, softURL string) {
		// mark completed in DB via SessionsRepo directly or expose method in service
		_ = sessions.SetSoftcopy(context.Background(), sessionID, softURL, ptr(time.Now()))
		hub.Publish("global", services.Event{Type: "render_done", Payload: map[string]any{"session_id": sessionID, "url": softURL}})
	}

	// payments provider (stub)
	payProv := services.StubXendit{AppBaseURL: cfg.AppBaseURL, Secret: cfg.WebhookSecret}

	// service orchestrator
	svc := &services.SessionsService{Frames: frames, Booths: booths, Sessions: sessions, Shots: shots, Payments: payments, Prints: prints, Events: hub, PayProv: payProv, Render: render}

	server := http.NewServer(svc, hub)
	log.Printf("listening on :%s", cfg.Port)
	if err := server.Engine.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }
