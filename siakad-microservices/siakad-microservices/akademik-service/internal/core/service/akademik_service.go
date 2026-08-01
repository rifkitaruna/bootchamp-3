package service

import (
	"context"
	"math"
	"strconv"

	"akademik-service/internal/core/domain"
	"akademik-service/internal/core/ports/input"
	"akademik-service/internal/core/ports/output"
)

type akademikService struct {
	mahasiswaRepo output.MahasiswaRepository
	nilaiRepo     output.NilaiRepository
}

func NewAkademikService(mRepo output.MahasiswaRepository, nRepo output.NilaiRepository) input.AkademikUseCase {
	return &akademikService{
		mahasiswaRepo: mRepo,
		nilaiRepo:     nRepo,
	}
}

func (s *akademikService) TambahMahasiswa(ctx context.Context, m domain.Mahasiswa) (domain.Mahasiswa, error) {
	if len(m.NIM) != 8 {
		return domain.Mahasiswa{}, domain.ErrNIMTidakValid
	}
	if _, err := strconv.Atoi(m.NIM); err != nil {
		return domain.Mahasiswa{}, domain.ErrNIMTidakValid
	}

	existing, _ := s.mahasiswaRepo.FindByNIM(ctx, m.NIM)
	if existing.NIM != "" {
		return domain.Mahasiswa{}, domain.ErrMahasiswaSudahAda
	}

	m.Status = "Aktif"
	m.IPK = 0.00

	err := s.mahasiswaRepo.Create(ctx, m)
	if err != nil {
		return domain.Mahasiswa{}, err
	}

	return m, nil
}

func (s *akademikService) TambahNilai(ctx context.Context, nim string, n domain.Nilai) error {
	m, err := s.mahasiswaRepo.FindByNIM(ctx, nim)
	if err != nil || m.NIM == "" {
		return domain.ErrMahasiswaTidakAda
	}

	if n.SKS <= 0 {
		return domain.ErrSKSTidakValid
	}
	if n.Mutu < 0.0 || n.Mutu > 4.0 {
		return domain.ErrNilaiTidakValid
	}

	n.NIM = nim
	return s.nilaiRepo.Create(ctx, n)
}

func (s *akademikService) GetTranskrip(ctx context.Context, nim string) (domain.Transkrip, error) {
	m, err := s.mahasiswaRepo.FindByNIM(ctx, nim)
	if err != nil || m.NIM == "" {
		return domain.Transkrip{}, domain.ErrMahasiswaTidakAda
	}

	listNilai, err := s.nilaiRepo.FindByNIM(ctx, nim)
	if err != nil {
		return domain.Transkrip{}, err
	}

	totalSKS, ipk := calculateIPK(listNilai)

	if listNilai == nil {
		listNilai = []domain.Nilai{}
	}

	return domain.Transkrip{
		NIM:      m.NIM,
		Nama:     m.Nama,
		Jurusan:  m.Jurusan,
		TotalSKS: totalSKS,
		IPK:      ipk,
		Nilai:    listNilai,
	}, nil
}

func (s *akademikService) GetRingkasan(ctx context.Context, nim string) (domain.Ringkasan, error) {
	m, err := s.mahasiswaRepo.FindByNIM(ctx, nim)
	if err != nil || m.NIM == "" {
		return domain.Ringkasan{}, domain.ErrMahasiswaTidakAda
	}

	listNilai, err := s.nilaiRepo.FindByNIM(ctx, nim)
	if err != nil {
		return domain.Ringkasan{}, err
	}

	totalSKS, ipk := calculateIPK(listNilai)

	return domain.Ringkasan{
		NIM:      m.NIM,
		Nama:     m.Nama,
		Jurusan:  m.Jurusan,
		Status:   m.Status,
		TotalSKS: totalSKS,
		IPK:      ipk,
	}, nil
}

func (s *akademikService) ListMahasiswa(ctx context.Context) ([]domain.Ringkasan, error) {
	mList, err := s.mahasiswaRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]domain.Ringkasan, 0, len(mList))
	for _, m := range mList {
		listNilai, err := s.nilaiRepo.FindByNIM(ctx, m.NIM)
		if err != nil {
			return nil, err
		}
		totalSKS, ipk := calculateIPK(listNilai)
		result = append(result, domain.Ringkasan{
			NIM:      m.NIM,
			Nama:     m.Nama,
			Jurusan:  m.Jurusan,
			Status:   m.Status,
			TotalSKS: totalSKS,
			IPK:      ipk,
		})
	}

	return result, nil
}

func calculateIPK(list []domain.Nilai) (int, float64) {
	if len(list) == 0 {
		return 0, 0.00
	}
	var totalMutu float64
	var totalSKS int
	for _, n := range list {
		totalMutu += float64(n.SKS) * n.Mutu
		totalSKS += n.SKS
	}
	if totalSKS == 0 {
		return 0, 0.00
	}
	rawIPK := totalMutu / float64(totalSKS)
	roundedIPK := math.Round(rawIPK*100) / 100
	return totalSKS, roundedIPK
}