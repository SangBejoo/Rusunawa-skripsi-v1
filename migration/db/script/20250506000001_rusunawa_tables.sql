-- filepath: d:\journal skripsi\rusunawa\Rusunawa-skripsi-v1\migration\db\script\20250506000001_rusunawa_tables.sql
-- Simplified PostgreSQL schema for Rusunawa room rental application

-- Enable required extensions for distance calculation
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

-- Create ENUMs if they don't exist
DO $$ 
BEGIN
    -- Only create types if they don't exist
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_status') THEN
        CREATE TYPE payment_status AS ENUM('pending', 'verified', 'failed', 'refunded', 'expired');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_method') THEN
        CREATE TYPE payment_method AS ENUM('manual', 'midtrans');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'invoice_status') THEN
        CREATE TYPE invoice_status AS ENUM('unpaid', 'partially_paid', 'paid');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'booking_status') THEN
        CREATE TYPE booking_status AS ENUM('pending', 'approved', 'rejected', 'cancelled', 'completed');
    END IF;
END $$;

-- Clean up triggers if tables exist
DO $$
BEGIN
    -- Only try to drop triggers if the tables exist
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'payments') THEN
        DROP TRIGGER IF EXISTS update_invoice_on_payment_verify ON payments;
    END IF;
    
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'bookings') THEN
        DROP TRIGGER IF EXISTS auto_create_invoice_on_booking ON bookings;
    END IF;
END $$;

-- CORE USER MANAGEMENT
CREATE TABLE IF NOT EXISTS roles (
    role_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- penyewa, admin, wakil_direktorat, super_admin
);

CREATE TABLE IF NOT EXISTS users (
    user_id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES roles(role_id),
    full_name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- TENANT MANAGEMENT
CREATE TABLE IF NOT EXISTS tenant_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- mahasiswa, non_mahasiswa
);

-- Insert the tenant types if they don't exist
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa'),
    (2, 'non_mahasiswa')
ON CONFLICT (type_id) DO NOTHING;

-- For tenants table modification, make it more robust
DO $$ 
BEGIN
    -- Drop the constraint if it exists
    BEGIN
        ALTER TABLE tenants DROP CONSTRAINT IF EXISTS check_student_nim;
    EXCEPTION WHEN undefined_table THEN
        -- Table doesn't exist yet, do nothing
        NULL;
    END;
END $$;

-- Then create or modify the table
CREATE TABLE IF NOT EXISTS tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    type_id INTEGER NOT NULL REFERENCES tenant_types(type_id),
    gender CHAR(1) CHECK (gender IN ('L','P')) NOT NULL,
    phone TEXT,
    address TEXT,
    nim TEXT,                         -- Student ID number
    home_latitude NUMERIC(10,7),      -- For distance calculation
    home_longitude NUMERIC(10,7),
    distance_to_campus NUMERIC(10,2), -- in kilometers
    is_verified BOOLEAN DEFAULT FALSE,
    verification_token VARCHAR(255),
    token_expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Add the constraint after table creation
ALTER TABLE tenants 
    ADD CONSTRAINT check_student_nim CHECK (
        (type_id = 2) OR -- non-mahasiswa doesn't need NIM
        (type_id = 1 AND nim IS NOT NULL) -- mahasiswa must have NIM
    );

-- Create email verification table
CREATE TABLE IF NOT EXISTS tenant_email_verifications (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT unique_active_token UNIQUE (token, is_verified)
);

-- PAYMENT SYSTEM
-- Create payment providers table first since it's referenced by other tables
CREATE TABLE IF NOT EXISTS payment_providers (
    provider_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    code TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    provider_type payment_method NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Insert default payment providers
INSERT INTO payment_providers (name, code, display_name, provider_type) VALUES
    ('Manual Bank Transfer', 'manual_transfer', 'Bank Transfer (Manual)', 'manual'),
    ('Midtrans GoPay', 'midtrans_gopay', 'GoPay', 'midtrans'),
    ('Midtrans BCA', 'midtrans_bca', 'BCA Virtual Account', 'midtrans'),
    ('Midtrans Mandiri', 'midtrans_mandiri', 'Mandiri Virtual Account', 'midtrans'),
    ('Midtrans BNI', 'midtrans_bni', 'BNI Virtual Account', 'midtrans'),
    ('Midtrans Permata', 'midtrans_permata', 'Permata Virtual Account', 'midtrans'),
    ('Midtrans BRI', 'midtrans_bri', 'BRI Virtual Account', 'midtrans'),
    ('Midtrans Credit Card', 'midtrans_credit_card', 'Credit Card', 'midtrans')
ON CONFLICT (code) DO NOTHING;

-- ROOM MANAGEMENT
CREATE TABLE IF NOT EXISTS room_classifications (
    classification_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- perempuan, laki_laki, VIP, ruang_rapat
);

CREATE TABLE IF NOT EXISTS rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- harian, bulanan
);

CREATE TABLE IF NOT EXISTS room_rates (
    rate_id SERIAL PRIMARY KEY,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate NUMERIC(12,2) NOT NULL,
    UNIQUE(classification_id, rental_type_id)
);

CREATE TABLE IF NOT EXISTS rooms (
    room_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate_id INTEGER REFERENCES room_rates(rate_id),
    rate NUMERIC(12,2) NOT NULL,
    capacity INTEGER,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- BOOKING SYSTEM
CREATE TABLE IF NOT EXISTS bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),    
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,
    status booking_status DEFAULT 'pending',
    payment_status VARCHAR(20) DEFAULT 'unpaid',
    payment_method payment_method DEFAULT 'manual',
    payment_provider_id INTEGER REFERENCES payment_providers(provider_id),
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Now create invoice table after bookings
CREATE TABLE IF NOT EXISTS invoices (
    invoice_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,
    status invoice_status DEFAULT 'unpaid',
    issue_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    due_date TIMESTAMPTZ NOT NULL,
    paid_date TIMESTAMPTZ,
    notes TEXT,
    payment_method payment_method,
    payment_provider_id INTEGER REFERENCES payment_providers(provider_id),
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Now create payments table after invoices
CREATE TABLE IF NOT EXISTS payments (
    payment_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    amount NUMERIC(12,2) NOT NULL,
    status payment_status DEFAULT 'pending',
    payment_method payment_method NOT NULL,
    payment_channel VARCHAR(50),
    transaction_id VARCHAR(100) UNIQUE,
    payment_url TEXT,
    payment_date TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Now create dependent tables and indexes
CREATE TABLE IF NOT EXISTS payment_proofs (
    proof_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    file_url TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    image_content BYTEA,
    thumbnail_url TEXT,
    bank_name VARCHAR(100),
    account_number VARCHAR(50),
    account_holder_name VARCHAR(100),
    transfer_date TIMESTAMP,
    notes TEXT,
    uploaded_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create functions before triggers
CREATE OR REPLACE FUNCTION update_invoice_on_payment_verify()
    RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'verified'::payment_status THEN
        UPDATE invoices
        SET payment_amount = payment_amount + NEW.amount,
            status = CASE 
                WHEN payment_amount + NEW.amount >= total_amount THEN 'paid'::invoice_status
                ELSE 'partially_paid'::invoice_status
            END
        WHERE id = NEW.invoice_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION create_invoice_for_booking()
    RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO invoices (booking_id, total_amount, payment_amount, status)
    VALUES (NEW.id, 
            (SELECT monthly_price FROM rooms WHERE id = NEW.room_id) * 
            (EXTRACT(MONTH FROM age(NEW.end_date, NEW.start_date)) + 1),
            0,
            'unpaid'::invoice_status);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers only after ensuring tables exist
DO $$
BEGIN
    -- Create payment verification trigger
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'payments') THEN
        CREATE TRIGGER update_invoice_on_payment_verify
            AFTER UPDATE OF status ON payments
            FOR EACH ROW
            WHEN (OLD.status IS DISTINCT FROM NEW.status)
            EXECUTE FUNCTION update_invoice_on_payment_verify();
    END IF;

    -- Create auto invoice creation trigger
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'bookings') THEN
        CREATE TRIGGER auto_create_invoice_on_booking
            AFTER INSERT ON bookings
            FOR EACH ROW
            EXECUTE FUNCTION create_invoice_for_booking();
    END IF;
END $$;

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_payments_booking_id ON payments(booking_id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id ON payments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_invoices_booking_id ON invoices(booking_id);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_id ON invoices(tenant_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);
CREATE INDEX IF NOT EXISTS idx_payment_provider_code ON payment_providers(code);
CREATE INDEX IF NOT EXISTS idx_payment_provider_type ON payment_providers(provider_type);
CREATE INDEX IF NOT EXISTS idx_bookings_payment_method ON bookings(payment_method);
CREATE INDEX IF NOT EXISTS idx_invoices_payment_method ON invoices(payment_method);
CREATE INDEX IF NOT EXISTS idx_email_verifications_tenant_id ON tenant_email_verifications(tenant_id);
CREATE INDEX IF NOT EXISTS idx_email_verifications_email ON tenant_email_verifications(email);
CREATE INDEX IF NOT EXISTS idx_email_verifications_token ON tenant_email_verifications(token);

-- Insert default data
INSERT INTO roles (name) VALUES
    ('admin'),
    ('user'),
    ('super_admin'),
    ('wakil_direktorat'),
    ('penyewa')
ON CONFLICT (name) DO NOTHING;

-- Insert room classifications
INSERT INTO room_classifications (name) VALUES
    ('perempuan'),
    ('laki_laki'),
    ('VIP'),
    ('ruang_rapat')
ON CONFLICT (name) DO NOTHING;

-- Insert rental types
INSERT INTO rental_types (name) VALUES
    ('harian'),
    ('bulanan')
ON CONFLICT (name) DO NOTHING;

-- Create initial admin user with password "admin123"
INSERT INTO users (role_id, full_name, email, password_hash, created_at, updated_at)
VALUES (
    (SELECT role_id FROM roles WHERE name = 'admin'),
    'Admin User',
    'admin@rusunawa.com',
    '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i',
    NOW(),
    NOW()
) ON CONFLICT (email) DO NOTHING;

-- Add a function to calculate distance to campus
CREATE OR REPLACE FUNCTION calculate_distance_to_campus()
RETURNS TRIGGER AS $$
DECLARE
    campus_lat NUMERIC(10,7);
    campus_lon NUMERIC(10,7);
BEGIN
    -- Get the default campus location coordinates
    SELECT latitude, longitude INTO campus_lat, campus_lon
    FROM campus_locations
    WHERE is_default = true
    LIMIT 1;
    
    -- If both tenant coordinates and campus coordinates are available, calculate distance
    IF NEW.home_latitude IS NOT NULL AND NEW.home_longitude IS NOT NULL 
       AND campus_lat IS NOT NULL AND campus_lon IS NOT NULL THEN
        -- Calculate distance using earth_distance (in meters) and convert to kilometers
        NEW.distance_to_campus := earth_distance(
            ll_to_earth(NEW.home_latitude, NEW.home_longitude),
            ll_to_earth(campus_lat, campus_lon)
        ) / 1000;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically calculate distance when a tenant's location is updated
CREATE TRIGGER tenant_location_update
BEFORE INSERT OR UPDATE OF home_latitude, home_longitude ON tenants
FOR EACH ROW EXECUTE FUNCTION calculate_distance_to_campus();

-- CAMPUS LOCATIONS
CREATE TABLE campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT false
);
-- Insert default campus location
INSERT INTO campus_locations (name, latitude, longitude, is_default)
VALUES ('Politeknik Negeri Jakarta', -6.371355292523935, 106.82418567314572, true);