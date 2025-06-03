-- Note: Some tables are already populated in the schema file (roles, tenant_types, etc.)
-- This file adds additional dummy data for testing

-- First, modify the constraint to match the actual tenant_types values
DO $$
BEGIN
    -- Drop the constraint if it exists
    ALTER TABLE tenants DROP CONSTRAINT IF EXISTS check_student_nim;
    
    -- Recreate it with the correct type_id (2 for non-mahasiswa)
    ALTER TABLE tenants ADD CONSTRAINT check_student_nim CHECK (
        (type_id = 2) OR -- non-mahasiswa doesn't need NIM
        (type_id = 1 AND nim IS NOT NULL) -- mahasiswa must have NIM
    );
END $$;

-- Add more users (with password "password123" - hashed)
-- Fixed syntax error by removing the extra parenthesis
INSERT INTO users (role_id, full_name, email, password_hash) VALUES
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Budi Santoso', 'budi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Siti Nuraini', 'siti@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Agus Priyanto', 'agus@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Dewi Lestari', 'dewi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Rudi Hermawan', 'rudi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'wakil_direktorat'), 'Dr. Hendra Wijaya', 'hendra@rusunawa.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'super_admin'), 'System Administrator', 'superadmin@rusunawa.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i');

-- Check if users exist before proceeding - more graceful error handling
DO $$
DECLARE 
    user_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO user_count FROM users;
    RAISE NOTICE 'Number of users inserted: %', user_count;
    
    IF user_count < 7 THEN
        RAISE NOTICE 'Warning: Not all users were inserted. Some later data may fail.';
    END IF;
END $$;

-- Add tenants - Keep it simple and direct
INSERT INTO tenants (user_id, type_id, gender, phone, address, nim, home_latitude, home_longitude)
VALUES
    ((SELECT user_id FROM users WHERE email = 'budi@example.com'), 1, 'L', 
     '081234567890', 'Jl. Kenanga No. 10, Jakarta', '42516010', -6.3801, 106.8338),
    ((SELECT user_id FROM users WHERE email = 'siti@example.com'), 1, 'P', 
     '081234567891', 'Jl. Melati No. 15, Depok', '42516011', -6.3825, 106.8300),
    ((SELECT user_id FROM users WHERE email = 'agus@example.com'), 1, 'L', 
     '081234567892', 'Jl. Dahlia No. 22, Bekasi', '42516012', -6.2382, 106.9756),
    ((SELECT user_id FROM users WHERE email = 'dewi@example.com'), 1, 'P', 
     '081234567893', 'Jl. Mawar No. 33, Tangerang', '42516013', -6.2023, 106.6523),
    ((SELECT user_id FROM users WHERE email = 'rudi@example.com'), 2, 'L', 
     '081234567894', 'Jl. Anggrek No. 45, Jakarta', NULL, -6.3215, 106.8562);

-- Simple check for tenant insertion
DO $$
DECLARE 
    tenant_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO tenant_count FROM tenants;
    RAISE NOTICE 'Number of tenants inserted: %', tenant_count;
END $$;

-- Add rooms
INSERT INTO rooms (name, classification_id, rental_type_id, rate_id, rate, capacity, description) VALUES
    ('A101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'perempuan') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     350000, 2, 'Twin bed female student room with AC'),
    
    ('A102', 
     (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'perempuan') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     350000, 2, 'Twin bed female student room with AC'),
    
    ('B101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     300000, 2, 'Twin bed male student room with fan'),
    
    ('B102', 
     (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     300000, 2, 'Twin bed male student room with fan'),
    
    ('C101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'VIP') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     500000, 1, 'Single VIP room with private bathroom and AC'),
    
    ('D101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     500000, 20, 'Large meeting room with projector and AC');

-- Add room amenities
INSERT INTO room_amenities (room_id, feature_id, quantity) VALUES
    -- A101 amenities
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    -- A102 amenities (similar to A101)
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    -- B101 amenities
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    -- C101 VIP amenities
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'private_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'double_bed'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 1);

-- Add room availability for the next 30 days
DO $$
DECLARE
    room_cursor CURSOR FOR SELECT room_id FROM rooms;
    r_record RECORD;
    current_date DATE := CURRENT_DATE;
BEGIN
    FOR r_record IN room_cursor LOOP
        FOR i IN 0..30 LOOP
            -- Most rooms are available, but randomly make some unavailable
            INSERT INTO room_availability (room_id, date, is_available)
            VALUES (r_record.room_id, current_date + i, random() > 0.2);
        END LOOP;
    END LOOP;
END $$;

-- Create dummy notification types
INSERT INTO notification_types (name, template, channel) VALUES
    ('booking_confirmation', 'Your booking for room {room} has been confirmed for {date}', 'email'),
    ('payment_reminder', 'Please complete your payment for invoice #{invoice} by {date}', 'email'),
    ('document_approval', 'Your document {document} has been {status}', 'email'),
    ('booking_approved', 'Your booking for room {room} has been approved', 'email'),
    ('booking_rejected', 'Your booking for room {room} has been rejected', 'email');

-- Create dummy tenant documents - Simplified direct approach
INSERT INTO tenant_documents (tenant_id, doc_type_id, file_url, file_name, file_type, status, notes)
SELECT 
    t.tenant_id,
    dt.doc_type_id,
    'https://storage.example.com/documents/ktp_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg',
    'ktp_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg',
    'image/jpeg',
    'approved',
    'Valid ID card'
FROM tenants t 
JOIN users u ON t.user_id = u.user_id
CROSS JOIN document_types dt 
WHERE dt.name = 'identity_card'
AND u.email IN ('budi@example.com', 'siti@example.com', 'agus@example.com');

-- Create dummy bookings - Create multiple bookings with different statuses and date ranges
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, status, total_amount)
VALUES
    -- Budi books a male dorm room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'budi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'B101'),
     CURRENT_DATE + 5,
     CURRENT_DATE + 35,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'B101')),
     
    -- Siti books a female dorm room (pending)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'siti@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'A101'),
     CURRENT_DATE + 10,
     CURRENT_DATE + 40,
     'pending',
     (SELECT rate FROM rooms WHERE name = 'A101')),
     
    -- Agus books a male dorm room (rejected)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'agus@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'B102'),
     CURRENT_DATE + 3,
     CURRENT_DATE + 33,
     'rejected',
     (SELECT rate FROM rooms WHERE name = 'B102')),
     
    -- Dewi books a female dorm room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'dewi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'A102'),
     CURRENT_DATE + 15,
     CURRENT_DATE + 45,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'A102')),
     
    -- Rudi (non-mahasiswa) books a VIP room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'rudi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'C101'),
     CURRENT_DATE + 2,
     CURRENT_DATE + 32,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'C101')),
     
    -- Budi books meeting room for one day (completed)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'budi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'D101'),
     CURRENT_DATE - 5,
     CURRENT_DATE - 4,
     'completed',
     (SELECT rate FROM rooms WHERE name = 'D101'));

-- Verify bookings
DO $$
DECLARE 
    booking_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO booking_count FROM bookings;
    RAISE NOTICE 'Bookings created: %', booking_count;
END $$;

-- Add booking approvals for approved and rejected bookings
INSERT INTO booking_approvals (booking_id, approver_id, approved, comments)
SELECT 
    b.booking_id,
    (SELECT user_id FROM users WHERE email = 'admin@rusunawa.com'),
    CASE 
        WHEN b.status = 'approved' OR b.status = 'completed' THEN TRUE
        WHEN b.status = 'rejected' THEN FALSE
        ELSE NULL
    END,
    CASE 
        WHEN b.status = 'approved' OR b.status = 'completed' THEN 'Documents verified and approved'
        WHEN b.status = 'rejected' THEN 'Missing required documentation'
        ELSE NULL
    END
FROM bookings b
WHERE b.status IN ('approved', 'rejected', 'completed');

-- Add invoices for approved and completed bookings
INSERT INTO invoices (booking_id, method_id, invoice_no, issued_at, due_date, amount, status, midtrans_payment_id, receipt_url, paid_at)
SELECT
    b.booking_id,
    (SELECT method_id FROM payment_methods WHERE name = 
        CASE WHEN u.email = 'rudi@example.com' THEN 'midtrans' ELSE 'manual_upload' END),
    'INV-2023-' || LPAD(b.booking_id::text, 3, '0'),
    CASE
        WHEN b.status = 'completed' THEN NOW() - INTERVAL '10 days'
        ELSE NOW()
    END,
    CASE
        WHEN b.status = 'completed' THEN CURRENT_DATE - 7
        ELSE CURRENT_DATE + 7
    END,
    b.total_amount,
    CASE
        WHEN b.status = 'completed' THEN 'paid'::invoice_status
        WHEN u.email IN ('rudi@example.com', 'budi@example.com') THEN 'paid'::invoice_status
        ELSE 'pending'::invoice_status
    END,
    CASE 
        WHEN u.email = 'rudi@example.com' THEN 'mid-' || MD5(RANDOM()::text)::varchar(10)
        ELSE ''
    END,
    CASE
        WHEN b.status = 'completed' OR u.email IN ('rudi@example.com', 'budi@example.com') THEN 
            'https://storage.example.com/payments/receipt_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg'
        ELSE ''
    END,
    CASE
        WHEN b.status = 'completed' THEN NOW() - INTERVAL '8 days'
        WHEN u.email IN ('rudi@example.com', 'budi@example.com') THEN NOW() - INTERVAL '2 days'
        ELSE NULL
    END
FROM bookings b
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
WHERE b.status IN ('approved', 'completed');

-- Add payments for paid invoices
INSERT INTO payments (invoice_id, amount, payment_method, payment_channel, payment_url, virtual_account, qr_code_url, expiry_time, provider, transaction_id, status, payment_date, paid_at)
SELECT
    i.invoice_id,
    i.amount,
    CASE 
        WHEN u.email = 'rudi@example.com' THEN 'Credit Card'
        ELSE 'Bank Transfer'
    END,
    CASE 
        WHEN u.email = 'rudi@example.com' THEN 'credit_card'
        ELSE 'bank_transfer'
    END,
    'https://storage.example.com/payments/receipt_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg',
    CASE 
        WHEN u.email != 'rudi@example.com' THEN '8881' || LPAD(i.invoice_id::text, 10, '0')
        ELSE NULL
    END,
    'https://storage.example.com/payments/qr_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.png',
    CASE 
        WHEN i.status = 'paid' THEN NULL
        ELSE NOW() + INTERVAL '3 days'
    END,
    CASE 
        WHEN u.email = 'rudi@example.com' THEN 'midtrans'
        ELSE 'manual'
    END,
    CASE 
        WHEN u.email = 'rudi@example.com' THEN 'mid-trx-' || MD5(RANDOM()::text)::varchar(8)
        ELSE 'manual-trx-' || i.invoice_id
    END,
    'success'::payment_status,
    CASE
        WHEN b.status = 'completed' THEN NOW() - INTERVAL '8 days'
        ELSE NOW() - INTERVAL '2 days'
    END,
    CASE
        WHEN b.status = 'completed' THEN NOW() - INTERVAL '8 days'
        ELSE NOW() - INTERVAL '2 days'
    END
FROM invoices i
JOIN bookings b ON i.booking_id = b.booking_id
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
WHERE i.status = 'paid';

-- Add notifications only for existing users
INSERT INTO notifications (user_id, type_id, content, is_read)
SELECT 
    u.user_id,
    (SELECT type_id FROM notification_types WHERE name = 'booking_confirmation'),
    'Your booking for room B101 has been confirmed for ' || (CURRENT_DATE + 5)::text,
    true
FROM users u
WHERE u.email = 'budi@example.com';

-- Add issues only if bookings exist
INSERT INTO issues (booking_id, tenant_id, reported_by, description, status)
SELECT
    b.booking_id,
    t.tenant_id,
    u.user_id,
    'The shower in the shared bathroom is not working properly',
    'in_progress'::issue_status
FROM bookings b
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
WHERE u.email = 'budi@example.com';

-- Update the invoice status to reflect payments
UPDATE invoices i
SET last_payment_id = p.payment_id
FROM payments p
WHERE i.invoice_id = p.invoice_id;

-- Final success check
DO $$
DECLARE 
    tenant_count INTEGER;
    booking_count INTEGER;
    invoice_count INTEGER;
    payment_count INTEGER;
    inconsistency_found BOOLEAN := FALSE;
BEGIN
    SELECT COUNT(*) INTO tenant_count FROM tenants;
    SELECT COUNT(*) INTO booking_count FROM bookings;
    SELECT COUNT(*) INTO invoice_count FROM invoices;
    SELECT COUNT(*) INTO payment_count FROM payments;
    
    -- Check if all bookings have corresponding approvals
    IF (SELECT COUNT(*) FROM bookings b LEFT JOIN booking_approvals ba ON b.booking_id = ba.booking_id WHERE ba.booking_id IS NULL) > 0 THEN
        RAISE NOTICE 'Some bookings do not have corresponding approvals';
        inconsistency_found := TRUE;
    END IF;
    
    -- Check if all invoices are paid
    IF (SELECT COUNT(*) FROM invoices WHERE status != 'paid') > 0 THEN
        RAISE NOTICE 'Not all invoices are marked as paid';
        inconsistency_found := TRUE;
    END IF;
    
    -- Check if all payments are recorded
    IF (SELECT COUNT(*) FROM payments WHERE status != 'success') > 0 THEN
        RAISE NOTICE 'Some payments are not recorded as successful';
        inconsistency_found := TRUE;
    END IF;
    
    IF NOT inconsistency_found THEN
        RAISE NOTICE 'All data is consistent and complete';
    END IF;
    
    RAISE NOTICE 'Final counts - Tenants: %, Bookings: %, Invoices: %, Payments: %', 
        tenant_count, booking_count, invoice_count, payment_count;

    IF tenant_count > 0 THEN
        RAISE NOTICE 'Seed data insertion mostly successful.';
    ELSE
        RAISE NOTICE 'Warning: No tenants were created.';
    END IF;
END $$;
