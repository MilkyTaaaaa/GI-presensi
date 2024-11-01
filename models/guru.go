package models

import (
	"time"
)

type Guru struct {
	ID           int       `json:"id"`
	IDSekolah    int       `json:"id_sekolah"`
	NIP          int       `json:"nip"` // Mengubah ke string
	Nama         string    `json:"nama"`
	JenisKelamin string    `json:"jenis_kelamin"`
	TempatLahir  string    `json:"tempat_lahir"`
	TanggalLahir time.Time `json:"tanggal_lahir"` // Tetap menggunakan time.Time
	Alamat       string    `json:"alamat"`
	NoHP         string    `json:"no_hp"`
	Email        string    `json:"email"`
	Password     string    `json:"password"`
	IDRole       int       `json:"id_role"`
}
