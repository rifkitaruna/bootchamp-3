package output

import (
	"context"
	"akademik-service/internal/core/domain"
)

type MahasiswaRepository interface {
	Create(ctx context.Context, m domain.Mahasiswa) error
	FindByNIM(ctx context.Context, nim string) (domain.Mahasiswa, error)
	FindAll(ctx context.Context) ([]domain.Mahasiswa, error)
}