package handlers

import (
	"context"
	"log"
	"GI-presensi/db"
	//"GI-presensi/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// INSERT data jam sekolah (menggunakan form data)
func InsertJamSekolah(c *fiber.Ctx) error {
	// Parsing form data
	idSekolah, err := strconv.Atoi(c.FormValue("id_sekolah"))
	if err != nil {
		log.Printf("Gagal parsing id_sekolah: %v\n", err)
		return c.Status(400).JSON(fiber.Map{"error": "ID sekolah tidak valid"})
	}

	idRombel, err := strconv.Atoi(c.FormValue("id_rombel"))
	if err != nil {
		log.Printf("Gagal parsing id_rombel: %v\n", err)
		return c.Status(400).JSON(fiber.Map{"error": "ID rombel tidak valid"})
	}

	hari := c.FormValue("hari")
	jamSekolah := c.FormValue("jam_sekolah")

	// Validasi input form
	if hari == "" || jamSekolah == "" {
		log.Printf("Data input tidak lengkap")
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi"})
	}

	// Insert ke database
	query := `
		INSERT INTO jam_sekolah (id_sekolah, id_rombel, hari, jam_sekolah) 
		VALUES ($1, $2, $3, $4)
	`
	_, err = db.Pool.Exec(context.Background(), query, idSekolah, idRombel, hari, jamSekolah)
	if err != nil {
		log.Printf("Kesalahan database saat menambahkan jam_sekolah: %v\n", err)
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat memasukkan data ke database"})
	}

	return c.JSON(fiber.Map{"message": "Data jam sekolah berhasil ditambahkan!"})
}

// UPDATE data jam sekolah (menggunakan form data)
func UpdateJamSekolah(c *fiber.Ctx) error {
	id := c.Params("id")

	// Parsing form data
	idSekolah, err := strconv.Atoi(c.FormValue("id_sekolah"))
	if err != nil {
		log.Printf("Gagal parsing id_sekolah: %v\n", err)
		return c.Status(400).JSON(fiber.Map{"error": "ID sekolah tidak valid"})
	}

	idRombel, err := strconv.Atoi(c.FormValue("id_rombel"))
	if err != nil {
		log.Printf("Gagal parsing id_rombel: %v\n", err)
		return c.Status(400).JSON(fiber.Map{"error": "ID rombel tidak valid"})
	}

	hari := c.FormValue("hari")
	jamSekolah := c.FormValue("jam_sekolah")

	// Validasi input form
	if hari == "" || jamSekolah == "" {
		log.Printf("Data input tidak lengkap")
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi"})
	}

	// Update ke database
	query := `
		UPDATE jam_sekolah 
		SET id_sekolah = $1, id_rombel = $2, hari = $3, jam_sekolah = $4 
		WHERE id = $5
	`
	_, err = db.Pool.Exec(context.Background(), query, idSekolah, idRombel, hari, jamSekolah, id)
	if err != nil {
		log.Printf("Kesalahan database saat memperbarui jam_sekolah dengan id %s: %v\n", id, err)
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat memperbarui data di database"})
	}

	return c.JSON(fiber.Map{"message": "Data jam sekolah berhasil diperbarui!"})
}

// DELETE data jam sekolah
func DeleteJamSekolah(c *fiber.Ctx) error {
	id := c.Params("id")

	// Delete dari database
	query := `DELETE FROM jam_sekolah WHERE id = $1`
	_, err := db.Pool.Exec(context.Background(), query, id)
	if err != nil {
		log.Printf("Kesalahan database saat menghapus jam_sekolah dengan id %s: %v\n", id, err)
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat menghapus data dari database"})
	}

	return c.JSON(fiber.Map{"message": "Data jam sekolah berhasil dihapus!"})
}

// READ semua data jam sekolah dengan join id dan nama sekolah serta rombel
func ReadAllJamSekolah(c *fiber.Ctx) error {
	query := `
        SELECT 
            jam_sekolah.id, 
            jam_sekolah.id_sekolah,
            sekolah.nama_sekolah, 
            jam_sekolah.id_rombel,
            rombel.nama_rombel, 
            jam_sekolah.hari, 
            jam_sekolah.jam_sekolah
        FROM 
            jam_sekolah
        JOIN 
            sekolah ON jam_sekolah.id_sekolah = sekolah.id
        JOIN 
            rombel ON jam_sekolah.id_rombel = rombel.id
    `

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		log.Printf("Kesalahan database saat mengambil data jam_sekolah: %v\n", err)
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat mengambil data dari database"})
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var jamSekolah struct {
			ID           int    `json:"id"`
			IDSekolah    int    `json:"id_sekolah"`
			NamaSekolah  string `json:"nama_sekolah"`
			IDRombel     int    `json:"id_rombel"`
			NamaRombel   string `json:"nama_rombel"`
			Hari         string `json:"hari"`
			JamSekolah   string `json:"jam_sekolah"`
		}

		if err := rows.Scan(&jamSekolah.ID, &jamSekolah.IDSekolah, &jamSekolah.NamaSekolah, &jamSekolah.IDRombel, &jamSekolah.NamaRombel, &jamSekolah.Hari, &jamSekolah.JamSekolah); err != nil {
			log.Printf("Kesalahan saat membaca data jam_sekolah: %v\n", err)
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data"})
		}

		result = append(result, fiber.Map{
			"id":           jamSekolah.ID,
			"id_sekolah":   jamSekolah.IDSekolah,
			"nama_sekolah": jamSekolah.NamaSekolah,
			"id_rombel":    jamSekolah.IDRombel,
			"nama_rombel":  jamSekolah.NamaRombel,
			"hari":         jamSekolah.Hari,
			"jam_sekolah":  jamSekolah.JamSekolah,
		})
	}

	return c.JSON(result)
}

// READ data jam sekolah berdasarkan id_sekolah, dengan join id dan nama sekolah serta rombel
func ReadJamSekolah(c *fiber.Ctx) error {
	idSekolah := c.Params("id_sekolah")

	query := `
        SELECT 
            jam_sekolah.id, 
            jam_sekolah.id_sekolah,
            sekolah.nama_sekolah, 
            jam_sekolah.id_rombel,
            rombel.nama_rombel, 
            jam_sekolah.hari, 
            jam_sekolah.jam_sekolah
        FROM 
            jam_sekolah
        JOIN 
            sekolah ON jam_sekolah.id_sekolah = sekolah.id
        JOIN 
            rombel ON jam_sekolah.id_rombel = rombel.id
        WHERE 
            jam_sekolah.id_sekolah = $1
    `

	rows, err := db.Pool.Query(context.Background(), query, idSekolah)
	if err != nil {
		log.Printf("Kesalahan database saat mengambil data jam_sekolah dengan id_sekolah %s: %v\n", idSekolah, err)
		return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat mengambil data dari database"})
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var jamSekolah struct {
			ID           int    `json:"id"`
			IDSekolah    int    `json:"id_sekolah"`
			NamaSekolah  string `json:"nama_sekolah"`
			IDRombel     int    `json:"id_rombel"`
			NamaRombel   string `json:"nama_rombel"`
			Hari         string `json:"hari"`
			JamSekolah   string `json:"jam_sekolah"`
		}

		if err := rows.Scan(&jamSekolah.ID, &jamSekolah.IDSekolah, &jamSekolah.NamaSekolah, &jamSekolah.IDRombel, &jamSekolah.NamaRombel, &jamSekolah.Hari, &jamSekolah.JamSekolah); err != nil {
			log.Printf("Kesalahan saat membaca data jam_sekolah: %v\n", err)
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data"})
		}

		result = append(result, fiber.Map{
			"id":           jamSekolah.ID,
			"id_sekolah":   jamSekolah.IDSekolah,
			"nama_sekolah": jamSekolah.NamaSekolah,
			"id_rombel":    jamSekolah.IDRombel,
			"nama_rombel":  jamSekolah.NamaRombel,
			"hari":         jamSekolah.Hari,
			"jam_sekolah":  jamSekolah.JamSekolah,
		})
	}

	return c.JSON(result)
}