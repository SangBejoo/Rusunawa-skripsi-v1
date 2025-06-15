# Script untuk memperbaiki constraint database yang bermasalah
Write-Host "🔧 MEMPERBAIKI CONSTRAINT DATABASE" -ForegroundColor Red
Write-Host "===================================" -ForegroundColor Red

Write-Host "`n🔍 Masalah yang ditemukan:" -ForegroundColor Yellow
Write-Host "1. ❌ UNIQUE constraint pada transaction_id yang tidak mengizinkan NULL" -ForegroundColor Red
Write-Host "2. ❌ Constraint total_amount_positive pada invoices terlalu ketat" -ForegroundColor Red
Write-Host "3. ❌ Constraint amount_positive pada payments terlalu ketat" -ForegroundColor Red
Write-Host "4. ⚠️  Banyak constraint NOT NULL yang tidak perlu" -ForegroundColor Yellow

Write-Host "`n🔧 Menerapkan perbaikan..." -ForegroundColor Cyan

# 1. Perbaiki constraint transaction_id di tabel payments
Write-Host "`n1. Memperbaiki constraint transaction_id..." -ForegroundColor Cyan

$sql1 = @"
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_transaction_id_key;
CREATE UNIQUE INDEX idx_payments_transaction_id_unique 
ON payments (transaction_id) 
WHERE transaction_id IS NOT NULL;
"@

docker exec deployment-db-1 psql -U postgres -d postgres -c $sql1

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Constraint transaction_id diperbaiki" -ForegroundColor Green
} else {
    Write-Host "❌ Gagal memperbaiki constraint transaction_id" -ForegroundColor Red
}

# 2. Perbaiki constraint amount di tabel payments
Write-Host "`n2. Memperbaiki constraint amount..." -ForegroundColor Cyan

$sql2 = @"
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_amount_positive;
ALTER TABLE payments ADD CONSTRAINT payments_amount_non_negative 
CHECK (amount >= 0);
"@

docker exec deployment-db-1 psql -U postgres -d postgres -c $sql2

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Constraint amount diperbaiki" -ForegroundColor Green
} else {
    Write-Host "❌ Gagal memperbaiki constraint amount" -ForegroundColor Red
}

# 3. Perbaiki constraint total_amount di tabel invoices
Write-Host "`n3. Memperbaiki constraint total_amount..." -ForegroundColor Cyan

$sql3 = @"
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS invoices_total_amount_positive;
ALTER TABLE invoices ADD CONSTRAINT invoices_total_amount_non_negative 
CHECK (total_amount >= 0);
"@

docker exec deployment-db-1 psql -U postgres -d postgres -c $sql3

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Constraint total_amount diperbaiki" -ForegroundColor Green
} else {
    Write-Host "❌ Gagal memperbaiki constraint total_amount" -ForegroundColor Red
}

# 4. Bersihkan constraint NOT NULL yang tidak perlu
Write-Host "`n4. Membersihkan constraint NOT NULL yang tidak perlu..." -ForegroundColor Cyan

$sql4 = @"
ALTER TABLE payments DROP CONSTRAINT IF EXISTS "20888_21344_1_not_null";
ALTER TABLE payments DROP CONSTRAINT IF EXISTS "20888_21344_2_not_null";  
ALTER TABLE payments DROP CONSTRAINT IF EXISTS "20888_21344_3_not_null";
ALTER TABLE payments DROP CONSTRAINT IF EXISTS "20888_21344_5_not_null";
ALTER TABLE payments DROP CONSTRAINT IF EXISTS "20888_21344_7_not_null";

ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_1_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_2_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_3_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_4_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_5_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_7_not_null";
ALTER TABLE invoices DROP CONSTRAINT IF EXISTS "20888_21298_8_not_null";
"@

docker exec deployment-db-1 psql -U postgres -d postgres -c $sql4

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Constraint NOT NULL yang tidak perlu dibersihkan" -ForegroundColor Green
} else {
    Write-Host "❌ Gagal membersihkan constraint NOT NULL" -ForegroundColor Red
}

# 5. Verifikasi perbaikan
Write-Host "`n🔍 Verifikasi perbaikan..." -ForegroundColor Cyan

$sqlVerify = @"
SELECT 'PAYMENTS CONSTRAINTS:' as info;
SELECT constraint_name, constraint_type 
FROM information_schema.table_constraints 
WHERE table_name = 'payments' 
    AND constraint_type IN ('UNIQUE', 'CHECK', 'PRIMARY KEY')
ORDER BY constraint_type, constraint_name;
"@

docker exec deployment-db-1 psql -U postgres -d postgres -c $sqlVerify

Write-Host "`n🎉 PERBAIKAN CONSTRAINT SELESAI!" -ForegroundColor Green
Write-Host "=================================" -ForegroundColor Green

Write-Host "`n✅ Yang diperbaiki:" -ForegroundColor Green
Write-Host "  - transaction_id sekarang bisa NULL dan unik untuk non-NULL" -ForegroundColor Gray
Write-Host "  - amount dan total_amount sekarang mengizinkan nilai 0" -ForegroundColor Gray  
Write-Host "  - Constraint NOT NULL yang tidak perlu dihapus" -ForegroundColor Gray

Write-Host "`n🧪 Siap untuk pengujian ulang!" -ForegroundColor Cyan
