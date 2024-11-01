package handlers

import (
    "context"
    "log"
    "strconv"
    "GI-presensi/db"
    "GI-presensi/models"
    "github.com/gofiber/fiber/v2"
)

// Fungsi untuk membaca data Rombel
func ReadRombel(c *fiber.Ctx) error {
    // Menyiapkan query tanpa filter untuk mengambil semua data di tabel "rombel"
    query := `
        SELECT id, id_tahun_ajaran, id_sekolah, nama_rombel, id_kelas, id_jadwal, id_siswa 
        FROM rombel
    `

    // Menjalankan query tanpa parameter tambahan
    rows, err := db.Pool.Query(context.Background(), query)
    if err != nil {
        log.Printf("Gagal membaca data Rombel: %v", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal membaca data Rombel"})
    }
    defer rows.Close()

    var rombelList []models.Rombel
    for rows.Next() {
        var rombel models.Rombel
        if err := rows.Scan(&rombel.ID, &rombel.IDTahunAjaran, &rombel.IDSekolah, &rombel.NamaRombel, &rombel.IDKelas, &rombel.IDJadwal, &rombel.IDSiswa); err != nil {
            log.Printf("Gagal memindai data: %v", err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memproses data Rombel"})
        }
        rombelList = append(rombelList, rombel)
    }

    // Mengembalikan data dalam bentuk JSON
    return c.JSON(rombelList)
}

// Fungsi untuk menambahkan data Rombel
func InsertRombel(c *fiber.Ctx) error {
    rombel := new(models.Rombel)

    // Ambil data dari form-data
    rombel.IDTahunAjaran, _ = strconv.Atoi(c.FormValue("id_tahun_ajaran"))
    rombel.IDSekolah, _ = strconv.Atoi(c.FormValue("id_sekolah"))
    rombel.NamaRombel = c.FormValue("nama_rombel")
    rombel.IDKelas, _ = strconv.Atoi(c.FormValue("id_kelas"))
    rombel.IDJadwal, _ = strconv.Atoi(c.FormValue("id_jadwal"))
    rombel.IDSiswa, _ = strconv.Atoi(c.FormValue("id_siswa"))

    query := `
        INSERT INTO rombel (id_tahun_ajaran, id_sekolah, nama_rombel, id_kelas, id_jadwal, id_siswa)
        VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
    `


    err := db.Pool.QueryRow(context.Background(), query, rombel.IDTahunAjaran, rombel.IDSekolah, rombel.NamaRombel, rombel.IDKelas, rombel.IDJadwal, rombel.IDSiswa).Scan(&rombel.ID)
    if err != nil {
        log.Printf("Gagal menambahkan data Rombel: %v", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menambahkan data Rombel"})
    }

    return c.Status(fiber.StatusCreated).JSON(rombel)
}

// Fungsi untuk mengupdate data Rombel
func UpdateRombel(c *fiber.Ctx) error {
    // Ambil ID dari parameter URL
    idParam := c.Params("id")
    id, err := strconv.Atoi(idParam)
    if err != nil {
        log.Printf("Gagal parsing id: %v", err)
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ID tidak valid"})
    }
    log.Printf("ID yang diterima untuk update: %d", id)

    // Ambil data dari form-data
    rombel := models.Rombel{}
    rombel.IDTahunAjaran, err = strconv.Atoi(c.FormValue("id_tahun_ajaran"))
    if err != nil {
        log.Printf("Gagal parsing id_tahun_ajaran: %v", err)
    }
    rombel.IDSekolah, err = strconv.Atoi(c.FormValue("id_sekolah"))
    if err != nil {
        log.Printf("Gagal parsing id_sekolah: %v", err)
    }
    rombel.NamaRombel = c.FormValue("nama_rombel")
    rombel.IDKelas, err = strconv.Atoi(c.FormValue("id_kelas"))
    if err != nil {
        log.Printf("Gagal parsing id_kelas: %v", err)
    }
    rombel.IDJadwal, err = strconv.Atoi(c.FormValue("id_jadwal"))
    if err != nil {
        log.Printf("Gagal parsing id_jadwal: %v", err)
    }
    rombel.IDSiswa, err = strconv.Atoi(c.FormValue("id_siswa"))
    if err != nil {
        log.Printf("Gagal parsing id_siswa: %v", err)
    }

    // Debug data yang diterima
    log.Printf("Data yang diterima dari form-data: %+v", rombel)

    // Query update
    query := `
        UPDATE rombel 
        SET id_tahun_ajaran=$1, id_sekolah=$2, nama_rombel=$3, id_kelas=$4, id_jadwal=$5, id_siswa=$6 
        WHERE id=$7
    `
    log.Printf("Query yang akan dieksekusi: %s", query)
    log.Printf("Parameter query: id_tahun_ajaran=%d, id_sekolah=%d, nama_rombel=%s, id_kelas=%d, id_jadwal=%d, id_siswa=%d, id=%d",
        rombel.IDTahunAjaran, rombel.IDSekolah, rombel.NamaRombel, rombel.IDKelas, rombel.IDJadwal, rombel.IDSiswa, id)

    // Eksekusi query
    result, err := db.Pool.Exec(context.Background(), query, rombel.IDTahunAjaran, rombel.IDSekolah, rombel.NamaRombel, rombel.IDKelas, rombel.IDJadwal, rombel.IDSiswa, id)
    if err != nil {
        log.Printf("Gagal mengupdate data Rombel: %v", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengupdate data Rombel"})
    }

    // Cek apakah ada baris yang diupdate
    rowsAffected := result.RowsAffected()
    log.Printf("Jumlah baris yang diperbarui: %d", rowsAffected)
    if rowsAffected == 0 {
        log.Printf("Tidak ada data yang diperbarui. ID mungkin tidak ditemukan: %d", id)
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Rombel tidak ditemukan atau tidak ada perubahan pada data"})
    }

    return c.JSON(fiber.Map{"message": "Rombel berhasil diperbarui"})
}
// Fungsi untuk menghapus data Rombel
func DeleteRombel(c *fiber.Ctx) error {
    id := c.Params("id")

    query := `DELETE FROM rombel WHERE id=$1`
    result, err := db.Pool.Exec(context.Background(), query, id)
    if err != nil || result.RowsAffected() == 0 {
        log.Printf("Gagal menghapus data Rombel: %v", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menghapus data Rombel"})
    }

    return c.JSON(fiber.Map{"message": "Rombel berhasil dihapus"})
}
