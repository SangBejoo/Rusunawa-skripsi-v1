# StarUML Implementation Specifications - Rusunawa Business Processes

## Overview untuk StarUML Implementation
Dokumentasi ini menyediakan spesifikasi detail untuk mengimplementasikan business process diagrams dalam StarUML. Setiap proses dibagi menjadi actors, activities, dan decision points yang dapat langsung diterjemahkan ke UML Activity Diagrams.

---

## 1. PROSES MANAJEMEN PENGGUNA (User Management)

### 1.1 Login & Authentication Process

**Actors:**
- Admin/User (Primary)
- System (Secondary)
- JWT Service (Secondary)

**Pre-conditions:**
- User memiliki akun yang valid
- System dalam kondisi operasional
- Database dapat diakses

**Main Flow Steps:**

1. **Initial Access Step**
   User mengakses halaman login sistem Rusunawa melalui web browser. System menampilkan form login dengan field email dan password, serta opsi "Remember Me".

2. **Credential Input Step**
   User memasukkan email dan password pada form yang disediakan. System melakukan validasi format email dan requirement password secara real-time di frontend.

3. **Credential Submission Step**
   User menekan tombol "Login". System mengirim request POST ke endpoint `/v1/auth/login` dengan payload berisi email dan password yang telah di-hash.

4. **Backend Validation Step**
   Backend system menerima request dan melakukan validasi kredensial dengan database. System mengecek apakah email exists, password hash cocok, dan account status aktif.

5. **JWT Generation Step**
   Jika validasi berhasil, system generate JWT token dengan payload berisi user_id, role, dan expiration time. Token di-sign menggunakan secret key yang secure.

6. **Response & Storage Step**
   System mengirim response success dengan JWT token. Frontend menyimpan token di browser storage (localStorage/sessionStorage) dan redirect user ke dashboard.

7. **Role-based Redirect Step**
   System mengecek role user dari JWT token dan melakukan redirect sesuai authority: wakil_direktorat ke approval dashboard, admin ke management dashboard.

**Alternative Flows:**
- **AF1 - Invalid Credentials**: Jika email/password salah, tampilkan error message dan allow retry
- **AF2 - Account Locked**: Jika akun ter-lock, tampilkan informasi contact admin
- **AF3 - System Error**: Jika terjadi server error, tampilkan generic error message

**Post-conditions:**
- User berhasil login dan memiliki valid JWT token
- User di-redirect ke dashboard sesuai role
- Session tracking dimulai

---

### 1.2 Role-Based Access Control (RBAC) Process

**Actors:**
- Authenticated User (Primary)
- Authorization Service (Secondary)
- Resource Server (Secondary)

**Pre-conditions:**
- User sudah login dan memiliki valid JWT token
- Role dan permissions sudah terdefinisi dalam system

**Main Flow Steps:**

1. **Resource Access Request Step**
   User mencoba mengakses specific resource atau functionality dalam system. Frontend mengecek apakah user sudah authenticated sebelum mengirim request.

2. **Token Validation Step**
   System extract JWT token dari request header Authorization. Backend melakukan validasi token signature, expiration time, dan format token.

3. **Role Extraction Step**
   System decode JWT payload untuk mendapatkan user role (wakil_direktorat, admin, penyewa). System juga extract user_id dan additional claims jika ada.

4. **Permission Checking Step**
   System mengecek permission matrix berdasarkan user role dan requested resource. System compare role authority dengan required permission untuk specific action.

5. **Access Decision Step**
   Jika user memiliki sufficient permission, system allow access dan proceed dengan request. Jika tidak, system deny access dan return 403 Forbidden response.

6. **Audit Logging Step**
   System mencatat access attempt dalam audit log dengan detail: user_id, role, requested resource, access decision, timestamp, dan IP address.

7. **Response Generation Step**
   System mengirim appropriate response: success dengan requested data jika allowed, atau error message dengan insufficient permission details jika denied.

**Role-Specific Permissions:**
- **Wakil Direktorat**: Full approval authority, system configuration, user management
- **Admin**: Data management, review capability, low-cost approvals (NO final approval authority)
- **Penyewa**: Personal data access, booking management, document upload, issue reporting

---

## 2. PROSES MANAJEMEN PENYEWA (Tenant Management)

### 2.1 Tenant Registration Process

**Actors:**
- Calon Penyewa (Primary)
- System (Secondary)
- Email Service (Secondary)
- Distance Calculator Service (Secondary)

**Pre-conditions:**
- Calon penyewa memiliki dokumen yang diperlukan
- System dapat mengakses external services
- Email service operational

**Main Flow Steps:**

1. **Registration Initiation Step**
   Calon penyewa mengakses portal registrasi Rusunawa. System menampilkan pilihan tipe penyewa: Mahasiswa atau Non-Mahasiswa dengan deskripsi masing-masing tipe.

2. **Tenant Type Selection Step**
   User memilih tipe penyewa yang sesuai. System menampilkan form registrasi yang berbeda berdasarkan tipe: form mahasiswa include field NIM, universitas, fakultas; form non-mahasiswa include pekerjaan dan instansi.

3. **Personal Data Input Step**
   User mengisi data personal lengkap: nama lengkap, email, nomor telepon, gender (L/P), tempat lahir, tanggal lahir, dan alamat asal lengkap. System melakukan real-time validation untuk setiap field.

4. **Location Processing Step**
   System menggunakan alamat asal untuk calculate distance ke Rusunawa menggunakan Google Maps API atau similar service. Distance digunakan untuk priority calculation dalam waiting list.

5. **Data Validation Step**
   System melakukan comprehensive validation: email uniqueness check, phone number format validation, age requirement (minimal 17 tahun), dan completeness check semua required fields.

6. **Account Creation Step**
   Jika validasi pass, system create tenant record dalam database dengan status "pending email verification". System generate unique verification token dengan expiration time.

7. **Email Verification Step**
   System mengirim verification email ke alamat yang didaftarkan containing verification link. Email include welcome message dan instructions untuk melengkapi proses registrasi.

8. **Verification Completion Step**
   User click verification link dalam email. System validate token dan update account status menjadi "email verified". User di-redirect ke document upload page.

**Alternative Flows:**
- **AF1 - Duplicate Email**: Jika email sudah terdaftar, tampilkan error dan suggest login
- **AF2 - Invalid Age**: Jika umur kurang dari 17 tahun, reject registration
- **AF3 - Email Service Down**: Queue email untuk later delivery dan inform user

---

### 2.2 Document Verification Process  

**Actors:**
- Penyewa (Primary)
- Admin (Secondary)
- Wakil Direktorat (Secondary)
- Document Processing Service (Secondary)

**Pre-conditions:**
- Penyewa sudah verify email
- Required documents tersedia (KTP, Surat Perjanjian)
- Document processing service operational

**Main Flow Steps:**

1. **Document Upload Initiation Step**
   Penyewa mengakses document upload page. System menampilkan list required documents (KTP, Surat Perjanjian) dengan upload requirements: format PDF/JPG/PNG, max 5MB per file.

2. **File Selection & Validation Step**
   User select file untuk upload. System melakukan client-side validation: file format check, file size validation, dan image quality assessment jika applicable.

3. **File Upload & Storage Step**
   System upload file ke secure storage dengan encrypted filename. System generate thumbnail dan extract metadata (file size, mime type, upload timestamp).

4. **OCR & Content Extraction Step**
   System melakukan OCR processing untuk extract text content dari document. System extract key data points dan melakukan auto-validation terhadap common document fields.

5. **Admin Review Queue Step**
   System add document ke admin review queue dengan priority berdasarkan upload time dan auto-validation score. System notify admin team tentang new document yang perlu direview.

6. **Admin Quality Review Step**
   Admin membuka document untuk quality assessment. Admin check image clarity, document completeness, data consistency, dan overall document validity.

7. **Content Verification Step**
   Admin verify extracted data terhadap document content. Admin check consistency antara OCR results dengan visual document content dan identify any discrepancies.

8. **Admin Decision Step**
   Admin membuat keputusan: approve untuk forward ke Wakil Direktorat, reject dengan specific reason, atau request re-upload dengan detailed feedback.

9. **Wakil Direktorat Final Review Step**
   Jika approved oleh admin, document dikirim ke Wakil Direktorat untuk final approval. Wakil Direktorat review document completeness dan make final approval decision.

10. **Status Update & Notification Step**
    System update document status berdasarkan final decision dan notify penyewa via email. System juga update tenant overall status jika semua required documents approved.

**Alternative Flows:**
- **AF1 - Poor Quality**: Request re-upload dengan specific quality requirements
- **AF2 - Incomplete Document**: Request additional information atau document pages
- **AF3 - Suspicious Document**: Escalate ke security team untuk fraud investigation

---

## 3. PROSES MANAJEMEN KAMAR (Room Management)

### 3.1 Room Creation Process

**Actors:**
- Admin (Primary)
- System (Secondary)
- Dynamic Pricing Service (Secondary)

**Pre-conditions:**
- Admin memiliki authority untuk create rooms
- Room classification sudah terdefinisi
- Dynamic pricing rules sudah dikonfigurasi

**Main Flow Steps:**

1. **Room Creation Initiation Step**
   Admin access room management module dan click "Create New Room". System menampilkan room creation form dengan semua required fields dan validation rules.

2. **Basic Information Input Step**
   Admin input basic room information: room number (must be unique), floor number, area dalam square meters, dan basic description room features.

3. **Classification Selection Step**
   Admin select room classification dari predefined options: Perempuan, Laki-laki, VIP, atau Ruang Rapat. Classification ini akan menentukan pricing rules dan access restrictions.

4. **Capacity Configuration Step**
   Admin set room capacity (1-4 people). System validate capacity sesuai dengan room classification rules dan ensure consistency dengan area room.

5. **Amenities Assignment Step**
   Admin select amenities yang tersedia di room dari predefined list: AC, WiFi, private bathroom, wardrobe, study desk, dll. System track quantity dan condition setiap amenity.

6. **Image Upload Step**
   Admin upload room images (minimum 3 images required). System process images untuk generate thumbnails, optimize untuk web display, dan create image gallery.

7. **Availability Setup Step**
   Admin set initial room status sebagai "Available" dan configure availability calendar. System create default availability schedule dan pricing parameters.

8. **Dynamic Pricing Activation Step**
   System automatically calculate dan assign dynamic pricing rules berdasarkan room classification. Pricing akan calculated real-time saat booking berdasarkan tenant type.

9. **Validation & Creation Step**
   System melakukan final validation untuk ensure semua required fields complete dan consistent. System create room record dalam database dan assign unique room ID.

10. **Notification & Completion Step**
    System notify team tentang new room availability dan update room inventory dashboard. Room becomes available untuk booking immediately.

**Alternative Flows:**
- **AF1 - Duplicate Room Number**: Show error dan suggest alternative room numbers
- **AF2 - Invalid Capacity**: Validate capacity sesuai building regulations
- **AF3 - Missing Images**: Require minimum image upload before room activation

---

### 3.2 Dynamic Pricing Calculation Process

**Actors:**
- Booking System (Primary)
- Pricing Engine (Secondary)
- Configuration Service (Secondary)

**Pre-conditions:**
- Room classification terdefinisi
- Tenant type sudah identified
- Pricing rules sudah dikonfigurasi dalam system

**Main Flow Steps:**

1. **Pricing Request Initiation Step**
   System receive pricing request dengan parameters: room_id, tenant_type, rental_type (harian/bulanan), check_in_date, check_out_date. System validate semua required parameters.

2. **Room Classification Retrieval Step**
   System query database untuk get room classification (Perempuan/Laki-laki/VIP/Ruang Rapat) dan associated metadata. System juga check room availability untuk specified dates.

3. **Tenant Type Analysis Step**
   System analyze tenant type (Mahasiswa/Non-Mahasiswa) dan determine applicable pricing tier. Different tenant types have different pricing structures untuk encourage student accommodation.

4. **Base Rate Calculation Step**
   System calculate base rate berdasarkan room classification dan tenant type matrix:
   - Mahasiswa + Standard Room: Rp 300.000/bulan (Laki-laki), Rp 350.000/bulan (Perempuan)
   - Non-Mahasiswa + Standard Room: Rp 500.000/bulan
   - VIP Room: Rp 500.000/bulan (both tenant types)
   - Ruang Rapat: Rp 500.000/hari (daily only)

5. **Duration Calculation Step**
   System calculate total duration berdasarkan check-in dan check-out dates. For monthly rentals, system calculate months dan pro-rate partial months. For daily rentals, calculate exact days.

6. **Total Cost Calculation Step**
   System multiply base rate dengan duration untuk get subtotal. System tambah administrative fees (10% dari subtotal) dan applicable taxes sesuai dengan regulations.

7. **Discount Application Step**
   System check untuk applicable discounts: long-term stay discounts, early booking discounts, student discounts, atau promotional discounts yang sedang active.

8. **Final Price Generation Step**
   System generate final pricing breakdown dengan detail: base rate, duration, subtotal, administrative fees, taxes, discounts, dan total amount. System juga include payment terms dan due dates.

9. **Price Validity Assignment Step**
   System assign validity period untuk generated price (typically 24 hours) untuk ensure price consistency during booking process. After validity expires, price perlu recalculated.

10. **Response & Caching Step**
    System return pricing information ke requesting service dan cache result untuk performance optimization. Cache key based pada input parameters untuk quick retrieval.

**Special Pricing Rules:**
- **Ruang Rapat**: Only daily rental available, no monthly option
- **Student Discount**: Mahasiswa get preferential rates untuk standard rooms
- **VIP Premium**: VIP rooms same rate regardless of tenant type
- **Administrative Fee**: 10% dari base rate untuk semua bookings

---

## 4. PROSES MANAJEMEN BOOKING (Booking Management)

### 4.1 Booking Creation & Approval Process

**Actors:**
- Penyewa (Primary)
- Admin (Secondary)
- Wakil Direktorat (Secondary)
- Payment System (Secondary)

**Pre-conditions:**
- Penyewa sudah verified dan documents approved
- Room tersedia untuk selected dates
- Payment system operational

**Main Flow Steps:**

1. **Room Selection Step**
   Penyewa browse available rooms dengan filters: gender compatibility, price range, amenities, check-in/check-out dates. System menampilkan rooms yang match criteria dengan real-time availability.

2. **Booking Details Input Step**
   Penyewa select specific room dan input booking details: check-in date, check-out date, rental type (harian/bulanan), special requests atau notes untuk admin.

3. **Cost Calculation Step**
   System calculate total booking cost menggunakan dynamic pricing engine. System tampilkan detailed cost breakdown: base rate, duration, administrative fees, taxes, dan total amount.

4. **Booking Submission Step**
   Penyewa review booking summary dan submit booking request. System create booking record dengan status "Pending" dan generate unique booking ID untuk tracking.

5. **Document Status Verification Step**
   System automatically check penyewa document approval status. Jika documents belum approved, system reject booking dengan message untuk complete document verification first.

6. **Admin Review Initiation Step**
   System add booking ke admin review queue dan notify admin team. Admin receive notification dengan booking details dan penyewa profile information.

7. **Admin Assessment Step**
   Admin review booking details, check room availability conflicts, verify penyewa eligibility, dan assess overall booking validity. Admin dapat add review notes untuk Wakil Direktorat.

8. **Wakil Direktorat Approval Step**
   Admin forward booking ke Wakil Direktorat untuk final approval. Wakil Direktorat review admin notes, booking details, dan make approval decision dengan proper authorization check.

9. **Approval Decision Processing Step**
   Jika approved, system update booking status menjadi "Approved" dan generate payment invoice. Jika rejected, system update status menjadi "Rejected" dengan detailed rejection reason.

10. **Payment Invoice Generation Step**
    System generate payment invoice dengan payment instructions untuk both manual transfer dan Midtrans payment options. Invoice include payment deadline (24 hours) dan bank details.

11. **Notification & Next Steps Step**
    System send notification ke penyewa tentang booking approval/rejection. Untuk approved bookings, include payment instructions dan deadline. Untuk rejected bookings, include improvement suggestions.

**Alternative Flows:**
- **AF1 - Document Issues**: Auto-reject booking dan direct penyewa untuk complete documents
- **AF2 - Room Conflict**: Suggest alternative rooms atau dates
- **AF3 - Payment Timeout**: Auto-cancel booking after 24 hours without payment

---

### 4.2 RBAC Implementation untuk Booking Approval

**Actors:**
- Admin (Secondary)
- Wakil Direktorat (Primary)
- Authorization Service (Secondary)

**Pre-conditions:**
- User sudah authenticated dengan valid JWT token
- Role-based permissions sudah dikonfigurasi
- Booking sudah dalam approval queue

**Main Flow Steps:**

1. **Authorization Request Step**
   User attempt untuk access booking approval functionality. System extract JWT token dari request header dan validate token authenticity dan expiration.

2. **Role Verification Step**
   System decode JWT payload untuk extract user role dan permissions. System check role terhadap required permissions untuk booking approval actions.

3. **Admin Role Processing Step**
   Untuk admin role: system allow access untuk view booking details, add review notes, dan forward ke Wakil Direktorat. Admin cannot approve atau reject bookings directly.

4. **Wakil Direktorat Role Processing Step**
   Untuk wakil_direktorat role: system allow full approval authority including approve booking, reject booking, modify booking terms, dan override admin recommendations.

5. **Approval Action Execution Step**
   Berdasarkan user role, system enable appropriate actions. System validate each action terhadap user authority dan ensure proper approval hierarchy.

6. **Audit Trail Creation Step**
   System create detailed audit record untuk every approval action: user_id, role, booking_id, action_type, decision_reason, timestamp, IP address, dan user_agent.

7. **Status Update & Synchronization Step**
   System update booking status dalam database dan broadcast change ke all connected systems. System ensure real-time synchronization across admin dashboard, mobile app, dan reporting systems.

8. **Notification Distribution Step**
   System send appropriate notifications: approval confirmation ke penyewa, status update ke admin team, dan escalation alerts jika required.

9. **Business Rule Enforcement Step**
   System enforce business rules: payment invoice generation untuk approved bookings, automatic room hold release untuk rejected bookings, dan waiting list activation untuk room conflicts.

**Role-Specific Capabilities:**
- **Admin**: Review, comment, forward (NO approval authority)
- **Wakil Direktorat**: Full approval authority, final decision maker

---

## 5. PROSES MANAJEMEN PEMBAYARAN (Payment Management)

### 5.1 Manual Payment Verification Process

**Actors:**
- Penyewa (Primary)
- Admin (Secondary)
- Wakil Direktorat (Secondary)
- Bank System (External)

**Pre-conditions:**
- Booking sudah approved
- Payment invoice sudah generated
- Bank transfer sudah completed oleh penyewa

**Main Flow Steps:**

1. **Payment Proof Upload Step**
   Penyewa upload bukti transfer bank melalui payment portal. System validate file format (PDF/JPG/PNG), file size (<5MB), dan image quality untuk ensure readability.

2. **Payment Information Extraction Step**
   System extract payment information dari uploaded proof: transfer amount, transfer date/time, bank reference number, sender account details, dan recipient verification.

3. **Admin Notification Step**
   System notify admin team tentang new payment proof submission. Notification include booking details, payment amount, dan direct link ke payment verification interface.

4. **Admin Initial Review Step**
   Admin open payment proof untuk initial quality assessment. Admin check image clarity, completeness of information, dan basic validation terhadap expected payment amount.

5. **Payment Details Verification Step**
   Admin verify payment details terhadap invoice: amount matching (exact atau acceptable variance), transfer date within deadline, correct bank account recipient, dan valid transfer reference.

6. **Bank Statement Cross-Reference Step**
   Admin check bank statement atau banking system untuk confirm actual receipt of payment. Admin verify transaction exists dengan matching amount, date, dan reference number.

7. **Admin Review Decision Step**
   Admin make initial decision: approve untuk forward ke Wakil Direktorat (jika payment valid), reject dengan specific reason (jika payment invalid atau insufficient), atau request clarification dari penyewa.

8. **Wakil Direktorat Final Verification Step**
   Untuk payments forwarded oleh admin, Wakil Direktorat perform final verification. Wakil Direktorat review admin notes, payment proof, dan make final approval decision.

9. **Payment Status Update Step**
   System update payment status berdasarkan final decision: "Verified" untuk approved payments, "Failed" untuk rejected payments. System also update related booking status untuk trigger next workflow steps.

10. **Confirmation & Receipt Generation Step**
    System generate payment receipt untuk verified payments dan send confirmation ke penyewa. System also trigger booking confirmation workflow dan room assignment process.

**Alternative Flows:**
- **AF1 - Insufficient Payment**: Request additional payment untuk cover difference
- **AF2 - Late Payment**: Apply late fees sesuai payment terms
- **AF3 - Fraudulent Payment**: Escalate ke security team untuk investigation

---

### 5.2 Midtrans Integration Process

**Actors:**
- Penyewa (Primary)
- Midtrans System (External)
- Backend System (Secondary)
- Webhook Handler (Secondary)

**Pre-conditions:**
- Booking sudah approved
- Midtrans integration configured
- Penyewa choose Midtrans payment option

**Main Flow Steps:**

1. **Payment Method Selection Step**
   Penyewa select Midtrans payment option dari available payment methods. System menampilkan available Midtrans payment channels: credit card, bank transfer, e-wallet, QRIS.

2. **Transaction Initialization Step**
   System send transaction creation request ke Midtrans API dengan payment details: order_id (booking_id), gross_amount, customer_details, dan item_details. System receive Snap token dari Midtrans.

3. **Midtrans Snap Interface Step**
   System redirect penyewa ke Midtrans Snap interface menggunakan received token. Penyewa interact dengan Midtrans untuk complete payment menggunakan preferred payment method.

4. **Payment Processing Step**
   Midtrans process payment sesuai selected method. Midtrans handle all payment validation, fraud detection, dan transaction security untuk ensure safe payment processing.

5. **Webhook Notification Step**
   Midtrans send real-time notification ke system webhook endpoint dengan transaction status update. Webhook include transaction_status, fraud_status, settlement_time, dan payment_type.

6. **Webhook Verification Step**
   System verify webhook authenticity menggunakan signature verification dengan Midtrans server key. System also validate webhook content untuk ensure data integrity.

7. **Transaction Status Processing Step**
   System process transaction status: "settlement" untuk successful payment, "pending" untuk awaiting payment, "failure" untuk failed payment, "cancel" untuk cancelled payment.

8. **Database Update Step**
   System update payment record dalam database dengan transaction details dari Midtrans. System also update booking status untuk trigger subsequent workflow steps.

9. **Status Synchronization Step**
   System trigger real-time status synchronization menggunakan database triggers. All related records (booking, invoice, notifications) automatically updated untuk maintain data consistency.

10. **Confirmation & Receipt Step**
    System send payment confirmation ke penyewa dengan transaction details dan digital receipt. System also trigger booking confirmation dan room assignment workflow.

**Midtrans Status Handling:**
- **Settlement**: Payment success - trigger booking confirmation
- **Pending**: Payment in progress - monitor untuk completion
- **Failure**: Payment failed - allow retry atau alternative payment
- **Cancel**: Payment cancelled - release room hold

---

## 6. PROSES MANAJEMEN ISSUE (Issue Management)

### 6.1 Issue Reporting & Tracking Process

**Actors:**
- Penyewa (Primary)
- Admin (Secondary)
- Wakil Direktorat (Secondary)
- Maintenance Team (External)

**Pre-conditions:**
- Penyewa sudah check-in dan memiliki active booking
- Issue reporting system operational
- Maintenance team tersedia

**Main Flow Steps:**

1. **Issue Identification Step**
   Penyewa mengidentifikasi masalah di kamar atau fasilitas Rusunawa: kerusakan AC, masalah listrik, kebocoran air, WiFi tidak berfungsi, atau keluhan kebersihan. Penyewa decide untuk report issue melalui system.

2. **Issue Reporting Initiation Step**
   Penyewa mengakses issue reporting module melalui tenant portal atau mobile app. System menampilkan form pelaporan dengan kategori issue: maintenance, cleanliness, security, noise, facilities, other.

3. **Issue Details Input Step**
   Penyewa mengisi detail lengkap issue: kategori masalah, deskripsi detail, lokasi spesifik (room number/area), tingkat urgensi (low/medium/high/urgent), dan upload foto evidence jika diperlukan.

4. **Issue Validation & Submission Step**
   System melakukan validation untuk ensure completeness informasi: required fields terisi, kategori valid, deskripsi adequate. System generate unique issue ticket number dan timestamp submission.

5. **Automatic Priority Assignment Step**
   System automatically assign priority level berdasarkan kategori dan urgency: electrical/water issues = high priority, AC/WiFi = medium priority, cosmetic issues = low priority. Emergency situations automatically flagged as urgent.

6. **Admin Notification & Assignment Step**
   System notify admin team tentang new issue report. Admin receive notification dengan issue details dan dapat assign issue ke appropriate maintenance team atau vendor berdasarkan issue category.

7. **Admin Initial Assessment Step**
   Admin review issue details, validate legitimacy, assess resource requirements, dan estimate resolution time. Admin dapat reclassify priority jika necessary dan add internal notes untuk maintenance team.

8. **Maintenance Team Assignment Step**
   Admin assign issue ke specific maintenance team member atau external vendor. Assignment include issue details, priority level, expected completion time, dan any special instructions atau safety requirements.

9. **Work Progress Tracking Step**
   Maintenance team update work progress dalam system: work started, parts ordered, work in progress, waiting for approval, work completed. Each update automatically notify admin dan dapat visible ke penyewa.

10. **Resolution Verification Step**
    Setelah maintenance team report completion, admin conduct verification check. Admin visit location untuk confirm issue resolved, quality check work performed, dan ensure penyewa satisfaction.

11. **Wakil Direktorat Approval Step**
    Untuk high-cost repairs (>Rp 1.000.000) atau structural changes, Wakil Direktorat must approve completion dan associated costs. Wakil Direktorat review work performed dan cost justification.

12. **Issue Closure & Feedback Step**
    System update issue status ke "Resolved" dan notify penyewa tentang completion. System request feedback dari penyewa regarding resolution quality dan overall satisfaction dengan handling process.

**Alternative Flows:**
- **AF1 - Emergency Issue**: Immediate escalation ke admin dan maintenance untuk urgent response
- **AF2 - Recurring Issue**: Link dengan previous tickets untuk pattern analysis
- **AF3 - Vendor Required**: Escalate ke external vendor dengan proper procurement process

---

### 6.2 Issue Escalation & Management Process

**Actors:**
- Admin (Primary)
- Wakil Direktorat (Secondary)
- Maintenance Team (Secondary)
- External Vendors (External)

**Pre-conditions:**
- Issue sudah reported dan dalam system
- Escalation rules sudah terdefinisi
- Approval authorities established

**Main Flow Steps:**

1. **Issue Evaluation Step**
   Admin evaluate incoming issue berdasarkan multiple factors: safety impact, cost implications, tenant satisfaction risk, compliance requirements, dan resource availability untuk determine handling approach.

2. **Complexity Assessment Step**
   Admin assess issue complexity: routine maintenance (handled internally), specialized repair (external vendor required), emergency response (immediate action), atau policy violation (disciplinary process).

3. **Resource Planning Step**
   Admin plan resource allocation: internal maintenance team availability, budget approval requirements, external vendor procurement needs, dan timeline estimation untuk completion.

4. **Cost Authorization Step**
   Admin check cost implications: under Rp 500.000 (admin authority), Rp 500.000-1.000.000 (admin approval dengan documentation), over Rp 1.000.000 (requires Wakil Direktorat approval).

5. **Vendor Procurement Step**
   Jika external vendor required, admin initiate procurement process: vendor quotation requests, cost comparison, vendor selection, contract negotiation, dan service level agreement establishment.

6. **Wakil Direktorat Escalation Step**
   Untuk major issues atau high costs, admin escalate ke Wakil Direktorat dengan comprehensive report: issue details, cost analysis, vendor recommendations, risk assessment, dan proposed resolution timeline.

7. **Approval Decision Processing Step**
   Wakil Direktorat review escalated issues dan make approval decisions: approve with budget allocation, approve with modifications, request additional information, atau reject dengan alternative solutions.

8. **Implementation Coordination Step**
   Admin coordinate implementation berdasarkan approved plan: schedule maintenance work, coordinate dengan penyewa untuk access, ensure safety protocols, dan manage vendor activities jika applicable.

9. **Quality Assurance Step**
   Admin conduct quality checks throughout process: work progress monitoring, safety compliance verification, vendor performance evaluation, dan interim penyewa communication untuk satisfaction tracking.

10. **Cost Control & Documentation Step**
    Admin track actual costs terhadap approved budget, document any variances, maintain vendor performance records, dan prepare cost reports untuk Wakil Direktorat review.

11. **Performance Analysis Step**
    System analyze issue resolution patterns: common issue types, resolution times, cost trends, vendor performance, penyewa satisfaction scores untuk continuous improvement.

12. **Process Improvement Step**
    Wakil Direktorat review performance analytics dan implement process improvements: preventive maintenance schedules, vendor contract optimization, staff training needs, atau system enhancements.

**Escalation Triggers:**
- **Cost >Rp 1.000.000**: Automatic Wakil Direktorat approval required
- **Safety Issues**: Immediate escalation regardless of cost
- **Recurring Issues**: Pattern analysis dan root cause investigation
- **Vendor Delays**: Performance review dan contract enforcement

---

## CORRECTED ROLE STRUCTURE (Admin & Wakil Direktorat Only):

### Role-Specific Authorities & Responsibilities:

**ADMIN Role:**
- **User Management**: View dan manage tenant data, tidak dapat create admin users
- **Review Authority**: Can review documents, bookings, payments (NO approval authority)
- **Issue Management**: Can assign, coordinate, approve low-cost maintenance (<Rp 500.000)
- **Room Management**: Create, update, manage room data dan availability
- **Data Access**: Full read/write access untuk operational data
- **Reporting**: Generate operational reports dan analytics

**WAKIL DIREKTORAT Role:**
- **Final Approval Authority**: Approve bookings, payments, documents
- **High-level Decisions**: Approve major expenses, policy changes, vendor contracts
- **Strategic Oversight**: Analytics access, performance review, system configuration
- **Escalation Handler**: Final decision maker untuk escalated issues
- **Audit Authority**: Access audit trails, compliance reports, security logs
- **System Administration**: Can override admin decisions, bulk operations

### Simplified Permission Matrix:

| Function | Admin | Wakil Direktorat |
|----------|-------|------------------|
| View Data | ✅ | ✅ |
| Manage Data | ✅ | ✅ |
| Review Submissions | ✅ | ✅ |
| Approve Bookings | ❌ | ✅ |
| Approve Payments | ❌ | ✅ |
| Approve Documents | ❌ | ✅ |
| Approve High-Cost Issues | ❌ | ✅ |
| System Configuration | ❌ | ✅ |
| User Management | ❌ | ✅ |
| Audit Access | Limited | ✅ |

---

## Updated Implementation Package Structure:

```
Rusunawa System
├── User Management
├── Tenant Management  
├── Room Management
├── Booking Management
├── Payment Management
├── Document Management
└── Issue Management
```

---
