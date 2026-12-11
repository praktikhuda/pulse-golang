# Susunan Komponen Global: ConfirmModal

- **Target File:** `app/components/ui/ConfirmModal.vue` (~110 baris)
- **Tanggung Jawab:** Menyediakan modal konfirmasi tindakan destruktif (delete) atau konfirmasi penting dengan proteksi anti double-click, loading spinner, aksesibilitas Escape & backdrop close, serta responsif tri-device (Bottom Sheet di mobile, Centered Popup di tablet/desktop).
- **Props Utama:** `modelValue: Boolean`, `title: String`, `message: String`, `confirmText: String`, `cancelText: String`, `type: 'danger'|'primary'|'warning'`, `loading: Boolean`
- **Emits:** `@update:modelValue`, `@confirm`, `@cancel`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Tombol konfirmasi dapat diklik berulang kali (double submit)** | `handleConfirm` guard | `const handleConfirm =` | `props.loading` | Blok fungsi `handleConfirm` (~10 baris) |
| **Modal tidak menutup saat tombol Esc ditekan** | `handleKeyDown` | `const handleKeyDown = (e) =>` | `document.addEventListener('keydown'` | Blok listener keydown (~15 baris) |
| **Tampilan melar / tidak rapi di layar HP (Bottom Sheet)** | Layout Container Markup | `<div class="fixed inset-0` | Responsive Tailwind classes | Blok markup wrapper modal (~20 baris) |
| **Status loading tombol tidak mematikan tombol cancel** | Disabled bindings | `:disabled="loading"` | Button markup | Blok markup buttons (~15 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA fungsi target di `ConfirmModal.vue`.
2. Dilarang membaca keseluruhan file.
