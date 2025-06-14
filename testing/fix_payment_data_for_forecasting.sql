-- Fix existing payment and add historical verified payments for forecasting
-- Update the existing failed payment to verified
UPDATE payments 
SET 
    status = 'verified',
    verified_at = NOW(),
    payment_date = NOW() - INTERVAL '5 days'
WHERE payment_id = 20 AND status = 'failed';

-- Add historical verified payments for the past 6 months
-- Month 1 (5 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 2500000.00, 'verified', 'manual', 'HIST-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '5 months')::TEXT, NOW() - INTERVAL '5 months', NOW() - INTERVAL '5 months' + INTERVAL '1 hour', NOW() - INTERVAL '5 months');

-- Month 2 (4 months ago) 
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 3000000.00, 'verified', 'midtrans', 'HIST-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '4 months')::TEXT, NOW() - INTERVAL '4 months', NOW() - INTERVAL '4 months' + INTERVAL '1 hour', NOW() - INTERVAL '4 months');

-- Month 3 (3 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 2800000.00, 'verified', 'manual', 'HIST-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '3 months')::TEXT, NOW() - INTERVAL '3 months', NOW() - INTERVAL '3 months' + INTERVAL '1 hour', NOW() - INTERVAL '3 months');

-- Month 4 (2 months ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 3200000.00, 'verified', 'midtrans', 'HIST-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '2 months')::TEXT, NOW() - INTERVAL '2 months', NOW() - INTERVAL '2 months' + INTERVAL '1 hour', NOW() - INTERVAL '2 months');

-- Month 5 (1 month ago)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 2700000.00, 'verified', 'manual', 'HIST-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '1 month')::TEXT, NOW() - INTERVAL '1 month', NOW() - INTERVAL '1 month' + INTERVAL '1 hour', NOW() - INTERVAL '1 month');

-- Additional payments for more robust data
-- Add some smaller payments throughout the months
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
VALUES 
(1, 1, 1, 1500000.00, 'verified', 'manual', 'HIST-SMALL-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '4 months 15 days')::TEXT, NOW() - INTERVAL '4 months 15 days', NOW() - INTERVAL '4 months 15 days' + INTERVAL '1 hour', NOW() - INTERVAL '4 months 15 days'),
(1, 1, 1, 1800000.00, 'verified', 'midtrans', 'HIST-SMALL-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '3 months 10 days')::TEXT, NOW() - INTERVAL '3 months 10 days', NOW() - INTERVAL '3 months 10 days' + INTERVAL '1 hour', NOW() - INTERVAL '3 months 10 days'),
(1, 1, 1, 2100000.00, 'verified', 'manual', 'HIST-SMALL-' || EXTRACT(EPOCH FROM NOW() - INTERVAL '2 months 20 days')::TEXT, NOW() - INTERVAL '2 months 20 days', NOW() - INTERVAL '2 months 20 days' + INTERVAL '1 hour', NOW() - INTERVAL '2 months 20 days');

-- Check results
SELECT 'PAYMENT DATA SUMMARY AFTER FIXES:' as message;
SELECT 
    status,
    COUNT(*) as payment_count, 
    SUM(amount) as total_revenue,
    AVG(amount) as avg_payment
FROM payments 
GROUP BY status;

SELECT 'HISTORICAL PAYMENT TIMELINE:' as message;
SELECT 
    DATE_TRUNC('month', payment_date) as month,
    COUNT(*) as payment_count,
    SUM(amount) as monthly_revenue
FROM payments 
WHERE status = 'verified' AND payment_date IS NOT NULL
GROUP BY DATE_TRUNC('month', payment_date)
ORDER BY month;

SELECT 'Revenue forecasting should now work with ' || COUNT(*) || ' verified payments!' as result
FROM payments WHERE status = 'verified';
