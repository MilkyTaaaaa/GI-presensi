package models

type Kelas struct {
	ID int `json:"id"`
	IDSekolah int `json:"id_sekolah"`
	IDJurusan int `json:"id_jurusan"`
	Tingkat string `json:"tingkat"`
	NamaKelas string `json:"nama_kelas"`
}