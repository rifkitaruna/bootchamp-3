package service

import (
	"testing"
	"akademik-service/internal/core/domain"
)

func TestCalculateIPK(t *testing.T) {
	tests := []struct {
		name         string
		nilaiList    []domain.Nilai
		expectedSKS  int
		expectedIPK  float64
	}{
		{
			name:        "Empty Nilai List",
			nilaiList:   []domain.Nilai{},
			expectedSKS: 0,
			expectedIPK: 0.00,
		},
		{
			name: "Standard Calculation",
			nilaiList: []domain.Nilai{
				{MataKuliah: "Pemrograman Go", SKS: 3, Mutu: 4.0},
				{MataKuliah: "Basis Data", SKS: 2, Mutu: 3.0},
			},
			expectedSKS: 5,
			expectedIPK: 3.60,
		},
		{
			name: "Rounding Test",
			nilaiList: []domain.Nilai{
				{MataKuliah: "A", SKS: 3, Mutu: 3.5},
				{MataKuliah: "B", SKS: 3, Mutu: 3.0},
				{MataKuliah: "C", SKS: 2, Mutu: 3.7},
			},
			expectedSKS: 8,
			expectedIPK: 3.36,
		},
		{
			name: "Perfect Score",
			nilaiList: []domain.Nilai{
				{MataKuliah: "A", SKS: 4, Mutu: 4.0},
			},
			expectedSKS: 4,
			expectedIPK: 4.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sks, ipk := calculateIPK(tt.nilaiList)
			if sks != tt.expectedSKS {
				t.Errorf("expected SKS %d, got %d", tt.expectedSKS, sks)
			}
			if mathAbs(ipk-tt.expectedIPK) > 1e-9 {
				t.Errorf("expected IPK %.2f, got %.2f", tt.expectedIPK, ipk)
			}
		})
	}
}

func mathAbs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}