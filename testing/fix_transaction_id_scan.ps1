#!/usr/bin/env pwsh

# Fix transaction_id NULL scanning issue in payment repositories

Write-Host "Fixing transaction_id NULL scanning issue..." -ForegroundColor Green

# First, let's create a backup of the files
$repoPath = "internal\repository\payment"
$backupPath = "backup_payment_repo_$(Get-Date -Format 'yyyyMMdd_HHmmss')"

Write-Host "Creating backup..." -ForegroundColor Yellow
Copy-Item -Path $repoPath -Destination $backupPath -Recurse

# Fix the payment.go file by replacing problematic scans with sql.NullString
$paymentGoPath = "internal\repository\payment\payment.go"

Write-Host "Reading $paymentGoPath..." -ForegroundColor Yellow
$content = Get-Content -Path $paymentGoPath -Raw

# Replace transaction_id scans in payment.go
$content = $content -replace '&payment\.TransactionID', '&transactionID'

# Add transactionID variable declarations where missing
$content = $content -replace '(var\s+[^}]*verifiedBy\s+sql\.NullInt32[^}]*)(var\s+[^}]*(?:midtransToken|redirectURL)[^}]*sql\.NullString)', '$1$2, transactionID'

# Handle nullable transaction_id assignment after scan operations
$patterns = @(
    # Pattern for blocks that have redirectURL but missing transactionID assignment
    '(\s+if redirectURL\.Valid \{\s+payment\.RedirectURL = redirectURL\.String\s+\})'
    # Pattern for blocks that don't have redirectURL
    '(\s+if midtransToken\.Valid \{\s+payment\.MidtransToken = midtransToken\.String\s+\}(?!\s+if redirectURL\.Valid))'
)

$replacements = @(
    '$1

	if transactionID.Valid {
		payment.TransactionID = transactionID.String
	}'
    '$1

	if transactionID.Valid {
		payment.TransactionID = transactionID.String
	}'
)

for ($i = 0; $i -lt $patterns.Count; $i++) {
    $content = $content -replace $patterns[$i], $replacements[$i]
}

Write-Host "Writing updated $paymentGoPath..." -ForegroundColor Yellow
Set-Content -Path $paymentGoPath -Value $content

Write-Host "Transaction ID scanning issues fixed!" -ForegroundColor Green
Write-Host "Backup created at: $backupPath" -ForegroundColor Cyan

Write-Host "You can now test the payment system to verify the fix works." -ForegroundColor Yellow
