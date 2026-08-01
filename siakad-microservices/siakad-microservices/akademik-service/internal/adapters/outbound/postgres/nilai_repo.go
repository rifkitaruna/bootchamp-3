package postgres

import (
	"context"
	"database/sql"
	"akademik-service/internal/core/domain"
	"akademik-service/internal/core/ports/output"
)

type nilaiRepo struct {
	db *sql.DB
}

func NewNilaiRepository(db *sql.DB) output.NilaiRepository {
	return &nilaiRepo{db: db}
}

func (r *nilaiRepo) Create(ctx context.Context, n domain.Nilai) error {
	query := `INSERT INTO nilai (nim, mata_kuliah, sks, mutu) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, n.NIM, n.MataKuliah, n.SKS, n.Mutu)
	return err
}

func (r *nilaiRepo) FindByNIM(ctx context.Context, nim string) ([]domain.Nilai, error) {
	query := `SELECT id, nim, mata_kuliah, sks, mutu FROM nilai WHERE nim = $1 ORDER BY id ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Nilai
	for rows.Next() {
		var n domain.Nilai
		if err := rows.Scan(&n.ID, &n.NIM, &n.MataKuliah, &n.SKS, &n.Mutu); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, nil
}