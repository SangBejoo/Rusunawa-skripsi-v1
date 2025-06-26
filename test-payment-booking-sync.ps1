# Test Payment-Booking Status Synchronization
# This script tests that booking payment_status is updated when payments are verified

$baseUrl = "http://localhost:8001/v1"
$headers = @{
    "Content-Type" = "application/json"
}

Write-Host "🔄 Testing Payment-Booking Status Synchronization..." -ForegroundColor Green
Write-Host "Base URL: $baseUrl" -ForegroundColor Yellow

# Test the specific booking and payment from your example
$bookingId = 2
$paymentId = 1

Write-Host ""
Write-Host "📋 Step 1: Check current booking status..." -ForegroundColor Cyan

try {
    $booking = Invoke-RestMethod -Uri "$baseUrl/bookings/$bookingId" -Method GET -Headers $headers
    Write-Host "✅ Current Booking Status:" -ForegroundColor Green
    Write-Host "   Booking ID: $($booking.booking.bookingId)" -ForegroundColor White
    Write-Host "   Status: $($booking.booking.status)" -ForegroundColor White
    Write-Host "   Payment Status: $($booking.booking.paymentStatus)" -ForegroundColor White
    Write-Host "   Total Amount: Rp $($booking.booking.totalAmount)" -ForegroundColor White
} catch {
    Write-Host "❌ Failed to get booking details: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "💰 Step 2: Check current payment status..." -ForegroundColor Cyan

try {
    $payment = Invoke-RestMethod -Uri "$baseUrl/payments/$paymentId" -Method GET -Headers $headers
    Write-Host "✅ Current Payment Status:" -ForegroundColor Green
    Write-Host "   Payment ID: $($payment.payment.paymentId)" -ForegroundColor White
    Write-Host "   Status: $($payment.payment.status)" -ForegroundColor White
    Write-Host "   Amount: Rp $($payment.payment.amount)" -ForegroundColor White
    Write-Host "   Transaction ID: $($payment.payment.transactionId)" -ForegroundColor White
    Write-Host "   Verified By User ID: $($payment.payment.verifiedByUserId)" -ForegroundColor White
    Write-Host "   Verified By Role: $($payment.payment.verifiedByRole)" -ForegroundColor White
    Write-Host "   Verification Notes: $($payment.payment.verificationNotes)" -ForegroundColor White
} catch {
    Write-Host "❌ Failed to get payment details: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "📊 Step 3: Check related invoice status..." -ForegroundColor Cyan

$invoiceId = $payment.payment.invoiceId
if ($invoiceId -gt 0) {
    try {
        $invoice = Invoke-RestMethod -Uri "$baseUrl/invoices/$invoiceId" -Method GET -Headers $headers
        Write-Host "✅ Current Invoice Status:" -ForegroundColor Green
        Write-Host "   Invoice ID: $($invoice.invoice.invoiceId)" -ForegroundColor White
        Write-Host "   Status: $($invoice.invoice.status)" -ForegroundColor White
        Write-Host "   Total Amount: Rp $($invoice.invoice.totalAmount)" -ForegroundColor White
        Write-Host "   Paid Date: $($invoice.invoice.paidDate)" -ForegroundColor White
    } catch {
        Write-Host "❌ Failed to get invoice details: $($_.Exception.Message)" -ForegroundColor Red
    }
} else {
    Write-Host "⚠️  No invoice linked to this payment" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "🔍 Step 4: Expected Status Analysis..." -ForegroundColor Cyan

if ($payment.payment.status -eq "verified" -and $invoice.invoice.status -eq "paid") {
    Write-Host "✅ Payment is verified and invoice is paid" -ForegroundColor Green
    if ($booking.booking.paymentStatus -eq "paid") {
        Write-Host "✅ Booking payment status is correctly synced: paid" -ForegroundColor Green
        Write-Host "🎉 All statuses are properly synchronized!" -ForegroundColor Green
    } else {
        Write-Host "❌ ISSUE FOUND: Booking payment status should be 'paid' but is '$($booking.booking.paymentStatus)'" -ForegroundColor Red
        Write-Host "🔧 This indicates the synchronizeBookingStatus function is not working correctly" -ForegroundColor Red
    }
} elseif ($payment.payment.status -eq "verified") {
    Write-Host "✅ Payment is verified" -ForegroundColor Green
    if ($booking.booking.paymentStatus -eq "partially_paid" -or $booking.booking.paymentStatus -eq "paid") {
        Write-Host "✅ Booking payment status reflects payment verification" -ForegroundColor Green
    } else {
        Write-Host "❌ ISSUE FOUND: Booking payment status should reflect payment verification" -ForegroundColor Red
    }
} else {
    Write-Host "ℹ️  Payment is not yet verified, booking status sync not expected" -ForegroundColor Blue
}

Write-Host ""
Write-Host "📈 Step 5: Verify Midtrans auto-verification fields..." -ForegroundColor Cyan

if ($payment.payment.verifiedByRole -eq "midtrans") {
    Write-Host "✅ Payment was auto-verified by Midtrans" -ForegroundColor Green
    Write-Host "   Verified By User ID: $($payment.payment.verifiedByUserId)" -ForegroundColor White
    Write-Host "   Verified By Role: $($payment.payment.verifiedByRole)" -ForegroundColor White
    Write-Host "   Verification Notes: $($payment.payment.verificationNotes)" -ForegroundColor White
} elseif ($payment.payment.verifiedByUserId -gt 0) {
    Write-Host "✅ Payment was manually verified by admin" -ForegroundColor Green
    Write-Host "   Verified By User ID: $($payment.payment.verifiedByUserId)" -ForegroundColor White
    Write-Host "   Verified By Role: $($payment.payment.verifiedByRole)" -ForegroundColor White
} else {
    Write-Host "⚠️  Payment verification fields are not properly set" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "🏁 Test Complete!" -ForegroundColor Green
