package models

type Jadwal struct {
	ID         int             `json:"id"`
	NamaJadwal string          `json:"nama_jadwal"`
	Jadwal     map[string]Hari `json:"jadwal"` // Jadwal disimpan sebagai map untuk setiap hari
}

type Hari struct {
	Masuk  string `json:"masuk"`
	Pulang string `json:"pulang"`
}
