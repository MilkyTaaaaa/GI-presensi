package models

import (
	"time"
	"encoding/json"
	"fmt"
)

type Siswa struct {
	ID           int       `json:"id"`
	IDSekolah    int       `json:"id_sekolah"`
	IDKelas      *int       `json:"id_kelas"`
	NIS          int       `json:"nis"`
	Nama         string    `json:"nama"`
	JenisKelamin string    `json:"jenis_kelamin"`
	TempatLahir  string    `json:"tempat_lahir"`
	TanggalLahir time.Time `json:"tanggal_lahir"` // Menggunakan time.Time
	Alamat       string    `json:"alamat"`
	TahunMasuk   int       `json:"tahun_masuk"`
	NomerOrtu    string    `json:"no_ortu"`
	NomerHP      string    `json:"no_hp"`
	Email        string    `json:"email"`
	Password     string    `json:"password"`
}

// Custom UnmarshalJSON untuk TanggalLahir
func (s *Siswa) UnmarshalJSON(data []byte) error {
	type Alias Siswa
	aux := &struct {
		TanggalLahir string `json:"tanggal_lahir"`
		*Alias
	}{
		Alias: (*Alias)(s),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Parsing tanggal lahir dari string ke time.Time
	tanggalLahir, err := time.Parse("2006-01-02", aux.TanggalLahir)
	if err != nil {
		return fmt.Errorf("format tanggal lahir harus YYYY-MM-DD")
	}
	s.TanggalLahir = tanggalLahir

	return nil
}
