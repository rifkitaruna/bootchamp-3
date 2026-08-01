package postgres

import (
	"context"
	"database/sql"
	"akademik-service/internal/core/domain"
	"akademik-service/internal/core/ports/output"
)

type mahasiswaRepo struct {
	db *sql.DB
}

func NewMahasiswaRepository(db *sql.DB) output.MahasiswaRepository {
	return &mahasiswaRepo{db: db}
}

func (r *mahasiswaRepo) Create(ctx context.Context, m domain.Mahasiswa) error {
	query := `INSERT INTO mahasiswa (nim, nama, jurusan, status) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, m.NIM, m.Nama, m.Jurusan, m.Status)
	return err
}

func (r *mahasiswaRepo) FindByNIM(ctx context.Context, nim string) (domain.Mahasiswa, error) {
	query := `SELECT nim, nama, jurusan, status FROM mahasiswa WHERE nim = $1`
	var m domain.Mahasiswa
	err := r.db.QueryRowContext(ctx, query, nim).Scan(&m.NIM, &m.Nama, &m.Jurusan, &m.Status)
	if err == sql.ErrNoRows {
		return domain.Mahasiswa{}, nil
	}
	return m, err
}

func (r *mahasiswaRepo) FindAll(ctx context.Context) ([]domain.Mahasiswa, error) {
	query := `SELECT nim, nama, jurusan, status FROM mahasiswa ORDER BY nim ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Mahasiswa
	for rows.Next() {
		var m domain.Mahasiswa
		if err := rows.Scan(&m.NIM, &m.Nama, &m.Jurusan, &m.Status); err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, nil
}