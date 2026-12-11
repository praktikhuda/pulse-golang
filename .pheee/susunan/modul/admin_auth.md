# Susunan Modul Bisnis: Admin Auth

- **Target File:** `modules/relay/admin_auth.go` (~122 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/admin_auth.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `handleAdminLogin` | `func (s *RelayServer) handleAdminLogi...` | Blok kurung kurawal fungsi `handleAdminLogin` (~20 baris) |
| **Sesi tidak terhapus saat pengguna keluar** | `handleAdminLogout` | `func (s *RelayServer) handleAdminLogo...` | Blok kurung kurawal fungsi `handleAdminLogout` (~20 baris) |
| **Fungsi handleAdminMe mengalami kendala logika atau error saat dieksekusi** | `handleAdminMe` | `func (s *RelayServer) handleAdminMe(w...` | Blok kurung kurawal fungsi `handleAdminMe` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/admin_auth.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
