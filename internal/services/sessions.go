package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"booth_backend/internal/models"
	"booth_backend/internal/repository"

	"github.com/google/uuid"
)

type SessionsService struct {
	Frames   *repository.FrameRepo
	Booths   *repository.BoothRepo
	Sessions *repository.SessionRepo
	Shots    *repository.ShotRepo
	Payments *repository.PaymentRepo
	Prints   *repository.PrintJobRepo

	Events  *EventsHub
	PayProv PaymentProvider
	Render  RenderClient
}

func (s *SessionsService) CreateSession(ctx context.Context, boothID uuid.UUID, totalPrints int) (*models.Session, error) {
	// verify booth + frame
	if _, err := s.Booths.GetByID(ctx, boothID); err != nil {
		return nil, err
	}
	booth, err := s.Booths.GetByID(ctx, boothID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	sess := &models.Session{
		BoothID:      boothID,
		Status:       "pending",
		Price:        booth.Price*float64(totalPrints),
		StartedAt:    &now,
	}
	if err := s.Sessions.Create(ctx, sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *SessionsService) CreatePayment(ctx context.Context, sessionID uuid.UUID) (invoiceID, qrURL string, amount float64, err error) {
	sess, err := s.Sessions.GetByID(ctx, sessionID)
	if err != nil {
		return "", "", 0, err
	}
	invID, qr, err := s.PayProv.CreateInvoice(ctx, sess.Price, sess.ID)
	if err != nil {
		return "", "", 0, err
	}
	p := &models.Payment{SessionID: sess.ID, Provider: "Xendit", InvoiceID: invID, Amount: sess.Price, Status: "pending"}
	if err := s.Payments.Create(ctx, p); err != nil {
		return "", "", 0, err
	}
	return invID, qr, sess.Price, nil
}

func (s *SessionsService) MarkPaid(ctx context.Context, invoiceID string) error {
	p, err := s.Payments.GetByInvoiceID(ctx, invoiceID)
	if err != nil {
		return err
	}
	if err := s.Payments.UpdateStatus(ctx, invoiceID, "paid"); err != nil {
		return err
	}
	if err := s.Sessions.SetPaid(ctx, p.SessionID, time.Now()); err != nil {
		return err
	}
	s.Events.Publish("global", Event{Type: "payment_confirmed", Payload: map[string]any{"session_id": p.SessionID, "invoice_id": invoiceID}})
	return nil
}

func (s *SessionsService) UploadShot(ctx context.Context, sessionID uuid.UUID, idx int, url string) error {
	return s.Shots.UpsertOriginal(ctx, sessionID, idx, url)
}

func (s *SessionsService) CompleteSession(ctx context.Context, sessionID uuid.UUID) error {
	sess, err := s.Sessions.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if sess.Status != "paid" {
		return errors.New("session not paid")
	}
	// collect shots
	count, err := s.Shots.CountBySession(ctx, sessionID)
	if err != nil {
		return err
	}
	if int(count) < sess.ShotsPlanned {
		return errors.New("waiting_shots")
	}
	// enqueue render
	var layout json.RawMessage = nil
	if s.Render != nil {
		s.Render.Enqueue(ctx, sess.ID, layout, nil)
	}
	s.Events.Publish("global", Event{Type: "rendering", Payload: map[string]any{"session_id": sess.ID}})
	return nil
}
