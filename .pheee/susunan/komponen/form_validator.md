# Susunan Komponen Global: Form Validation, Sanitizer & Enter-Next

- **Target File:**
  - Input Komponen: `app/components/ui/BaseInput.vue` (~95 baris)
  - Form Wrapper: `app/components/ui/FormWrapper.vue` (~65 baris)
  - Sanitizer Composable: `app/composables/useSanitizer.js` (~55 baris)
  - Enter-Next Directive: `app/directives/vEnterNext.js` (~65 baris)
- **Tanggung Jawab:**
  1. Validasi masukan dan sanitasi ketat (membersihkan/menolak tag PHP `<?php`, script JS `<script>`, event handler `onerror=`, XSS vector).
  2. Navigasi keyboard form: Saat tombol `Enter` ditekan, kursor otomatis melompat ke input berikutnya yang masih kosong tanpa perlu mengarahkan mouse.
  3. Mencegah submit dini (premature form submit) saat pengguna menekan Enter di tengah-tengah pengisian form.
  4. Desain responsif 3-Device: Mobile (<768px), Tablet (768-1023px), Desktop (≥1024px) dengan tap target min 44px.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Tag PHP atau script JS lolos ke payload API** | `sanitizeInput` & `hasMaliciousCode` | `const sanitizeInput =` | `useSanitizer.js` | Blok fungsi regex sanitizer (~25 baris) |
| **Tekan Enter tidak lompat ke input berikutnya yang kosong** | `handleKeyDown` | `const handleKeyDown = (event) =>` | `vEnterNext.js` | Blok event handler keydown Enter (~35 baris) |
| **Enter malah men-submit form padahal field belum lengkap** | `preventDefault` guard | `event.preventDefault()` | `vEnterNext.js` | Logika pencegahan submit di `handleKeyDown` (~15 baris) |
| **Pesan error validasi tidak tampil di bawah input** | `activeError` | `const activeError = computed(` | `props.error`, `isMalicious` | Blok computed `activeError` (~12 baris) |
| **Input text terpotong atau overflow di mobile screen** | Form Control responsive class | `<input` | `class="input ... min-h-[44px]"` | Blok markup input di `BaseInput.vue` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Identifikasi masalah sanitasi atau navigasi enter.
2. Buka HANYA fungsi target pada berkas terkait menggunakan pola Signature Anchor.
3. DILARANG membaca keseluruhan berkas secara utuh.
