-- Comprehensive seed data for testing

-- First, modify the constraint to match tenant_types values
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
INSERT INTO users (role_id, full_name, email, password_hash) VALUES
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Budi Santoso', 'budi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Siti Nuraini', 'siti@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Agus Priyanto', 'agus@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Dewi Lestari', 'dewi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Rudi Hermawan', 'rudi@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Anita Wijaya', 'anita@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Rizal Fahmi', 'rizal@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Nina Sari', 'nina@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Dimas Putra', 'dimas@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'penyewa'), 'Rina Maulida', 'rina@example.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'wakil_direktorat'), 'Dr. Hendra Wijaya', 'hendra@rusunawa.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'admin'), 'Ratna Kemala', 'ratna@rusunawa.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'),
    ((SELECT role_id FROM roles WHERE name = 'super_admin'), 'System Administrator', 'superadmin@rusunawa.com', '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i');

-- Add tenants with varied data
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
     '081234567894', 'Jl. Anggrek No. 45, Jakarta', NULL, -6.3215, 106.8562),
    ((SELECT user_id FROM users WHERE email = 'anita@example.com'), 1, 'P',
     '081234567895', 'Jl. Cempaka No. 50, Bogor', '42516014', -6.5971, 106.8060),
    ((SELECT user_id FROM users WHERE email = 'rizal@example.com'), 1, 'L',
     '081234567896', 'Jl. Teratai No. 55, Jakarta Selatan', '42516015', -6.2602, 106.8456),
    ((SELECT user_id FROM users WHERE email = 'nina@example.com'), 1, 'P',
     '081234567897', 'Jl. Kamboja No. 60, Tangerang Selatan', '42516016', -6.2839, 106.7113),
    ((SELECT user_id FROM users WHERE email = 'dimas@example.com'), 2, 'L',
     '081234567898', 'Jl. Flamboyan No. 65, Bekasi Timur', NULL, -6.2333, 107.0001),
    ((SELECT user_id FROM users WHERE email = 'rina@example.com'), 1, 'P',
     '081234567899', 'Jl. Delima No. 70, Jakarta Timur', '42516017', -6.2255, 106.9005);

-- Add more document types
INSERT INTO document_types (name) VALUES
    ('student_card'),
    ('family_card'),
    ('proof_of_residence'),
    ('medical_certificate'),
    ('scholarship_letter'),
    ('recommendation_letter')
ON CONFLICT (name) DO NOTHING;

-- Add more rooms with varied classifications and prices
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
    
    ('A103', 
     (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'perempuan') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     100000, 2, 'Twin bed female student room daily rental'),
    
    ('A104', 
     (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'perempuan') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     350000, 3, 'Triple bed female student room with AC'),
    
    ('A105', 
     (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'perempuan') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     350000, 1, 'Single bed female student room with AC'),
    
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
    
    ('B103', 
     (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     100000, 2, 'Twin bed male student room daily rental'),
    
    ('B104', 
     (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     300000, 3, 'Triple bed male student room with fan'),

    ('B105', 
     (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     300000, 1, 'Single bed male student room with fan'),
     
    ('C101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'VIP') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     500000, 1, 'Single VIP room with private bathroom and AC'),
    
    ('C102', 
     (SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'VIP') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan')),
     500000, 2, 'Double VIP room with private bathroom and AC'),
    
    ('C103', 
     (SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'VIP') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     150000, 1, 'Single VIP room daily rental with private bathroom'),
    
    ('D101', 
     (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     500000, 20, 'Large meeting room with projector and AC'),
    
    ('D102', 
     (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'),
     (SELECT rate_id FROM room_rates WHERE classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat') 
      AND rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'harian')),
     300000, 10, 'Small meeting room with whiteboard and AC');

-- Add room amenities for each room
INSERT INTO room_amenities (room_id, feature_id, quantity) VALUES
    -- A101-A105 amenities (female rooms)
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A102'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    ((SELECT room_id FROM rooms WHERE name = 'A103'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A103'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A103'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'A103'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 3),
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 3),
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A104'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 3),
    
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'A105'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 1),
    
    -- B101-B105 amenities (male rooms)
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    ((SELECT room_id FROM rooms WHERE name = 'B102'), (SELECT feature_id FROM room_features WHERE name = 'shared_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B102'), (SELECT feature_id FROM room_features WHERE name = 'single_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B102'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'B102'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'B102'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2),
    
    -- C101-C103 amenities (VIP rooms)
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'private_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'double_bed'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C101'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 1),
    
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'AC'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'private_bathroom'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'double_bed'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'desk'), 2),
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'wifi'), 1),
    ((SELECT room_id FROM rooms WHERE name = 'C102'), (SELECT feature_id FROM room_features WHERE name = 'wardrobe'), 2);

-- Add room availability for the next 60 days - Fix the duplicate key issue
-- First, delete existing records to avoid duplicates
DELETE FROM room_availability;

DO $$
DECLARE
    room_cursor CURSOR FOR SELECT room_id FROM rooms;
    r_record RECORD;
    current_date DATE := CURRENT_DATE;
BEGIN
    FOR r_record IN room_cursor LOOP
        FOR i IN 0..60 LOOP
            -- Most rooms are available, but randomly make some unavailable
            -- More sophisticated pattern: weekends more likely to be booked for meeting rooms
            IF r_record.room_id IN (
                SELECT room_id FROM rooms WHERE name LIKE 'D%'
            ) AND (current_date + i)::text ~ '(Friday|Saturday|Sunday)' THEN
                -- Meeting rooms more likely unavailable on weekends
                INSERT INTO room_availability (room_id, date, is_available)
                VALUES (r_record.room_id, current_date + i, random() > 0.6);
            ELSE
                -- Other rooms have general availability
                INSERT INTO room_availability (room_id, date, is_available)
                VALUES (r_record.room_id, current_date + i, random() > 0.3);
            END IF;
        END LOOP;
    END LOOP;
END $$;

-- Add more document types
INSERT INTO document_types (name) VALUES
    ('passport'),
    ('driving_license'),
    ('vaccination_certificate')
ON CONFLICT (name) DO NOTHING;

-- Create tenant documents for all tenants
INSERT INTO tenant_documents (tenant_id, doc_type_id, file_url, file_name, file_type, status, notes)
SELECT 
    t.tenant_id,
    dt.doc_type_id,
    'https://storage.example.com/documents/' || dt.name || '_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg',
    dt.name || '_' || SUBSTRING(u.email FROM 1 FOR POSITION('@' IN u.email)-1) || '.jpg',
    CASE 
        WHEN random() > 0.7 THEN 'application/pdf'
        ELSE 'image/jpeg'
    END,
    CASE 
        WHEN random() > 0.7 THEN 'approved'
        WHEN random() > 0.4 THEN 'pending'
        ELSE 'rejected'
    END,
    CASE 
        WHEN random() > 0.7 THEN 'Document verified and approved'
        WHEN random() > 0.4 THEN 'Awaiting verification'
        ELSE 'Document unclear or invalid. Please resubmit.'
    END
FROM tenants t 
JOIN users u ON t.user_id = u.user_id
CROSS JOIN document_types dt
WHERE dt.name IN ('identity_card', 'formulir_pendaftaran', 'student_card', 'family_card', 'proof_of_residence')
ORDER BY t.tenant_id, dt.doc_type_id;

-- Create more notification types
INSERT INTO notification_types (name, template, channel) VALUES
    ('maintenance_scheduled', 'Maintenance has been scheduled for your room {room} on {date}', 'email'),
    ('payment_received', 'Your payment of {amount} for invoice #{invoice} has been received', 'email'),
    ('booking_expired', 'Your booking reservation has expired', 'email'),
    ('welcome_message', 'Welcome to Rusunawa! We hope you enjoy your stay', 'email'),
    ('contract_expiring', 'Your contract for room {room} will expire on {date}', 'email')
ON CONFLICT (name) DO NOTHING;

-- Create bookings with a range of statuses and dates
INSERT INTO bookings (tenant_id, room_id, check_in, check_out, status, total_amount, created_at, updated_at)
VALUES
    -- Budi books a male dorm room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'budi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'B101'),
     CURRENT_DATE + 5,
     CURRENT_DATE + 35,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'B101'),
     NOW() - INTERVAL '10 days',
     NOW() - INTERVAL '8 days'),
     
    -- Siti books a female dorm room (pending)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'siti@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'A101'),
     CURRENT_DATE + 10,
     CURRENT_DATE + 40,
     'pending',
     (SELECT rate FROM rooms WHERE name = 'A101'),
     NOW() - INTERVAL '5 days',
     NOW() - INTERVAL '5 days'),
     
    -- Agus books a male dorm room (rejected)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'agus@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'B102'),
     CURRENT_DATE + 3,
     CURRENT_DATE + 33,
     'rejected',
     (SELECT rate FROM rooms WHERE name = 'B102'),
     NOW() - INTERVAL '15 days',
     NOW() - INTERVAL '12 days'),
     
    -- Dewi books a female dorm room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'dewi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'A102'),
     CURRENT_DATE + 15,
     CURRENT_DATE + 45,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'A102'),
     NOW() - INTERVAL '20 days',
     NOW() - INTERVAL '18 days'),
     
    -- Rudi (non-mahasiswa) books a VIP room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'rudi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'C101'),
     CURRENT_DATE + 2,
     CURRENT_DATE + 32,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'C101'),
     NOW() - INTERVAL '7 days',
     NOW() - INTERVAL '6 days'),
     
    -- Budi books meeting room for one day (completed) - fixed join issue
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'budi@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'D101'),
     CURRENT_DATE - 5,
     CURRENT_DATE - 4,
     'completed',
     (SELECT rate FROM rooms WHERE name = 'D101'),
     NOW() - INTERVAL '10 days',
     NOW() - INTERVAL '4 days'),
     
    -- Anita books a female dorm room (cancelled)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'anita@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'A103'),
     CURRENT_DATE + 7,
     CURRENT_DATE + 8,
     'cancelled',
     (SELECT rate FROM rooms WHERE name = 'A103'),
     NOW() - INTERVAL '15 days',
     NOW() - INTERVAL '14 days'),
     
    -- Rizal books a male dorm room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'rizal@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'B103'),
     CURRENT_DATE + 1,
     CURRENT_DATE + 2,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'B103'),
     NOW() - INTERVAL '3 days',
     NOW() - INTERVAL '2 days'),
     
    -- Nina books a VIP room (pending)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'nina@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'C102'),
     CURRENT_DATE + 20,
     CURRENT_DATE + 50,
     'pending',
     (SELECT rate FROM rooms WHERE name = 'C102'),
     NOW() - INTERVAL '2 days',
     NOW() - INTERVAL '2 days'),
     
    -- Dimas books a meeting room (approved)
    ((SELECT t.tenant_id FROM tenants t JOIN users u ON t.user_id = u.user_id WHERE u.email = 'dimas@example.com'),
     (SELECT room_id FROM rooms WHERE name = 'D102'),
     CURRENT_DATE + 14,
     CURRENT_DATE + 15,
     'approved',
     (SELECT rate FROM rooms WHERE name = 'D102'),
     NOW() - INTERVAL '5 days',
     NOW() - INTERVAL '3 days');

-- Add booking approvals for approved, rejected, and completed bookings
INSERT INTO booking_approvals (booking_id, approver_id, approved, comments, acted_at)
SELECT 
    b.booking_id,
    -- Assign a specific approver to avoid subquery returning multiple rows
    (SELECT user_id FROM users WHERE email = 'admin@rusunawa.com' LIMIT 1),
    CASE 
        WHEN b.status IN ('approved', 'completed') THEN TRUE
        WHEN b.status = 'rejected' THEN FALSE
        ELSE NULL
    END,
    CASE 
        WHEN b.status IN ('approved', 'completed') THEN 'Documents verified and approved'
        WHEN b.status = 'rejected' THEN 'Missing required documentation'
        ELSE NULL
    END,
    CASE
        WHEN b.status = 'completed' THEN NOW() - INTERVAL '9 days'
        WHEN b.status = 'approved' THEN b.updated_at
        WHEN b.status = 'rejected' THEN b.updated_at
        ELSE NULL
    END
FROM bookings b
WHERE b.status IN ('approved', 'rejected', 'completed');

-- Add invoices for all bookings except cancelled ones
INSERT INTO invoices (booking_id, method_id, invoice_no, issued_at, due_date, amount, status, midtrans_payment_id, receipt_url, paid_at)
SELECT
    b.booking_id,
    (SELECT method_id FROM payment_methods WHERE name = 'manual_upload' LIMIT 1),
    'INV-' || TO_CHAR(NOW(), 'YYYYMM') || '-' || LPAD(b.booking_id::text, 4, '0'),
    CASE
        WHEN b.status = 'completed' THEN b.created_at + INTERVAL '1 day'
        ELSE b.created_at
    END,
    CASE
        WHEN b.status = 'completed' THEN b.created_at + INTERVAL '7 days'
        ELSE CURRENT_DATE + INTERVAL '7 days'
    END,
    b.total_amount,
    CASE
        WHEN b.status = 'completed' THEN 'paid'::invoice_status
        WHEN b.status = 'approved' AND b.booking_id % 2 = 0 THEN 'paid'::invoice_status
        WHEN b.status = 'approved' THEN 'pending'::invoice_status
        WHEN b.status = 'pending' THEN 'pending'::invoice_status
        WHEN b.status = 'rejected' THEN 'failed'::invoice_status
        ELSE 'pending'::invoice_status
    END,
    CASE 
        WHEN b.booking_id % 3 = 0 THEN 'mid-' || MD5(RANDOM()::text)::varchar(10)
        ELSE ''
    END,
    CASE
        WHEN b.status = 'completed' OR (b.status = 'approved' AND b.booking_id % 2 = 0) THEN 
            'https://storage.example.com/payments/receipt_' || b.booking_id || '.jpg'
        ELSE ''
    END,
    CASE
        WHEN b.status = 'completed' THEN b.created_at + INTERVAL '2 days'
        WHEN b.status = 'approved' AND b.booking_id % 2 = 0 THEN b.created_at + INTERVAL '1 day'
        ELSE NULL
    END
FROM bookings b
WHERE b.status != 'cancelled';

-- Add payments for paid invoices - Fix the issued_at vs created_at issue
INSERT INTO payments (invoice_id, amount, payment_method, payment_channel, payment_url, virtual_account, qr_code_url, expiry_time, provider, transaction_id, status, payment_date, paid_at, metadata)
SELECT
    i.invoice_id,
    i.amount,
    CASE 
        WHEN i.invoice_id % 3 = 0 THEN 'Credit Card'
        WHEN i.invoice_id % 3 = 1 THEN 'Bank Transfer'
        ELSE 'E-wallet'
    END as payment_method,
    CASE 
        WHEN i.invoice_id % 3 = 0 THEN 'credit_card'
        WHEN i.invoice_id % 3 = 1 THEN 'bank_transfer'
        ELSE 'e_wallet'
    END as payment_channel,
    i.receipt_url as payment_url,
    CASE 
        WHEN i.invoice_id % 2 = 0 THEN '8881' || LPAD(i.invoice_id::text, 10, '0')
        ELSE NULL
    END as virtual_account,
    CASE
        WHEN i.invoice_id % 2 = 0 THEN 'https://storage.example.com/payments/qr_' || i.invoice_id || '.png'
        ELSE NULL
    END as qr_code_url,
    CASE 
        WHEN i.status = 'paid' THEN NULL
        ELSE NOW() + INTERVAL '3 days'
    END as expiry_time,
    CASE 
        WHEN i.invoice_id % 2 = 0 THEN 'midtrans'
        ELSE 'manual'
    END as provider,
    'trx-' || MD5(RANDOM()::text)::varchar(8) as transaction_id,
    CASE
        WHEN i.status = 'paid' THEN 'success'::payment_status
        WHEN i.status = 'pending' THEN 'pending'::payment_status
        ELSE 'failed'::payment_status
    END as status,
    i.paid_at as payment_date,
    i.paid_at as paid_at,
    jsonb_build_object(
        'card_type', CASE WHEN i.invoice_id % 2 = 0 THEN 'Visa' ELSE 'Mastercard' END,
        'payment_gateway', CASE WHEN i.invoice_id % 2 = 0 THEN 'midtrans' ELSE 'manual' END,
        'notes', 'Payment for booking #' || i.booking_id
    ) as metadata
FROM invoices i
WHERE i.status IN ('paid', 'pending');

-- Create notifications for all users - Fix the created_at vs issued_at issue
INSERT INTO notifications (user_id, type_id, content, is_read, created_at, read_at)
SELECT DISTINCT
    u.user_id,
    (SELECT type_id FROM notification_types WHERE name = 'welcome_message' LIMIT 1),
    'Welcome to Rusunawa! We hope you enjoy your stay',
    CASE WHEN u.user_id % 2 = 0 THEN true ELSE false END,
    NOW() - INTERVAL '30 days',
    CASE WHEN u.user_id % 2 = 0 THEN NOW() - INTERVAL '29 days' ELSE NULL::timestamp with time zone END
FROM users u
JOIN tenants t ON u.user_id = t.user_id;

-- Add booking notifications for tenants with bookings - Fixed NULL handling
INSERT INTO notifications (user_id, type_id, content, is_read, created_at, read_at)
SELECT DISTINCT
    u.user_id,
    (SELECT type_id FROM notification_types WHERE name = 'booking_confirmation' LIMIT 1),
    'Your booking for room ' || r.name || ' has been confirmed for ' || b.check_in::text,
    false,
    b.created_at,
    NULL::timestamp with time zone  -- Explicit cast to timestamp with time zone
FROM bookings b
JOIN rooms r ON b.room_id = r.room_id
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
WHERE b.status IN ('approved', 'completed');

-- Create issues with varied statuses
INSERT INTO issues (booking_id, tenant_id, reported_by, description, status, reported_at, resolved_at)
VALUES
    -- Issue 1: Plumbing problem (open)
    (
        (SELECT booking_id FROM bookings WHERE status = 'approved' ORDER BY booking_id LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id LIMIT 1),
        'The bathroom sink is leaking and causing water damage to the floor',
        'open',
        NOW() - INTERVAL '5 days',
        NULL
    ),
    
    -- Issue 2: Electrical problem (in_progress)
    (
        (SELECT booking_id FROM bookings WHERE status = 'approved' ORDER BY booking_id OFFSET 1 LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id OFFSET 1 LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id OFFSET 1 LIMIT 1),
        'Power outlet near the desk is not working properly',
        'in_progress',
        NOW() - INTERVAL '10 days',
        NULL
    ),
    
    -- Issue 3: AC not working (resolved)
    (
        (SELECT booking_id FROM bookings WHERE status = 'approved' ORDER BY booking_id OFFSET 2 LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id OFFSET 2 LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id OFFSET 2 LIMIT 1),
        'Air conditioner is making loud noise and not cooling properly',
        'resolved',
        NOW() - INTERVAL '20 days',
        NOW() - INTERVAL '15 days'
    ),
    
    -- Issue 4: Furniture damage (closed)
    (
        (SELECT booking_id FROM bookings WHERE status = 'completed' ORDER BY booking_id LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id OFFSET 3 LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id OFFSET 3 LIMIT 1),
        'The desk chair is broken and needs replacement',
        'closed',
        NOW() - INTERVAL '30 days',
        NOW() - INTERVAL '25 days'
    ),
    
    -- Issue 5: Wi-Fi connectivity (in_progress)
    (
        (SELECT booking_id FROM bookings WHERE status = 'approved' ORDER BY booking_id OFFSET 3 LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id OFFSET 4 LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id OFFSET 4 LIMIT 1),
        'Wi-Fi signal is very weak in this room, cannot connect properly',
        'in_progress',
        NOW() - INTERVAL '7 days',
        NULL
    ),
    
    -- Issue 6: Security concern (open)
    (
        (SELECT booking_id FROM bookings WHERE status = 'approved' ORDER BY booking_id OFFSET 4 LIMIT 1),
        (SELECT tenant_id FROM tenants ORDER BY tenant_id OFFSET 5 LIMIT 1),
        (SELECT user_id FROM users ORDER BY user_id OFFSET 5 LIMIT 1),
        'Door lock is not functioning properly, security concern',
        'open',
        NOW() - INTERVAL '2 days',
        NULL
    );

-- Update the invoice last_payment_id to link invoices to payments
UPDATE invoices i
SET last_payment_id = p.payment_id
FROM payments p
WHERE i.invoice_id = p.invoice_id AND i.status = 'paid';

-- Run a final check and report the data counts
DO $$
DECLARE 
    user_count INTEGER;
    tenant_count INTEGER;
    room_count INTEGER;
    booking_count INTEGER;
    invoice_count INTEGER;
    payment_count INTEGER;
    issue_count INTEGER;
    notification_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO user_count FROM users;
    SELECT COUNT(*) INTO tenant_count FROM tenants;
    SELECT COUNT(*) INTO room_count FROM rooms;
    SELECT COUNT(*) INTO booking_count FROM bookings;
    SELECT COUNT(*) INTO invoice_count FROM invoices;
    SELECT COUNT(*) INTO payment_count FROM payments;
    SELECT COUNT(*) INTO issue_count FROM issues;
    SELECT COUNT(*) INTO notification_count FROM notifications;
    
    RAISE NOTICE 'Data summary:';
    RAISE NOTICE 'Users: %', user_count;
    RAISE NOTICE 'Tenants: %', tenant_count;
    RAISE NOTICE 'Rooms: %', room_count;
    RAISE NOTICE 'Bookings: %', booking_count;
    RAISE NOTICE 'Invoices: %', invoice_count;
    RAISE NOTICE 'Payments: %', payment_count;
    RAISE NOTICE 'Issues: %', issue_count;
    RAISE NOTICE 'Notifications: %', notification_count;
    
    RAISE NOTICE 'Seed data generation complete!';
END $$;
