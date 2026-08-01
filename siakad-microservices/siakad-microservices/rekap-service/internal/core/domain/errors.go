package domain

import "errors"

var (
	ErrAkademikTimeout      = errors.New("layanan akademik tidak merespons, coba lagi")
	ErrAkademikTidakTersedia = errors.New("layanan akademik sedang tidak tersedia")
	ErrMahasiswaTidakAda     = errors.New("mahasiswa tidak ditemukan")
)