package domain

import "errors"

var (
	ErrNIMTidakValid     = errors.New("NIM harus berupa 8 digit angka")
	ErrMahasiswaSudahAda = errors.New("NIM sudah terdaftar")
	ErrMahasiswaTidakAda = errors.New("mahasiswa tidak ditemukan")
	ErrNilaiTidakValid   = errors.New("mutu harus berada di antara 0.0 sampai 4.0")
	ErrSKSTidakValid     = errors.New("SKS harus lebih besar dari 0")
)