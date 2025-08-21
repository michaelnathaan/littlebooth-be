package http

import (
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

func (s *Server) streamEvents(c *gin.Context) {
	boothID := c.Param("booth_id")
	_, ch, cancel := s.Hub.Subscribe(boothID)
	defer cancel()
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	c.Stream(func(w io.Writer) bool {
		select {
		case e := <-ch:
			c.SSEvent(e.Type, e.Payload)
			return true
		case <-ticker.C:
			c.SSEvent("ping", time.Now().Unix())
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}
