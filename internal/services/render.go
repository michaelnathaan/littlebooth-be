package services

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type RenderClient interface {
	Enqueue(ctx context.Context, sessionID uuid.UUID, layoutJSON json.RawMessage, shots []RenderShot)
}

type RenderShot struct {
	URL   string `json:"url"`
	Index int    `json:"index"`
}

type renderJob struct {
	SessionID  uuid.UUID
	LayoutJSON json.RawMessage
	Shots      []RenderShot
}

type renderWorker struct {
	baseURL string
	jobs    chan renderJob
	http    *http.Client
	OnDone  func(sessionID uuid.UUID, softURL string)
}

func NewRenderWorker(baseURL string) *renderWorker {
	w := &renderWorker{
		baseURL: baseURL,
		jobs:    make(chan renderJob, 64),
		http:    &http.Client{Timeout: 30 * time.Second},
	}
	go w.loop()
	return w
}

func (w *renderWorker) Enqueue(ctx context.Context, sessionID uuid.UUID, layoutJSON json.RawMessage, shots []RenderShot) {
	w.jobs <- renderJob{SessionID: sessionID, LayoutJSON: layoutJSON, Shots: shots}
}

func (w *renderWorker) loop() {
	for j := range w.jobs {
		payload := map[string]any{
			"session_id":  j.SessionID,
			"layout_json": j.LayoutJSON,
			"shots":       j.Shots,
		}
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", w.baseURL+"/render", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		resp, err := w.http.Do(req)
		if err == nil && resp.StatusCode == 200 {
			var out struct {
				PrintLayoutURL string `json:"print_layout_url"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&out)
			_ = resp.Body.Close()
			if w.OnDone != nil {
				w.OnDone(j.SessionID, out.PrintLayoutURL)
			}
		}
	}
}
