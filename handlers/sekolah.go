package handlers

import (
	"GI-presensi/models"
	"github.com/gofiber/fiber/v2"
	"GI-presensi/db"
	"context"
	"log"
)

// GET data sekolah
func ReadSekolah(c *fiber.Ctx) error {
	rows, err := db.Pool.Query(context.Background(), "SELECT * FROM sekolah")
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	defer rows.Close()

	var sekolahList []models.Sekolah
	for rows.Next() {
		var sekolah models.Sekolah
		if err := rows.Scan(&sekolah.ID, &sekolah.NamaSekolah, &sekolah.Alamat, &sekolah.NPSN, &sekolah.Jenjang); err != nil{
			log.Println("Error scanning row", err)
		}
		sekolahList = append(sekolahList, sekolah)
	}
	return c.JSON(sekolahList)
}

// POST data Sekolah
func InsertSekolah(c *fiber.Ctx) error {
	sekolah := new(models.Sekolah)
	if err := c.BodyParser(sekolah); err != nil{
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if sekolah.NamaSekolah == "" || sekolah.Alamat == "" || sekolah.NPSN == 0 || sekolah.Jenjang == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query :=`
		INSERT INTO sekolah (nama_sekolah, alamat, npsn, id_jenjang)
		VALUES ($1, $2, $3, $4)`
	
	_, err := db.Pool.Exec(context.Background(), query, sekolah.NamaSekolah, sekolah.Alamat, sekolah.NPSN, sekolah.Jenjang)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	return c.JSON(fiber.Map{"message": "Data sekolah berhasil ditambahkan"})
}

// Update data Sekolah
func  UpdateSekolah(c *fiber.Ctx) error{
	id := c.Params("id")
	sekolah := new(models.Sekolah)
	if err := c.BodyParser(sekolah); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
	}

	// Validasi data
	if sekolah.NamaSekolah == "" || sekolah.Alamat == "" || sekolah.NPSN == 0 || sekolah.Jenjang == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi dengan benar"})
	}

	query := `
		UPDATE sekolah SET nama_sekolah=$1, alamat=$2, npsn=$3, id_jenjang=$4 WHERE id=$5`
	_, err := db.Pool.Exec(context.Background(), query, sekolah.NamaSekolah, sekolah.Alamat, sekolah.NPSN, sekolah.Jenjang, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data sekolah berhasil diperbarui!"})
}

func DeleteSekolah(c *fiber.Ctx) error{
	id := c.Params("id")
	_, err := db.Pool.Exec(context.Background(), "DELETE FROM sekolah WHERE id=$1", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database Error!"})
	}
	return c.JSON(fiber.Map{"message": "Data sekolah berhasil dihapus!"})
}