# Coding Mistakes & Anti-Patterns Dataset

Dataset rekaman kesalahan teknis, bug, dan insiden pemborosan token yang pernah terjadi di proyek ini. Berkas ini HANYA dibaca saat pengguna memanggil perintah `review-kesalahan` atau `catat-rules` demi menjaga konsumsi token tetap nol pada percakapan rutin.

---

### [ERR-TEMPLATE-01] Pembacaan Berkas Penuh Tanpa Identifier
- **Kategori:** Token Management
- **Pola Salah (Anti-Pattern):** Agen membaca 500 baris kode sumber dari baris pertama sampai akhir untuk memperbaiki bug kecil.
- **Solusi Bersih (Clean Pattern):** Memeriksa `.pheee/susunan/README.md`, menemukan fungsi target pada Action-to-Function Table, lalu membuka HANYA rentang kurung kurawal `{ ... }` fungsi target.
- **Aturan Pencegahan:** Dilarang keras melakukan full-file read pada berkas kode sumber; wajib gunakan Surgical Read berbasis Signature Anchor.

---

<!-- Entri kesalahan baru akan otomatis di-append di bawah ini oleh AI saat terjadi perbaikan bug -->
