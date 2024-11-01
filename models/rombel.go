package models

type Rombel struct {
    ID            int    `json:"id"`
    IDTahunAjaran int    `json:"id_tahun_ajaran"`
    IDSekolah     int    `json:"id_sekolah"`
    NamaRombel    string `json:"nama_rombel"`
    IDKelas       int    `json:"id_kelas"`
    IDJadwal      int    `json:"id_jadwal"`
    IDSiswa       int    `json:"id_siswa"`
}
