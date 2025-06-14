-- Insert test data for manual payment testing
-- This script creates the minimum required data to test manual payment with image storage

-- Insert roles
INSERT INTO roles (name) VALUES 
('penyewa'),
('admin'),
('wakil_direktorat'),
('super_admin')
ON CONFLICT (name) DO NOTHING;

-- Insert tenant types
INSERT INTO tenant_types (name) VALUES 
('mahasiswa'),
('non_mahasiswa')
ON CONFLICT (name) DO NOTHING;

-- Insert test user
INSERT INTO users (role_id, full_name, email, password_hash) VALUES 
(1, 'Test User', 'test@example.com', '$2a$10$dummy.hash.for.testing')
ON CONFLICT (email) DO NOTHING;

-- Insert test tenant
INSERT INTO tenants (user_id, type_id, gender, phone, address, nim, is_verified) VALUES 
(1, 1, 'L', '081234567890', 'Test Address', 'NIM123456', true)
ON CONFLICT DO NOTHING;

-- Insert room classification
INSERT INTO room_classifications (name) VALUES 
('laki_laki'),
('perempuan'),
('VIP'),
('ruang_rapat')
ON CONFLICT (name) DO NOTHING;

-- Insert rental types
INSERT INTO rental_types (name) VALUES 
('harian'),
('bulanan')
ON CONFLICT (name) DO NOTHING;

-- Insert room rates
INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES 
(1, 1, 50000.00),
(1, 2, 1000000.00),
(2, 1, 50000.00),
(2, 2, 1000000.00)
ON CONFLICT (classification_id, rental_type_id) DO NOTHING;

-- Insert test room
INSERT INTO rooms (name, classification_id, rental_type_id, rate_id, rate, capacity, description) VALUES 
('Test Room 1', 1, 2, 2, 1000000.00, 4, 'Test room for manual payment testing')
ON CONFLICT DO NOTHING;

-- Insert test booking
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, payment_status) VALUES 
(1, 1, '2025-06-01', '2025-06-30', 1000000.00, 'approved', 'pending')
ON CONFLICT DO NOTHING;

-- Insert test invoice
INSERT INTO invoices (booking_id, tenant_id, invoice_number, total_amount, amount, status, issue_date, due_date, payment_method) VALUES 
(1, 1, 'INV-TEST-001', 1000000.00, 1000000.00, 'unpaid', NOW(), NOW() + INTERVAL '30 days', 'manual')
ON CONFLICT (invoice_number) DO NOTHING;

-- Verify data was inserted
SELECT 'Data insertion completed. Verification:' as status;
SELECT COUNT(*) as users_count FROM users;
SELECT COUNT(*) as tenants_count FROM tenants;
SELECT COUNT(*) as bookings_count FROM bookings;
SELECT COUNT(*) as invoices_count FROM invoices;
SELECT COUNT(*) as rooms_count FROM rooms;
