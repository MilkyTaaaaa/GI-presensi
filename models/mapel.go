package models

// Struktur Model Mapel
type Mapel struct {
	ID            int    `json:"id"`
	NamaPelajaran string `json:"nama_pelajaran"`
	IDGuru        int    `json:"id_guru"`
	IDRombel      int    `json:"id_rombel"`
	IDJamSekolah  int    `json:"id_jam_sekolah"`
}
