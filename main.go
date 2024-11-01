package main

import (
	"GI-presensi/db"       // Mengimpor koneksi database
	"GI-presensi/handlers"  // Mengimpor handler API
	"github.com/gofiber/fiber/v2"
	"log"
)

func main() {
	// Inisialisasi koneksi ke database
	db.InitDB()
	defer db.CloseDB()

	// Inisialisasi Fiber app
	app := fiber.New()

	// Route untuk API Sekolah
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
	
	// Route API Tahun ajaran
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
	app.Put("/user/:id", handlers.UpdateUser)     
	app.Delete("/user/:id", handlers.DeleteUser)   

	// Route untuk Rombel
    app.Get("/data-rombel", handlers.ReadRombel)
    app.Post("/tambah-rombel", handlers.InsertRombel)
    app.Put("/edit-rombel/:id", handlers.UpdateRombel)
    app.Delete("/hapus-rombel/:id", handlers.DeleteRombel)

	// Route untuk jam sekolah
	app.Get("/jam-sekolah", handlers.ReadAllJamSekolah)              // Menampilkan semua data jam sekolah
	app.Get("/jam-sekolah/:id_sekolah", handlers.ReadJamSekolah)      // Menampilkan data jam sekolah berdasarkan id_sekolah
	app.Post("/jam-sekolah", handlers.InsertJamSekolah)               // Menambahkan data jam sekolah
	app.Put("/jam-sekolah/:id", handlers.UpdateJamSekolah)            // Mengupdate data jam sekolah berdasarkan id
	app.Delete("/jam-sekolah/:id", handlers.DeleteJamSekolah)         // Menghapus data jam sekolah berdasarkan id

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
	

	// Menjalankan server di port 3000
	log.Fatal(app.Listen(":3000"))
}
