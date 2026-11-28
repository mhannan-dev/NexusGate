// Package httpapi assembles the control plane's HTTP routes and middleware.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mhannan-dev/NexusGate/services/control-plane/internal/auth"
)

const maxBodyBytes = 64 << 10 // 64 KiB is plenty for management requests.

// NewRouter returns the Gin engine with all control-plane routes.
func NewRouter(authHandler *auth.Handler, log *slog.Logger) *gin.Engine {
	r := gin.New()
	// The control plane is reached directly in development; do not trust X-Forwarded-For from clients.
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), requestLog(log), limitBody(maxBodyBytes))

	r.NoRoute(func(c *gin.Context) {
		auth.WriteError(c, http.StatusNotFound, "not_found", "No endpoint matches this path.")
	})

	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	v1 := r.Group("/api/v1")
	v1.POST("/auth/login", authHandler.Login)
	v1.GET("/auth/me", authHandler.RequireAuth(), authHandler.Me)

	return r
}

// requestLog records method, path, status and latency. It never logs bodies or headers.
func requestLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("request",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

func limitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		c.Next()
	}
}
