package handlers

import (
	"GI-presensi/db"
	"github.com/gofiber/fiber/v2"
	"log"
)

// POST Role
func InsertRole(c *fiber.Ctx) error {
	// Ambil nama role dari form data
	name := c.FormValue("name")

	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "error", "message": "Nama role tidak boleh kosong"})
	}

	// Query untuk menambahkan role ke database
	query := "INSERT INTO role (name) VALUES ($1)"
	_, err := db.Pool.Exec(c.Context(), query, name)
	if err != nil {
		log.Printf("Gagal menambahkan role: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Gagal menambahkan role"})
	}

	return c.JSON(fiber.Map{"status": "success", "message": "Role berhasil ditambahkan"})
}

// GET data role
func ReadRole(c *fiber.Ctx) error {
	id := c.Params("id")

	var name string
	query := "SELECT name FROM role WHERE id = $1"

	err := db.Pool.QueryRow(c.Context(), query, id).Scan(&name)
	if err != nil {
		log.Printf("Gagal mengambil role dengan ID %s: %v", id, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Gagal mengambil role"})
	}

	return c.JSON(fiber.Map{"status": "success", "role": fiber.Map{"id": id, "name": name}})
}
