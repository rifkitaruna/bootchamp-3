package service

import (
	"context"
	"sort"

	"rekap-service/internal/core/domain"
	"rekap-service/internal/core/ports/input"
	"rekap-service/internal/core/ports/output"
)

type rekapService struct {
	akademikClient output.AkademikClient
}

func NewRekapService(client output.AkademikClient) input.RekapUseCase {
	return &rekapService{akademikClient: client}
}

func (s *rekapService) PerJurusan(ctx context.Context) (map[string][]domain.Ringkasan, error) {
	list, err := s.akademikClient.DaftarMahasiswa(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]domain.Ringkasan)
	for _, m := range list {
		result[m.Jurusan] = append(result[m.Jurusan], m)
	}

	return result, nil
}

func (s *rekapService) TopIPK(ctx context.Context, n int) ([]domain.Ringkasan, error) {
	list, err := s.akademikClient.DaftarMahasiswa(ctx)
	if err != nil {
		return nil, err
	}

	// Sorting rules: Primary IPK descending, Secondary NIM ascending (Tie Breaking)
	sort.Slice(list, func(i, j int) bool {
		if list[i].IPK == list[j].IPK {
			return list[i].NIM < list[j].NIM
		}
		return list[i].IPK > list[j].IPK
	})

	if n > len(list) {
		n = len(list)
	}

	return list[:n], nil
}

func (s *rekapService) RingkasanMahasiswa(ctx context.Context, nim string) (domain.Ringkasan, error) {
	return s.akademikClient.Ringkasan(ctx, nim)
}