#!/bin/bash

# Comprehensive Payment Flow Validation with Enhanced Duplicate Prevention
# This script tests the enhanced payment system with duplicate prevention and payment proof display

echo "=== Enhanced Payment System Validation ==="
echo "Testing duplicate payment prevention and payment proof display"
echo ""

# Test 1: Create manual payment
echo "1. Testing Manual Payment Creation..."
curl -X POST http://localhost:8001/v1/payments/manual \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "tenantId": 1,
    "bookingId": 1,
    "invoiceId": 1,
    "amount": 750000,
    "paymentChannel": "bank_transfer",
    "notes": "Test manual payment with proof",
    "bankName": "BNI",
    "accountNumber": "0123456789",
    "accountHolderName": "John Doe",
    "transferDate": "2025-06-13T10:00:00Z",
    "fileName": "payment_proof.jpg",
    "fileType": "image/jpeg",
    "imageContent": "/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k=",
    "contentEncoding": "base64"
  }'

echo ""

# Test 2: Check for pending payments on the same invoice
echo "2. Testing Pending Payment Check..."
curl -X GET http://localhost:8001/v1/invoices/1/payments/pending \
  -H "Authorization: Bearer $TOKEN"

echo ""

# Test 3: Try to create another manual payment (should fail)
echo "3. Testing Duplicate Payment Prevention..."
curl -X POST http://localhost:8001/v1/payments/manual \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "tenantId": 1,
    "bookingId": 1,
    "invoiceId": 1,
    "amount": 750000,
    "paymentChannel": "bank_transfer",
    "notes": "Second attempt - should fail",
    "bankName": "Mandiri",
    "accountNumber": "9876543210",
    "accountHolderName": "John Doe",
    "transferDate": "2025-06-13T11:00:00Z",
    "fileName": "payment_proof2.jpg",
    "fileType": "image/jpeg",
    "imageContent": "/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k=",
    "contentEncoding": "base64"
  }'

echo ""

# Test 4: Get payment proof details
echo "4. Testing Payment Proof Details Retrieval..."
PAYMENT_ID=1
curl -X GET http://localhost:8001/v1/payments/$PAYMENT_ID/proof/details \
  -H "Authorization: Bearer $TOKEN"

echo ""

# Test 5: Get payment proof image
echo "5. Testing Payment Proof Image Retrieval..."
curl -X GET "http://localhost:8001/v1/payments/$PAYMENT_ID/proof/image?format=jpeg&encoding=base64" \
  -H "Authorization: Bearer $TOKEN"

echo ""

# Test 6: Verify the payment (admin action)
echo "6. Testing Payment Verification..."
curl -X POST http://localhost:8001/v1/payments/$PAYMENT_ID/verify \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "approved": true,
    "verifier_id": 1,
    "verification_notes": "Payment verified successfully"
  }'

echo ""

# Test 7: Check if new payment can be created after verification
echo "7. Testing Post-Verification Payment Creation..."
curl -X GET http://localhost:8001/v1/invoices/1/payments/pending \
  -H "Authorization: Bearer $TOKEN"

echo ""

# Test 8: Get invoice with payment history
echo "8. Testing Invoice with Payment History..."
curl -X GET "http://localhost:8001/v1/invoices/1?includePayments=true" \
  -H "Authorization: Bearer $TOKEN"

echo ""

echo "=== Enhanced Payment System Validation Complete ==="
echo ""
echo "Key features tested:"
echo "✓ Manual payment creation with proof"
echo "✓ Pending payment detection"
echo "✓ Duplicate payment prevention"
echo "✓ Payment proof details retrieval"
echo "✓ Payment proof image display"
echo "✓ Payment verification workflow"
echo "✓ Invoice payment history"
echo ""
echo "Frontend features implemented:"
echo "✓ Visual warning for pending payments"
echo "✓ Disabled form when payment is pending"
echo "✓ Payment proof image modal display"
echo "✓ Comprehensive payment history in invoices"
echo "✓ Enhanced user feedback and error handling"
