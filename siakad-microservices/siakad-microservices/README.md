# SIAKAD Backend Microservices (Hexagonal Architecture)

Proyek ini merupakan refactoring arsitektur backend SIAKAD dari Monolith menjadi Microservices independen menggunakan Go, Gin Framework, PostgreSQL, dan Docker Compose.

## Modul & Service
1. **Akademik Service (Port Host: 8081)**: Single source of truth data Mahasiswa & Nilai. Terhubung ke PostgreSQL.
2. **Rekap Service (Port Host: 8082)**: Service analitis tanpa database. Memanggil Akademik Service via HTTP REST sinkron.

---

## 🚀 Cara Menjalankan Ekosistem

Cukup jalankan perintah tunggal berikut dari root direktori:

```bash
docker compose up --build