package models

type Sekolah struct {
	ID int `json:"id"`
	NamaSekolah string `json:"nama_sekolah"`
	Alamat string `json:"alamat"`
	NPSN int `json:"npsn"`
	Jenjang int `json:"id_jenjang"`

}