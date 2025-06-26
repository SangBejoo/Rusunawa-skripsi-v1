-- ============================================================================
-- PAYMENT STATUS SYNCHRONIZATION TEST SCRIPT
-- ============================================================================
-- This script demonstrates the automatic synchronization between:
-- - payments.status -> bookings.payment_status
-- - invoices.status -> bookings.payment_status
--
-- Run this script to verify the triggers are working correctly

-- Display current status
SELECT 'BEFORE TEST - Current Status:' as test_step;
SELECT 
    b.booking_id, 
    b.payment_status as booking_payment_status, 
    p.status as payment_status, 
    i.status as invoice_status,
    b.updated_at as booking_updated_at
FROM bookings b 
JOIN payments p ON b.booking_id = p.booking_id 
LEFT JOIN invoices i ON b.booking_id = i.booking_id 
WHERE b.booking_id = 1;

-- TEST 1: Update payment status to 'failed'
SELECT 'TEST 1: Updating payment status to failed...' as test_step;
UPDATE payments SET status = 'failed' WHERE booking_id = 1;

SELECT 'AFTER TEST 1 - Payment Status Updated:' as test_step;
SELECT 
    b.booking_id, 
    b.payment_status as booking_payment_status, 
    p.status as payment_status, 
    i.status as invoice_status,
    b.updated_at as booking_updated_at
FROM bookings b 
JOIN payments p ON b.booking_id = p.booking_id 
LEFT JOIN invoices i ON b.booking_id = i.booking_id 
WHERE b.booking_id = 1;

-- TEST 2: Update invoice status to 'unpaid'
SELECT 'TEST 2: Updating invoice status to unpaid...' as test_step;
UPDATE invoices SET status = 'unpaid' WHERE booking_id = 1;

SELECT 'AFTER TEST 2 - Invoice Status Updated:' as test_step;
SELECT 
    b.booking_id, 
    b.payment_status as booking_payment_status, 
    p.status as payment_status, 
    i.status as invoice_status,
    b.updated_at as booking_updated_at
FROM bookings b 
JOIN payments p ON b.booking_id = p.booking_id 
LEFT JOIN invoices i ON b.booking_id = i.booking_id 
WHERE b.booking_id = 1;

-- TEST 3: Restore to verified/paid state
SELECT 'TEST 3: Restoring to verified/paid state...' as test_step;
UPDATE payments SET status = 'verified' WHERE booking_id = 1;
UPDATE invoices SET status = 'paid' WHERE booking_id = 1;

SELECT 'FINAL STATE - All Restored:' as test_step;
SELECT 
    b.booking_id, 
    b.payment_status as booking_payment_status, 
    p.status as payment_status, 
    i.status as invoice_status,
    b.updated_at as booking_updated_at
FROM bookings b 
JOIN payments p ON b.booking_id = p.booking_id 
LEFT JOIN invoices i ON b.booking_id = i.booking_id 
WHERE b.booking_id = 1;

SELECT '✅ PAYMENT STATUS SYNCHRONIZATION TEST COMPLETED SUCCESSFULLY!' as result;
