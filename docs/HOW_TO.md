# Tilaxi Platform — How to Work with Aka

Panduan ini berisi contoh prompt untuk memerintahkan Aka melakukan berbagai tugas di platform Tilaxi.
Aka akan membaca prompt, membuat ticket, mengeksekusi tugas, dan menulis laporan secara otomatis.

---

## Daftar Isi

1. [Membuat Ticket](#1-membuat-ticket)
2. [Mengerjakan Ticket](#2-mengerjakan-ticket)
3. [Update Ticket](#3-update-ticket)
4. [Menulis Feature Spec](#4-menulis-feature-spec)
5. [Menulis Dokumentasi](#5-menulis-dokumentasi)
6. [Menjalankan Tests](#6-menjalankan-tests)
7. [Code Review](#7-code-review)
8. [Generate Report](#8-generate-report)
9. [Multi-user / Multi-task](#9-multi-user--multi-task)
10. [Tips Prompt](#10-tips-prompt)

---

## 1. Membuat Ticket

Gunakan prompt ini untuk meminta Aka membuat ticket baru dari sebuah deskripsi tugas.

**Contoh prompt:**

```
Buatkan ticket untuk menambahkan fitur login menggunakan OAuth2 di Tilaxi.
```

```
Buat ticket: integrasi Prometheus untuk monitoring workspace VM.
Assigned ke AI.
```

```
Create a ticket for implementing file upload support in OpenVSCode Server.
Priority: high. Assigned to: gilang.
```

**Hasil yang diharapkan:**
- File baru di `tickets/TXKT-NNNN-*.md` dengan `Status: Open`
- Judul, deskripsi, dan assignee terisi otomatis
- Nomor ticket diincrement dari ticket terakhir

---

## 2. Mengerjakan Ticket

Perintah Aka untuk mengeksekusi pekerjaan yang tertulis di sebuah ticket secara penuh.
Skill `execute-ticket` menangani seluruh lifecycle secara otomatis:
**`Open` → `In Progress` → eksekusi task → isi report → `Done`**

**Contoh prompt:**

```
Kerjakan ticket TXKT-0002.
```

```
Eksekusi ticket TXKT-0003 — implementasikan sesuai deskripsinya.
```

```
Start working on TXKT-0004. Execute the task and close the ticket when done.
```

```
Kerjakan semua ticket yang statusnya Open dan Assigned ke AI.
```

```
Kerjakan TXKT-0005. Kalau ada bagian yang butuh feature spec atau dokumentasi, buat sekalian.
```

**Hasil yang diharapkan:**
- Status ticket diubah ke `In Progress` di awal eksekusi
- Aka mengeksekusi semua task dari `## Description` (kode, docs, feature spec, tests, dll)
- `## Report` diisi otomatis: date, actions performed, test results, notes
- Status diubah ke `Done` setelah selesai
- Jika ada blocker atau test gagal, status tetap `In Progress` dan notes diisi penjelasannya

---

## 3. Update Ticket

Gunakan prompt ini untuk mengubah status, menambah catatan, atau mengisi laporan di ticket yang sudah ada.

### Update Status

```
Update status TXKT-0002 menjadi Done.
```

```
Tandai ticket TXKT-0005 sebagai In Progress.
```

### Tambah Notes

```
Tambahkan notes di TXKT-0003: "Dependency pada modul auth belum tersedia, tunggu TXKT-0002 selesai."
```

```
Add a note to TXKT-0006: "API endpoint changed from /v1 to /v2, update all references."
```

### Isi Report

```
Tutup ticket TXKT-0004 dan isi reportnya:
- Actions: Implementasi login OAuth2 selesai, integrasi dengan Google dan GitHub.
- Test Results: 12/12 unit tests passed.
- Notes: Token refresh belum dihandle, buat ticket terpisah.
```

```
Close TXKT-0007 with report. Tests all passed. No issues found.
```

### Update Last Updated

```
Perbarui tanggal Last Updated di TXKT-0003 menjadi hari ini.
```

---

## 4. Menulis Feature Spec

Perintah Aka untuk membuat atau mengupdate spesifikasi fitur di folder `features/`.

**Contoh prompt:**

```
Buatkan feature spec untuk fitur "Workspace Snapshots" —
user bisa menyimpan kondisi VM dan melanjutkan nanti dari titik yang sama.
```

```
Tulis feature spec: AI-Assisted Code Review.
Fitur ini memungkinkan Aka untuk mereview PR secara otomatis dan memberikan feedback.
Related ticket: TXKT-0005.
```

```
Update feature spec workspace-isolation.md — tambahkan section tentang
network isolation per workspace menggunakan WireGuard.
```

```
Create a feature spec for multi-region workspace deployment.
Status: Draft. No related ticket yet.
```

**Hasil yang diharapkan:**
- File baru atau yang diupdate di `features/{kebab-case-name}.md`
- Format terstandar: Overview, Goals, Non-Goals, Technical Design, Notes
- Tilaxi branding footer tercantum

---

## 5. Menulis Dokumentasi

Perintah Aka untuk membuat atau mengupdate file dokumentasi di folder `docs/`.

**Contoh prompt:**

```
Buatkan dokumen docs/api-reference.md yang menjelaskan semua endpoint REST API Tilaxi.
```

```
Update docs/getting-started.md — tambahkan section tentang cara setup API key untuk Gemini.
```

```
Tulis docs/troubleshooting.md berisi panduan mengatasi masalah umum saat menjalankan workspace VM.
```

```
Create docs/contributing.md with guidelines for contributors:
branching strategy, PR process, and how to work with Aka.
```

**Hasil yang diharapkan:**
- File baru atau yang diupdate di `docs/`
- Konsisten dengan standar format Tilaxi (Markdown, branding footer)

---

## 6. Menjalankan Tests

Perintah Aka untuk mengeksekusi test dan mencatat hasilnya ke dalam ticket.

**Contoh prompt:**

```
Jalankan tests untuk modul auth dan catat hasilnya di ticket TXKT-0004.
```

```
Run all unit tests. Update TXKT-0006 with the results.
```

```
Eksekusi integration tests untuk workspace VM provisioning.
Test command: `pytest tests/integration/vm/ -v`
Catat hasilnya di TXKT-0008.
```

```
Run tests for the API service. If all pass, close the ticket TXKT-0009.
If any fail, keep it In Progress and add failure notes.
```

**Hasil yang diharapkan:**
- Test dieksekusi dengan command yang diberikan
- Hasil (passed/failed/skipped) dicatat di `## Report` ticket
- Ticket ditutup jika semua test pass, atau tetap `In Progress` jika ada kegagalan

---

## 7. Code Review

Perintah Aka untuk mereview kode dan menulis hasil review ke dalam ticket.

**Contoh prompt:**

```
Review file `src/auth/oauth.py` dan catat temuan di TXKT-0005.
```

```
Lakukan code review untuk semua perubahan di `src/vm/` —
fokus pada keamanan dan performa. Update TXKT-0010.
```

```
Review the diff of the latest commit. Write findings to TXKT-0011.
Criteria: correctness, test coverage, and code style.
```

```
Code review `src/api/endpoints.py`. Jika tidak ada isu, approve dan tutup TXKT-0012.
Jika ada isu, list perubahan yang diperlukan di notes.
```

**Hasil yang diharapkan:**
- Temuan ditulis ke `## Notes` dan `## Report` di ticket
- Status review: `Approved` atau `Changes Requested`
- Ticket diupdate sesuai hasil review

---

## 8. Generate Report

Perintah Aka untuk membuat laporan progres atau ringkasan ke `docs/reports/`.

**Contoh prompt:**

```
Generate laporan progres untuk semua ticket hari ini.
```

```
Buat report mingguan untuk periode 2026-02-24 sampai 2026-03-02.
```

```
Generate a summary report of all Done tickets this month.
Save to docs/reports/report-march-2026.md.
```

```
Buat report semua ticket yang Assigned ke gilang.
```

```
Generate report untuk semua ticket yang masih Open atau In Progress.
```

**Hasil yang diharapkan:**
- File report di `docs/reports/report-YYYY-MM-DD.md`
- Berisi ringkasan: total ticket, open/in-progress/done, tabel detail per ticket
- Catatan platform-wide jika ada

---

## 9. Multi-user / Multi-task

Aka dapat mengelola ticket dari beberapa user secara bersamaan.

**Contoh prompt:**

```
Buat ticket untuk gilang: setup CI/CD pipeline menggunakan GitHub Actions.
```

```
Buat ticket untuk user "rani": tulis dokumentasi onboarding untuk developer baru.
Assigned to: rani.
```

```
Tampilkan semua ticket yang sedang In Progress beserta assignee-nya.
```

```
Kerjakan semua ticket Open yang Assigned ke AI secara berurutan.
```

```
Generate report untuk user "budi" — tampilkan semua ticket yang dia assign.
```

**Catatan:**
- Ticket concurrent antar user tidak akan saling overwrite
- Gunakan `**Assigned:** {username}` untuk menghubungkan ticket ke user tertentu

---

## 10. Tips Prompt

### Gabungkan beberapa instruksi sekaligus

```
Buat ticket untuk fitur notifikasi email saat workspace idle terlalu lama.
Langsung kerjakan dan tutup ticketnya kalau bisa.
```

```
Buat feature spec dan ticket sekaligus untuk fitur "Workspace Templates".
Feature spec status: Draft. Ticket assigned ke AI.
```

### Dekatkan pada konteks yang jelas

```
Di Tilaxi, setiap workspace VM bisa di-snapshot.
Buatkan ticket untuk mengimplementasikan auto-snapshot setiap 24 jam.
```

### Minta Aka untuk mengecek dulu sebelum membuat

```
Cek apakah sudah ada ticket tentang OAuth2. Kalau belum, buat ticket baru.
```

```
Periksa semua ticket yang Open. Kalau ada yang terkait dengan monitoring, update saja.
Kalau belum ada, buat ticket baru untuk integrasi Grafana.
```

### Tutup ticket dengan detail lengkap

```
Tutup TXKT-0005 dengan report:
- Semua perubahan sudah diimplementasi
- 15/15 tests passed
- Tidak ada breaking changes
- Dokumentasi sudah diupdate di docs/api-reference.md
```

---

*Tilaxi Platform — How-To Guide*
