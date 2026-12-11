# Susunan Modul: Dynamic Universal Dashboard

- **Target File:** `app/pages/[...slug].vue` (~380 baris)
- **Tanggung Jawab:** Engine perutean dinamis dashboard, sinkronisasi filter antarmuka, dan orkestrasi pemanggilan data widget analitik.
- **Dependencies / Composables:**
  - `useRoute()` -> Ekstraksi parameter route URL slug dan query params
  - `useFilterStore()` (`app/stores/filter.js`) -> Manajemen state filter global
  - `useApiClient()` (`app/composables/useApiClient.js`) -> Fetcher data API upstream

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Filter default tidak muncul saat buka menu** | `initDashboardFilters` | `const initDashboardFilters = () =>` | `filterStore`, `schema` | Blok fungsi `initDashboardFilters` (~20 baris) |
| **Data widget error / kartu blank saat filter diubah** | `executeFetchWidget` | `const executeFetchWidget = async (widget` | `widgetStates`, `useApiClient` | Blok fungsi `executeFetchWidget` (~35 baris) |
| **Tombol refresh individual pada kartu widget macet** | `onRefreshWidget` | `const onRefreshWidget = (widgetId` | `executeFetchWidget` | Blok fungsi `onRefreshWidget` (~15 baris) |
| **Pindah route slug URL tidak memperbarui tampilan** | `watch(slug)` | `watch(slug,` | `schema`, `slug` | Blok watcher slug (~25 baris) |
| **Tombol reset filter tidak mengembalikan nilai awal** | `onFilterReset` | `const onFilterReset = () =>` | `filterStore` | Blok fungsi `onFilterReset` (~15 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris kasus masalah pada tabel di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal fungsi terkait** di `app/pages/[...slug].vue`.
4. DILARANG membaca keseluruhan berkas halaman.
