# 🔐 Blackbox Testing - Login & Register Tenant

## 📋 Test Overview

Testing semua aspek autentikasi dan registrasi penyewa dari perspektif blackbox, termasuk validasi input, flow multi-step, email verification, dan JWT authentication.

---

## 🆕 TENANT REGISTRATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-REG-001 | Registrasi tenant dengan data valid lengkap multi-step | 1. Navigate to `/tenant/register`<br>2. Fill Step 1 - Account Info<br>3. Click "Next Step"<br>4. Fill Step 2 - Personal Info<br>5. Click "Next Step"<br>6. Step 3 - Location Picker<br>7. Click "Next Step"<br>8. Step 4 - Review & Submit<br>9. Click "Register" | **Step 1:**<br>- Full Name: "Ahmad Rizki"<br>- Email: "ahmad.rizki@example.com"<br>- Password: "SecurePass123!"<br>- Confirm Password: "SecurePass123!"<br><br>**Step 2:**<br>- Tenant Type: "Mahasiswa"<br>- NIM: "2021001234"<br>- Phone: "081234567890"<br>- Gender: "Laki-laki"<br>- Birth Date: "1999-05-15"<br>- Emergency Contact: "081987654321"<br><br>**Step 3:**<br>- Location: Near campus (< 10km)<br><br>**Step 4:**<br>- Terms & conditions: checked | ✅ Registration successful<br>✅ Redirect to email verification page<br>✅ Verification email sent<br>✅ Success toast notification shown<br>✅ User data saved in database with status "pending_verification" | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-REG-002 | Registrasi dengan format email tidak valid | 1. Navigate to registration Step 1<br>2. Enter invalid email format<br>3. Fill other required fields correctly<br>4. Try to proceed to next step | **Email tidak valid:**<br>- "test@"<br>- "test.com"<br>- "@domain.com"<br>- "test space@domain.com"<br><br>**Field lain:**<br>- Full Name: "Ahmad Rizki"<br>- Password: "SecurePass123!"<br>- Confirm Password: "SecurePass123!" | ❌ Validation error shown: "Format email tidak valid"<br>❌ Cannot proceed to next step<br>❌ Error styling applied to email field | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-REG-003-1 | Validasi password minimal 8 karakter | 1. Navigate to registration Step 1<br>2. Enter password < 8 characters<br>3. Try to proceed | Password: "123456" | ❌ "Password minimal 8 karakter" | ✅ |
| TC-REG-003-2 | Validasi password harus mengandung huruf besar | 1. Navigate to registration Step 1<br>2. Enter password without uppercase<br>3. Try to proceed | Password: "password" | ❌ "Password harus mengandung huruf besar" | ✅ |
| TC-REG-003-3 | Validasi password harus mengandung huruf kecil | 1. Navigate to registration Step 1<br>2. Enter password without lowercase<br>3. Try to proceed | Password: "PASSWORD" | ❌ "Password harus mengandung huruf kecil" | ✅ |
| TC-REG-003-4 | Validasi password harus mengandung angka | 1. Navigate to registration Step 1<br>2. Enter password without numbers<br>3. Try to proceed | Password: "Password" | ❌ "Password harus mengandung angka" | ✅ |
| TC-REG-003-5 | Validasi password harus mengandung karakter khusus | 1. Navigate to registration Step 1<br>2. Enter password without special chars<br>3. Try to proceed | Password: "Password123" | ❌ "Password harus mengandung karakter khusus" | ✅ |
| TC-REG-003-6 | Validasi password yang memenuhi semua kriteria | 1. Navigate to registration Step 1<br>2. Enter strong password<br>3. Try to proceed | Password: "Password123!" | ✅ Valid password | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-REG-004 | Pencegahan registrasi dengan email duplikat | 1. Register with existing email<br>2. Complete all registration steps<br>3. Submit registration | **Email existing:**<br>- Email: "existing@example.com"<br>**Data lain valid:**<br>- Full Name: "Test User"<br>- Password: "SecurePass123!"<br>- Tenant Type: "Mahasiswa"<br>- NIM: "2021001235" | ❌ Error message: "Email sudah terdaftar"<br>❌ Registration blocked<br>❌ Error toast notification | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-REG-005 | Validasi jarak lokasi dari kampus | 1. Complete registration up to location picker<br>2. Select location > 50km from campus<br>3. Try to proceed | **Location Data:**<br>- Latitude: -6.1234567<br>- Longitude: 106.1234567<br>- Distance from campus: > 50km | ⚠️ Warning message: "Lokasi terlalu jauh dari kampus"<br>⚠️ Additional confirmation required<br>✅ Still allowed to proceed with warning | ✅ |

---

## 🔑 TENANT LOGIN TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-LOGIN-001 | Login dengan kredensial valid | 1. Navigate to `/tenant/login`<br>2. Enter valid email and password<br>3. Click "Login" | **Valid Credentials:**<br>- Email: "ahmad.rizki@example.com"<br>- Password: "SecurePass123!" | ✅ Redirect to tenant dashboard<br>✅ JWT token stored in localStorage<br>✅ Authentication context updated<br>✅ Welcome message displayed | ✅ |
| TC-LOGIN-002-1 | Login dengan password salah | 1. Navigate to `/tenant/login`<br>2. Enter valid email but wrong password<br>3. Click "Login" | **Invalid Credentials:**<br>- Email: "valid@example.com"<br>- Password: "wrongpass" | ❌ "Email atau password salah" | ✅ |
| TC-LOGIN-002-2 | Login dengan email tidak terdaftar | 1. Navigate to `/tenant/login`<br>2. Enter unregistered email<br>3. Click "Login" | **Invalid Credentials:**<br>- Email: "invalid@example.com"<br>- Password: "validpass" | ❌ "Email atau password salah" | ✅ |
| TC-LOGIN-002-3 | Login dengan email kosong | 1. Navigate to `/tenant/login`<br>2. Leave email field empty<br>3. Enter password<br>4. Click "Login" | **Invalid Credentials:**<br>- Email: "" (empty)<br>- Password: "password" | ❌ "Email wajib diisi" | ✅ |
| TC-LOGIN-002-4 | Login dengan password kosong | 1. Navigate to `/tenant/login`<br>2. Enter email<br>3. Leave password field empty<br>4. Click "Login" | **Invalid Credentials:**<br>- Email: "email@test.com"<br>- Password: "" (empty) | ❌ "Password wajib diisi" | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-LOGIN-003 | Login dengan akun belum diverifikasi | 1. Login with unverified account credentials<br>2. Try to access protected pages | **Unverified Account:**<br>- Email: "unverified@example.com"<br>- Password: "SecurePass123!"<br>- Status: "pending_verification" | ⚠️ Redirect to email verification page<br>⚠️ Message: "Silakan verifikasi email terlebih dahulu"<br>❌ Cannot access protected content | ✅ |

---

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-LOGIN-004 | Penguncian akun setelah gagal login berulang | 1. Attempt login with wrong password 5 times<br>2. Try to login with correct password<br>3. Wait for lockout period to expire<br>4. Try login again | **Failed Attempts:**<br>- Email: "test@example.com"<br>- Wrong Password: "wrongpass" (5x)<br>- Correct Password: "SecurePass123!"<br>- Lockout Period: 15 minutes | ❌ Account locked after 5 failed attempts<br>❌ Error: "Akun dikunci selama 15 menit"<br>✅ Can login after lockout period expires | ✅ |

---

## 📧 EMAIL VERIFICATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-EMAIL-001 | Verifikasi email melalui link verifikasi | 1. Register new account<br>2. Check email inbox for verification link<br>3. Click verification link<br>4. Try to login | **Account Data:**<br>- Email: "newuser@example.com"<br>- Password: "SecurePass123!"<br>- Verification Token: Auto-generated | ✅ Verification email received<br>✅ Link redirects to success page<br>✅ Account status updated to "verified"<br>✅ Can login successfully | ✅ |
| TC-EMAIL-002 | Pengiriman ulang email verifikasi | 1. Navigate to verification page<br>2. Click "Resend Email"<br>3. Check email inbox<br>4. Verify rate limiting (max 3 resends per hour) | **Rate Limiting Test:**<br>- Email: "test@example.com"<br>- Resend attempts: 4 times<br>- Time window: 1 hour | ✅ New verification email sent<br>✅ Rate limiting prevents spam<br>✅ Success message shown | ✅ |

---

## 🔄 PASSWORD RESET TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-RESET-001 | Flow reset password lengkap | 1. Click "Forgot Password" on login page<br>2. Enter registered email<br>3. Check email for reset link<br>4. Click reset link<br>5. Enter new password<br>6. Confirm password reset<br>7. Login with new password | **Reset Data:**<br>- Email: "user@example.com"<br>- New Password: "NewSecure123!"<br>- Confirm Password: "NewSecure123!"<br>- Token Validity: 1 hour | ✅ Reset email sent<br>✅ Reset link works within 1 hour<br>✅ Password successfully updated<br>✅ Can login with new password<br>❌ Old password no longer works | ✅ |
| TC-RESET-002 | Reset password dengan token tidak valid | 1. Use expired reset link (>1 hour old)<br>2. Use already-used reset token<br>3. Use malformed reset token | **Invalid Token Tests:**<br>- Expired token: >1 hour<br>- Used token: already consumed<br>- Malformed: corrupted string | ❌ Error: "Link reset password tidak valid atau sudah kedaluwarsa"<br>❌ Redirect to forgot password page | ✅ |

---

## 🔒 JWT AUTHENTICATION TESTING

| ID Kasus Uji | Skenario Uji | Langkah Uji | Data Uji | Hasil Diharapkan | Status |
|---------------|--------------|-------------|----------|------------------|--------|
| TC-JWT-001 | Penanganan ekspirasi token JWT | 1. Login successfully<br>2. Wait for token to expire (or manipulate token)<br>3. Make API request to protected endpoint<br>4. Check automatic token refresh behavior | **Token Test:**<br>- Valid JWT token<br>- Expiry time: 24 hours<br>- Protected endpoint: `/tenant/profile` | ⚠️ Expired token detected<br>✅ Automatic redirect to login<br>✅ User session cleared<br>❌ No access to protected resources | ✅ |
| TC-JWT-002 | Deteksi manipulasi token JWT | 1. Login and get valid JWT token<br>2. Modify token payload in browser storage<br>3. Try to access protected resources | **Tampering Test:**<br>- Valid token: eyJ0eXAiOiJKV1Q...<br>- Modified payload: corrupted data<br>- Protected resource: tenant dashboard | ❌ Invalid token detected<br>❌ Automatic logout<br>❌ Redirect to login page | ✅ |

---

## 📊 Test Summary

| Test Category | Total Tests | Passed | Failed | Skipped |
|---------------|-------------|--------|--------|---------|
| Registration | 5 | 5 | 0 | 0 |
| Login | 4 | 4 | 0 | 0 |
| Email Verification | 2 | 2 | 0 | 0 |
| Password Reset | 2 | 2 | 0 | 0 |
| JWT Security | 2 | 2 | 0 | 0 |
| **TOTAL** | **15** | **15** | **0** | **0** |

---

## 🐛 Known Issues

| Issue ID | Description | Priority | Status |
|----------|-------------|----------|--------|
| AUTH-001 | Email verification sometimes delayed | Low | Open |
| AUTH-002 | Password strength indicator UI lag | Low | Open |

---

**Generated on**: July 8, 2025  
**Tested by**: Blackbox Testing Team  
**Environment**: Development (localhost:8001)
