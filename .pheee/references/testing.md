# Panduan Lengkap Pengujian Perangkat Lunak (Software Testing)

Dokumen ini merangkum hierarki, strategi, dan implementasi piramida pengujian (*Testing Pyramid*) untuk arsitektur Backend maupun Frontend, serta peran Test Runner deterministik dan AI dalam alur pengembangan modern.

---

## 1. Piramida Pengujian (*The Testing Pyramid*)

Piramida pengujian adalah model konseptual yang membagi strategi pengujian menjadi tiga lapisan berdasarkan cakupan, kecepatan eksekusi, dan biaya pemeliharaannya.

```text
       / \
      / E2E \         <- Paling lambat, alur menyeluruh, biaya tinggi
     /-------\
    /  Integ  \       <- Menengah, interaksi modul & sistem luar
   /-----------\
  /    Unit     \     <- Paling cepat, terisolasi, murah, jumlah terbanyak
 /---------------\
```

### Karakteristik Tiap Lapisan

| Parameter | Unit Test | Integration Test | End-to-End (E2E) Test |
| :--- | :--- | :--- | :--- |
| **Cakupan Pengujian** | 1 fungsi / modul terisolasi | Gabungan beberapa modul, DB, API | Seluruh alur sistem nyata |
| **Kecepatan** | Milidetik ($< 10$ ms) | Detik ($0.5 - 5$ s) | Relatif lama (detik hingga menit) |
| **Ketergantungan Eksternal** | Nihil (*mocking / stubbing*) | Ada (DB lokal, Redis, dummy API) | Lengkap (Browser, Auth, Backend, DB) |
| **Tingkat Kerapuhan (*Flakiness*)** | Sangat rendah | Rendah | Tinggi (bergantung pada UI/jaringan) |
| **Tujuan Utama** | Verifikasi logika kode | Verifikasi kontrak & integrasi data | Verifikasi alur skenario pengguna |

---

## 2. Perbandingan Implementasi: Backend vs Frontend

Meskipun prinsip piramida pengujian tetap sama, objek yang diuji pada Backend dan Frontend memiliki karakteristik berbeda.

### A. Backend

* **Unit Test:**
  * **Fokus:** Menguji fungsi matematika, logika bisnis, parsing data, atau validasi input murni.
  * **Ketergantungan:** Semua dependensi luar seperti koneksi database atau HTTP request digantikan dengan objek tiruan (*mock*).
  * **Tool Populer:** Pytest (Python), Go Test (Golang), JUnit (Java), Jest / Vitest (Node.js).
* **Integration Test:**
  * **Fokus:** Memastikan query database berjalan benar, migration tabel valid, atau router/endpoint HTTP menerima dan mengembalikan format status code serta payload yang sesuai.
  * **Ketergantungan:** Menggunakan database lokal (misal: Docker / Testcontainers) atau SQLite in-memory.
* **E2E Test:**
  * **Fokus:** Menguji alur API lengkap dari autentikasi token, transaksi multi-tabel, hingga pesan terkirim ke message broker (Kafka/RabbitMQ) dan worker latar belakang.
  * **Tool Populer:** Postman/Newman, Supertest, Pytest + Docker Compose.

---

### B. Frontend

* **Unit Test:**
  * **Fokus:** Menguji fungsi helper/utility murni (format mata uang, kalkulator diskon, manipulasi string) atau composables/hooks murni tanpa interaksi DOM.
  * **Lingkungan:** Node.js murni CLI.
  * **Tool Populer:** Vitest, Jest.
* **Integration Test (Component Testing):**
  * **Fokus:** Merender komponen UI ke dalam Virtual DOM, mensimulasikan interaksi pengguna (mengetik teks, mengklik tombol), memvalidasi perubahan state, dan mengecek feedback UI saat API di-*mock*. Menguji kepatuhan 4-State Visual (Loading, Error, Empty, Ready).
  * **Lingkungan:** Virtual DOM (`jsdom` atau `happy-dom`).
  * **Tool Populer:** Testing Library (`@testing-library/vue`, `@testing-library/react`), Vitest, Vue Test Utils.
* **E2E Test:**
  * **Fokus:** Membuka browser asli secara headless, melakukan navigasi URL, input form, verifikasi local storage, cookie, hingga layout CSS.
  * **Lingkungan:** Browser Chromium, Firefox, WebKit asli.
  * **Tool Populer:** Playwright, Cypress.

---

## 3. Contoh Kode Implementasi

### Studi Kasus: Fitur Validasi & Login

#### 1. Unit Test (Fungsi Helper Terisolasi)

```typescript
// utils/validator.ts
export function isValidEmail(email: string): boolean {
  const pattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return pattern.test(email);
}

// tests/unit/validator.test.ts
import { describe, it, expect } from 'vitest';
import { isValidEmail } from '@/utils/validator';

describe('isValidEmail', () => {
  it('harus mengembalikan true untuk format email yang valid', () => {
    expect(isValidEmail('pengguna@domain.com')).toBe(true);
  });

  it('harus mengembalikan false jika tidak ada simbol @', () => {
    expect(isValidEmail('penggunadomain.com')).toBe(false);
  });
});
```

#### 2. Integration / Component Test (Interaksi Komponen UI)

```typescript
// tests/integration/LoginForm.test.ts
import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/vue';
import LoginForm from '@/components/LoginForm.vue';

describe('<LoginForm />', () => {
  it('menampilkan peringatan jika tombol ditekan dengan formulir kosong', async () => {
    render(LoginForm);

    const submitButton = screen.getByRole('button', { name: /masuk/i });
    await fireEvent.click(submitButton);

    const alertMessage = await screen.findByText(/email dan password wajib diisi/i);
    expect(alertMessage).toBeDefined();
  });
});
```

#### 3. E2E Test (Alur Peramban Nyata)

```typescript
// tests/e2e/auth.spec.ts
import { test, expect } from '@playwright/test';

test('User berhasil login dan diarahkan ke halaman dashboard', async ({ page }) => {
  await page.goto('http://localhost:3000/login');

  await page.fill('input#email', 'admin@example.com');
  await page.fill('input#password', 'PasswordRahasia123');
  await page.click('button[type="submit"]');

  // Memastikan perpindahan rute dan komponen dashboard termuat
  await expect(page).toHaveURL('http://localhost:3000/dashboard');
  await expect(page.locator('h1')).toContainText('Dashboard Ringkasan');
});
```

---

## 4. Mekanisme Eksekusi: Test Runner vs AI Agent

Penting untuk memisahkan peran antara **eksekusi pengujian** dan **pembuatan kode pengujian**:

```text
+-----------------------------------------------------------------+
|                         AI AGENT                                |
| (Membantu menulis skenario, generate dummy data, mock, & test)  |
+-----------------------------------------------------------------+
                                |
                                v (Menghasilkan file .test.*)
+-----------------------------------------------------------------+
|                       TEST RUNNER                               |
| (Eksekutor deterministik kaku: Vitest, Pytest, Go Test, Playwright)|
+-----------------------------------------------------------------+
                                |
                                v (Jalankan di terminal / CI/CD)
+-----------------------------------------------------------------+
|                    VERIFIKASI HASIL: PASSED / FAILED            |
+-----------------------------------------------------------------+
```

1. **Test Runner (Penentu Kelulusan Sistem):**
   * Bekerja secara **deterministik** ($1 + 1$ harus selalu sama dengan $2$).
   * Menghentikan pipeline CI/CD jika terdapat satu *assertion error*.
   * Mengeliminasi ambiguitas dan halusinasi.

2. **AI Agent (Akselerator Penulisan):**
   * Bertindak sebagai asisten untuk menyusun *test cases*, skenario *edge cases*, *data fixture*, dan script boilerplate.
   * **Larangan Mutlak:** AI DILARANG mengklaim pengujian berhasil hanya berdasarkan inspeksi visual kode. AI wajib mengeksekusi test runner proyek dan melihat exit code aktual.

---

## 5. Otomasi Melalui CI/CD Pipeline

File konfigurasi otomatisasi (contoh: GitHub Actions) memastikan semua lapisan pengujian dieksekusi secara berurutan:

```yaml
# .github/workflows/pipeline.yml
name: Test Pipeline

on: [push, pull_request]

jobs:
  testing:
    runs-on: ubuntu-24.04
    steps:
      - name: Checkout Code
        uses: actions/checkout@v4

      - name: Setup Environment
        uses: actions/setup-node@v4
        with:
          node-version: 20

      - name: Install Dependencies
        run: npm ci

      # 1. Jalankan Unit & Component Test terlebih dahulu (cepat)
      - name: Run Unit & Integration Tests
        run: npm run test:unit

      # 2. Jalankan E2E Test jika lapisan pertama lulus
      - name: Install Playwright Browsers
        run: npx playwright install --with-deps

      - name: Run E2E Tests
        run: npm run test:e2e
```
