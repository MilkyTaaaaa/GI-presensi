package handlers

import (
	"GI-presensi/models"
	"github.com/gofiber/fiber/v2"
	"GI-presensi/db"
	"context"
	"log"
)

// GET data jurusan
func ReadJurusan(c *fiber.Ctx) error {
	rows, err := db.Pool.Query(context.Background(), "SELECT * FROM jurusan")
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	defer rows.Close()

	var jurusanList []models.Jurusan
	for rows.Next() {
		var jurusan models.Jurusan
		if err := rows.Scan(&jurusan.ID, &jurusan.NamaJurusan, &jurusan.IDSekolah); err != nil{
			log.Println("Error scanning row", err)
		}
		jurusanList = append(jurusanList, jurusan)
	}
	return c.JSON(jurusanList)
}

// POST data jurusan
func InsertJurusan(c *fiber.Ctx) error {
	jurusan := new(models.Jurusan)
	if err := c.BodyParser(jurusan); err != nil{
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if jurusan.NamaJurusan == "" || jurusan.IDSekolah == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query :=`
		INSERT INTO jurusan (nama_jurusan, id_sekolah)
		VALUES ($1, $2)`
	
	_, err := db.Pool.Exec(context.Background(), query, jurusan.NamaJurusan, jurusan.IDSekolah)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	return c.JSON(fiber.Map{"message": "Data jurusan berhasil ditambahkan"})
}

// Update data jurusan
func UpdateJurusan(c *fiber.Ctx) error{
	id := c.Params("id")
	jurusan := new(models.Jurusan)
	if err := c.BodyParser(jurusan); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if jurusan.NamaJurusan == "" || jurusan.IDSekolah == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query := `
		UPDATE jurusan SET nama_jurusan=$1, id_sekolah=$2 WHERE id=$3`
	_, err := db.Pool.Exec(context.Background(), query, jurusan.NamaJurusan, jurusan.IDSekolah, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data jurusan berhasil diperbarui!"})
}

func DeleteJurusan(c *fiber.Ctx) error{
	id := c.Params("id")
	_, err := db.Pool.Exec(context.Background(), "DELETE FROM jurusan WHERE id=$1", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data jurusan berhasil dihapus!"})
}