package main

import (
	"log"

	"rekap-service/internal/adapters/inbound/http"
	"rekap-service/internal/adapters/outbound/rest"
	"rekap-service/internal/config"
	"rekap-service/internal/core/service"
)

func main() {
	cfg := config.LoadConfig()

	akademikClient := rest.NewHTTPAkademikClient(cfg.AkademikBaseURL, cfg.AkademikClientTimeout)
	rekapUC := service.NewRekapService(akademikClient)
	httpHandler := http.NewHTTPHandler(rekapUC)

	router := http.SetupRouter(httpHandler)

	log.Printf("Rekap Service running on port :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}