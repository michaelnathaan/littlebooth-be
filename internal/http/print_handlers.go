package http

import (
	"time"

	"booth_backend/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s *Server) createPrintJob(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	var req struct {
		Copies int `json:"copies"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	pj := &models.PrintJob{SessionID: sid, Copies: max(1, req.Copies), Status: "queued"}
	if err := s.Svc.Prints.Create(c, pj); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// enqueue to simulated printer
	// (hook up via services.PrintQueue if you wire it in main)
	c.JSON(201, gin.H{"print_job_id": pj.ID, "status": pj.Status})
}

func (s *Server) listPrintJobs(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	list, err := s.Svc.Prints.ListBySession(c, sid)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, list)
}

func (s *Server) patchPrintJob(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad id"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if req.Status == "done" {
		t := time.Now()
		_ = t
	}
	if err := s.Svc.Prints.UpdateStatus(c, id, req.Status); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
