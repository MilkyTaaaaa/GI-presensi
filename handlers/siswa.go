package handlers

import (
    "context"
    "log"
    "GI-presensi/db"
    "GI-presensi/models"
    "time"
	"strconv"
    "database/sql"
    "github.com/gofiber/fiber/v2"
)

// GET data siswa
func ReadSiswa(c *fiber.Ctx) error {
    query := `
        SELECT 
            s.id_sekolah, sk.nama_sekolah AS nama_sekolah, s.id_kelas, k.nama_kelas AS nama_kelas, 
            s.nis, s.nama, s.jenis_kelamin, s.tempat_lahir, s.tanggal_lahir, 
            s.alamat, s.tahun_masuk, s.no_ortu, s.no_hp, s.password
        FROM siswa s
        LEFT JOIN sekolah sk ON s.id_sekolah = sk.id
        LEFT JOIN kelas k ON s.id_kelas = k.id;
    `
    rows, err := db.Pool.Query(context.Background(), query)
    if err != nil {
        log.Printf("Kesalahan database saat mengambil data siswa: %v\n", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan database!"})
    }
    defer rows.Close()

    // Variabel untuk menyimpan data siswa
    var siswaList []fiber.Map
    for rows.Next() {
        var siswa models.Siswa
        var namaSekolah, namaKelas sql.NullString // Menggunakan sql.NullString untuk menangani NULL
        var noOrtu, noHP, password sql.NullString    // Tambahkan sql.NullString untuk kolom lain yang mungkin NULL

        // Scan data dari database
        if err := rows.Scan(
            &siswa.IDSekolah, &namaSekolah, &siswa.IDKelas, &namaKelas,
            &siswa.NIS, &siswa.Nama, &siswa.JenisKelamin, &siswa.TempatLahir,
            &siswa.TanggalLahir, &siswa.Alamat, &siswa.TahunMasuk, 
            &noOrtu, &noHP, &password, // Menggunakan sql.NullString
        ); err != nil {
            log.Println("Kesalahan saat memindai baris:", err)
            return c.Status(500).JSON(fiber.Map{"error": "Kesalahan pemindaian baris"})
        }
        
        // Mengatasi nilai NULL dari sql.NullString
        namaSekolahStr := ""
        if namaSekolah.Valid {
            namaSekolahStr = namaSekolah.String
        }

        namaKelasStr := ""
        if namaKelas.Valid {
            namaKelasStr = namaKelas.String
        }

        noOrtuStr := ""
        if noOrtu.Valid {
            noOrtuStr = noOrtu.String
        }

        noHPStr := ""
        if noHP.Valid {
            noHPStr = noHP.String
        }

		passwordStr := ""
		if password.Valid {
			passwordStr = password.String
		}

        // Membuat map JSON manual dengan format tanggal yang diinginkan
        siswaMap := fiber.Map{
            "id_sekolah":    siswa.IDSekolah,
            "nama_sekolah":  namaSekolahStr,
            "id_kelas":      siswa.IDKelas,
            "nama_kelas":    namaKelasStr,
            "nis":           siswa.NIS,
            "nama":          siswa.Nama,
            "jenis_kelamin": siswa.JenisKelamin,
            "tempat_lahir":  siswa.TempatLahir,
            "tanggal_lahir": siswa.TanggalLahir.Format("2006-01-02"), // Format tanggal
            "alamat":        siswa.Alamat,
            "tahun_masuk":   siswa.TahunMasuk,
            "no_ortu":       noOrtuStr,
            "no_hp":         noHPStr,
            "password":      passwordStr,
        }
        siswaList = append(siswaList, siswaMap)
    }

    // Kirim data JSON
    return c.JSON(siswaList)
}

// POST data siswa (menggunakan form data)
func InsertSiswa(c *fiber.Ctx) error {
    var siswa models.Siswa

    // Mengambil data dari form-data
    idSekolah, err := strconv.Atoi(c.FormValue("id_sekolah"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "ID Sekolah harus berupa angka"})
    }
    siswa.IDSekolah = idSekolah

    nis, err := strconv.Atoi(c.FormValue("nis"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "NIS harus berupa angka"})
    }
    siswa.NIS = nis

    // Konversi id_kelas jika ada
    idKelasStr := c.FormValue("id_kelas")
    if idKelasStr != "" {
        idKelas, err := strconv.Atoi(idKelasStr)
        if err != nil {
            return c.Status(400).JSON(fiber.Map{"error": "ID Kelas harus berupa angka"})
        }
        siswa.IDKelas = &idKelas
    }

    siswa.Nama = c.FormValue("nama")
    siswa.JenisKelamin = c.FormValue("jenis_kelamin")
    siswa.TempatLahir = c.FormValue("tempat_lahir")

    // Parsing tanggal lahir
    tglLahir, err := time.Parse("2006-01-02", c.FormValue("tanggal_lahir"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Format tanggal lahir harus YYYY-MM-DD"})
    }
    siswa.TanggalLahir = tglLahir

    siswa.Alamat = c.FormValue("alamat")
    
    tahunMasuk, err := strconv.Atoi(c.FormValue("tahun_masuk"))
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Tahun Masuk harus berupa angka"})
    }
    siswa.TahunMasuk = tahunMasuk

    siswa.NomerOrtu = c.FormValue("no_ortu")
    siswa.NomerHP = c.FormValue("no_hp")
    siswa.Password = c.FormValue("password")

    // Insert data siswa ke database
    query := `
        INSERT INTO siswa (id_sekolah, id_kelas, nis, nama, jenis_kelamin, tempat_lahir, tanggal_lahir, alamat, tahun_masuk, no_ortu, no_hp, password)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
    `
    _, err = db.Pool.Exec(context.Background(), query,
        siswa.IDSekolah, siswa.IDKelas, siswa.NIS, siswa.Nama, siswa.JenisKelamin, siswa.TempatLahir, siswa.TanggalLahir, siswa.Alamat,
        siswa.TahunMasuk, siswa.NomerOrtu, siswa.NomerHP, siswa.Password,
    )
    if err != nil {
        log.Printf("Kesalahan saat menambah data siswa: %v\n", err)
        return c.Status(500).JSON(fiber.Map{"error": "Gagal menambah data siswa"})
    }

    return c.Status(201).JSON(fiber.Map{"message": "Data siswa berhasil ditambahkan"})
}


// UPDATE data siswa (menggunakan form data)
func UpdateSiswa(c *fiber.Ctx) error {
    // Ambil id_sekolah dan nis dari parameter URL
    idSekolah, err := strconv.Atoi(c.Params("id_sekolah"))
    if err != nil {
        log.Printf("Gagal parsing id_sekolah: %v", err)
        return c.Status(400).JSON(fiber.Map{"error": "ID Sekolah harus berupa angka"})
    }
    
    nis, err := strconv.Atoi(c.Params("nis"))
    if err != nil {
        log.Printf("Gagal parsing nis: %v", err)
        return c.Status(400).JSON(fiber.Map{"error": "NIS harus berupa angka"})
    }

    // Variabel untuk menyimpan data siswa
    var siswa models.Siswa
    siswa.IDSekolah = idSekolah
    siswa.NIS = nis  // Menyimpan NIS dari parameter ke struct siswa

    // Debug untuk memeriksa apakah nilai NIS tersimpan dengan benar
    log.Printf("ID Sekolah: %d, NIS: %d", siswa.IDSekolah, siswa.NIS)

    // Ambil data siswa dari form-data
    // Konversi id_kelas jika ada
    idKelasStr := c.FormValue("id_kelas")
    if idKelasStr != "" {
        idKelas, err := strconv.Atoi(idKelasStr)
        if err != nil {
            log.Printf("Gagal parsing id_kelas: %v", err)
            return c.Status(400).JSON(fiber.Map{"error": "ID Kelas harus berupa angka"})
        }
        siswa.IDKelas = &idKelas
    }

    siswa.Nama = c.FormValue("nama")
    siswa.JenisKelamin = c.FormValue("jenis_kelamin")
    siswa.TempatLahir = c.FormValue("tempat_lahir")

    // Parsing tanggal lahir
    tglLahir, err := time.Parse("2006-01-02", c.FormValue("tanggal_lahir"))
    if err != nil {
        log.Printf("Gagal parsing tanggal_lahir: %v", err)
        return c.Status(400).JSON(fiber.Map{"error": "Format tanggal lahir harus YYYY-MM-DD"})
    }
    siswa.TanggalLahir = tglLahir

    siswa.Alamat = c.FormValue("alamat")

    tahunMasukStr := c.FormValue("tahun_masuk")
    if tahunMasukStr != "" {
        tahunMasuk, err := strconv.Atoi(tahunMasukStr)
        if err != nil {
            log.Printf("Gagal parsing tahun_masuk: %v", err)
            return c.Status(400).JSON(fiber.Map{"error": "Tahun Masuk harus berupa angka"})
        }
        siswa.TahunMasuk = tahunMasuk
    }

    siswa.NomerOrtu = c.FormValue("no_ortu")
    siswa.NomerHP = c.FormValue("no_hp")
    siswa.Password = c.FormValue("password")

    // Debug untuk melihat data siswa yang akan diupdate
    log.Printf("Data siswa yang diterima: %+v", siswa)

    // Query untuk mengupdate data siswa
    query := `
        UPDATE siswa 
        SET id_kelas = $1, nama = $2, jenis_kelamin = $3, tempat_lahir = $4, 
            tanggal_lahir = $5, alamat = $6, tahun_masuk = $7, no_ortu = $8, 
            no_hp = $9, password = $10
        WHERE id_sekolah = $11 AND nis = $12;
    `
    log.Printf("Query yang akan dieksekusi: %s", query)
    log.Printf("Parameter query: id_kelas=%v, nama=%s, jenis_kelamin=%s, tempat_lahir=%s, tanggal_lahir=%v, alamat=%s, tahun_masuk=%d, no_ortu=%s, no_hp=%s, password=%s, id_sekolah=%d, nis=%d",
        siswa.IDKelas, siswa.Nama, siswa.JenisKelamin, siswa.TempatLahir, siswa.TanggalLahir, siswa.Alamat, siswa.TahunMasuk, siswa.NomerOrtu, siswa.NomerHP, siswa.Password, siswa.IDSekolah, siswa.NIS)

    // Eksekusi query
    result, err := db.Pool.Exec(
        context.Background(),
        query,
        siswa.IDKelas, siswa.Nama, siswa.JenisKelamin, siswa.TempatLahir,
        siswa.TanggalLahir, siswa.Alamat, siswa.TahunMasuk, siswa.NomerOrtu,
        siswa.NomerHP, siswa.Password, siswa.IDSekolah, siswa.NIS,
    )
    if err != nil {
        log.Printf("Kesalahan saat mengupdate data siswa: %v", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan saat mengupdate data siswa"})
    }

    // Cek apakah ada baris yang diperbarui
    rowsAffected := result.RowsAffected()
    log.Printf("Jumlah baris yang diperbarui: %d", rowsAffected)
    if rowsAffected == 0 {
        log.Printf("Tidak ada data yang diperbarui. ID Sekolah atau NIS mungkin tidak ditemukan.")
        return c.Status(404).JSON(fiber.Map{"error": "Siswa tidak ditemukan atau tidak ada perubahan pada data"})
    }

    // Berhasil diupdate
    return c.JSON(fiber.Map{"message": "Data siswa berhasil diupdate"})
}

// DELETE data siswa
func DeleteSiswa(c *fiber.Ctx) error {
    // Mengambil id_sekolah dan nis dari URL parameter
    idSekolah := c.Params("id_sekolah")
    nis := c.Params("nis")

    // Membuat query untuk menghapus data siswa berdasarkan id_sekolah dan nis
    query := `
        DELETE FROM siswa WHERE id_sekolah = $1 AND nis = $2
    `
    
    // Eksekusi query untuk menghapus siswa
    _, err := db.Pool.Exec(context.Background(), query, idSekolah, nis)
    if err != nil {
        log.Println("Kesalahan database:", err)
        return c.Status(500).JSON(fiber.Map{"error": "Kesalahan database saat menghapus siswa"})
    }

    return c.JSON(fiber.Map{"message": "Data siswa berhasil dihapus!"})
}
