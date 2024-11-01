package models

type User struct {
    ID        int    `json:"id"`
    IdSekolah int    `json:"id_sekolah"`
    IdRole    int    `json:"id_role"`
    Username  string `json:"username"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}
