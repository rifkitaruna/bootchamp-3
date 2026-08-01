package main

import (
	"log"

	"akademik-service/internal/adapters/inbound/http"
	"akademik-service/internal/adapters/outbound/postgres"
	"akademik-service/internal/config"
	"akademik-service/internal/core/service"
)

func main() {
	cfg := config.LoadConfig()

	db := postgres.NewPostgresDB(cfg.DBDSN)
	defer db.Close()

	mahasiswaRepo := postgres.NewMahasiswaRepository(db)
	nilaiRepo := postgres.NewNilaiRepository(db)

	akademikUC := service.NewAkademikService(mahasiswaRepo, nilaiRepo)
	httpHandler := http.NewHTTPHandler(akademikUC)

	router := http.SetupRouter(httpHandler)

	log.Printf("Akademik Service running on port :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}