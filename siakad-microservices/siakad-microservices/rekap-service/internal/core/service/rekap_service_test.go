package service

import (
	"context"
	"testing"

	"rekap-service/internal/core/domain"
)

type mockAkademikClient struct {
	data []domain.Ringkasan
	err  error
}

func (m *mockAkademikClient) DaftarMahasiswa(ctx context.Context) ([]domain.Ringkasan, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.data, nil
}

func (m *mockAkademikClient) Ringkasan(ctx context.Context, nim string) (domain.Ringkasan, error) {
	for _, item := range m.data {
		if item.NIM == nim {
			return item, nil
		}
	}
	return domain.Ringkasan{}, domain.ErrMahasiswaTidakAda
}

func TestTopIPK_TieBreakingAndLimit(t *testing.T) {
	mockData := []domain.Ringkasan{
		{NIM: "23010003", Nama: "Ahmad", Jurusan: "TI", IPK: 3.80},
		{NIM: "23010001", Nama: "Bunga", Jurusan: "TI", IPK: 3.80}, // Same IPK, smaller NIM
		{NIM: "23010002", Nama: "Candra", Jurusan: "SI", IPK: 3.90},
	}

	mockClient := &mockAkademikClient{data: mockData}
	service := NewRekapService(mockClient)

	top2, err := service.TopIPK(context.Background(), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(top2) != 2 {
		t.Fatalf("expected 2 items, got %d", len(top2))
	}

	if top2[0].NIM != "23010002" {
		t.Errorf("expected 1st item NIM 23010002, got %s", top2[0].NIM)
	}

	if top2[1].NIM != "23010001" {
		t.Errorf("expected 2nd item NIM 23010001 (tie breaking), got %s", top2[1].NIM)
	}
}