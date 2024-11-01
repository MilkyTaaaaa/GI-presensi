package handlers

import (
	"GI-presensi/models"
	"github.com/gofiber/fiber/v2"
	"GI-presensi/db"
	"context"
	"log"
)

// GET data tahun ajaran
func ReadTahunAjaran(c *fiber.Ctx) error {
	rows, err := db.Pool.Query(context.Background(), "SELECT * FROM tahun_ajaran")
	if err != nil{
		return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
	}
	defer rows.Close()

	var tahunajaranList []models.TahunAjaran
	for rows.Next() {
		var tahunajaran models.TahunAjaran
		if err := rows.Scan(&tahunajaran.ID, &tahunajaran.TahunAjaran); err != nil{
			log.Println("Error scanning row", err)
		}
		tahunajaranList = append(tahunajaranList, tahunajaran)
	}
	return c.JSON(tahunajaranList)
}

// POST data tahun ajaran
func InsertTahunAjaran(c *fiber.Ctx) error {
    tahunajaran := new(models.TahunAjaran)
    if err := c.BodyParser(tahunajaran); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Gagal parsing JSON"})
    }

    // Validasi data
    if tahunajaran.TahunAjaran == "" {
        return c.Status(400).JSON(fiber.Map{"error": "Field harus diisi dengan benar"})
    }

    query := `
        INSERT INTO tahun_ajaran (tahun_ajaran)
        VALUES ($1) RETURNING id` 
    err := db.Pool.QueryRow(context.Background(), query, tahunajaran.TahunAjaran).Scan(&tahunajaran.ID)
    if err != nil {
        log.Println("Error saat menyimpan data ke database:", err)
        return c.Status(500).JSON(fiber.Map{"error": "Database error!"})
    }

    return c.JSON(fiber.Map{
        "message": "Tahun ajaran berhasil ditambahkan",
        "id":      tahunajaran.ID,
    })
}
