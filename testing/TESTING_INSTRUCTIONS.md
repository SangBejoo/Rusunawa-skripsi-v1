# Instruksi Penggunaan Sistem Pengujian UAT Rusunawa

## Akses Sistem Pengujian

### 1. Melalui Web Interface
- Buka aplikasi Rusunawa Admin: http://localhost:3000
- Login dengan akun admin
- Klik menu **"Testing & UAT"** di sidebar
- Atau akses langsung: http://localhost:3000/admin/testing

### 2. URL Alternatif
- `/admin/testing` - URL utama
- `/admin/pengujian` - URL alternatif (bahasa Indonesia)
- `/admin/uat` - URL singkat

## Cara Menggunakan Form Pengujian

### Step 1: Informasi Responden
- Isi data responden yang akan melakukan pengujian
- Data ini akan muncul di header laporan PDF

### Step 2: Navigasi Antar Section
- Gunakan tombol **Next** dan **Previous** untuk navigasi
- Progress akan ditampilkan di bagian atas form
- Setiap section memiliki validasi otomatis

### Step 3: Mengisi Form
- **Rating Scale**: Gunakan skala 1-5 untuk penilaian fitur
  - 1 = Sangat Tidak Puas
  - 2 = Tidak Puas  
  - 3 = Cukup
  - 4 = Puas
  - 5 = Sangat Puas

- **Multiple Choice**: Pilih salah satu opsi yang tersedia
- **Text Input**: Isi komentar atau saran dengan detail
- **Checkbox**: Pilih semua yang berlaku

### Step 4: Export ke PDF
- Setelah mengisi semua section, klik **Export to PDF**
- File PDF akan otomatis terdownload
- Nama file: `UAT_Test_Results_[timestamp].pdf`

## Section yang Tersedia

1. **Informasi Responden** - Data dasar penguji
2. **Authentication** - Login & keamanan
3. **Dashboard** - Tampilan utama admin
4. **User Management** - Pengelolaan pengguna
5. **Room Management** - Pengelolaan ruangan
6. **Booking Management** - Pengelolaan pemesanan
7. **Document Management** - Pengelolaan dokumen
8. **Payment Management** - Pengelolaan pembayaran
9. **Issue Management** - Pengelolaan masalah
10. **Notification System** - Sistem notifikasi
11. **Overall Evaluation** - Penilaian keseluruhan
12. **Technical Issues** - Masalah teknis

## Format Laporan PDF

### Header
- Judul: "Hasil Pengujian UAT - Sistem Rusunawa"
- Informasi responden
- Tanggal pengujian

### Isi Laporan
- **Tabel Detail**: Semua pertanyaan dan jawaban per section
- **Summary**: Ringkasan penilaian per kategori
- **Rata-rata Skor**: Perhitungan otomatis rating
- **Komentar**: Kumpulan feedback dan saran

### Footer
- Timestamp pembuatan laporan
- Signature penguji (jika diisi)

## Tips Penggunaan

### Untuk Admin/Penguji
1. **Persiapan**: Pastikan semua fitur aplikasi sudah aktif
2. **Pengujian Bertahap**: Uji setiap modul secara sistematis
3. **Dokumentasi**: Catat bug atau issue yang ditemukan
4. **Backup**: Simpan hasil PDF sebagai bukti pengujian

### Untuk Keperluan Skripsi
1. **Multiple Testing**: Lakukan pengujian dengan beberapa responden
2. **Comparative Analysis**: Bandingkan hasil antar responden
3. **Documentation**: Gunakan hasil PDF untuk lampiran skripsi
4. **Evidence**: Screenshot proses pengujian sebagai bukti

## Troubleshooting

### Masalah Umum
- **Form tidak muncul**: Refresh browser atau clear cache
- **Export PDF gagal**: Pastikan browser support download
- **Navigation error**: Gunakan tombol Next/Previous yang disediakan
- **Data hilang**: Form otomatis save, tapi backup manual direkomendasikan

### Support
- Jika ada masalah teknis, check console browser (F12)
- Pastikan JavaScript enabled
- Gunakan browser modern (Chrome, Firefox, Edge)

## Validasi & Quality Assurance

### Validasi Otomatis
- Required fields harus diisi
- Format data akan divalidasi
- Navigation terbatas hingga validasi passed

### Manual Check
- Review jawaban sebelum export
- Pastikan semua section terisi
- Verifikasi data responden

---

**Catatan**: Sistem ini dibuat khusus untuk keperluan pengujian UAT skripsi dan tidak menyimpan data ke database. Semua data hanya ada di browser session dan hasil akhir dalam bentuk PDF.
