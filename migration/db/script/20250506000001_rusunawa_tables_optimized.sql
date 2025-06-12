-- Optimized PostgreSQL schema for Rusunawa room rental application
-- Removed unnecessary components and simplified complex triggers/functions

-- Enable required extensions for distance calculation
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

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

-- Insert the tenant types
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa'),
    (2, 'non_mahasiswa')
ON CONFLICT (type_id) DO NOTHING;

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
    updated_at TIMESTAMPTZ DEFAULT now(),
    CONSTRAINT check_student_nim CHECK (
        (type_id = 2) OR -- non-mahasiswa doesn't need NIM
        (type_id = 1 AND nim IS NOT NULL) -- mahasiswa must have NIM
    )
);

-- DOCUMENT MANAGEMENT (Simplified)
CREATE TABLE IF NOT EXISTS document_types (
    doc_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL CHECK (name IN ('ktp', 'surat_perjanjian'))
);

INSERT INTO document_types (name) VALUES
    ('ktp'),
    ('surat_perjanjian')
ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS tenant_documents (
    doc_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    doc_type_id INTEGER NOT NULL REFERENCES document_types(doc_type_id),
    file_url TEXT,
    file_name TEXT,
    file_type TEXT,
    content BYTEA,
    is_image BOOLEAN DEFAULT false,
    status TEXT DEFAULT 'pending',
    notes TEXT,
    approved_by INTEGER REFERENCES users(user_id),
    approved_at TIMESTAMPTZ,
    uploaded_at TIMESTAMPTZ DEFAULT now(),
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE(tenant_id, doc_type_id)
);

-- ROOM MANAGEMENT
CREATE TABLE IF NOT EXISTS room_classifications (
    classification_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- perempuan, laki_laki, VIP, ruang_rapat
);

CREATE TABLE IF NOT EXISTS rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- harian, bulanan
);

-- Room price configuration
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
    rate NUMERIC(12,2) NOT NULL,     -- Actual rate applied
    capacity INTEGER DEFAULT 4,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Room features (Simplified)
CREATE TABLE IF NOT EXISTS room_features (
    feature_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS room_amenities (
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    feature_id INTEGER NOT NULL REFERENCES room_features(feature_id),
    quantity INTEGER DEFAULT 1,
    PRIMARY KEY (room_id, feature_id)
);

-- PAYMENT SYSTEM (Simplified)
CREATE TYPE payment_status AS ENUM('pending', 'verified', 'failed', 'refunded', 'expired');
CREATE TYPE payment_method AS ENUM('manual', 'midtrans');
CREATE TYPE invoice_status AS ENUM('unpaid', 'partially_paid', 'paid');
CREATE TYPE booking_status AS ENUM('pending', 'approved', 'rejected', 'cancelled', 'completed');

-- Bookings table stores reservation information
CREATE TABLE IF NOT EXISTS bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),    
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,
    status booking_status DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Invoice Table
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
    payment_method VARCHAR(50) DEFAULT 'manual',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Payments Table
CREATE TABLE IF NOT EXISTS payments (
    payment_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    amount NUMERIC(12,2) NOT NULL,
    status payment_status DEFAULT 'pending',
    payment_method payment_method NOT NULL DEFAULT 'manual',
    payment_channel VARCHAR(50) DEFAULT 'bank_transfer',
    transaction_id VARCHAR(100) UNIQUE,
    payment_url TEXT,
    payment_date TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    notes TEXT DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Payment Proofs Table (Simplified)
CREATE TABLE IF NOT EXISTS payment_proofs (
    proof_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    file_url TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    image_content BYTEA,
    bank_name VARCHAR(100),
    account_number VARCHAR(50),
    account_holder_name VARCHAR(100),
    transfer_date TIMESTAMP,
    notes TEXT,
    uploaded_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Midtrans Transaction Table (Simplified)
CREATE TABLE IF NOT EXISTS midtrans_transactions (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(100) UNIQUE NOT NULL,
    transaction_id VARCHAR(100) UNIQUE,
    payment_id INTEGER REFERENCES payments(payment_id),
    status_code VARCHAR(10),
    transaction_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    fraud_status VARCHAR(50) DEFAULT 'accept',
    payment_type VARCHAR(50),
    gross_amount NUMERIC(12,2),
    transaction_time TIMESTAMPTZ,
    signature_key TEXT,
    raw_response JSONB,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- CAMPUS LOCATIONS (Simplified)
CREATE TABLE IF NOT EXISTS campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT false
);

-- NOTIFICATION SYSTEM (Simplified)
CREATE TABLE IF NOT EXISTS notification_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    template TEXT NOT NULL,
    channel TEXT NOT NULL   -- email, sms, in_app
);

CREATE TABLE IF NOT EXISTS notifications (
    notification_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id),
    type_id INTEGER NOT NULL REFERENCES notification_types(type_id),
    content TEXT NOT NULL,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT now(),
    read_at TIMESTAMPTZ
);

-- ISSUE REPORTING (Simplified)
CREATE TYPE issue_status AS ENUM('open', 'in_progress', 'resolved', 'closed');

CREATE TABLE IF NOT EXISTS issues (
    issue_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    tenant_id INTEGER REFERENCES tenants(tenant_id),
    reported_by INTEGER NOT NULL REFERENCES users(user_id),
    description TEXT NOT NULL,
    status issue_status DEFAULT 'open',
    reported_at TIMESTAMPTZ DEFAULT now(),
    resolved_at TIMESTAMPTZ
);

-- Create essential indexes only
CREATE INDEX IF NOT EXISTS idx_payments_booking_id ON payments(booking_id);
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id ON payments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);

CREATE INDEX IF NOT EXISTS idx_invoices_booking_id ON invoices(booking_id);
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_id ON invoices(tenant_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);

CREATE INDEX IF NOT EXISTS idx_payment_proofs_payment_id ON payment_proofs(payment_id);
CREATE INDEX IF NOT EXISTS idx_midtrans_order_id ON midtrans_transactions(order_id);
CREATE INDEX IF NOT EXISTS idx_midtrans_payment_id ON midtrans_transactions(payment_id);

-- Simple function to update invoice status when payment is verified
CREATE OR REPLACE FUNCTION update_invoice_status()
RETURNS TRIGGER AS $$
DECLARE
    inv_id INTEGER;
    total_amount NUMERIC(12,2);
    paid_amount NUMERIC(12,2);
BEGIN
    SELECT invoice_id INTO inv_id FROM payments WHERE payment_id = NEW.payment_id;
    
    IF inv_id IS NOT NULL THEN
        SELECT total_amount INTO total_amount FROM invoices WHERE invoice_id = inv_id;
        
        SELECT COALESCE(SUM(amount), 0) INTO paid_amount 
        FROM payments 
        WHERE invoice_id = inv_id AND status = 'verified';
        
        IF paid_amount >= total_amount THEN
            UPDATE invoices SET status = 'paid', paid_date = NOW()
            WHERE invoice_id = inv_id;
        ELSIF paid_amount > 0 THEN
            UPDATE invoices SET status = 'partially_paid'
            WHERE invoice_id = inv_id;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for updating invoice status when payment status changes
CREATE TRIGGER update_invoice_on_payment_verify
AFTER UPDATE OF status ON payments
FOR EACH ROW
WHEN (NEW.status = 'verified' AND OLD.status != 'verified')
EXECUTE FUNCTION update_invoice_status();

-- Simple function to auto-create invoice when booking is created
CREATE OR REPLACE FUNCTION create_invoice_for_booking()
RETURNS TRIGGER AS $$
DECLARE
    invoice_num VARCHAR(50);
    due_date TIMESTAMPTZ;
BEGIN
    invoice_num := to_char(now(), 'YYYY-MM-') || NEW.booking_id;
    due_date := NEW.created_at + interval '7 days';
    
    INSERT INTO invoices (
        booking_id, 
        tenant_id, 
        invoice_number, 
        total_amount, 
        status, 
        issue_date,
        due_date
    ) VALUES (
        NEW.booking_id,
        NEW.tenant_id,
        invoice_num,
        NEW.total_amount,
        'unpaid',
        NEW.created_at,
        due_date
    );

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER create_invoice_on_booking
AFTER INSERT ON bookings
FOR EACH ROW
EXECUTE FUNCTION create_invoice_for_booking();

-- Simple function to auto-generate transaction IDs
CREATE OR REPLACE FUNCTION auto_populate_payment_fields()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.transaction_id IS NULL OR NEW.transaction_id = '' THEN
        NEW.transaction_id = 'TXN-' || NEW.booking_id || '-' || EXTRACT(EPOCH FROM NOW())::bigint;
    END IF;
    
    NEW.updated_at = NOW();
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_auto_populate_payment_fields
BEFORE INSERT OR UPDATE ON payments
FOR EACH ROW
EXECUTE FUNCTION auto_populate_payment_fields();

-- Insert default campus location
INSERT INTO campus_locations (name, latitude, longitude, is_default)
VALUES ('Politeknik Negeri Jakarta', -6.371355292523935, 106.82418567314572, true)
ON CONFLICT DO NOTHING;

-- Insert roles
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

-- Insert standard rates
INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES
    -- Female students
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 350000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
     
    -- Male students
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 300000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
     
    -- Non-students (VIP)
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),
     
    -- Meeting rooms - only daily rate
    ((SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 500000)
ON CONFLICT (classification_id, rental_type_id) DO NOTHING;

-- Insert room features
INSERT INTO room_features (name, description) VALUES
    ('AC', 'Air Conditioning'),
    ('private_bathroom', 'Private attached bathroom'),
    ('shared_bathroom', 'Shared bathroom'),
    ('single_bed', 'Single bed'),
    ('double_bed', 'Double bed'),
    ('desk', 'Study desk'),
    ('wifi', 'Wi-Fi access'),
    ('wardrobe', 'Clothes wardrobe')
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

-- Add data validation constraints
ALTER TABLE payments ADD CONSTRAINT check_payment_amount_positive 
    CHECK (amount > 0);

ALTER TABLE payments ADD CONSTRAINT check_payment_dates_logical
    CHECK (payment_date IS NULL OR payment_date >= created_at);

-- Ensure transaction_id is always generated
ALTER TABLE payments ALTER COLUMN transaction_id SET NOT NULL;
ALTER TABLE payments ALTER COLUMN status SET NOT NULL;
ALTER TABLE payments ALTER COLUMN payment_method SET NOT NULL;
ALTER TABLE payments ALTER COLUMN payment_channel SET NOT NULL;
ALTER TABLE payments ALTER COLUMN notes SET NOT NULL;
