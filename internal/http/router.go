package http

import (
	"booth_backend/internal/services"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Engine *gin.Engine
	Svc    *services.SessionsService
	Hub    *services.EventsHub
}

func NewServer(svc *services.SessionsService, hub *services.EventsHub) *Server {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{AllowOrigins: []string{"*"}, AllowMethods: []string{"GET", "POST", "PATCH"}, AllowHeaders: []string{"*"}, MaxAge: 12 * time.Hour}))

	s := &Server{Engine: r, Svc: svc, Hub: hub}
	s.register()
	return s
}

func (s *Server) register() {
	r := s.Engine
	r.GET("/health", s.health)

	r.POST("/sessions", s.createSession)
	r.GET("/sessions/:id/status", s.getSessionStatus)
	r.POST("/sessions/:id/shots/:idx/upload", s.uploadShot)
	r.POST("/sessions/:id/complete", s.completeSession)
	r.GET("/sessions/:id/download", s.getDownload)

	r.POST("/sessions/:id/payments", s.createPayment)
	r.POST("/webhooks/payments", s.paymentWebhook)
	r.GET("/payments/:invoice/status", s.getPaymentStatus)

	r.POST("/sessions/:id/print_jobs", s.createPrintJob)
	r.GET("/sessions/:id/print_jobs", s.listPrintJobs)
	r.PATCH("/print_jobs/:id", s.patchPrintJob)

	r.GET("/events/:booth_id/stream", s.streamEvents)
}
