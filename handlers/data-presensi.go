package handlers

import (
	"GI-presensi/db"
	"GI-presensi/models"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Format waktu yang diharapkan
const timeFormat = "15:04:05"

// GET data presensi
func ReadDataPresensi(c *fiber.Ctx) error {
    query := `
        SELECT id_sekolah, waktu, id_siswa, jam_standar_datang, jam_standar_pulang, jam_datang, jam_pulang, foto 
        FROM data_presensi
    `
    rows, err := db.Pool.Query(context.Background(), query)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan database"})
    }
    defer rows.Close()

    var presensiList []map[string]interface{}
    for rows.Next() {
        var presensi models.DataPresensi
        var jamStandarDatang, jamDatang time.Time
        var jamStandarPulang, jamPulang *time.Time // Menggunakan pointer

        // Pindahkan hasil query ke variabel
        if err := rows.Scan(&presensi.IdSekolah, &presensi.Waktu, &presensi.IdSiswa, &jamStandarDatang, &jamStandarPulang, &jamDatang, &jamPulang, &presensi.Foto); err != nil {
            log.Println("Kesalahan dalam pemindaian baris:", err)
            return c.Status(500).JSON(fiber.Map{"error": "Kesalahan dalam pemindaian baris"})
        }

        // Format jam untuk menghilangkan tanggal dan hanya menampilkan waktu (HH:MM:SS)
        jamStandarDatangStr := jamStandarDatang.Format("15:04:05")
        jamDatangStr := jamDatang.Format("15:04:05")

        // Untuk jam_standar_pulang dan jam_pulang, cek apakah nilainya NULL
        var jamStandarPulangStr, jamPulangStr string
        if jamStandarPulang != nil {
            jamStandarPulangStr = jamStandarPulang.Format("15:04:05")
        }
        if jamPulang != nil {
            jamPulangStr = jamPulang.Format("15:04:05")
        }

        presensiList = append(presensiList, map[string]interface{}{
            "id":                 presensi.ID,
            "id_sekolah":         presensi.IdSekolah,
            "id_siswa":           presensi.IdSiswa,
            "waktu":              presensi.Waktu,
            "jam_standar_datang": jamStandarDatangStr,
            "jam_standar_pulang": jamStandarPulangStr, // Bisa kosong jika NULL
            "jam_datang":         jamDatangStr,
            "jam_pulang":         jamPulangStr,        // Bisa kosong jika NULL
            "foto":               presensi.Foto,
        })
    }

    return c.JSON(presensiList)
}

// POST data presensi (absen masuk)
func InsertDataPresensi(c *fiber.Ctx) error {
    // Ambil data dari form
    idSiswa := c.Params("id")
    idSekolah := c.FormValue("id_sekolah")
    jamStandarDatang := c.FormValue("jam_standar_datang")
    jamStandarPulang := c.FormValue("jam_standar_pulang") // Tambahkan jam_standar_pulang dari form-data
    jamDatang := c.FormValue("jam_datang")

    // Ambil tanggal hari ini
    today := time.Now().Format("2006-01-02") // Format tanggal hari ini sebagai string

    // Gabungkan tanggal hari ini dengan jam standar datang dari form input
    parsedJamStandarDatang, err := time.Parse("2006-01-02 15:04:05", today+" "+jamStandarDatang)
    if err != nil {
        log.Println("Kesalahan format jam_standar_datang:", err)
        return c.Status(400).JSON(fiber.Map{"error": "Format jam_standar_datang tidak valid, harus dalam format HH:MM:SS"})
    }

    // Parse jam_standar_pulang jika ada
    var parsedJamStandarPulang *time.Time
    if jamStandarPulang != "" {
        t, err := time.Parse("2006-01-02 15:04:05", today+" "+jamStandarPulang)
        if err != nil {
            log.Println("Kesalahan format jam_standar_pulang:", err)
            return c.Status(400).JSON(fiber.Map{"error": "Format jam_standar_pulang tidak valid, harus dalam format HH:MM:SS"})
        }
        parsedJamStandarPulang = &t // Assign to pointer jika berhasil parse
    }

    parsedJamDatang, err := time.Parse("2006-01-02 15:04:05", today+" "+jamDatang)
    if err != nil {
        log.Println("Kesalahan format jam_datang:", err)
        return c.Status(400).JSON(fiber.Map{"error": "Format jam_datang tidak valid, harus dalam format HH:MM:SS"})
    }

    // Ambil file foto dari form
    file, err := c.FormFile("foto")
    if err != nil {
        log.Println("Gagal mendapatkan file foto:", err)
        return c.Status(400).JSON(fiber.Map{
            "error": "Gagal mendapatkan file foto",
        })
    }

    // Menyimpan file foto ke dalam direktori
    filePath := fmt.Sprintf("./uploads/%s-%s", idSiswa, file.Filename)
    if err := c.SaveFile(file, filePath); err != nil {
        log.Println("Gagal menyimpan foto:", err)
        return c.Status(500).JSON(fiber.Map{
            "error": "Gagal menyimpan foto",
        })
    }

    // Proses data lainnya
    waktu := time.Now() // Waktu absensi

    // Insert data presensi ke database
    query := `
        INSERT INTO data_presensi (id_sekolah, waktu, id_siswa, jam_standar_datang, jam_standar_pulang, jam_datang, foto)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `
    _, err = db.Pool.Exec(context.Background(), query, idSekolah, waktu, idSiswa, parsedJamStandarDatang, parsedJamStandarPulang, parsedJamDatang, filePath)
    if err != nil {
        log.Println("Kesalahan dalam insert database:", err)
        return c.Status(500).JSON(fiber.Map{
            "error": "Kesalahan dalam memasukkan data ke database",
        })
    }

    // Cek apakah parsedJamStandarPulang bukan nil sebelum melakukan Format
    jamPulangStr := ""
    if parsedJamStandarPulang != nil {
        jamPulangStr = parsedJamStandarPulang.Format("15:04:05")
    }

    return c.JSON(fiber.Map{
        "message": "Absensi berhasil disimpan",
        "data": map[string]interface{}{
            "id_sekolah":          idSekolah,
            "id_siswa":            idSiswa,
            "waktu":               waktu,
            "jam_standar_datang":   parsedJamStandarDatang.Format("15:04:05"),
            "jam_standar_pulang":   jamPulangStr, // Gunakan string yang aman
            "jam_datang":          parsedJamDatang.Format("15:04:05"),
            "foto":                filePath,
        },
    })
}

// PUT update data presensi (absen pulang)
func UpdateDataPresensi(c *fiber.Ctx) error {
    idSiswa := c.Params("id")
    idSekolah := c.FormValue("id_sekolah")

    jamPulang := c.FormValue("jam_pulang")
    if jamPulang == "" {
        return c.Status(400).JSON(fiber.Map{
            "error": "Field jam_pulang wajib diisi",
        })
    }

    today := time.Now().Format("2006-01-02")

    parsedJamPulang, err := time.Parse("2006-01-02 15:04:05", today+" "+jamPulang)
    if err != nil {
        log.Println("Kesalahan format jam_pulang:", err)
        return c.Status(400).JSON(fiber.Map{"error": "Format jam_pulang tidak valid, harus dalam format HH:MM:SS"})
    }

    var waktu time.Time
    querySelect := `
        SELECT waktu FROM data_presensi
        WHERE id_sekolah = $1 AND id_siswa = $2
        ORDER BY waktu DESC LIMIT 1
    `
    err = db.Pool.QueryRow(context.Background(), querySelect, idSekolah, idSiswa).Scan(&waktu)
    if err != nil {
        log.Println("Kesalahan saat mencari record terakhir:", err)
        return c.Status(500).JSON(fiber.Map{
            "error": "Tidak dapat menemukan data presensi terakhir",
        })
    }

    queryUpdate := `
        UPDATE data_presensi
        SET jam_pulang = $1
        WHERE id_sekolah = $2 AND id_siswa = $3 AND waktu = $4
    `
    _, err = db.Pool.Exec(context.Background(), queryUpdate, parsedJamPulang, idSekolah, idSiswa, waktu)
    if err != nil {
        log.Println("Kesalahan dalam update database:", err)
        return c.Status(500).JSON(fiber.Map{
            "error": "Kesalahan dalam update data di database",
        })
    }

    return c.JSON(fiber.Map{
        "message": "Jam pulang berhasil diupdate",
        "data": map[string]interface{}{
            "id_siswa":   idSiswa,
            "jam_pulang": parsedJamPulang.Format("15:04:05"), // Hanya menampilkan waktu
        },
    })
}
