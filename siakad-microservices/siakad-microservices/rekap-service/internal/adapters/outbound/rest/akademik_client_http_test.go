package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"rekap-service/internal/core/domain"
)

func TestHTTPAkademikClient_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond) // Simulate delay
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewHTTPAkademikClient(ts.URL, 50*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := client.DaftarMahasiswa(ctx)
	if err != domain.ErrAkademikTimeout {
		t.Fatalf("expected ErrAkademikTimeout, got %v", err)
	}
}

func TestHTTPAkademikClient_ServiceUnavailable(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	client := NewHTTPAkademikClient(ts.URL, 1*time.Second)
	_, err := client.DaftarMahasiswa(context.Background())
	if err != domain.ErrAkademikTidakTersedia {
		t.Fatalf("expected ErrAkademikTidakTersedia, got %v", err)
	}
}