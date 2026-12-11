# Susunan Komponen Global: FileUpload

- **Target File:** `app/components/ui/FileUpload.vue` (~150 baris)
- **Tanggung Jawab:** Mengelola unggahan berkas dengan validasi ekstensi berbahaya (anti shell/PHP script), pembatasan ukuran file (client-side limit), pratinjau instan (*instant thumbnail preview*), serta drag-and-drop yang adaptif.
- **Props Utama:** `modelValue: File|Array`, `label: String`, `accept: String`, `maxSizeMb: Number`, `multiple: Boolean`, `disabled: Boolean`, `error: String`
- **Emits:** `@update:modelValue`, `@change`, `@error`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **File berbahaya (.php, .sh, .exe) lolos validasi** | `validateAndProcessFile` | `const blockedExtensions =` | `blockedExtensions`, `ext` | Blok validasi ekstensi & guard (~25 baris) |
| **File melebihi batas MB tidak menampilkan pesan error** | Size checking guard | `if (file.size > maxBytes)` | `props.maxSizeMb`, `localError` | Blok validasi ukuran file (~15 baris) |
| **Pratinjau gambar thumbnail tidak muncul / memory leak** | `URL.createObjectURL` | `previewUrl.value = URL.createObjectURL(` | `previewUrl`, `file.type` | Blok image preview (~15 baris) |
| **Drag and drop tidak bereaksi saat file dilepaskan** | `handleDrop` | `const handleDrop = (e) =>` | `e.dataTransfer.files`, `isDragging` | Blok handler drag drop (~20 baris) |
| **Tombol Hapus File tidak mereset input file asli** | `clearFile` | `const clearFile = () =>` | `fileInputRef.value.value = ''` | Blok fungsi `clearFile` (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA blok fungsi target di `FileUpload.vue`.
2. Dilarang membaca keseluruhan file.
