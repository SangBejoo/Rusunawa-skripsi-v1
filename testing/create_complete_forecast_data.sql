-- Recreate booking and payment data for forecasting
-- First, let's check what room data exists
SELECT 'Current rooms:' as info;
SELECT room_id, name FROM rooms LIMIT 5;

-- Create a booking for the existing tenant
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, payment_status, created_at, updated_at)
VALUES (1, 1, '2025-06-01', '2025-06-30', 1000000.00, 'approved', 'pending', '2025-06-13 08:24:49.735299+00', '2025-06-13 08:24:49.735299+00')
ON CONFLICT DO NOTHING;

-- Get the booking_id that was just created or already exists
SELECT 'Booking created:' as info;
SELECT booking_id, tenant_id, total_amount FROM bookings WHERE tenant_id = 1;

-- Now create the invoice
INSERT INTO invoices (booking_id, tenant_id, invoice_number, total_amount, amount, status, issue_date, issued_at, due_date, payment_method, created_at, updated_at)
VALUES (1, 1, 'INV-TEST-001', 1000000.00, 1000000.00, 'unpaid', '2025-06-13 08:24:49.740251+00', '2025-06-13 08:24:49.740251+00', '2025-07-13 08:24:49.740251+00', 'manual', '2025-06-13 08:24:49.740251+00', '2025-06-13 08:25:04.897008+00')
ON CONFLICT DO NOTHING;

-- Create verified historical payments spanning several months
-- Current month payment (verified version)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 1000000.00, 'verified', 'manual', 'CURRENT-VERIFIED', NOW() - INTERVAL '5 days', NOW() - INTERVAL '4 days', NOW() - INTERVAL '5 days');

-- Historical payments for past 6 months
-- Month 1 (5 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 2500000.00, 'verified', 'manual', 'HIST-5MONTHS', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '15 days', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '16 days', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '15 days');

-- Month 2 (4 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 3000000.00, 'verified', 'midtrans', 'HIST-4MONTHS', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '15 days', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '16 days', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '15 days');

-- Month 3 (3 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 2800000.00, 'verified', 'manual', 'HIST-3MONTHS', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '15 days', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '16 days', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '15 days');

-- Month 4 (2 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 3200000.00, 'verified', 'midtrans', 'HIST-2MONTHS', DATE_TRUNC('month', NOW() - INTERVAL '2 months') + INTERVAL '15 days', DATE_TRUNC('month', NOW() - INTERVAL '2 months') + INTERVAL '16 days', DATE_TRUNC('month', NOW() - INTERVAL '2 months') + INTERVAL '15 days');

-- Month 5 (1 month ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES (1, 1, 1, 2700000.00, 'verified', 'manual', 'HIST-1MONTH', DATE_TRUNC('month', NOW() - INTERVAL '1 month') + INTERVAL '15 days', DATE_TRUNC('month', NOW() - INTERVAL '1 month') + INTERVAL '16 days', DATE_TRUNC('month', NOW() - INTERVAL '1 month') + INTERVAL '15 days');

-- Additional payments to make the data more realistic
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 1500000.00, 'verified', 'manual', 'HIST-5M-2', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '5 days', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '6 days', DATE_TRUNC('month', NOW() - INTERVAL '5 months') + INTERVAL '5 days'),
(1, 1, 1, 1800000.00, 'verified', 'midtrans', 'HIST-4M-2', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '5 days', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '6 days', DATE_TRUNC('month', NOW() - INTERVAL '4 months') + INTERVAL '5 days'),
(1, 1, 1, 2100000.00, 'verified', 'manual', 'HIST-3M-2', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '5 days', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '6 days', DATE_TRUNC('month', NOW() - INTERVAL '3 months') + INTERVAL '5 days');

-- Summary
SELECT 'FINAL PAYMENT DATA SUMMARY:' as message;
SELECT 
    status,
    COUNT(*) as payment_count, 
    SUM(amount) as total_revenue,
    AVG(amount) as avg_payment
FROM payments 
GROUP BY status;

SELECT 'MONTHLY REVENUE FOR FORECASTING:' as message;
SELECT 
    DATE_TRUNC('month', payment_date) as month,
    COUNT(*) as payment_count,
    SUM(amount) as monthly_revenue
FROM payments 
WHERE status = 'verified' AND payment_date IS NOT NULL
GROUP BY DATE_TRUNC('month', payment_date)
ORDER BY month;

SELECT 'Total verified payments: ' || COUNT(*) || ' - Revenue forecasting should now work!' as result
FROM payments WHERE status = 'verified';
