## Menjalankan secara lokal

Siapkan Go 1.27.3, Node.js 22.23.2 dengan npm, dan Docker Compose. Jalankan perintah dari root proyek.

### 1. Database dan backend

```sh
cd backend
cp -n .env.example .env
```

Gunakan `APP_PORT=3000` agar sesuai dengan proxy frontend. Jika memakai volume lama, gunakan kredensial database yang sudah ada.

```sh
docker compose up -d postgres
docker compose ps
```

Compose hanya menjalankan PostgreSQL. Skrip `migrations/001_create_persons.sql` membuat tabel `persons` otomatis saat volume pertama kali diinisialisasi. Setelah status PostgreSQL `healthy`, jalankan:

```sh
go run .
```

### 2. Frontend

Buka terminal kedua dari root proyek:

```sh
cd frontend
npm ci
npm run dev
```

Buka alamat yang ditampilkan Vite, masukkan `CUT MINI 28 BANDA ACEH`, lalu klik **Simpan**. Jika berhasil, halaman menampilkan ID dan hasil parsing.
