package input

import (
	"context"
	"akademik-service/internal/core/domain"
)

type AkademikUseCase interface {
	TambahMahasiswa(ctx context.Context, m domain.Mahasiswa) (domain.Mahasiswa, error)
	TambahNilai(ctx context.Context, nim string, n domain.Nilai) error
	GetTranskrip(ctx context.Context, nim string) (domain.Transkrip, error)
	GetRingkasan(ctx context.Context, nim string) (domain.Ringkasan, error)
	ListMahasiswa(ctx context.Context) ([]domain.Ringkasan, error)
}