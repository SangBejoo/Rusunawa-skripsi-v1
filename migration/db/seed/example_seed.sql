-- Asumsi: Tabel roles, tenant_types, room_classifications, rental_types, dan room_rates sudah diisi
-- dengan data awal sesuai skema. Misalnya, role_id untuk 'admin' adalah 1, 'penyewa' adalah 2, dst.

-- 1. Insert into users (5 users: 1 admin, 1 super_admin, 1 wakil_direktorat, 2 penyewa)
INSERT INTO users (role_id, full_name, email, password_hash) VALUES
(1, 'Admin User', 'admin@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
(3, 'Super Admin', 'superadmin@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
(4, 'Wakil Direktorat', 'wakil@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
(2, 'Tenant One', 'tenant1@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
(2, 'Tenant Two', 'tenant2@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i')
ON CONFLICT (email) DO NOTHING;

-- 2. Insert into tenants (2 tenants related to user_id 4 and 5)
INSERT INTO tenants (user_id, type_id, gender, phone, address, nim, home_latitude, home_longitude) VALUES
(4, 1, 'L', '081234567890', 'Jl. Example 1 | Jakarta', '1234567890', -6.200000, 106.800000),
(5, 2, 'P', '081234567891', 'Jl. Example 2 | Jakarta', NULL, -6.210000, 106.810000)
ON CONFLICT DO NOTHING;

-- 3. Insert into rooms (5 rooms with different classifications and rental types)
INSERT INTO rooms (name, classification_id, rental_type_id, rate, capacity, description) VALUES
('Room 101', 1, 2, 350000, 4, 'Perempuan bulanan room'),
('Room 102', 2, 2, 300000, 4, 'Laki-laki bulanan room'),
('Room 103', 3, 2, 500000, 4, 'VIP bulanan room'),
('Room 104', 1, 1, 100000, 4, 'Perempuan harian room'),
('Meeting Room 1', 4, 1, 500000, NULL, 'Ruang rapat harian')
ON CONFLICT DO NOTHING;

-- 4. Insert into bookings (5 bookings for tenants 1 and 2)
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, total_amount, status, payment_status) VALUES
(1, 2, '2023-01-01', '2023-02-01', 300000, 'pending', 'pending'),
(2, 1, '2023-01-01', '2023-02-01', 350000, 'pending', 'pending'),
(1, 2, '2023-02-01', '2023-03-01', 300000, 'pending', 'pending'),
(2, 1, '2023-02-01', '2023-03-01', 350000, 'pending', 'pending'),
(1, 3, '2023-01-01', '2023-02-01', 500000, 'pending', 'pending')
ON CONFLICT DO NOTHING;

-- 5. Insert into invoices (5 invoices for the 5 bookings)
INSERT INTO invoices (booking_id, tenant_id, invoice_number, total_amount, status, due_date) VALUES
(1, 1, 'INV-001', 300000, 'unpaid', '2023-01-10'),
(2, 2, 'INV-002', 350000, 'unpaid', '2023-01-10'),
(3, 1, 'INV-003', 300000, 'unpaid', '2023-02-10'),
(4, 2, 'INV-004', 350000, 'unpaid', '2023-02-10'),
(5, 1, 'INV-005', 500000, 'unpaid', '2023-01-10')
ON CONFLICT (invoice_number) DO NOTHING;

-- 6. Insert into payments (5 payments for the 5 invoices)
INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method) VALUES
(1, 1, 1, 300000, 'pending', 'manual'),
(2, 2, 2, 350000, 'pending', 'manual'),
(3, 1, 3, 300000, 'pending', 'manual'),
(4, 2, 4, 350000, 'pending', 'manual'),
(5, 1, 5, 500000, 'pending', 'manual')
ON CONFLICT DO NOTHING;