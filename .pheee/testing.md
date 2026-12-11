# Alur Pengujian Proyek (Project Testing Workflow)

Dokumen ini mendefinisikan konfigurasi lingkungan, alur berjenjang 3 tahapan pengujian (*The Testing Pyramid*), dan catatan verifikasi deterministik khusus untuk proyek ini.

---

## 1. Konfigurasi Lingkungan Pengujian Proyek

Setiap proyek memiliki tumpukan teknologi (*tech stack*) dan perkakas pengujian yang unik. Konfigurasi untuk workspace saat ini:

| Parameter | Konfigurasi Proyek Ini |
| :--- | :--- |
| **Stack Utama** | Ekosistem Antigravity & Protokol `.pheee/` |
| **Test Runner Unit** | Shell & Script Verification (`bash / node`) |
| **Test Runner Integration** | Schema & Blueprint Validator |
| **Test Runner E2E** | Workflow Sync & Verification (`sync-to-gemini.sh`) |
| **Test Environment** | Ubuntu 24.04 (WSL) / Windows 11 |
| **Database Mock / Test** | N/A (Config & Protocol Workspace) |

---

## 2. Alur 3 Tahapan Pengujian (*The 3-Stage Testing Workflow*)

Pengujian pada proyek ini wajib mengikuti hierarki 3 tahapan pengujian deterministik:

```text
       / \
      /   \       Tahap 3: End-to-End (E2E) Test (Sync & Integrasi Penuh Sistem)
     /     \      - Verifikasi sinkronisasi global (~/.gemini/) & integritas lintas platform
    /-------\
   /         \    Tahap 2: Integration & Component Test (Validasi Kontrak & Schema)
  /           \   - Integritas template, Action-to-Function Table, dan JSON schema
 /-------------\
/               \ Tahap 1: Unit Test (Logika Murni & Sintaks)
/-----------------\ - Validasi sintaks Bash, YAML frontmatter skill, dan integritas Markdown
```

### Tahap 1: Unit Test (Sintaks & Validasi Dokumen)
* **Tujuan:** Memvalidasi format YAML frontmatter pada seluruh `SKILL.md`, sintaks shell script (`bash -n sync-to-gemini.sh`), dan format berkas subagent.
* **Perintah Eksekusi:**
  ```bash
  bash -n sync-to-gemini.sh
  ```
* **Syarat Kelulusan:** 0 syntax error, 0 trailing unclosed blocks.

### Tahap 2: Integration Test (Integritas Template & Kontrak Protokol)
* **Tujuan:** Memastikan seluruh berkas master template di `skills/auto-agents-protocol/templates/.pheee/` lengkap dan sinkron dengan `.pheee/` aktif.
* **Perintah Eksekusi:**
  ```bash
  diff -qr skills/auto-agents-protocol/templates/.pheee/ .pheee/
  ```
* **Syarat Kelulusan:** Tidak ada berkas esensial yang hilang antara template dan target operasional.

### Tahap 3: End-to-End (E2E) Test (Sinkronisasi Global & Verifikasi Runtime)
* **Tujuan:** Menjalankan script sinkronisasi ke global `.gemini` dan memverifikasi keberadaan seluruh skill serta agent di direktori target WSL dan Windows.
* **Perintah Eksekusi:**
  ```bash
  bash sync-to-gemini.sh
  ```
* **Syarat Kelulusan:** Exit code 0, semua direktori target terisi penuh tanpa kegagalan izin.

---

## 3. Pemetaan Kamus Perintah `test <target>`

Gunakan pemetaan perintah berikut saat AI atau pengembang mengeksekusi perintah `test <target>` dari `.pheee/command.md`:

| Perintah | Tahapan yang Dijalankan | Keterangan |
| :--- | :--- | :--- |
| `test all` | Tahap 1 $\rightarrow$ Tahap 2 $\rightarrow$ Tahap 3 | Validasi sintaks, template diff, dan sinkronisasi global |
| `test unit` | Tahap 1 (Unit Test) | Validasi sintaks skrip dan YAML |
| `test integration` | Tahap 2 (Integration Test) | Validasi konsistensi template `.pheee/` |
| `test e2e` | Tahap 3 (E2E Test) | Sinkronisasi global dan verifikasi file |
| `test <nama_file>` | Target Terisolasi | Menjalankan pengujian pada berkas spesifik |

---

## 4. Ledger Deterministic Verification (Catatan Hasil Uji)

> [!IMPORTANT]
> AI dilarang keras mengklaim perbaikan atau fitur telah selesai sebelum test runner berhasil dieksekusi dengan **exit code 0** dan dicatat pada tabel di bawah ini.

| Tanggal & Waktu | Tahap (1/2/3) | Target / File | Perintah yang Dijalankan | Exit Code | Status | Catatan / Hasil Ringkas |
| :--- | :---: | :--- | :--- | :---: | :---: | :--- |
| 2026-11-14 20:41 | Setup | `.pheee/testing.md` | Inisialisasi Alur Pengujian Proyek | 0 | PASS | Berkas konfigurasi testing proyek aktif dibuat |

