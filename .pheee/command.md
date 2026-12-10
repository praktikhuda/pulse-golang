# Agent Command Triggers & Execution Protocols (.pheee/command.md)

Batasan izin tindakan berdasarkan kata kunci prompt pengguna.

---

### 1. `init-pheee` (Inisialisasi Konteks Proyek)
- **Izin:** Pemindaian codebase untuk mengisi `.pheee/`: `structure.md`, `contracts.md`, `store_state.md`, `susunan/README.md`, catatan awal `changelog.md`.
- **Status proyek ini:** sudah diinisialisasi.

### 2. `init-ulang` (Pembaruan Rules & Protocol)
- **Izin:** Memperbarui `rules.md` dan `command.md` ke standar terbaru **tanpa** menghapus isi `susunan/`.

### 3. `test <target>` (Deterministic Test Runner)
- **Izin:** Menjalankan test terverifikasi pada target spesifik.
- **Aturan:** DILARANG menyatakan berhasil sebelum runner selesai dengan **exit code 0**.
- **Runner:** `go test -v -run <TargetName> ./...` atau `go test -v ./<paket>/...`

### 4. `build` (Verifikasi Kompilasi)
- **Izin:** `go build ./...` + `go vet ./...` + cek arsitektur binary.
- **Aturan:** Laporkan exit code sebenarnya, bukan asumsi.

### 5. `catat-rules <deskripsi>`
- **Izin:** Mempromosikan insiden teknis terakhir menjadi pasal permanen di `rules.md`.

### 6. `update-susunan`
- **Izin:** Menyegarkan `.pheee/susunan/` dan `structure.md` setelah modul/halaman baru.

### 7. `migrate` (Tambah Skema Data)
- **Izin:** Menambah berkas SQL di `internal/database/migration/` **hanya setelah** persetujuan DDL (Fase 1).
- **Aturan:** Nomor file berurutan; jangan mengubah file migrasi yang sudah pernah dijalankan.

### 8. `deploy` (Build & Rilis)
- **Izin:** Build arm64 + transfer + restart service Swarm.
- **Aturan:** Wajib snapshot/backup dulu, wajib verifikasi HTTP pasca-deploy, wajib lapor exit code nyata.

---

## Matriks Izin

| Kata kunci | Boleh tulis kode? | Boleh build? | Boleh deploy? |
|---|---|---|---|
| `analisa`, `cek`, `baca` | TIDAK | TIDAK | TIDAK |
| `buatkan`, `tambah fitur` | TIDAK (Fase 1: konsep + DDL) | TIDAK | TIDAK |
| `setuju`, `oke`, `lanjut` | YA | YA | TIDAK |
| `build`, `test` | TIDAK | YA | TIDAK |
| `deploy`, `rilis` | TIDAK | YA | YA |
| `catat-rules` | YA (hanya `.pheee/`) | TIDAK | TIDAK |
