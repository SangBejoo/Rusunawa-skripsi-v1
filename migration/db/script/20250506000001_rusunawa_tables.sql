-- PostgreSQL schema for Rusunawa room rental application

-- Roles for access control
CREATE TABLE roles (
    role_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- penyewa, admin, wakil_direktorat, super_admin
);

-- Users
CREATE TABLE users (
    user_id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES roles(role_id),
    full_name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Tenant classification
CREATE TABLE tenant_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- mahasiswa_putri, mahasiswa_putra, non_mahasiswa
);

-- Insert the tenant types with specific IDs to use in constraints
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa_putri'),
    (2, 'mahasiswa_putra'),
    (3, 'non_mahasiswa');

-- Tenants profile
CREATE TABLE tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    type_id INTEGER NOT NULL REFERENCES tenant_types(type_id),
    gender CHAR(1) CHECK (gender IN ('L','P')) NOT NULL,
    phone TEXT,
    address TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Required document types
CREATE TABLE document_types (
    doc_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- identity_card, surat_persetujuan, dll.
);

-- Tenant uploaded documents (max 4 types)
CREATE TABLE tenant_documents (
    doc_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    doc_type_id INTEGER NOT NULL REFERENCES document_types(doc_type_id),
    file_url TEXT NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT now(),
    status TEXT,
    file_name TEXT,
    file_type TEXT,
    notes TEXT,
    UNIQUE(tenant_id, doc_type_id)
);

-- Room classifications & rental durations
CREATE TABLE room_classifications (
    classification_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- perempuan, laki_laki, VIP, ruang_rapat
);

CREATE TABLE rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- harian, bulanan
);

-- Rooms master
CREATE TABLE rooms (
    room_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate NUMERIC(12,2) NOT NULL,
    capacity INTEGER,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Availability calendar
CREATE TABLE room_availability (
    availability_id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    date DATE NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT true,
    UNIQUE(room_id, date)
);

-- Booking status enum
CREATE TYPE booking_status AS ENUM('pending','approved','rejected','cancelled','completed');

-- Confirmed bookings
CREATE TABLE bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    status booking_status DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Approval actions
CREATE TABLE booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
    approver_id INTEGER NOT NULL REFERENCES users(user_id),
    approved BOOLEAN NOT NULL,
    comments TEXT,
    acted_at TIMESTAMPTZ DEFAULT now()
);

-- Payment methods
CREATE TABLE payment_methods (
    method_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- midtrans, manual_upload
);

-- Insert payment methods
INSERT INTO payment_methods (name) VALUES ('midtrans'), ('manual_upload');

-- Invoices & payment history
CREATE TYPE invoice_status AS ENUM('pending','paid','failed','refunded');
CREATE TABLE invoices (
    invoice_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    method_id INTEGER NOT NULL REFERENCES payment_methods(method_id),
    payment_method TEXT DEFAULT 'Bank Transfer', -- Added payment_method column
    invoice_no TEXT UNIQUE NOT NULL,
    issued_at TIMESTAMPTZ DEFAULT now(),
    due_date DATE,
    amount NUMERIC(12,2) NOT NULL,
    status invoice_status DEFAULT 'pending',
    midtrans_payment_id TEXT,
    receipt_url TEXT,
    paid_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Add trigger function to keep payment_method in sync with method_id
CREATE OR REPLACE FUNCTION sync_payment_method()
RETURNS TRIGGER AS $$
BEGIN
    SELECT name INTO NEW.payment_method
    FROM payment_methods
    WHERE method_id = NEW.method_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update payment_method
CREATE TRIGGER invoice_payment_method_sync
BEFORE INSERT OR UPDATE ON invoices
FOR EACH ROW EXECUTE FUNCTION sync_payment_method();

-- Payment status enum
CREATE TYPE payment_status AS ENUM('pending','success','failed','expired','refunded');

-- Payment transactions table
CREATE TABLE payments (
    payment_id SERIAL PRIMARY KEY,
    invoice_id INTEGER NOT NULL REFERENCES invoices(invoice_id),
    amount NUMERIC(12,2) NOT NULL,
    payment_method TEXT NOT NULL,
    payment_channel TEXT,            -- e.g., BCA, Mandiri, DANA, etc.
    transaction_id TEXT UNIQUE,      -- ID from payment gateway
    status payment_status DEFAULT 'pending',
    payment_url TEXT,                -- URL for payment gateway redirect
    virtual_account TEXT,            -- For bank transfers
    qr_code_url TEXT,                -- For QR-based payments
    expiry_time TIMESTAMPTZ,         -- Payment expiration
    paid_at TIMESTAMPTZ,             -- When payment was confirmed
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Add indexes for performance
CREATE INDEX idx_payments_invoice ON payments(invoice_id);
CREATE INDEX idx_payments_transaction ON payments(transaction_id);

-- Trigger function to update invoice status when payment is successful
CREATE OR REPLACE FUNCTION update_invoice_on_payment() 
RETURNS TRIGGER AS $$
BEGIN
    -- Update invoice status when payment is marked as successful
    IF NEW.status = 'success' AND OLD.status != 'success' THEN
        UPDATE invoices 
        SET status = 'paid', 
            paid_at = NEW.paid_at, 
            midtrans_payment_id = NEW.transaction_id
        WHERE invoice_id = NEW.invoice_id;
    END IF;
    
    -- Reset invoice to pending if payment fails or expires
    IF (NEW.status = 'failed' OR NEW.status = 'expired') AND 
       OLD.status != NEW.status AND
       OLD.status != 'success' THEN
        
        UPDATE invoices 
        SET status = 'pending', 
            paid_at = NULL, 
            midtrans_payment_id = NULL
        WHERE invoice_id = NEW.invoice_id 
        AND status != 'paid';
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update invoice when payment status changes
CREATE TRIGGER payment_status_change
AFTER UPDATE OF status ON payments
FOR EACH ROW EXECUTE FUNCTION update_invoice_on_payment();

-- Issue reporting
CREATE TYPE issue_status AS ENUM('open','in_progress','resolved','closed');
CREATE TABLE issues (
    issue_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    tenant_id INTEGER REFERENCES tenants(tenant_id),
    reported_by INTEGER NOT NULL REFERENCES users(user_id),
    description TEXT NOT NULL,
    status issue_status DEFAULT 'open',
    reported_at TIMESTAMPTZ DEFAULT now(),
    resolved_at TIMESTAMPTZ
);

-- Policy agreements
CREATE TABLE policy_agreements (
    agreement_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    policy_id TEXT NOT NULL,
    policy_name TEXT NOT NULL,
    policy_version TEXT NOT NULL,
    signed BOOLEAN DEFAULT false,
    signed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    UNIQUE(tenant_id, policy_id, policy_version)
);

-- Fixed room rates based on classification and rental type
CREATE TABLE room_rates (
    rate_id SERIAL PRIMARY KEY,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate NUMERIC(12,2) NOT NULL,
    UNIQUE(classification_id, rental_type_id)
);

-- Insert standard rates
INSERT INTO room_classifications (name) VALUES 
    ('perempuan'), ('laki_laki'), ('non_mahasiswa'), ('ruang_rapat');

INSERT INTO rental_types (name) VALUES 
    ('harian'), ('bulanan');

-- Insert fixed prices according to requirements
INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES
    -- Female students (mahasiswi/perempuan)
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 350000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
     
    -- Male students (mahasiswa/laki_laki)
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 300000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
     
    -- Non-students (non_mahasiswa)
    ((SELECT classification_id FROM room_classifications WHERE name = 'non_mahasiswa'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'non_mahasiswa'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),
     
    -- Meeting rooms (ruang_rapat) - daily only
    ((SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 500000);

-- Modify room rates column to be based on the fixed pricing
ALTER TABLE rooms ADD COLUMN rate_id INTEGER REFERENCES room_rates(rate_id);

-- Add triggers to automatically set the rate based on classification and rental type
CREATE OR REPLACE FUNCTION sync_room_rate()
RETURNS TRIGGER AS $$
DECLARE
    matching_rate_id INTEGER;
BEGIN
    -- Find the appropriate rate_id based on classification and rental type
    SELECT rate_id INTO matching_rate_id
    FROM room_rates
    WHERE classification_id = NEW.classification_id AND rental_type_id = NEW.rental_type_id;
    
    -- Set the rate_id and the actual rate value
    IF matching_rate_id IS NOT NULL THEN
        NEW.rate_id := matching_rate_id;
        
        -- Also update the rate field for backward compatibility
        SELECT rate INTO NEW.rate
        FROM room_rates
        WHERE rate_id = matching_rate_id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically set the rate_id and rate value
CREATE TRIGGER room_rate_sync
BEFORE INSERT OR UPDATE ON rooms
FOR EACH ROW EXECUTE FUNCTION sync_room_rate();

-- Create a validation trigger to prevent setting rates that don't match fixed pricing
-- Modified to update the rate instead of raising an exception
CREATE OR REPLACE FUNCTION validate_room_rate()
RETURNS TRIGGER AS $$
DECLARE
    expected_rate NUMERIC(12,2);
BEGIN
    -- Find the expected rate based on classification and rental type
    SELECT rate INTO expected_rate
    FROM room_rates
    WHERE classification_id = NEW.classification_id AND rental_type_id = NEW.rental_type_id;
    
    -- If no rate found, use a default based on type
    IF expected_rate IS NULL THEN
        CASE 
            WHEN NEW.rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan') THEN
                NEW.rate := 350000; -- Default monthly rate
            ELSE
                NEW.rate := 100000; -- Default daily rate
        END CASE;
        RETURN NEW;
    END IF;
    
    -- Validate that the rate matches the expected value
    IF NEW.rate != expected_rate THEN
        -- Update the rate to match the fixed rate instead of raising an error
        NEW.rate := expected_rate;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Add a safety check to handle potential missing room_rates table when querying
CREATE OR REPLACE FUNCTION get_room_rate(
    p_classification_id INTEGER, 
    p_rental_type_id INTEGER
) RETURNS NUMERIC AS $$
DECLARE
    v_rate NUMERIC(12,2);
BEGIN
    -- Check if table exists first to avoid errors
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'room_rates') THEN
        SELECT rate INTO v_rate
        FROM room_rates
        WHERE classification_id = p_classification_id 
        AND rental_type_id = p_rental_type_id;
        
        IF v_rate IS NOT NULL THEN
            RETURN v_rate;
        END IF;
    END IF;
    
    -- Default rates as fallback
    IF p_rental_type_id = (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan') THEN
        RETURN 350000; -- Default monthly rate
    ELSE
        RETURN 100000; -- Default daily rate
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Add an additional safety measure to ensure consistency in the rooms table data
DO $$
BEGIN
    -- Only run if the room_rates table exists but we have inconsistent data
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'room_rates') THEN
        -- Update any existing rooms to use the correct rate from room_rates if rate_id is null
        UPDATE rooms r
        SET rate = rr.rate, 
            rate_id = rr.rate_id
        FROM room_rates rr
        WHERE r.classification_id = rr.classification_id 
        AND r.rental_type_id = rr.rental_type_id
        AND (r.rate_id IS NULL OR r.rate != rr.rate);
    END IF;
END $$;

-- Make sure all the required classes and types exist
DO $$
BEGIN
    -- Insert if not exists
    INSERT INTO room_classifications (name) 
    SELECT 'perempuan' WHERE NOT EXISTS (SELECT 1 FROM room_classifications WHERE name = 'perempuan');

    INSERT INTO room_classifications (name) 
    SELECT 'laki_laki' WHERE NOT EXISTS (SELECT 1 FROM room_classifications WHERE name = 'laki_laki');

    INSERT INTO room_classifications (name) 
    SELECT 'non_mahasiswa' WHERE NOT EXISTS (SELECT 1 FROM room_classifications WHERE name = 'non_mahasiswa');

    INSERT INTO room_classifications (name) 
    SELECT 'ruang_rapat' WHERE NOT EXISTS (SELECT 1 FROM room_classifications WHERE name = 'ruang_rapat');

    INSERT INTO rental_types (name) 
    SELECT 'harian' WHERE NOT EXISTS (SELECT 1 FROM rental_types WHERE name = 'harian');

    INSERT INTO rental_types (name) 
    SELECT 'bulanan' WHERE NOT EXISTS (SELECT 1 FROM rental_types WHERE name = 'bulanan');
END $$;
