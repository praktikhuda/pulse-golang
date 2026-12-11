# Susunan Komponen Global: Toast Notification Center

- **Target File:**
  - Container Komponen: `app/components/ui/ToastContainer.vue` (~60 baris)
  - Composable Store: `app/composables/useToast.js` (~50 baris)
- **Tanggung Jawab:** Menyediakan notifikasi toast global untuk umpan balik instan (Success, Error, Warning, Info), auto-dismiss dengan timer, pembatasan tumpukan notifikasi (max 4 toast), dan posisi responsif (bottom-center di Mobile, top-right di Desktop).
- **Metode Composable:** `showToast({ message, type, duration })`, `success(msg)`, `error(msg)`, `warning(msg)`, `info(msg)`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Toast tidak hilang otomatis setelah durasi waktu** | `setTimeout` dismiss | `setTimeout(() => {` | `duration`, `removeToast` | Blok auto-dismiss timer di `useToast.js` (~15 baris) |
| **Tumpukan toast menumpuk berlebihan menutupi layar** | Stack limiter guard | `if (toasts.value.length >= 4)` | `toasts.value.shift()` | Blok limiter di `showToast` (~10 baris) |
| **Tombol close (X) tidak menghapus toast tertentu** | `removeToast` | `const removeToast = (id) =>` | `toasts.value.filter` | Blok fungsi `removeToast` (~8 baris) |
| **Animasi muncul/keluar toast patah atau tidak halus** | TransitionGroup wrapper | `<TransitionGroup` | Tailwind transition classes | Blok template di `ToastContainer.vue` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA fungsi target di `useToast.js` atau blok template di `ToastContainer.vue`.
2. Dilarang membaca keseluruhan berkas.
