package output

import (
	"context"
	"rekap-service/internal/core/domain"
)

type AkademikClient interface {
	DaftarMahasiswa(ctx context.Context) ([]domain.Ringkasan, error)
	Ringkasan(ctx context.Context, nim string) (domain.Ringkasan, error)
}