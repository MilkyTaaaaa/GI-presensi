package models

type JamSekolah struct {
    ID         int    `json:"id"`
    IDSekolah  int    `json:"id_sekolah"`
    IDRombel   int    `json:"id_rombel"`
    Hari       string `json:"hari"`
    JamSekolah string `json:"jam_sekolah"`
}