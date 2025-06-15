-- Complete minimal dataset for revenue forecasting
-- Create rooms first
INSERT INTO rooms (name, classification_id, rental_type_id, rate, capacity, description, created_at, updated_at) 
VALUES 
('Room 101', 1, 2, 1000000.00, 2, 'Standard room', NOW(), NOW()),
('Room 102', 1, 2, 1000000.00, 2, 'Standard room', NOW(), NOW())
ON CONFLICT DO NOTHING;

-- Create bookings for the past 6 months (spread across months)
-- Booking 1 (current month)
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, payment_status, created_at, updated_at)
VALUES (1, 1, '2025-06-01', '2025-06-30', 1000000.00, 'approved', 'pending', NOW() - INTERVAL '10 days', NOW() - INTERVAL '10 days');

-- Historical bookings
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, payment_status, created_at, updated_at)
VALUES 
(1, 1, '2025-01-01', '2025-01-31', 1000000.00, 'completed', 'verified', '2025-01-01', '2025-01-01'),
(1, 2, '2025-02-01', '2025-02-28', 1000000.00, 'completed', 'verified', '2025-02-01', '2025-02-01'),  
(1, 1, '2025-03-01', '2025-03-31', 1000000.00, 'completed', 'verified', '2025-03-01', '2025-03-01'),
(1, 2, '2025-04-01', '2025-04-30', 1000000.00, 'completed', 'verified', '2025-04-01', '2025-04-01'),
(1, 1, '2025-05-01', '2025-05-31', 1000000.00, 'completed', 'verified', '2025-05-01', '2025-05-01');

-- Create invoices for all bookings
INSERT INTO invoices (booking_id, tenant_id, invoice_number, total_amount, amount, status, issue_date, issued_at, due_date, payment_method, created_at, updated_at)
SELECT 
    b.booking_id,
    b.tenant_id,
    'INV-' || LPAD(b.booking_id::TEXT, 6, '0'),
    b.total_amount,
    b.total_amount,
    CASE WHEN b.payment_status = 'verified' THEN 'paid' ELSE 'unpaid' END,
    b.created_at,
    b.created_at,
    b.created_at + INTERVAL '30 days',
    'manual',
    b.created_at,
    b.updated_at
FROM bookings b
WHERE NOT EXISTS (SELECT 1 FROM invoices WHERE booking_id = b.booking_id);

-- Create verified payments for historical data (essential for forecasting)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
SELECT 
    b.booking_id,
    b.tenant_id,
    i.invoice_id,
    b.total_amount,
    'verified',
    'manual',
    'PAY-' || LPAD(b.booking_id::TEXT, 6, '0'),
    b.created_at + INTERVAL '2 days',
    b.created_at + INTERVAL '3 days',
    b.created_at + INTERVAL '2 days'
FROM bookings b
JOIN invoices i ON b.booking_id = i.booking_id
WHERE b.payment_status = 'verified'
AND NOT EXISTS (SELECT 1 FROM payments WHERE booking_id = b.booking_id);

-- Create current month payment (still pending)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, transaction_id, payment_date, created_at)
SELECT 
    b.booking_id,
    b.tenant_id,
    i.invoice_id,
    b.total_amount,
    'pending',
    'manual',
    'PAY-CURRENT-' || LPAD(b.booking_id::TEXT, 6, '0'),
    NULL,
    b.created_at + INTERVAL '2 days'
FROM bookings b
JOIN invoices i ON b.booking_id = i.booking_id
WHERE b.payment_status = 'pending'
AND NOT EXISTS (SELECT 1 FROM payments WHERE booking_id = b.booking_id);

-- Verify the data
SELECT 'VERIFICATION - BOOKINGS BY MONTH:' as info;
SELECT 
    DATE_TRUNC('month', check_in) as month,
    COUNT(*) as bookings,
    SUM(total_amount) as total_revenue
FROM bookings 
GROUP BY DATE_TRUNC('month', check_in)
ORDER BY month;

SELECT 'VERIFICATION - VERIFIED PAYMENTS BY MONTH:' as info;
SELECT 
    DATE_TRUNC('month', payment_date) as month,
    COUNT(*) as payments,
    SUM(amount) as monthly_revenue
FROM payments 
WHERE status = 'verified' AND payment_date IS NOT NULL
GROUP BY DATE_TRUNC('month', payment_date)
ORDER BY month;

SELECT 'TOTAL VERIFIED PAYMENTS: ' || COUNT(*) || ' (Need >= 3 for forecasting)' as result
FROM payments WHERE status = 'verified';
