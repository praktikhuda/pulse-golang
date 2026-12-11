# Susunan Komponen Global: DataTable (Client & Server Side)

- **Target File:**
  - Client-side: `app/components/ui/DataTableClient.vue` (~200 baris)
  - Server-side: `app/components/ui/DataTableServer.vue` (~180 baris)
- **Tanggung Jawab:**
  1. Menampilkan data tabular terstruktur, pencarian interaktif (debounce pada server-side), pagination, dan pengurutan kolom.
  2. Menjamin tata letak responsif 3-Device: Mobile (<768px horizontal scroll guard), Tablet (768-1023px), dan Desktop (≥1024px).
  3. Memenuhi 4-State Visual UI: Loading (skeleton), Error (+ retry), Empty State kontekstual, dan Success/Ready.
- **Props Utama:** `items: Array`, `columns: Array`, `loading: Boolean`, `total: Number`, `perPage: Number`, `searchable: Boolean`, `error: String`
- **Emits:** `@update:page`, `@update:perPage`, `@update:search`, `@update:sort`, `@retry`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Pencarian input server tidak debounce / spam request** | `handleSearchInput` | `const handleSearchInput =` | `searchQuery`, `debounceTimer` | Blok fungsi search input (~15 baris) |
| **Filter pencarian client-side macet / tidak cocok** | `filteredItems` | `const filteredItems = computed(` | `props.items`, `searchQuery` | Blok computed `filteredItems` (~15 baris) |
| **Sorting kolom client-side terbalik / salah tipe data** | `sortedItems` | `const sortedItems = computed(` | `sortKey`, `sortOrder` | Blok computed `sortedItems` (~20 baris) |
| **Ganti halaman pagination tidak respon** | `changePage` & emits | `const changePage =` atau `@click="$emit('update:page'` | `currentPage`, `page`, `totalPages` | Blok navigasi pagination (~15 baris) |
| **Skeleton loading tabel tidak muncul saat fetch data** | `tableLoadingSkeleton` | `<tr v-if="loading"` | `props.loading` | Blok markup skeleton (~15 baris) |
| **Tabel meluber (overflow horizontal) di layar HP/Tablet** | `tableContainer` | `<div class="overflow-x-auto"` | Tailwind responsive wrapper | Blok markup kontainer tabel (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Saat pengguna menanyakan masalah atau meminta penyesuaian pada komponen tabel:
2. Buka **HANYA rentang kurung kurawal `{ ... }` dari fungsi target** di `DataTableClient.vue` atau `DataTableServer.vue`.
3. DILARANG membaca keseluruhan berkas kode demi efisiensi token.
