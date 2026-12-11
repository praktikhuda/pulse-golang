# Susunan Komponen Global: SelectSearch (Client & Server)

- **Target File:**
  - Client-side: `app/components/ui/SelectSearchClient.vue` (~140 baris)
  - Server-side: `app/components/ui/SelectSearchServer.vue` (~150 baris)
- **Tanggung Jawab:** Menyediakan pemilihan opsi pencarian interaktif (combobox) baik dari kumpulan data lokal (client-side) maupun pencarian async berbasis API ke server (server-side) dengan debounce, keyboard accessible, dan mobile touch target aman (min 44px).
- **Props Utama:** `modelValue`, `options: Array`, `placeholder: String`, `label: String`, `error: String`, `loading: Boolean`, `clearable: Boolean`
- **Emits:** `@update:modelValue`, `@change`, `@search` (khusus server-side)

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Ketik pencarian server tidak debounce / spam request** | `handleSearchInput` | `const handleSearchInput =` | `searchQuery`, `debounceTimer` | Blok fungsi `handleSearchInput` (~15 baris) |
| **Opsi lokal tidak terfilter saat user mengetik** | `filteredOptions` | `const filteredOptions = computed(` | `normalizedOptions`, `searchQuery` | Blok computed `filteredOptions` (~10 baris) |
| **Dropdown tidak menutup saat klik di luar area** | `handleClickOutside` | `const handleClickOutside =` | `containerRef`, `isOpen` | Blok listener event click (~15 baris) |
| **Label opsi terpilih tidak muncul / undefined** | `selectedLabel` | `const selectedLabel = computed(` | `props.modelValue`, `options` | Blok computed `selectedLabel` (~10 baris) |
| **Tombol Clear (X) tidak mereset nilai model** | `clearSelection` | `const clearSelection =` | `modelValue`, `emit` | Blok fungsi `clearSelection` (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Saat terjadi kendala pada komponen dropdown pencarian:
2. Buka **HANYA rentang kurung kurawal `{ ... }` dari fungsi target** di `SelectSearchClient.vue` atau `SelectSearchServer.vue`.
3. DILARANG membaca keseluruhan berkas di luar fungsi target.
