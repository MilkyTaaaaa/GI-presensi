package handlers

import (
	"context"
	"log"
	"strconv"
	"GI-presensi/db"
	//"GI-presensi/models"
	"time"

	"github.com/gofiber/fiber/v2"
)


// CREATE - Tambahkan Guru
func CreateGuru(c *fiber.Ctx) error {
    // Ambil data dari form
    idSekolah, err := strconv.Atoi(c.FormValue("id_sekolah"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID Sekolah tidak valid"})
    }

    nipStr := c.FormValue("nip")
    nip, err := strconv.Atoi(nipStr) // Konversi string ke int
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "NIP tidak valid"})
    }

    nama := c.FormValue("nama")
    jenisKelamin := c.FormValue("jenis_kelamin")
    tempatLahir := c.FormValue("tempat_lahir")

    // Parsing tanggal lahir dari string ke time.Time
    tanggalLahirStr := c.FormValue("tanggal_lahir")
    tanggalLahir, err := time.Parse("2006-01-02", tanggalLahirStr)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Format tanggal lahir harus YYYY-MM-DD"})
    }

    alamat := c.FormValue("alamat")
    noHP := c.FormValue("no_hp")
    email := c.FormValue("email")
    password := c.FormValue("password")

    // Parsing id role
    idRoleStr := c.FormValue("id_role")
    idRole, err := strconv.Atoi(idRoleStr)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID Role tidak valid"})
    }

    // Validasi input data
    if nama == "" || jenisKelamin == "" || tempatLahir == "" || alamat == "" || noHP == "" || email == "" || password == "" {
        return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
    }

    // Query untuk menambahkan guru ke database
    query := `
        INSERT INTO guru (id_sekolah, nip, nama, jenis_kelamin, tempat_lahir, tanggal_lahir, alamat, no_hp, email, password, id_role) 
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    `
    _, err = db.Pool.Exec(context.Background(), query, idSekolah, nip, nama, jenisKelamin, tempatLahir, tanggalLahir, alamat, noHP, email, password, idRole)
    if err != nil {
        log.Printf("Kesalahan database saat menambahkan guru: %v\n", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat memasukkan data ke database"})
    }

    return c.JSON(fiber.Map{"message": "Data guru berhasil ditambahkan!"})
}

// READ - Ambil Semua Data Guru dengan Nama Sekolah (Menggunakan JOIN)
func ReadGuru(c *fiber.Ctx) error {
    query := `
        SELECT 
            guru.id, 
            guru.id_sekolah, 
            sekolah.nama_sekolah, 
            guru.nip, 
            guru.nama, 
            guru.jenis_kelamin, 
            guru.tempat_lahir, 
            guru.tanggal_lahir, 
            guru.alamat, 
            guru.no_hp, 
            guru.email, 
            guru.password, 
            guru.id_role 
        FROM 
            guru 
        JOIN sekolah ON guru.id_sekolah = sekolah.id
    `

    rows, err := db.Pool.Query(context.Background(), query)
    if err != nil {
        log.Printf("Kesalahan database saat mengambil data guru: %v\n", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat mengambil data dari database"})
    }
    defer rows.Close()

    // Hasil dari query akan disimpan dalam map
    var result []map[string]interface{}
    for rows.Next() {
        var guru struct {
            ID           int       `json:"id"`
            IDSekolah    int       `json:"id_sekolah"`
            NamaSekolah  string    `json:"nama_sekolah"`
            NIP          int       `json:"nip"` // Tetap sebagai int
            Nama         string    `json:"nama"`
            JenisKelamin string    `json:"jenis_kelamin"`
            TempatLahir  string    `json:"tempat_lahir"`
            TanggalLahir time.Time `json:"tanggal_lahir"`
            Alamat       string    `json:"alamat"`
            NoHP         string    `json:"no_hp"`
            Email        string    `json:"email"`
            Password     string    `json:"password"`
            IDRole       int       `json:"id_role"`
        }

        if err := rows.Scan(&guru.ID, &guru.IDSekolah, &guru.NamaSekolah, &guru.NIP, &guru.Nama, &guru.JenisKelamin, &guru.TempatLahir, &guru.TanggalLahir, &guru.Alamat, &guru.NoHP, &guru.Email, &guru.Password, &guru.IDRole); err != nil {
            log.Printf("Kesalahan saat memindai baris guru: %v\n", err)
            return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data"})
        }

        // Konversikan NIP ke string jika diperlukan
        result = append(result, fiber.Map{
            "id":            guru.ID,
            "id_sekolah":    guru.IDSekolah,
            "nama_sekolah":  guru.NamaSekolah,
            "nip":           strconv.Itoa(guru.NIP), // Konversi int ke string
            "nama":          guru.Nama,
            "jenis_kelamin": guru.JenisKelamin,
            "tempat_lahir":  guru.TempatLahir,
            "tanggal_lahir": guru.TanggalLahir.Format("2006-01-02"),
            "alamat":        guru.Alamat,
            "no_hp":         guru.NoHP,
            "email":         guru.Email,
            "password":      guru.Password,
            "id_role":       guru.IDRole,
        })
    }

    return c.JSON(result)
}


// UPDATE - Perbarui Data Guru
func UpdateGuru(c *fiber.Ctx) error {
    id := c.Params("id")

    // Ambil data dari form
    idSekolah, err := strconv.Atoi(c.FormValue("id_sekolah"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID Sekolah tidak valid"})
    }

    nipStr := c.FormValue("nip")
    nip, err := strconv.Atoi(nipStr) // Konversi string ke int
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "NIP tidak valid"})
    }

    nama := c.FormValue("nama")
    jenisKelamin := c.FormValue("jenis_kelamin")
    tempatLahir := c.FormValue("tempat_lahir")

    // Parsing tanggal lahir dari string ke time.Time
    tanggalLahirStr := c.FormValue("tanggal_lahir")
    tanggalLahir, err := time.Parse("2006-01-02", tanggalLahirStr)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Format tanggal lahir harus YYYY-MM-DD"})
    }

    alamat := c.FormValue("alamat")
    noHP := c.FormValue("no_hp")
    email := c.FormValue("email")
    password := c.FormValue("password")

    // Parsing id role
    idRoleStr := c.FormValue("id_role")
    idRole, err := strconv.Atoi(idRoleStr)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID Role tidak valid"})
    }

    // Validasi input data
    if nama == "" || jenisKelamin == "" || tempatLahir == "" || alamat == "" || noHP == "" || email == "" || password == "" {
        return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
    }

    // Query untuk mengupdate data guru
    query := `
        UPDATE guru SET id_sekolah = $1, nip = $2, nama = $3, jenis_kelamin = $4, tempat_lahir = $5, tanggal_lahir = $6, alamat = $7, no_hp = $8, email = $9, password = $10, id_role = $11
        WHERE id = $12
    `
    _, err = db.Pool.Exec(context.Background(), query, idSekolah, nip, nama, jenisKelamin, tempatLahir, tanggalLahir, alamat, noHP, email, password, idRole, id)
    if err != nil {
        log.Printf("Kesalahan database saat memperbarui guru: %v\n", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat memperbarui data guru"})
    }

    return c.JSON(fiber.Map{"message": "Data guru berhasil diperbarui!"})
}


// DELETE - Hapus Data Guru Berdasarkan id_sekolah dan NIP dari URL Parameter
func DeleteGuru(c *fiber.Ctx) error {
	// Mendapatkan id_sekolah dan nip dari URL params
	idSekolahStr := c.Params("id_sekolah")
	nipStr := c.Params("nip")

	// Mengonversi ke tipe data yang sesuai
	idSekolah, err := strconv.Atoi(idSekolahStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID sekolah tidak valid"})
	}

	nip, err := strconv.Atoi(nipStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "NIP tidak valid"})
	}

	// Query untuk menghapus data guru berdasarkan id_sekolah dan NIP
	query := `DELETE FROM guru WHERE id_sekolah = $1 AND nip = $2`
	_, err = db.Pool.Exec(context.Background(), query, idSekolah, nip)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat menghapus data guru"})
	}

	return c.JSON(fiber.Map{"message": "Data guru berhasil dihapus!"})
}
