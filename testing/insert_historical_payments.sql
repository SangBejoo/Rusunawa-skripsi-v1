-- Simple historical payment data for revenue forecasting
-- This script creates minimal data compatible with the current schema

-- Insert some basic reference data if not exists
INSERT INTO roles (name) VALUES ('penyewa') ON CONFLICT (name) DO NOTHING;
INSERT INTO roles (name) VALUES ('admin') ON CONFLICT (name) DO NOTHING;

INSERT INTO tenant_types (name) VALUES ('mahasiswa') ON CONFLICT (name) DO NOTHING;
INSERT INTO tenant_types (name) VALUES ('non_mahasiswa') ON CONFLICT (name) DO NOTHING;

-- Insert test users (only if they don't exist)
INSERT INTO users (role_id, full_name, email, password_hash) 
SELECT 1, 'Test Tenant 1', 'tenant1@test.com', '$2a$10$test'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'tenant1@test.com');

INSERT INTO users (role_id, full_name, email, password_hash) 
SELECT 1, 'Test Tenant 2', 'tenant2@test.com', '$2a$10$test'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'tenant2@test.com');

INSERT INTO users (role_id, full_name, email, password_hash) 
SELECT 1, 'Test Tenant 3', 'tenant3@test.com', '$2a$10$test'
WHERE NOT EXISTS (SELECT 1 FROM users WHERE email = 'tenant3@test.com');

-- Insert test tenants
INSERT INTO tenants (user_id, type_id, gender, phone, address, nim)
SELECT u.user_id, 1, 'L', '081234567890', 'Test Address 1', '12345'
FROM users u WHERE u.email = 'tenant1@test.com'
AND NOT EXISTS (SELECT 1 FROM tenants WHERE user_id = u.user_id);

INSERT INTO tenants (user_id, type_id, gender, phone, address, nim)
SELECT u.user_id, 1, 'P', '081234567891', 'Test Address 2', '12346'
FROM users u WHERE u.email = 'tenant2@test.com'
AND NOT EXISTS (SELECT 1 FROM tenants WHERE user_id = u.user_id);

INSERT INTO tenants (user_id, type_id, gender, phone, address, nim)
SELECT u.user_id, 2, 'L', '081234567892', 'Test Address 3', NULL
FROM users u WHERE u.email = 'tenant3@test.com'
AND NOT EXISTS (SELECT 1 FROM tenants WHERE user_id = u.user_id);

-- Insert classification and room reference data
INSERT INTO room_classifications (name) VALUES ('perempuan') ON CONFLICT (name) DO NOTHING;
INSERT INTO room_classifications (name) VALUES ('laki_laki') ON CONFLICT (name) DO NOTHING;

-- Insert test rooms if they don't exist
INSERT INTO rooms (number, floor, classification_id, capacity)
SELECT '101', 1, rc.classification_id, 2
FROM room_classifications rc WHERE rc.name = 'laki_laki'
AND NOT EXISTS (SELECT 1 FROM rooms WHERE number = '101');

INSERT INTO rooms (number, floor, classification_id, capacity)
SELECT '201', 2, rc.classification_id, 2  
FROM room_classifications rc WHERE rc.name = 'perempuan'
AND NOT EXISTS (SELECT 1 FROM rooms WHERE number = '201');

-- Insert historical bookings for the past 6 months
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, approved_at)
SELECT 
    t.tenant_id,
    r.room_id,
    DATE(NOW()) - INTERVAL '5 months' - INTERVAL '15 days',
    DATE(NOW()) - INTERVAL '4 months' - INTERVAL '15 days',
    2500000.00,
    'completed',
    NOW() - INTERVAL '5 months' - INTERVAL '16 days',
    NOW() - INTERVAL '5 months' - INTERVAL '15 days'
FROM tenants t, rooms r 
WHERE t.tenant_id = 1 AND r.room_id = 1
AND NOT EXISTS (SELECT 1 FROM bookings WHERE tenant_id = 1 AND check_in = DATE(NOW()) - INTERVAL '5 months' - INTERVAL '15 days');

INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, approved_at)
SELECT 
    t.tenant_id,
    r.room_id,
    DATE(NOW()) - INTERVAL '4 months' - INTERVAL '10 days',
    DATE(NOW()) - INTERVAL '3 months' - INTERVAL '10 days',
    2500000.00,
    'completed',
    NOW() - INTERVAL '4 months' - INTERVAL '11 days',
    NOW() - INTERVAL '4 months' - INTERVAL '10 days'
FROM tenants t, rooms r 
WHERE t.tenant_id = 2 AND r.room_id = 2
AND NOT EXISTS (SELECT 1 FROM bookings WHERE tenant_id = 2 AND check_in = DATE(NOW()) - INTERVAL '4 months' - INTERVAL '10 days');

INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, approved_at)
SELECT 
    t.tenant_id,
    r.room_id,
    DATE(NOW()) - INTERVAL '3 months' - INTERVAL '5 days',
    DATE(NOW()) - INTERVAL '2 months' - INTERVAL '5 days',
    2500000.00,
    'completed',
    NOW() - INTERVAL '3 months' - INTERVAL '6 days',
    NOW() - INTERVAL '3 months' - INTERVAL '5 days'
FROM tenants t, rooms r 
WHERE t.tenant_id = 3 AND r.room_id = 1
AND NOT EXISTS (SELECT 1 FROM bookings WHERE tenant_id = 3 AND check_in = DATE(NOW()) - INTERVAL '3 months' - INTERVAL '5 days');

INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, approved_at)
SELECT 
    t.tenant_id,
    r.room_id,
    DATE(NOW()) - INTERVAL '2 months',
    DATE(NOW()) - INTERVAL '1 month',
    2500000.00,
    'completed',
    NOW() - INTERVAL '2 months' - INTERVAL '1 day',
    NOW() - INTERVAL '2 months'
FROM tenants t, rooms r 
WHERE t.tenant_id = 1 AND r.room_id = 2
AND NOT EXISTS (SELECT 1 FROM bookings WHERE tenant_id = 1 AND check_in = DATE(NOW()) - INTERVAL '2 months');

INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, created_at, approved_at)
SELECT 
    t.tenant_id,
    r.room_id,
    DATE(NOW()) - INTERVAL '1 month' + INTERVAL '5 days',
    DATE(NOW()) + INTERVAL '5 days',
    2500000.00,
    'completed',
    NOW() - INTERVAL '1 month' + INTERVAL '4 days',
    NOW() - INTERVAL '1 month' + INTERVAL '5 days'
FROM tenants t, rooms r 
WHERE t.tenant_id = 2 AND r.room_id = 1
AND NOT EXISTS (SELECT 1 FROM bookings WHERE tenant_id = 2 AND check_in = DATE(NOW()) - INTERVAL '1 month' + INTERVAL '5 days');

-- Insert corresponding payment records
INSERT INTO payments (booking_id, tenant_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
SELECT 
    b.booking_id,
    b.tenant_id,
    b.total_amount,
    'verified',
    'manual',
    'HIST-' || EXTRACT(EPOCH FROM b.created_at)::TEXT,
    b.approved_at + INTERVAL '1 day',
    b.approved_at + INTERVAL '2 days',
    b.approved_at + INTERVAL '1 day'
FROM bookings b
WHERE NOT EXISTS (SELECT 1 FROM payments WHERE booking_id = b.booking_id);

-- Insert some additional monthly payments to reach the minimum threshold
INSERT INTO payments (booking_id, tenant_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
SELECT 
    1,
    1,
    1000000.00,
    'verified',
    'midtrans',
    'HIST-MONTH-6-' || GENERATE_RANDOM_UUID()::TEXT,
    NOW() - INTERVAL '6 months',
    NOW() - INTERVAL '6 months' + INTERVAL '1 hour',
    NOW() - INTERVAL '6 months'
WHERE NOT EXISTS (SELECT 1 FROM payments WHERE transaction_id LIKE 'HIST-MONTH-6-%');

INSERT INTO payments (booking_id, tenant_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
SELECT 
    2,
    2,
    1200000.00,
    'verified',
    'midtrans',
    'HIST-MONTH-5-' || GENERATE_RANDOM_UUID()::TEXT,
    NOW() - INTERVAL '5 months',
    NOW() - INTERVAL '5 months' + INTERVAL '1 hour',
    NOW() - INTERVAL '5 months'
WHERE NOT EXISTS (SELECT 1 FROM payments WHERE transaction_id LIKE 'HIST-MONTH-5-%');

INSERT INTO payments (booking_id, tenant_id, amount, status, payment_method, transaction_id, payment_date, verified_at, created_at)
SELECT 
    3,
    3,
    1500000.00,
    'verified',
    'manual',
    'HIST-MONTH-4-' || GENERATE_RANDOM_UUID()::TEXT,
    NOW() - INTERVAL '4 months',
    NOW() - INTERVAL '4 months' + INTERVAL '1 hour',
    NOW() - INTERVAL '4 months'
WHERE NOT EXISTS (SELECT 1 FROM payments WHERE transaction_id LIKE 'HIST-MONTH-4-%');

-- Summary output
SELECT 'HISTORICAL DATA SUMMARY:' as message;
SELECT COUNT(*) as total_payments, SUM(amount) as total_revenue 
FROM payments WHERE status = 'verified';
SELECT 'Revenue forecasting should now work with this historical data!' as message;
