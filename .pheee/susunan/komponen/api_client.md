# Susunan Komponen Bersama: API Client & Envelope Interceptor (Fullstack)

- **Target File:** `app/composables/useApiClient.js` (~190 baris)
- **Tanggung Jawab:** Client HTTP sentral (ofetch/axios wrapper), injeksi otomatis Authorization Bearer Token, normalisasi respon envelope `{status, message, data, metadata}`, dan penanganan global error (401 refresh token, 500 toast).

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Header Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Request API keluar tanpa header Authorization** | `onRequestInterceptor` | `onRequest({ request, options })` | Cookie `token`, Header `Authorization` | Blok interceptor request (~20 baris) |
| **Respon API 401 tidak memicu logout / refresh token** | `onResponseError401` | `if (response.status === 401)` | `authStore.logout()` / redirect | Blok handler error 401 (~25 baris) |
| **Envelope response `{ data }` tidak terekstrak otomatis** | `unwrapEnvelope` | `const unwrapEnvelope = (res` | Payload JSON `{ status, data }` | Blok helper unwrap (~15 baris) |
| **Pesan error backend tidak muncul di UI Toast** | `handleGlobalError` | `const handleGlobalError = (error` | `useToast()` / banner alert | Blok error notifier (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan kendala interaksi client-server pada tabel di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal fungsi terkait** di `app/composables/useApiClient.js`.
