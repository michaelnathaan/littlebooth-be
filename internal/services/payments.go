package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
)

type PaymentProvider interface {
	CreateInvoice(ctx context.Context, amount float64, sessionID uuid.UUID) (invoiceID string, qrURL string, err error)
	VerifySignature(body []byte, signature string) bool
}

type StubXendit struct{ AppBaseURL, Secret string }

func (s StubXendit) CreateInvoice(ctx context.Context, amount float64, sessionID uuid.UUID) (string, string, error) {
	invoiceID := fmt.Sprintf("inv_%s", uuid.NewString())
	qr := fmt.Sprintf("%s/pay/%s", s.AppBaseURL, invoiceID)
	return invoiceID, qr, nil
}

func (s StubXendit) VerifySignature(body []byte, signature string) bool {
	h := hmac.New(sha256.New, []byte(s.Secret))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil)) == signature
}
