package domain

type Nilai struct {
	ID         int     `json:"id,omitempty"`
	NIM        string  `json:"nim,omitempty"`
	MataKuliah string  `json:"mata_kuliah"`
	SKS        int     `json:"sks"`
	Mutu       float64 `json:"mutu"`
}

type Transkrip struct {
	NIM      string  `json:"nim"`
	Nama     string  `json:"nama"`
	Jurusan  string  `json:"jurusan"`
	TotalSKS int     `json:"total_sks"`
	IPK      float64 `json:"ipk"`
	Nilai    []Nilai `json:"nilai"`
}