package handlers

import (
	"context"
	"GI-presensi/db"
	"GI-presensi/models"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// CREATE - Tambah Mapel Baru
func InsertMapel(c *fiber.Ctx) error {
	namaPelajaran := c.FormValue("nama_pelajaran")
	idGuru, _ := strconv.Atoi(c.FormValue("id_guru"))
	idRombel, _ := strconv.Atoi(c.FormValue("id_rombel"))
	idJamSekolah, _ := strconv.Atoi(c.FormValue("id_jam_sekolah"))

	if namaPelajaran == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Nama pelajaran harus diisi"})
	}

	query := `
		INSERT INTO mapel (nama_pelajaran, id_guru, id_rombel, id_jam_sekolah)
		VALUES ($1, $2, $3, $4)
	`
	_, err := db.Pool.Exec(context.Background(), query, namaPelajaran, idGuru, idRombel, idJamSekolah)
	if err != nil {
		log.Printf("Kesalahan saat menambah mapel: %v\n", err)
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menambah mapel"})
	}

	return c.JSON(fiber.Map{"message": "Data mapel berhasil ditambahkan!"})
}

// READ - Mendapatkan Semua Data Mapel
func ReadMapel(c *fiber.Ctx) error {
	query := "SELECT * FROM mapel"

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data mapel"})
	}
	defer rows.Close()

	var result []models.Mapel
	for rows.Next() {
		var mapel models.Mapel
		if err := rows.Scan(&mapel.ID, &mapel.NamaPelajaran, &mapel.IDGuru, &mapel.IDRombel, &mapel.IDJamSekolah); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal memproses data mapel"})
		}
		result = append(result, mapel)
	}

	return c.JSON(result)
}

// UPDATE - Perbarui Data Mapel
func UpdateMapel(c *fiber.Ctx) error {
	id := c.Params("id")

	namaPelajaran := c.FormValue("nama_pelajaran")
	idGuru, _ := strconv.Atoi(c.FormValue("id_guru"))
	idRombel, _ := strconv.Atoi(c.FormValue("id_rombel"))
	idJamSekolah, _ := strconv.Atoi(c.FormValue("id_jam_sekolah"))

	query := `
		UPDATE mapel
		SET nama_pelajaran = $1, id_guru = $2, id_rombel = $3, id_jam_sekolah = $4
		WHERE id = $5
	`
	_, err := db.Pool.Exec(context.Background(), query, namaPelajaran, idGuru, idRombel, idJamSekolah, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal memperbarui data mapel"})
	}

	return c.JSON(fiber.Map{"message": "Data mapel berhasil diperbarui!"})
}

// DELETE - Hapus Data Mapel
func DeleteMapel(c *fiber.Ctx) error {
	id := c.Params("id")

	query := "DELETE FROM mapel WHERE id = $1"
	_, err := db.Pool.Exec(context.Background(), query, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus data mapel"})
	}

	return c.JSON(fiber.Map{"message": "Data mapel berhasil dihapus!"})
}

// READ - Mendapatkan Data Mapel yang Lebih Detail
func ReadDetailMapel(c *fiber.Ctx) error {
	query := `
		SELECT 
			mapel.id,
			mapel.nama_pelajaran,
			guru.nama AS nama_guru,
			rombel.nama_rombel,
			jam_sekolah.hari,
			jam_sekolah.jam_sekolah
		FROM mapel
		JOIN guru ON mapel.id_guru = guru.id
		JOIN rombel ON mapel.id_rombel = rombel.id
		JOIN jam_sekolah ON mapel.id_jam_sekolah = jam_sekolah.id
	`

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data mapel detail"})
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var id int
		var namaPelajaran, namaGuru, namaRombel, hari, jamSekolah string

		if err := rows.Scan(&id, &namaPelajaran, &namaGuru, &namaRombel, &hari, &jamSekolah); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal memproses data mapel detail"})
		}

		result = append(result, fiber.Map{
			"id":              id,
			"nama_pelajaran":  namaPelajaran,
			"nama_guru":       namaGuru,
			"nama_rombel":     namaRombel,
			"hari":            hari,
			"jam_sekolah":     jamSekolah,
		})
	}

	return c.JSON(result)
}
