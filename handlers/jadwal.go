package handlers

import (
	"GI-presensi/db"
	"GI-presensi/models"
	"context"
	"encoding/json" // Tambahkan ini
	"log"

	"github.com/gofiber/fiber/v2"
)

func ReadJadwal(c *fiber.Ctx) error {
	query := `SELECT id, nama_jadwal, jadwal FROM jadwal`
	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	defer rows.Close()

	var jadwalList []models.Jadwal
	for rows.Next() {
		var jadwal models.Jadwal
		var jadwalJSON string

		// Scan ke dalam jadwal struct, jadwal akan disimpan sebagai string (JSON)
		if err := rows.Scan(&jadwal.ID, &jadwal.NamaJadwal, &jadwalJSON); err != nil {
			log.Println("Kesalahan dalam scanning:", err)
			return c.Status(500).JSON(fiber.Map{"error": "Error scanning row"})
		}

		// Unmarshal JSON dari kolom 'jadwal' ke dalam struct Jadwal
		if err := json.Unmarshal([]byte(jadwalJSON), &jadwal.Jadwal); err != nil {
			log.Println("Kesalahan parsing JSON:", err)
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing JSON"})
		}

		jadwalList = append(jadwalList, jadwal)
	}

	return c.JSON(jadwalList)
}

func InsertJadwal(c *fiber.Ctx) error {
	jadwal := new(models.Jadwal)

	// Parsing body JSON ke struct Jadwal
	if err := c.BodyParser(jadwal); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Konversi struct Jadwal ke JSON string untuk disimpan di kolom 'jadwal'
	jadwalJSON, err := json.Marshal(jadwal.Jadwal)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal memproses data jadwal"})
	}

	// Insert data ke database
	query := `INSERT INTO jadwal (nama_jadwal, jadwal) VALUES ($1, $2)`
	_, err = db.Pool.Exec(context.Background(), query, jadwal.NamaJadwal, string(jadwalJSON))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}

	return c.JSON(fiber.Map{"message": "Jadwal berhasil ditambahkan"})
}

func UpdateJadwal(c *fiber.Ctx) error {
	id := c.Params("id")
	jadwal := new(models.Jadwal)

	// Parsing body JSON ke struct Jadwal
	if err := c.BodyParser(jadwal); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Konversi struct Jadwal ke JSON string
	jadwalJSON, err := json.Marshal(jadwal.Jadwal)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal memproses data jadwal"})
	}

	// Update data di database
	query := `UPDATE jadwal SET nama_jadwal=$1, jadwal=$2 WHERE id=$3`
	_, err = db.Pool.Exec(context.Background(), query, jadwal.NamaJadwal, string(jadwalJSON), id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}

	return c.JSON(fiber.Map{"message": "Jadwal berhasil diperbarui"})
}

func DeleteJadwal(c *fiber.Ctx) error {
	id := c.Params("id")

	// Hapus data dari database
	query := `DELETE FROM jadwal WHERE id=$1`
	_, err := db.Pool.Exec(context.Background(), query, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}

	return c.JSON(fiber.Map{"message": "Jadwal berhasil dihapus"})
}
