package http

import (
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

	// Middleware JSON Logging & Request ID Tracing
	r.Use(func(c *gin.Context) {
		start := time.Now()
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = "req-" + time.Now().Format("20060102150405111")
		}
		c.Set("X-Request-ID", reqID)
		c.Header("X-Request-ID", reqID)

		c.Next()

		logger.Info("http request handled",
			"time", time.Now().Format(time.RFC3339),
			"level", "INFO",
			"service", "akademik-service",
			"request_id", reqID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status_code", c.Writer.Status(),
			"duration_ms", float64(time.Since(start).Microseconds())/1000.0,
		)
	})

	// PERBAIKAN: daftarkan GET dan HEAD agar Docker Healthcheck bisa lewat
	r.GET("/health", handler.Liveness)
	r.HEAD("/health", handler.Liveness)

	api := r.Group("/api/v1")
	{
		api.POST("/mahasiswa", handler.TambahMahasiswa)
		api.GET("/mahasiswa", handler.ListMahasiswa)
		api.GET("/mahasiswa/:nim/transkrip", handler.GetTranskrip)
		api.POST("/mahasiswa/:nim/nilai", handler.TambahNilai)
		api.GET("/mahasiswa/:nim/ringkasan", handler.GetRingkasan)
	}

	return r
}