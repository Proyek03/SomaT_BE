# SomaT_BE — Backend REST API & Static Server

Backend layanan utama aplikasi **SomaT** yang dibangun menggunakan **Go (Golang)** dengan framework **Go Fiber v2** dan **GORM ORM**. Backend ini bertindak sebagai jembatan orkestrasi antara pengguna, database MySQL, dan microservice inferensi kecerdasan buatan (`SomaT_ML`), sekaligus menyajikan file statis antarmuka web (`SomaT_FE`).

---

## Arsitektur Aplikasi

```mermaid
flowchart LR
    FE["SomaT_FE<br/>Browser: HTML, CSS, dan JavaScript"]
    BE["SomaT_BE<br/>Go Fiber: server statis, REST API, dan JWT"]
    ML["SomaT_ML<br/>FastAPI: inferensi dan Grad-CAM"]
    DB[("MySQL<br/>users dan prediction_history")]
    Files[("Penyimpanan berkas<br/>uploads/")]

    BE -->|Halaman dan aset statis| FE
    FE -->|Login, prediksi, riwayat, dan penjelasan| BE
    BE -->|POST /predict dan POST /explain-region| ML
    ML -->|Hasil inferensi dan overlay Grad-CAM| BE
    BE -->|Baca dan tulis lewat GORM| DB
    BE -->|Simpan dan baca foto asli| Files
```

Browser berkomunikasi dengan backend Go Fiber. Backend menyajikan frontend, memverifikasi JWT, dan meneruskan permintaan inferensi ke layanan ML. MySQL menyimpan akun dan riwayat beserta alamat foto; berkas foto asli disimpan di `uploads/`.

## Alur Kerja Aplikasi

```mermaid
sequenceDiagram
    actor User as Pengguna
    participant FE as SomaT_FE
    participant BE as SomaT_BE
    participant DB as MySQL
    participant Files as uploads/
    participant ML as SomaT_ML

    User->>FE: Masuk ke akun
    FE->>BE: POST /api/auth/login
    BE->>DB: Ambil akun berdasarkan email
    BE-->>FE: JWT jika login berhasil
    User->>FE: Unggah foto daun tomat
    FE->>BE: POST /api/predict (JWT, field image)
    BE->>Files: Simpan foto asli
    BE->>ML: POST /predict (field file)
    ML-->>BE: Status, diagnosis jika didukung, dan visualisasi
    BE->>DB: Simpan hasil dan alamat foto
    BE-->>FE: Hasil prediksi dan ID riwayat
    FE-->>User: Tampilkan hasil prediksi

    opt Buka riwayat
        FE->>BE: GET /api/history atau /api/history/:id
        BE->>DB: Ambil riwayat milik pengguna
        BE-->>FE: Daftar atau detail riwayat
    end

    opt Minta Grad-CAM untuk wilayah tertentu
        FE->>BE: GET /api/predict/explain/:id?region=1
        BE->>DB: Verifikasi kepemilikan dan ambil alamat foto
        BE->>Files: Baca foto asli
        BE->>ML: POST /explain-region
        ML-->>BE: Overlay Grad-CAM
        BE-->>FE: Overlay wilayah
        FE-->>User: Tampilkan overlay Grad-CAM
    end
```

1. Pengguna masuk dan mendapat JWT, yang dikirim frontend pada setiap permintaan ke API terproteksi.
2. Saat foto diunggah, backend menyimpan foto asli, meminta inferensi ke layanan ML, lalu mencatat hasil di MySQL sebelum mengirimkannya ke frontend.
3. Pengguna dapat membuka riwayatnya atau meminta Grad-CAM untuk wilayah tertentu jika foto asli masih tersedia.

---

## Struktur Direktori

```text
SomaT_BE/
├── cmd/                        # Command line & entrypoints tambahan (jika ada)
├── config/                     # Konfigurasi aplikasi, database & CORS
│   ├── database/database.go    # Inisialisasi pool koneksi MySQL via GORM
│   ├── middleware/middleware.go # Middleware verifikasi otentikasi JWT
│   ├── config.go               # Pembacaan variabel lingkungan (.env)
│   └── cors.go                 # Aturan CORS Cross-Origin
├── controller/                 # HTTP Handler / Controller
│   ├── protected/              # Endpoint terproteksi (Prediction & History)
│   └── public/                 # Endpoint publik (Auth Register & Login)
├── migrations/                 # Migrasi skema MySQL
├── model/                      # Skema entitas database GORM (User, Prediction)
├── pkg/
│   ├── mlclient/client.go      # HTTP Client multipart komunikasi ke SomaT_ML
│   ├── password/hasher.go      # Utilitas hash kata sandi bcrypt
│   └── exception/exception.go  # Penanganan error sentral (Error Handler)
├── repository/                 # Data Access Layer / query database
├── routes/                     # Definisi rute Fiber (Auth, Predict, History)
├── uploads/                    # Direktori penyimpanan berkas citra diagnosa
├── .env                        # Konfigurasi environment lokal
├── go.mod & go.sum             # Manajemen modul Go
├── main.go                     # Titik masuk utama aplikasi (Server entrypoint)
└── README.md                   # Dokumentasi teknis
```

---

## Prasyarat & Konfigurasi

### 1. Database MySQL
Pastikan server MySQL telah aktif dan buat database:
```sql
CREATE DATABASE somat_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Sebelum menjalankan backend dengan database baru, jalankan perintah ini dari direktori `SomaT_BE` untuk membuat tabel `users` dan `prediction_history`:

```text
mysql -h 127.0.0.1 -u root -p somat_db -e "source migrations/000001_init_schema.up.sql"
```

Migrasi awal hanya membuat tabel yang belum ada. File `000001_init_schema.down.sql` menghapus kedua tabel beserta seluruh isinya.

### 2. Variabel Lingkungan (`.env`)
Sesuaikan berkas `.env` di direktori `SomaT_BE`:
```env
PORT=3000
DB_CONNECTION="root:@tcp(127.0.0.1:3306)/somat_db?charset=utf8mb4&parseTime=True&loc=Local"
JWT_SECRET="<isi-dengan-nilai-acak>"
ML_SERVICE_URL="http://127.0.0.1:8001/predict"
```

---

## Cara Menjalankan

### Mode Pengembangan
```powershell
cd SomaT_BE
go run main.go
```

### Kompilasi Biner (*Production Build*)
```powershell
go build -o somat_be.exe .
.\somat_be.exe
```
Layanan akan berjalan di `http://localhost:3000`.

---

## Daftar Endpoint API

### 1. Autentikasi Publik
* `POST /api/auth/register` — Pendaftaran akun baru (JSON: `name`, `email`, `password`).
* `POST /api/auth/login` — Autentikasi pengguna, mengembalikan JWT Bearer Token.

### 2. Diagnosa AI & Penjelasan (Memerlukan Header `Authorization: Bearer <token>`)
* `POST /api/predict` — Mengunggah citra daun tomat (`multipart/form-data`, field: `image`). Backend meneruskan citra ke `SomaT_ML` sebagai field `file`, menyimpan hasilnya di database, dan mengembalikannya ke klien.
* `GET /api/predict/explain/:id?region=1` — Meminta visualisasi Grad-CAM *on-demand* untuk helai daun tertentu pada riwayat diagnosa ID `:id`.

### 3. Riwayat Diagnosa (Memerlukan Header `Authorization: Bearer <token>`)
* `GET /api/history` — Mengambil daftar riwayat diagnosa milik pengguna yang sedang login.
* `GET /api/history/:id` — Mengambil rincian lengkap diagnosa (termasuk koordinat bounding box, metrik, dan status keandalan).
* `DELETE /api/history/:id` — Menghapus rekaman riwayat diagnosa dari database. Berkas citra tetap tersimpan di `uploads/`.

### 4. File Statis
* `GET /uploads/*` — Akses citra foto daun yang telah diunggah.
* `GET /*` — Menyajikan antarmuka pengguna Web UI `SomaT_FE` secara langsung.
