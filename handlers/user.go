package handlers

import (
	"GI-presensi/db"
	"github.com/gofiber/fiber/v2"
	"log"
	"golang.org/x/crypto/bcrypt"
)

// RegisterUser - Mendaftarkan user baru
func RegisterUser(c *fiber.Ctx) error {
	idSekolah := c.FormValue("id_sekolah")
	idRole := c.FormValue("id_role")
	username := c.FormValue("username")
	email := c.FormValue("email")
	password := c.FormValue("password")

	// Hash password sebelum menyimpannya
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Gagal mengenkripsi password: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Kesalahan saat mengenkripsi password"})
	}

	// Query untuk menyimpan user baru ke database
	query := `INSERT INTO users (id_sekolah, id_role, username, email, password) VALUES ($1, $2, $3, $4, $5)`
	_, err = db.Pool.Exec(c.Context(), query, idSekolah, idRole, username, email, hashedPassword)
	if err != nil {
		log.Printf("Gagal mendaftarkan user: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Gagal mendaftarkan user baru"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "success", "message": "User berhasil didaftarkan"})
}

// LoginUser - Melakukan login
func LoginUser(c *fiber.Ctx) error {
	username := c.FormValue("username")
	email := c.FormValue("email")
	password := c.FormValue("password")

	var storedPassword string
	query := "SELECT password FROM users WHERE username = $1 AND email = $2"

	err := db.Pool.QueryRow(c.Context(), query, username, email).Scan(&storedPassword)
	if err != nil {
		log.Printf("Gagal menemukan user: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "error", "message": "Username atau email salah"})
	}

	// Verifikasi password
	err = bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(password))
	if err != nil {
		log.Printf("Password salah untuk user %s: %v", username, err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "error", "message": "Password salah"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "Login berhasil"})
}

// UpdateUser - Memperbarui user
func UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	idSekolah := c.FormValue("id_sekolah")
	idRole := c.FormValue("id_role")
	username := c.FormValue("username")
	email := c.FormValue("email")
	password := c.FormValue("password")

	// Hash password baru
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Gagal mengenkripsi password: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Kesalahan saat mengenkripsi password"})
	}

	// Query untuk memperbarui user di database
	query := `UPDATE users SET id_sekolah = $1, id_role = $2, username = $3, email = $4, password = $5 WHERE id = $6`
	_, err = db.Pool.Exec(c.Context(), query, idSekolah, idRole, username, email, hashedPassword, id)
	if err != nil {
		log.Printf("Gagal memperbarui user dengan ID %s: %v", id, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Gagal memperbarui user"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "User berhasil diperbarui"})
}

// DeleteUser - Menghapus user
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := db.Pool.Exec(c.Context(), "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		log.Printf("Gagal menghapus user dengan ID %s: %v", id, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "message": "Gagal menghapus user"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "message": "User berhasil dihapus"})
}
