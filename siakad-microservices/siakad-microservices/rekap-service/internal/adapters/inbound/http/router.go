package http

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *HTTPHandler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Middleware Logging & Context Propagation
	r.Use(func(c *gin.Context) {
		start := time.Now()
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = "req-" + time.Now().Format("20060102150405111")
		}

		ctx := context.WithValue(c.Request.Context(), "X-Request-ID", reqID)
		c.Request = c.Request.WithContext(ctx)
		c.Header("X-Request-ID", reqID)

		c.Next()

		logger.Info("http request handled",
			"time", time.Now().Format(time.RFC3339),
			"level", "INFO",
			"service", "rekap-service",
			"request_id", reqID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status_code", c.Writer.Status(),
			"duration_ms", float64(time.Since(start).Microseconds())/1000.0,
		)
	})

	// PERBAIKAN: Daftarkan metode GET dan HEAD untuk health check
	r.GET("/health", handler.Liveness)
	r.HEAD("/health", handler.Liveness)

	api := r.Group("/api/v1/rekap")
	{
		api.GET("/jurusan", handler.PerJurusan)
		api.GET("/top-ipk", handler.TopIPK)
		api.GET("/mahasiswa/:nim", handler.RingkasanMahasiswa)
	}

	return r
}