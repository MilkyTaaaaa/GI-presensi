package models

import "time"

type DataPresensi struct {
    ID               int    `json:"id"`
    IdSekolah        int    `json:"id_sekolah"`
    IdSiswa          int    `json:"id_siswa"`
    Waktu            time.Time `json:"waktu"`
    JamStandarDatang time.Time `json:"jam_standar_datang"`
    JamStandarPulang *time.Time `json:"jam_standar_pulang,omitempty"` // Optional for Insert
    JamDatang        time.Time `json:"jam_datang"`
    JamPulang        *time.Time `json:"jam_pulang,omitempty"`         // Optional for Insert
    Foto             string `json:"foto,omitempty"`               // Optional
}
