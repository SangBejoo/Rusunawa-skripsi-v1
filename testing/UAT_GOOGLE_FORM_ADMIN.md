# USER ACCEPTANCE TESTING (UAT) - ADMIN/USER POV
## Sistem Manajemen Rusunawa - Google Form Structure

### OVERVIEW
UAT dengan Google Form untuk menguji sistem dari perspektif Admin dan User. Form ini akan digunakan untuk mengumpulkan feedback dari pengguna admin, wakil_direktorat, dan super_admin tentang fungsionalitas sistem.

---

## GOOGLE FORM STRUCTURE

### **SECTION 1: INFORMASI RESPONDEN**

**Pertanyaan Wajib:**
1. **Nama Lengkap** *(Text - Required)*
2. **Role/Posisi** *(Multiple Choice - Required)*
   - Admin
   - Wakil Direktorat
   - Super Admin
3. **Email** *(Email - Required)*
4. **Lama Pengalaman menggunakan sistem serupa** *(Multiple Choice)*
   - < 1 tahun
   - 1-3 tahun
   - 3-5 tahun
   - > 5 tahun

---

### **SECTION 2: AUTHENTICATION & AUTHORIZATION**

**Instruksi:** *Silakan login ke sistem menggunakan kredensial yang telah diberikan dan jawab pertanyaan berikut:*

**Skenario Testing:**
1. **Login Process** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah proses login ke sistem?
   
2. **Keamanan Login** *(Multiple Choice)*
   - Apakah sistem meminta konfirmasi saat login dari device baru?
   - Ya, meminta konfirmasi email
   - Ya, meminta konfirmasi SMS
   - Tidak ada konfirmasi
   - Tidak tahu/tidak mencoba

3. **Session Management** *(Multiple Choice)*
   - Apakah sistem logout otomatis setelah idle?
   - Ya, < 30 menit
   - Ya, 30-60 menit
   - Ya, > 1 jam
   - Tidak ada auto logout
   - Tidak tahu

4. **Role Access** *(Checkbox)*
   - Fitur mana yang dapat Anda akses sesuai role? (Pilih semua yang berlaku)
   - Dashboard
   - User Management
   - Room Management
   - Booking Approval
   - Document Review
   - Payment Verification
   - Issue Management
   - Notification Management

**Feedback:**
5. **Masalah Authentication** *(Long Text - Optional)*
   - Apakah ada masalah saat login/logout? Jelaskan.

---

### **SECTION 3: DASHBOARD & NAVIGATION**

**Instruksi:** *Navigasi ke halaman dashboard dan lakukan eksplorasi menu*

**Skenario Testing:**
1. **Dashboard Informativeness** *(Linear Scale 1-5: Tidak Informatif - Sangat Informatif)*
   - Seberapa informatif dashboard utama?

2. **Navigation Ease** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah navigasi antar menu?

3. **Menu Structure** *(Multiple Choice)*
   - Apakah struktur menu logis dan mudah dipahami?
   - Sangat mudah dipahami
   - Mudah dipahami
   - Cukup mudah dipahami
   - Sulit dipahami
   - Sangat sulit dipahami

4. **Response Time** *(Multiple Choice)*
   - Bagaimana kecepatan loading halaman?
   - Sangat cepat (< 2 detik)
   - Cepat (2-5 detik)
   - Normal (5-10 detik)
   - Lambat (10-20 detik)
   - Sangat lambat (> 20 detik)

**Feedback:**
5. **Saran Perbaikan Dashboard** *(Long Text - Optional)*
   - Apa yang perlu diperbaiki dari dashboard?

---

### **SECTION 4: USER MANAGEMENT**

**Instruksi:** *Coba akses menu User Management dan lakukan operasi berikut*

**Skenario Testing:**
1. **Create User** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Coba buat user baru. Seberapa mudah prosesnya?

2. **User Validation** *(Multiple Choice)*
   - Apakah sistem memberikan error yang jelas saat input invalid?
   - Ya, error message sangat jelas
   - Ya, error message cukup jelas
   - Error message tidak jelas
   - Tidak ada error message
   - Tidak mencoba

3. **Edit User** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Coba edit data user. Seberapa mudah prosesnya?

4. **Delete User** *(Multiple Choice)*
   - Apakah sistem meminta konfirmasi saat hapus user?
   - Ya, ada konfirmasi yang jelas
   - Ya, ada konfirmasi tapi tidak jelas
   - Tidak ada konfirmasi
   - Tidak mencoba

5. **User List Display** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana tampilan daftar user?

**Feedback:**
6. **Issue User Management** *(Long Text - Optional)*
   - Apakah ada masalah dalam User Management? Jelaskan.

---

### **SECTION 5: ROOM MANAGEMENT**

**Instruksi:** *Akses menu Room Management dan test fitur-fitur berikut*

**Skenario Testing:**
1. **Room Creation** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Coba buat ruangan baru. Seberapa mudah prosesnya?

2. **Room Classification** *(Multiple Choice)*
   - Apakah pilihan klasifikasi ruangan mudah dipahami?
   - Sangat mudah dipahami
   - Mudah dipahami
   - Cukup mudah dipahami
   - Sulit dipahami
   - Sangat sulit dipahami

3. **Amenities Management** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Coba tambah/edit amenities ruangan. Seberapa mudah?

4. **Image Upload** *(Multiple Choice)*
   - Coba upload gambar ruangan. Bagaimana hasilnya?
   - Berhasil, gambar tampil dengan baik
   - Berhasil, tapi gambar tidak optimal
   - Gagal upload
   - Tidak mencoba

5. **Room List & Filter** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana fitur pencarian dan filter ruangan?

**Feedback:**
6. **Room Management Issues** *(Long Text - Optional)*
   - Masalah apa yang ditemukan di Room Management?

---

### **SECTION 6: BOOKING MANAGEMENT**

**Instruksi:** *Akses menu Booking Management dan test approval workflow*

**Skenario Testing:**
1. **Booking List View** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana tampilan daftar booking?

2. **Booking Details** *(Multiple Choice)*
   - Apakah informasi detail booking lengkap dan jelas?
   - Sangat lengkap dan jelas
   - Lengkap dan jelas
   - Cukup lengkap
   - Kurang lengkap
   - Tidak lengkap sama sekali

3. **Approval Process** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah proses approve/reject booking?

4. **Status Updates** *(Multiple Choice)*
   - Apakah perubahan status booking real-time?
   - Ya, langsung terupdate
   - Ya, terupdate dalam 1-2 menit
   - Ya, terupdate dalam 5-10 menit
   - Tidak real-time
   - Tidak tahu

5. **Filter & Search** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana fitur filter dan pencarian booking?

**Feedback:**
6. **Booking Management Feedback** *(Long Text - Optional)*
   - Saran perbaikan untuk Booking Management?

---

### **SECTION 7: DOCUMENT MANAGEMENT**

**Instruksi:** *Test fitur review dan approval dokumen*

**Skenario Testing:**
1. **Document Review Interface** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana interface untuk review dokumen?

2. **Image Quality** *(Multiple Choice)*
   - Bagaimana kualitas gambar dokumen yang ditampilkan?
   - Sangat jelas dan mudah dibaca
   - Jelas dan mudah dibaca
   - Cukup jelas
   - Kurang jelas
   - Tidak jelas sama sekali

3. **Approval Process** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah proses approve/reject dokumen?

4. **Batch Operations** *(Multiple Choice)*
   - Apakah fitur batch approve berfungsi dengan baik?
   - Ya, sangat baik
   - Ya, cukup baik
   - Ya, tapi ada bug kecil
   - Tidak berfungsi
   - Tidak mencoba

5. **Document Filters** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana fitur filter dokumen berdasarkan status/tipe?

**Feedback:**
6. **Document Management Issues** *(Long Text - Optional)*
   - Masalah apa yang ditemukan di Document Management?

---

### **SECTION 8: PAYMENT MANAGEMENT**

**Instruksi:** *Test fitur verifikasi pembayaran*

**Skenario Testing:**
1. **Payment Proof Display** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana tampilan bukti pembayaran?

2. **Verification Process** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah proses verifikasi pembayaran?

3. **Payment Status Sync** *(Multiple Choice)*
   - Apakah status pembayaran sinkron dengan booking?
   - Ya, selalu sinkron
   - Ya, kadang-kadang sinkron
   - Tidak sinkron
   - Tidak tahu

4. **Payment History** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana fitur history pembayaran?

**Feedback:**
5. **Payment Management Feedback** *(Long Text - Optional)*
   - Saran untuk Payment Management?

---

### **SECTION 9: ISSUE MANAGEMENT**

**Instruksi:** *Test fitur manajemen issue/keluhan*

**Skenario Testing:**
1. **Issue List Display** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana tampilan daftar issue?

2. **Issue Details** *(Multiple Choice)*
   - Apakah detail issue lengkap dan informatif?
   - Sangat lengkap dan informatif
   - Lengkap dan informatif
   - Cukup lengkap
   - Kurang lengkap
   - Tidak lengkap

3. **Status Management** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah update status issue?

4. **Attachment Viewing** *(Multiple Choice)*
   - Bagaimana fitur lihat attachment gambar?
   - Sangat baik, gambar jelas
   - Baik, gambar cukup jelas
   - Cukup baik
   - Kurang baik
   - Tidak berfungsi

**Feedback:**
5. **Issue Management Feedback** *(Long Text - Optional)*
   - Saran perbaikan Issue Management?

---

### **SECTION 10: NOTIFICATION SYSTEM**

**Instruksi:** *Test sistem notifikasi*

**Skenario Testing:**
1. **Notification Display** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana tampilan notifikasi?

2. **Real-time Updates** *(Multiple Choice)*
   - Apakah notifikasi real-time?
   - Ya, sangat real-time
   - Ya, cukup real-time
   - Kadang-kadang delay
   - Tidak real-time
   - Tidak tahu

3. **Mark as Read** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Seberapa mudah mark notifikasi sebagai read?

4. **Notification Relevance** *(Multiple Choice)*
   - Apakah notifikasi yang diterima relevan dengan role Anda?
   - Sangat relevan
   - Relevan
   - Cukup relevan
   - Kurang relevan
   - Tidak relevan

**Feedback:**
5. **Notification System Feedback** *(Long Text - Optional)*
   - Saran untuk sistem notifikasi?

---

### **SECTION 11: OVERALL SYSTEM EVALUATION**

**Skenario Testing:**
1. **Overall Usability** *(Linear Scale 1-5: Sangat Sulit - Sangat Mudah)*
   - Secara keseluruhan, seberapa mudah menggunakan sistem?

2. **System Stability** *(Multiple Choice)*
   - Bagaimana stabilitas sistem selama penggunaan?
   - Sangat stabil, tidak ada error
   - Stabil, error minimal
   - Cukup stabil
   - Kurang stabil, sering error
   - Tidak stabil

3. **Performance** *(Linear Scale 1-5: Sangat Lambat - Sangat Cepat)*
   - Bagaimana performa sistem secara keseluruhan?

4. **User Experience** *(Linear Scale 1-5: Sangat Buruk - Sangat Baik)*
   - Bagaimana pengalaman pengguna secara keseluruhan?

5. **Feature Completeness** *(Multiple Choice)*
   - Apakah fitur sistem sudah lengkap untuk kebutuhan admin?
   - Sangat lengkap
   - Lengkap
   - Cukup lengkap
   - Kurang lengkap
   - Tidak lengkap

6. **Would you recommend this system?** *(Linear Scale 1-5: Definitely No - Definitely Yes)*
   - Apakah Anda akan merekomendasikan sistem ini?

**Feedback:**
7. **Most Liked Features** *(Long Text - Optional)*
   - Fitur apa yang paling Anda sukai?

8. **Most Disliked Features** *(Long Text - Optional)*
   - Fitur apa yang paling Anda tidak sukai?

9. **Missing Features** *(Long Text - Optional)*
   - Fitur apa yang masih kurang dan perlu ditambahkan?

10. **Overall Suggestions** *(Long Text - Optional)*
    - Saran keseluruhan untuk perbaikan sistem?

11. **Bug Reports** *(Long Text - Optional)*
    - Apakah ada bug/error yang ditemukan? Jelaskan detailnya.

---

### **SECTION 12: TECHNICAL ISSUES**

**Skenario Testing:**
1. **Browser Compatibility** *(Multiple Choice)*
   - Browser apa yang Anda gunakan untuk testing?
   - Chrome
   - Firefox
   - Safari
   - Edge
   - Lainnya

2. **Device Used** *(Multiple Choice)*
   - Device apa yang digunakan?
   - Desktop/Laptop
   - Tablet
   - Mobile Phone

3. **Screen Resolution** *(Multiple Choice)*
   - Resolusi layar yang digunakan?
   - 1920x1080 atau lebih tinggi
   - 1366x768
   - 1280x720
   - Mobile resolution
   - Lainnya

4. **Internet Connection** *(Multiple Choice)*
   - Kecepatan internet saat testing?
   - Sangat cepat (>50 Mbps)
   - Cepat (10-50 Mbps)
   - Sedang (1-10 Mbps)
   - Lambat (<1 Mbps)

**Feedback:**
5. **Technical Issues Encountered** *(Long Text - Optional)*
   - Masalah teknis apa yang ditemukan?

---

## FORM SETTINGS & DISTRIBUTION

### **Form Configuration:**
- **Require sign-in**: Yes (untuk tracking responden)
- **Limit to 1 response**: Yes
- **Collect email addresses**: Yes
- **Allow response editing**: Yes
- **Show progress bar**: Yes
- **Randomize question order**: No (untuk konsistensi testing)

### **Distribution Strategy:**
1. **Email invitation** ke daftar admin/user tester
2. **WhatsApp group** untuk koordinasi testing
3. **Testing schedule**: 1 minggu periode testing
4. **Follow-up reminder** setelah 3 hari

### **Response Analysis:**
- **Quantitative analysis**: untuk scale questions
- **Qualitative analysis**: untuk open-ended feedback
- **Issue tracking**: untuk bug reports
- **Priority matrix**: untuk feature requests

### **Success Criteria:**
- **Response rate**: ≥ 80% dari target responden
- **Average usability score**: ≥ 4.0/5.0
- **System stability**: ≥ 90% responden tidak mengalami error
- **Recommendation score**: ≥ 4.0/5.0

---

**Testing Environment:**
- **URL**: localhost:8001/v1 (untuk admin tester)
- **Credentials**: Akan diberikan terpisah
- **Testing duration**: 2-3 jam per responden
- **Support**: Kontak developer jika ada masalah

**Note**: Form ini dirancang khusus untuk UAT admin/user POV dengan fokus pada usability, functionality, dan user experience dari perspektif pengelola sistem.
