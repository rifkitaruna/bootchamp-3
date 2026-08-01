package input

import (
	"context"
	"rekap-service/internal/core/domain"
)

type RekapUseCase interface {
	PerJurusan(ctx context.Context) (map[string][]domain.Ringkasan, error)
	TopIPK(ctx context.Context, n int) ([]domain.Ringkasan, error)
	RingkasanMahasiswa(ctx context.Context, nim string) (domain.Ringkasan, error)
}