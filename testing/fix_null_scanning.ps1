#!/usr/bin/env pwsh

# Fix NULL scanning issues for payment_url and transaction_id in payment repositories

Write-Host "Fixing NULL scanning issues in payment repositories..." -ForegroundColor Green

# File paths
$paymentGoPath = "internal\repository\payment\payment.go"
$paymentRepoPath = "internal\repository\payment\payment_repository.go"

Write-Host "Processing $paymentRepoPath..." -ForegroundColor Yellow

# Read the content
$content = Get-Content -Path $paymentRepoPath -Raw

# Fix variable declarations - add nullable string variables
$content = $content -replace '(var\s+verifiedBy\s+sql\.NullInt32\s+var\s+verifiedAt,\s*paymentDate\s+sql\.NullTime)', '$1`n`t`tvar transactionID, paymentURL sql.NullString'

# Fix scanning calls - replace direct field assignments with nullable variables
$content = $content -replace '&payment\.TransactionID,\s*&payment\.PaymentURL,', '&transactionID,`n`t`t&paymentURL,'

# Add assignment logic after scanning
$patterns = @(
    # Pattern to find blocks with verifiedBy handling but missing our new assignments
    '(\s+if verifiedBy\.Valid \{\s+verifiedByInt := int\(verifiedBy\.Int32\)\s+payment\.VerifiedBy = verifiedByInt\s+\})(?!\s+if transactionID\.Valid)'
)

$replacements = @(
    '$1

	if transactionID.Valid {
		payment.TransactionID = transactionID.String
	}

	if paymentURL.Valid {
		payment.PaymentURL = paymentURL.String
	}'
)

for ($i = 0; $i -lt $patterns.Count; $i++) {
    $content = $content -replace $patterns[$i], $replacements[$i]
}

# Write the updated content
Set-Content -Path $paymentRepoPath -Value $content

Write-Host "Updated $paymentRepoPath" -ForegroundColor Green

# Check for syntax errors
Write-Host "Checking for syntax errors..." -ForegroundColor Yellow
$errorCheck = go build -o nul internal/repository/payment/payment_repository.go 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ No syntax errors in payment_repository.go" -ForegroundColor Green
} else {
    Write-Host "❌ Syntax errors found:" -ForegroundColor Red
    Write-Host $errorCheck -ForegroundColor Yellow
}

Write-Host "NULL scanning fixes applied!" -ForegroundColor Green
