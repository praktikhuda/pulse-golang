# Susunan Modul: Fullstack Manajemen CRUD Data

- **Target File Frontend:** `app/pages/admin/produk/index.vue` (~280 baris)
- **Target File Backend:** `internal/modules/produk/produk_handler.go` (~220 baris)
- **Tanggung Jawab:** Sinkronisasi end-to-end form input produk di frontend dengan REST API endpoint, validasi database, dan pembaruan tabel reaktif.

---

### 🗺️ Peta Navigasi End-to-End & Kasus Masalah (Action-to-Function Table)

| Skenario / Gejala Masalah | Lapisan Terdampak | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Form tambah produk submit dua kali (double click)** | Frontend | `handleSubmit` | `const handleSubmit = async () =>` | Blok handler form FE (~20 baris) |
| **Validasi harga negatif lolos ke database** | Backend | `ValidateProductDTO` | `func (dto *ProductDTO) Validate(` | Blok validator DTO BE (~15 baris) |
| **Respon API sukses tapi tabel FE tidak reload data** | Frontend | `fetchProducts` | `const fetchProducts = async () =>` | Blok fetcher tabel FE (~25 baris) |
| **Status code HTTP salah (`200` saat validasi gagal bukannya `400`)** | Backend | `CreateProduct` | `func (h *ProductHandler) Create(` | Blok handler response BE (~25 baris) |
| **Array data produk kosong menyebabkan FE crash** | Backend / FE | `GetProductList` | `func (h *ProductHandler) GetList(` | Blok return array `[]` BE (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Identifikasi apakah kendala berada di sisi **Frontend** atau **Backend**.
2. Cocokkan skenario masalah pada tabel di atas.
3. Buka **HANYA berkas dan rentang baris kurung kurawal fungsi yang terdampak** (FE atau BE, jangan membuka keduanya secara penuh).
