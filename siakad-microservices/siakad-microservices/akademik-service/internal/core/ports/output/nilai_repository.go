package output

import (
	"context"
	"akademik-service/internal/core/domain"
)

type NilaiRepository interface {
	Create(ctx context.Context, n domain.Nilai) error
	FindByNIM(ctx context.Context, nim string) ([]domain.Nilai, error)
}