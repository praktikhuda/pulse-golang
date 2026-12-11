# Susunan Komponen Global: StateView (4-State Visual Wrapper)

- **Target File:** `app/components/ui/StateView.vue` (~80 baris)
- **Tanggung Jawab:** Komponen pembungkus serbaguna untuk standardisasi 4-State Visual UI (Loading Skeleton, Error State + Retry button, Empty State kontekstual, dan Success/Ready State). Mengeliminasi duplikasi logika `v-if/v-else` di seluruh view dashboard dan kartu konten.
- **Props Utama:** `loading: Boolean`, `error: String|Object|null`, `empty: Boolean`, `emptyTitle: String`, `emptyMessage: String`, `skeletonRows: Number`
- **Emits:** `@retry`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Pesan error objek (Error instance) tidak ter-unwrap** | `errorMessage` helper | `const errorMessage = () =>` | `props.error`, `error.message` | Blok helper `errorMessage` (~10 baris) |
| **Tombol Coba Lagi (Retry) tidak memicu refresh data** | Retry emit button | `@click="$emit('retry')"` | `emit('retry')` | Blok markup error slot (~12 baris) |
| **Tampilan skeleton loading patah / baris tidak sesuai** | Skeleton placeholder loop | `<div v-for="n in skeletonRows"` | `props.skeletonRows` | Blok markup skeleton (~12 baris) |
| **Pesan empty state tidak kontekstual** | Empty state slots/props | `<h4 class="text-base font-semibold` | `emptyTitle`, `emptyMessage` | Blok markup empty state (~15 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA blok slot atau helper target di `StateView.vue`.
2. Dilarang membaca keseluruhan berkas.
