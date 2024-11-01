package handlers

import (
	"GI-presensi/models"
	"github.com/gofiber/fiber/v2"
	"GI-presensi/db"
	"context"
	"log"
)

// GET data kelas
func ReadKelas(c *fiber.Ctx) error {
	rows, err := db.Pool.Query(context.Background(), "SELECT * FROM kelas")
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	defer rows.Close()

	var kelasList []models.Kelas
	for rows.Next() {
		var kelas models.Kelas
		if err := rows.Scan(&kelas.ID, &kelas.IDSekolah, &kelas.IDJurusan, &kelas.Tingkat ,&kelas.NamaKelas); err != nil{
			log.Println("Error scanning row", err)
		}
		kelasList = append(kelasList, kelas)
	}
	return c.JSON(kelasList)
}

// POST data kelas
func InsertKelas(c *fiber.Ctx) error {
	kelas := new(models.Kelas)
	if err := c.BodyParser(kelas); err != nil{
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if kelas.NamaKelas == "" || kelas.Tingkat == "" || kelas.IDSekolah == 0 || kelas.IDJurusan == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query :=`
		INSERT INTO kelas (nama_kelas, tingkat, id_sekolah, id_jurusan)
		VALUES ($1, $2, $3, $4)`
	
	_, err := db.Pool.Exec(context.Background(), query, kelas.NamaKelas, kelas.Tingkat, kelas.IDSekolah, kelas.IDJurusan)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	return c.JSON(fiber.Map{"message": "Data kelas berhasil ditambahkan"})
}

// Update data kelas
func UpdateKelas(c *fiber.Ctx) error{
	id := c.Params("id")
	kelas := new(models.Kelas)
	if err := c.BodyParser(kelas); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if kelas.NamaKelas == "" || kelas.Tingkat == "" || kelas.IDSekolah == 0 || kelas.IDJurusan == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query := `
		UPDATE kelas SET nama_kelas=$1, tingkat=$2, id_sekolah=$3, id_jurusan=$4 WHERE id=$5`
	_, err := db.Pool.Exec(context.Background(), query, kelas.NamaKelas, kelas.Tingkat, kelas.IDSekolah, kelas.IDJurusan, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data kelas berhasil diperbarui!"})
}

func DeleteKelas(c *fiber.Ctx) error{
	id := c.Params("id")
	_, err := db.Pool.Exec(context.Background(), "DELETE FROM kelas WHERE id=$1", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data kelas berhasil dihapus!"})
}