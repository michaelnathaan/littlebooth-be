package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type createSessionReq struct {
	BoothID   string  `json:"booth_id" binding:"required"`
	TotalPrints int `json:"total_prints"`
}

type createSessionResp struct {
	SessionID string  `json:"session_id"`
	Price     float64 `json:"price"`
	Status    string  `json:"status"`
}

func (s *Server) createSession(c *gin.Context) {
	var req createSessionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	boothID, err := uuid.Parse(req.BoothID)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid booth_id"})
		return
	}
	sess, err := s.Svc.CreateSession(c, boothID, req.TotalPrints)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, createSessionResp{SessionID: sess.ID.String(), Price: sess.Price, Status: sess.Status})
}

func (s *Server) uploadShot(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	idx, err := strconv.Atoi(c.Param("idx"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad idx"})
		return
	}
	var body struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if err := s.Svc.UploadShot(c, sid, idx, body.URL); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func (s *Server) completeSession(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	if err := s.Svc.CompleteSession(c, sid); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(202, gin.H{"status": "rendering"})
}

func (s *Server) getSessionStatus(c *gin.Context) {
	sid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "bad session id"})
		return
	}
	// naive derived status
	// in production, compute from DB and background flags
	c.JSON(200, gin.H{"session_id": sid, "status": "rendering"})
}

func (s *Server) getDownload(c *gin.Context) {
	// TODO: sign URLs; for now return stored softcopy_url
	c.JSON(200, gin.H{"urls": []string{}})
}
