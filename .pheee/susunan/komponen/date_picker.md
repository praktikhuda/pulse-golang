# Susunan Komponen Global: DatePicker

- **Target File:** `app/components/ui/DatePicker.vue` (~75 baris)
- **Tanggung Jawab:** Input pemilihan tanggal dengan penyeragaman format ISO `YYYY-MM-DD` untuk backend, pratinjau teks format lokal bahasa Indonesia (contoh: `22 November 2026`), validasi batas tanggal minimal/maksimal, dan responsif.
- **Props Utama:** `modelValue: String`, `label: String`, `error: String`, `disabled: Boolean`, `required: Boolean`, `min: String`, `max: String`
- **Emits:** `@update:modelValue`, `@change`, `@blur`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Pratinjau tanggal bahasa Indonesia salah bulan / tahun** | `formattedDisplay` | `const formattedDisplay = computed(` | `Intl.DateTimeFormat('id-ID'` | Blok computed formatter (~15 baris) |
| **Format tanggal ter-emit bukan format ISO YYYY-MM-DD** | `handleInput` | `const handleInput = (e) =>` | `e.target.value`, `emit` | Blok fungsi `handleInput` (~10 baris) |
| **Batas tanggal min/max tidak membatasi kalender picker** | Native input attributes | `:min="min" :max="max"` | `props.min`, `props.max` | Blok markup input date (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA blok fungsi target di `DatePicker.vue`.
2. Dilarang membaca keseluruhan file.
