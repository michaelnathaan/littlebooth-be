package services

import (
	"time"

	"github.com/google/uuid"
)

type PrintQueue struct {
	jobs     chan uuid.UUID // print_job_id
	OnStatus func(jobID uuid.UUID, status string)
}

func NewPrintQueue() *PrintQueue {
	q := &PrintQueue{jobs: make(chan uuid.UUID, 64)}
	go q.loop()
	return q
}

func (q *PrintQueue) Enqueue(jobID uuid.UUID) { q.jobs <- jobID }

func (q *PrintQueue) loop() {
	for id := range q.jobs {
		if q.OnStatus != nil {
			q.OnStatus(id, "printing")
		}
		time.Sleep(2 * time.Second)
		if q.OnStatus != nil {
			q.OnStatus(id, "done")
		}
	}
}
