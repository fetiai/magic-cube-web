# Magic Cube Solver

## _oleh Kelompok 16_

_Magic Cube Solver adalah program yang mengimplementasikan algoritma pencarian lokal dan metaheuristik untuk menyelesaikan permasalahan optimasi pada susunan Magic Cube._
_Repository ini berisi implementasi berbagai algoritma pencarian lokal dan metaheuristik untuk menyelesaikan permasalahan Magic Cube. Algoritma yang diimplementasikan meliputi variasi Hill Climbing (dengan Steepest Ascent, Sideways Move, Random Restart, dan Stochastic), Simulated Annealing, serta Genetic Algorithm. Program ini bertujuan untuk mencari solusi optimal atau mendekati optimal dengan efisiensi waktu yang baik._

## Anggota Kelompok

1. Thalita Zahra Sutejo - **18222023**
2. Irfan Musthofa - **18222056**
3. Eleanor Cordelia - **18222059**
4. Muhammad Faiz Atharrahman - **18222063**

## Daftar Isi

- **Cara Setup dan Menjalankan Program**
- **Pembagian Kerja Anggota Kelompok**

### Cara Setup dan Menjalankan Program

Repository ini berisi **API HTTP berbasis Go + Fiber**. Antarmuka 3D berbasis
Three.js berada di repository terpisah, `magic-cube`, yang memanggil API ini.

Pastikan telah menginstall:

- **Go** (versi 1.25 atau lebih baru): https://golang.org/doc/install
- **Git**: https://git-scm.com/downloads

1. **Clone repository ini:**

   ```bash
   git clone https://github.com/fetiai/magic-cube.git
   cd magic-cube
   ```

2. **Jalankan server:**

   ```bash
   go run ./cmd/server
   ```

   Server berjalan di `http://127.0.0.1:3000`.

3. **Jalankan pengujian:**

   ```bash
   go test ./...
   go vet ./...
   ```

### Cara Menggunakan API

Pencarian dijalankan sebagai *job* di latar belakang, bukan sebagai satu
permintaan yang ditunggu sampai selesai. Steepest ascent mengevaluasi hingga
7750 tetangga per langkah dan simulated annealing dengan `cooling_rate`
mendekati 1 menjalankan puluhan ribu iterasi, sehingga menahan koneksi HTTP
selama itu tidak praktis.

1. **Kirim pekerjaan** — mengembalikan `job_id` seketika:

   ```bash
   curl -X POST http://127.0.0.1:3000/api/v1/solve \
     -H 'Content-Type: application/json' \
     -d '{
           "algorithm": "simulated_annealing",
           "objective_function": "violated_magic_sum_count",
           "seed": 42,
           "parameters": { "initial_temperature": 10000, "cooling_rate": 0.9999 }
         }'
   ```

2. **Pantau statusnya:**

   ```bash
   curl http://127.0.0.1:3000/api/v1/jobs/<job_id>
   ```

3. **Ambil hasilnya** setelah status menjadi `succeeded`:

   ```bash
   curl 'http://127.0.0.1:3000/api/v1/jobs/<job_id>/result?max_points=0'
   ```

4. **Batalkan** pekerjaan yang masih berjalan:

   ```bash
   curl -X DELETE http://127.0.0.1:3000/api/v1/jobs/<job_id>
   ```

Daftar algoritma beserta parameter dan nilai bawaannya dapat dibaca langsung
dari server:

```bash
curl http://127.0.0.1:3000/api/v1/algorithms
```

### Algoritma yang Tersedia

| Nama pada API | Parameter | Nilai bawaan |
|---|---|---|
| `steepest_ascent` | — | — |
| `sideways_move` | `max_sideways` | 10 |
| `random_restart` | `max_restart` | 10 |
| `stochastic` | `max_iteration` | 10000 |
| `simulated_annealing` | `initial_temperature`, `cooling_rate` | 10000, 0.9999 |
| `genetic` | `population`, `iteration` | 25, 10 |

Menyertakan `seed` membuat hasil pencarian dapat diulang secara persis. Jika
`seed` tidak diisi, server memilih satu dan mencantumkannya pada hasil,
sehingga pencarian tetap dapat direproduksi.

`genetic` berbeda dari lima algoritma lain: ia membangkitkan populasinya
sendiri sehingga tidak menerima `initial_state`, dan karena merupakan metode
populasi ia tidak menghasilkan urutan pertukaran yang bisa dianimasikan
(`swap_logs` bernilai `null`).

### Konfigurasi

Seluruh pengaturan dibaca dari environment variable. Nilai yang tidak valid
menghentikan server saat start, bukan diganti diam-diam dengan nilai bawaan.

| Variable | Bawaan | Keterangan |
|---|---|---|
| `MAGIC_CUBE_PORT` | `3000` | Port server |
| `MAGIC_CUBE_WORKERS` | jumlah core − 1 | Pencarian yang berjalan bersamaan |
| `MAGIC_CUBE_QUEUE_SIZE` | `64` | Batas antrean |
| `MAGIC_CUBE_JOB_TIMEOUT` | `10m` | Batas waktu satu pencarian |
| `MAGIC_CUBE_JOB_TTL` | `1h` | Lama hasil disimpan |
| `MAGIC_CUBE_MAX_JOBS` | `1000` | Batas jumlah job tersimpan |
| `MAGIC_CUBE_CORS_ORIGINS` | `https://fetiai.github.io, http://127.0.0.1:8000, http://localhost:8000` | Origin yang diizinkan |
| `MAGIC_CUBE_RATE_LIMIT` | `60` | Pengiriman per menit per IP |
| `MAGIC_CUBE_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `MAGIC_CUBE_LOG_FORMAT` | `json` | `json` atau `text` |

Endpoint operasional: `/livez`, `/readyz`, `/startupz`, dan `/metrics`.

### Menjalankan dengan Docker

```bash
docker build -t magic-cube .
docker run -p 3000:3000 magic-cube
```

## Pembagian Tugas

1. Thalita Zahra Sutejo - **18222023**

- Pengerjaan Laporan Bagian Deskripsi Persoalan
- Pengerjaan Laporan Bagian Pemilihan Objective Function
- Pengerjaan Laporan Bagian Penjelasan Implementasi 3 Algoritma Local Search (Hill-Climbing with Sideways Move, Random Restart Hill-Climbing, Stochastic Hill-Climbing)
- Pengerjaan Laporan Bagian Hasil Eksperimen dan Analisis (Bagian Analisis Perbandingan Algoritma dalam Mendekati Global Optima dan Bagian Analisis Perbandingan Hasil Pencarian Algoritma)
- Pengerjaan Bagian 3.1 Kesimpulan dan 3.2 Saran
- Pengerjaan README
- Finalisasi Laporan Tugas Besar

2. Irfan Musthofa - **18222056**

- Pembuatan Source Code Genetic Algorithm
- Finalisasi Source Code Steepest Ascent Hill-Climbing
- Finalisasi Source Code Hill-Climbing with Sideways Move
- Finalisasi Source Code Random Restart Hill-Climbing
- Finalisasi Source Code Stochastic Hill-Climbing
- Finalisasi Source Code Simulated Annealing
- Pembuatan Front-End
- Melakukan semua Testing dan Debugging
- Finalisasi Laporan Tugas Besar

3. Eleanor Cordelia - **18222059**

- Pengerjaan Laporan Bagian Deskripsi Persoalan
- Pengerjaan Laporan Bagian Pemilihan Objective Function
- Pengerjaan Laporan Bagian Penjelasan Implementasi 3 Algoritma Local Search (Steepest Ascent Hill-Climbing, Simulated Annealing, Genetic Algorithm)
- Pengerjaan Laporan Bagian Hasil Eksperimen dan Analisis (Analisis Perbandingan Durasi Pencarian Algoritma, Analisis Perbandingan Konsistensi Algoritma, Analisis Variasi Parameter pada Genetic Algorithm)
- Pengerjaan Bagian 3.2 Saran
- Pengerjaan README
- Finalisasi Laporan Tugas Besar

4. Muhammad Faiz Atharrahman - **18222063**

- Pembuatan Source Code Steepest Ascent Hill-Climbing
- Pembuatan Source Code Hill-Climbing with Sideways Move
- Pembuatan Source Code Random Restart Hill-Climbing
- Pembuatan Source Code Stochastic Hill-Climbing
- Pembuatan Source Code Simulated Annealing
- Pembuatan Visualisasi 3D
- Pembuatan Plot Grafik dan Pengisian Plot Objective Value pada Laporan
