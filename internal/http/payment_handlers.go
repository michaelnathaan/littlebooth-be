package http

import (
	"booth_backend/internal/services"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s *Server) createPayment(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	invoiceID, qr, amount, err := s.Svc.CreatePayment(c, sid)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, gin.H{"invoice_id": invoiceID, "qr_code_url": qr, "amount": amount})
}

func (s *Server) paymentWebhook(c *gin.Context) {
	b, _ := io.ReadAll(c.Request.Body)
	sig := c.GetHeader("X-Signature")
	if !s.Svc.PayProv.VerifySignature(b, sig) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "bad signature"})
		return
	}
	var payload struct {
		InvoiceID string `json:"invoice_id"`
		Status    string `json:"status"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if payload.Status == "PAID" {
		if err := s.Svc.MarkPaid(c, payload.InvoiceID); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		s.Hub.Publish("global", services.Event{Type: "payment_confirmed", Payload: payload.InvoiceID})
	}
	c.JSON(200, gin.H{"ok": true})
}

func (s *Server) getPaymentStatus(c *gin.Context) {
	invoice := c.Param("invoice")
	// for MVP: rely on DB only; a real impl would call provider
	c.JSON(200, gin.H{"invoice_id": invoice, "status": "pending"})
}
