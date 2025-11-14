package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"GI-presensi/db"
	"GI-presensi/handlers"
	"GI-presensi/middleware"
)

var secretKey string

// Inisialisasi variabel environment
func init() {
	// Memuat variabel dari file .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Gagal memuat file .env")
	}

	// Mendapatkan SECRET_KEY dari environment variables
	secretKey = os.Getenv("SECRET_KEY")
	if secretKey == "" {
		log.Fatal("SECRET_KEY tidak ditemukan dalam file .env")
	}
}

func main() {
	// Inisialisasi koneksi ke database
	db.InitDB()
	defer db.CloseDB()

	// Inisialisasi Fiber app
	app := fiber.New()

	// Mengatur semua route API
	setupRoutes(app)

	// Menjalankan server di port 3000
	log.Fatal(app.Listen(":3000"))
}

// setupRoutes mendefinisikan semua route aplikasi dalam satu fungsi
func setupRoutes(app *fiber.App) {
	// Route API Sekolah
	app.Get("/data-sekolah", handlers.ReadSekolah)
	app.Post("/tambah-sekolah", handlers.InsertSekolah)
	app.Put("/edit-sekolah/:id", handlers.UpdateSekolah)
	app.Delete("/hapus-sekolah/:id", handlers.DeleteSekolah)

	// Route API Jurusan
	app.Get("/data-jurusan", handlers.ReadJurusan)
	app.Post("/tambah-jurusan", handlers.InsertJurusan)
	app.Put("/edit-jurusan/:id", handlers.UpdateJurusan)
	app.Delete("/hapus-jurusan/:id", handlers.DeleteJurusan)

	// Route API Kelas
	app.Get("/data-kelas", handlers.ReadKelas)
	app.Post("/tambah-kelas", handlers.InsertKelas)
	app.Put("/edit-kelas/:id", handlers.UpdateKelas)
	app.Delete("/hapus-kelas/:id", handlers.DeleteKelas)

	// Route API Siswa
	app.Get("/data-siswa", handlers.ReadSiswa)
	app.Post("/tambah-siswa", handlers.InsertSiswa)
	app.Put("/edit-siswa/:id_sekolah/:nis", handlers.UpdateSiswa)
	app.Delete("/hapus-data-siswa/:id_sekolah/:nis", handlers.DeleteSiswa)

	// Route API Tahun Ajaran
	app.Get("/data-tahun_ajaran", handlers.ReadTahunAjaran)
	app.Post("/tambah-tahun_ajaran", handlers.InsertTahunAjaran)

	// Route API Absen
	app.Get("/data-presensi", handlers.ReadDataPresensi)
	app.Post("/siswa/:id/absen-masuk", handlers.InsertDataPresensi)
	app.Put("/siswa/:id/absen-pulang", handlers.UpdateDataPresensi)

	// Route API Jadwal
	app.Get("/data-jadwal", handlers.ReadJadwal)
	app.Post("/tambah-jadwal", handlers.InsertJadwal)
	app.Put("/edit-jadwal/:id", handlers.UpdateJadwal)
	app.Delete("/hapus-jadwal/:id", handlers.DeleteJadwal)

	// Route API Role
	app.Post("/role", handlers.InsertRole)
	app.Get("/role/:id", handlers.ReadRole)

	// Route API User
	app.Post("/register", handlers.RegisterUser)
	app.Post("/login", handlers.LoginUser)

	// Route proteksi JWT
	app.Use(middleware.AuthMiddleware)
	app.Put("/user/:id", handlers.UpdateUser)
	app.Delete("/user/:id", handlers.DeleteUser)

	// Route dilindungi untuk endpoint tertentu
	app.Get("/protected-endpoint", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "Berhasil", "message": "Anda berhasil mengakses route yang diproteksi!"})
	})

	// Route API Rombel
	app.Get("/data-rombel", handlers.ReadRombel)
	app.Post("/tambah-rombel", handlers.InsertRombel)
	app.Put("/edit-rombel/:id", handlers.UpdateRombel)
	app.Delete("/hapus-rombel/:id", handlers.DeleteRombel)

	// Route API Jam Sekolah
	app.Get("/jam-sekolah", handlers.ReadAllJamSekolah)
	app.Get("/jam-sekolah/:id_sekolah", handlers.ReadJamSekolah)
	app.Post("/jam-sekolah", handlers.InsertJamSekolah)
	app.Put("/jam-sekolah/:id", handlers.UpdateJamSekolah)
	app.Delete("/jam-sekolah/:id", handlers.DeleteJamSekolah)

	// Route API Guru
	app.Post("/guru", handlers.CreateGuru)
	app.Get("/guru", handlers.ReadGuru)
	app.Put("/guru/:id", handlers.UpdateGuru)
	app.Delete("/hapus-data-guru/:id_sekolah/:nip", handlers.DeleteGuru)

	// Route API Mapel
	app.Post("/mapel", handlers.InsertMapel)
	app.Get("/mapel", handlers.ReadMapel)
	app.Get("/mapel-detail", handlers.ReadDetailMapel)
	app.Put("/mapel/:id", handlers.UpdateMapel)
	app.Delete("/mapel/:id", handlers.DeleteMapel)
}
