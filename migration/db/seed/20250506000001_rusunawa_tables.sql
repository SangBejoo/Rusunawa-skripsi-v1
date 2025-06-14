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
    rate NUMERIC(12,2) NOT NULL CHECK (rate > 0),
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
    check_out DATE NOT NULL,    total_amount NUMERIC(12,2) NOT NULL CHECK (total_amount > 0),
    status booking_status DEFAULT 'pending',
    payment_status payment_status DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    CONSTRAINT check_booking_dates CHECK (check_out > check_in)
);

CREATE TABLE IF NOT EXISTS booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
    approver_id INTEGER NOT NULL REFERENCES users(user_id),
    approved BOOLEAN NOT NULL,
    comments TEXT,
    acted_at TIMESTAMPTZ DEFAULT now()
);

-- Invoice Table
CREATE TABLE IF NOT EXISTS invoices (
    invoice_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL CHECK (total_amount > 0),
    status invoice_status DEFAULT 'unpaid',
    issue_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    due_date TIMESTAMPTZ NOT NULL,
    paid_date TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    payment_method VARCHAR(50) DEFAULT 'manual',
    midtrans_payment_id VARCHAR(255) NULL,
    receipt_url VARCHAR(255) NULL,
    issued_at TIMESTAMP NULL,
    CONSTRAINT check_due_date_after_issue CHECK (due_date > issue_date)
);

-- Invoice Items Table
CREATE TABLE IF NOT EXISTS invoice_items (
    item_id SERIAL PRIMARY KEY,
    invoice_id INTEGER NOT NULL REFERENCES invoices(invoice_id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price NUMERIC(12,2) NOT NULL,
    total NUMERIC(12,2) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Payments Table
CREATE TABLE IF NOT EXISTS payments (
    payment_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    status payment_status DEFAULT 'pending',
    payment_method payment_method NOT NULL,
    payment_channel VARCHAR(50),
    transaction_id VARCHAR(100),
    payment_url TEXT,
    payment_date TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    CONSTRAINT unique_transaction_id UNIQUE (transaction_id),
    CONSTRAINT check_payment_dates CHECK (verified_at IS NULL OR payment_date IS NULL OR verified_at >= payment_date),
    CONSTRAINT check_transaction_id_not_empty CHECK (transaction_id IS NULL OR length(trim(transaction_id)) > 0)
);

-- Payment Proofs Table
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

-- Midtrans Payment Link Configuration Table
CREATE TABLE IF NOT EXISTS midtrans_payment_links (
    link_id SERIAL PRIMARY KEY,
    tenant_type VARCHAR(50) NOT NULL,
    rental_type VARCHAR(20) NOT NULL,
    payment_link TEXT NOT NULL,
    link_code VARCHAR(10) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    UNIQUE (tenant_type, rental_type)
);

-- Create payment-related indexes
CREATE INDEX idx_payments_booking_id ON payments(booking_id);
CREATE INDEX idx_payments_tenant_id ON payments(tenant_id);
CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_invoices_booking_id ON invoices(booking_id);
CREATE INDEX idx_invoices_tenant_id ON invoices(tenant_id);
CREATE INDEX idx_invoices_status ON invoices(status);

-- Function to update invoice status when a payment is verified
CREATE OR REPLACE FUNCTION update_invoice_status()
RETURNS TRIGGER AS $$
DECLARE
    inv_id INTEGER;
    total_amount NUMERIC(12,2);
    paid_amount NUMERIC(12,2);
BEGIN
    -- Get the invoice ID from the payment
    SELECT invoice_id INTO inv_id FROM payments WHERE payment_id = NEW.payment_id;
    
    -- If there's an invoice associated with this payment
    IF inv_id IS NOT NULL THEN
        -- Get the total invoice amount
        SELECT total_amount INTO total_amount FROM invoices WHERE invoice_id = inv_id;
        
        -- Calculate the total paid amount
        SELECT COALESCE(SUM(amount), 0) INTO paid_amount 
        FROM payments 
        WHERE invoice_id = inv_id AND status = 'verified';
        
        -- Update the invoice status based on the paid amount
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

-- Add trigger to automatically create an invoice when a booking is created
CREATE OR REPLACE FUNCTION create_invoice_for_booking()
RETURNS TRIGGER AS $$
DECLARE
    invoice_num VARCHAR(50);
    due_date TIMESTAMPTZ;
BEGIN
    -- Generate invoice number (YEAR-MONTH-BOOKING_ID)
    invoice_num := to_char(now(), 'YYYY-MM-') || NEW.booking_id;
    
    -- Set due date (7 days from booking creation)
    due_date := NEW.created_at + interval '7 days';
    
    -- Create the invoice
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


-- Add a trigger to update booking status when payment is verified
CREATE OR REPLACE FUNCTION update_booking_on_payment_verify()
RETURNS TRIGGER AS $$
DECLARE
    b_id INTEGER;
    inv_id INTEGER;
    total_amount NUMERIC(12,2);
    paid_amount NUMERIC(12,2);
BEGIN
    -- Get the booking ID from the payment
    SELECT booking_id INTO b_id FROM payments WHERE payment_id = NEW.payment_id;
    
    -- Get the invoice ID from the payment
    SELECT invoice_id INTO inv_id FROM payments WHERE payment_id = NEW.payment_id;
    
    -- If there's a booking and invoice associated with this payment
    IF b_id IS NOT NULL AND inv_id IS NOT NULL THEN
        -- Get the total invoice amount
        SELECT total_amount INTO total_amount FROM invoices WHERE invoice_id = inv_id;
        
        -- Calculate the total paid amount
        SELECT COALESCE(SUM(amount), 0) INTO paid_amount 
        FROM payments 
        WHERE invoice_id = inv_id AND status = 'verified';
        
        -- Update the booking status based on payment status
        IF paid_amount >= total_amount THEN
            -- If fully paid, update booking status to approved (if it was pending)
            UPDATE bookings 
            SET status = 
                CASE 
                    WHEN status = 'pending' THEN 'approved'::booking_status
                    ELSE status
                END
            WHERE booking_id = b_id;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for updating booking when payment is verified
CREATE TRIGGER update_booking_on_payment_verify
AFTER UPDATE OF status ON payments
FOR EACH ROW
WHEN (NEW.status = 'verified' AND OLD.status != 'verified')
EXECUTE FUNCTION update_booking_on_payment_verify();

-- CAMPUS LOCATIONS
CREATE TABLE IF NOT EXISTS campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT false
);

-- NOTIFICATION SYSTEM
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

-- ISSUE REPORTING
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

-- Insert default campus location
INSERT INTO campus_locations (name, latitude, longitude, is_default)
VALUES ('Politeknik Negeri Jakarta', -6.371355292523935, 106.82418567314572, true);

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

-- Update room rates to match specified pricing
-- Only delete if table has records
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM room_rates LIMIT 1) THEN
    DELETE FROM room_rates;
  END IF;
END $$;

-- Insert standard rates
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
     
    -- Non-students (VIP)
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),
     
    -- Meeting rooms (ruang_rapat) - only daily rate
    ((SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 500000);

-- Update any existing rooms with new capacities
UPDATE rooms 
SET capacity = 
    CASE 
        WHEN classification_id = (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat') 
        THEN NULL -- Meeting rooms have no capacity
        ELSE 4 -- All other rooms have capacity of 4
    END;

-- Remove problematic check constraint on rooms (subquery not allowed in CHECK)
ALTER TABLE rooms DROP CONSTRAINT IF EXISTS set_capacity_defaults;
-- If you want to enforce the logic, use a trigger instead (not included here)

-- Remove problematic check constraint on rooms (subquery not allowed in CHECK)
ALTER TABLE rooms DROP CONSTRAINT IF EXISTS set_capacity_defaults;

-- Create a function to handle the capacity logic instead of using a subquery in a CHECK constraint
CREATE OR REPLACE FUNCTION validate_room_capacity()
RETURNS TRIGGER AS $$
DECLARE
    meeting_room_id INTEGER;
BEGIN
    -- Get the classification_id for meeting rooms once
    SELECT classification_id INTO meeting_room_id 
    FROM room_classifications 
    WHERE name = 'ruang_rapat' 
    LIMIT 1;

    -- Apply the validation logic
    IF NEW.classification_id = meeting_room_id THEN
        -- Meeting rooms should have NULL capacity
        NEW.capacity := NULL;
    ELSIF NEW.capacity IS NULL THEN
        -- Non-meeting rooms should have a default capacity of 4
        NEW.capacity := 4;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create the trigger on the rooms table
DROP TRIGGER IF EXISTS enforce_room_capacity ON rooms;
CREATE TRIGGER enforce_room_capacity
BEFORE INSERT OR UPDATE OF classification_id, capacity ON rooms
FOR EACH ROW EXECUTE FUNCTION validate_room_capacity();

-- Insert room features
INSERT INTO room_features (name, description) VALUES
    ('AC', 'Air Conditioning'),
    ('private_bathroom', 'Private attached bathroom'),
    ('shared_bathroom', 'Shared bathroom'),
    ('single_bed', 'Single bed'),
    ('double_bed', 'Double bed'),
    ('desk', 'Study desk'),
    ('wifi', 'Wi-Fi access'),
    ('wardrobe', 'Clothes wardrobe');

-- Insert document types
INSERT INTO document_types (name) VALUES
    ('ktp'),
    ('surat_perjanjian')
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


--- Add email verification fields to tenants table
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT FALSE;
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS verification_token VARCHAR(255);
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS token_expires_at TIMESTAMP WITH TIME ZONE;

-- Create tenant_email_verifications table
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

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_email_verifications_tenant_id ON tenant_email_verifications(tenant_id);
CREATE INDEX IF NOT EXISTS idx_email_verifications_email ON tenant_email_verifications(email);
CREATE INDEX IF NOT EXISTS idx_email_verifications_token ON tenant_email_verifications(token);

-- Add payment_method column to invoices table if it doesn't exist
ALTER TABLE IF EXISTS invoices 
ADD COLUMN IF NOT EXISTS payment_method VARCHAR(50) DEFAULT 'manual';

-- Add other fields that might be referenced in the code
ALTER TABLE IF EXISTS invoices 
ADD COLUMN IF NOT EXISTS midtrans_payment_id VARCHAR(255) NULL,
ADD COLUMN IF NOT EXISTS receipt_url VARCHAR(255) NULL;

-- Ensure updated_at is present
ALTER TABLE IF EXISTS invoices
ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- Fix column names if they're different between code and database
DO $$
BEGIN
  -- Check if old column exists and new column doesn't before renaming
  IF EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'issued_at' AND table_schema = current_schema()
  ) AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'issue_date' AND table_schema = current_schema()
  ) THEN
    ALTER TABLE invoices RENAME COLUMN issued_at TO issue_date;
  END IF;
  
  IF EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'paid_at' AND table_schema = current_schema()
  ) AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'paid_date' AND table_schema = current_schema()
  ) THEN
    ALTER TABLE invoices RENAME COLUMN paid_at TO paid_date;
  END IF;
  
  IF EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'amount' AND table_schema = current_schema()
  ) AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'total_amount' AND table_schema = current_schema()
  ) THEN
    ALTER TABLE invoices RENAME COLUMN amount TO total_amount;
  END IF;
  
  IF EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'invoice_no' AND table_schema = current_schema()
  ) AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns 
    WHERE table_name = 'invoices' AND column_name = 'invoice_number' AND table_schema = current_schema()
  ) THEN
    ALTER TABLE invoices RENAME COLUMN invoice_no TO invoice_number;
  END IF;
END $$;

-- Add missing fields to payment_proofs table to support image rendering

-- Check if the image_content column already exists, add if not
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns 
                 WHERE table_name = 'payment_proofs' 
                 AND column_name = 'image_content' 
                 AND table_schema = current_schema()) THEN
    ALTER TABLE payment_proofs ADD COLUMN image_content BYTEA;
  END IF;
END $$;

-- Add additional columns to support the midtrans integration if they don't exist
ALTER TABLE payments ADD COLUMN IF NOT EXISTS payment_url TEXT;
ALTER TABLE payments ADD COLUMN IF NOT EXISTS transaction_id VARCHAR(100) UNIQUE;

-- Add index to improve payment proof lookup performance
CREATE INDEX IF NOT EXISTS idx_payment_proofs_payment_id ON payment_proofs(payment_id);

-- Create a table for storing midtrans transaction logs if it doesn't exist
CREATE TABLE IF NOT EXISTS midtrans_transactions (
    id SERIAL PRIMARY KEY,
    order_id VARCHAR(100) UNIQUE NOT NULL,
    transaction_id VARCHAR(100) UNIQUE,
    payment_id INTEGER REFERENCES payments(payment_id),
    status_code VARCHAR(10),
    transaction_status VARCHAR(50),
    fraud_status VARCHAR(50),
    payment_type VARCHAR(50),
    gross_amount NUMERIC(12,2),
    transaction_time TIMESTAMPTZ,
    signature_key TEXT,
    raw_response JSONB, -- Store the complete callback data
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Create index for midtrans transaction lookups
CREATE INDEX IF NOT EXISTS idx_midtrans_order_id ON midtrans_transactions(order_id);
CREATE INDEX IF NOT EXISTS idx_midtrans_payment_id ON midtrans_transactions(payment_id);

-- Function to update payment status based on midtrans callback
CREATE OR REPLACE FUNCTION update_payment_from_midtrans()
RETURNS TRIGGER AS $$
BEGIN
    -- Update the associated payment based on transaction status
    IF NEW.payment_id IS NOT NULL THEN
        UPDATE payments SET 
            status = 
                CASE 
                    WHEN NEW.transaction_status = 'capture' THEN 'verified'::payment_status
                    WHEN NEW.transaction_status = 'settlement' THEN 'verified'::payment_status
                    WHEN NEW.transaction_status = 'deny' THEN 'failed'::payment_status
                    WHEN NEW.transaction_status = 'cancel' THEN 'failed'::payment_status
                    WHEN NEW.transaction_status = 'expire' THEN 'expired'::payment_status
                    WHEN NEW.transaction_status = 'pending' THEN 'pending'::payment_status
                    ELSE status
                END,
            transaction_id = NEW.transaction_id,
            updated_at = NOW(),
            payment_date = 
                CASE 
                    WHEN NEW.transaction_status IN ('capture', 'settlement') THEN NEW.transaction_time
                    ELSE payment_date
                END
        WHERE payment_id = NEW.payment_id;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to update payment status when midtrans transaction is updated
CREATE TRIGGER update_payment_from_midtrans_trigger
AFTER INSERT OR UPDATE ON midtrans_transactions
FOR EACH ROW
EXECUTE FUNCTION update_payment_from_midtrans();

-- Create a dedicated log table for midtrans callbacks for debugging/auditing
CREATE TABLE IF NOT EXISTS midtrans_callback_logs (
    log_id SERIAL PRIMARY KEY,
    request_payload JSONB NOT NULL,
    response_payload JSONB,
    is_successful BOOLEAN,
    error_message TEXT,
    ip_address VARCHAR(45),
    request_time TIMESTAMPTZ DEFAULT now()
);

-- Create a table to save Snap token information
CREATE TABLE IF NOT EXISTS midtrans_snap_tokens (
    token_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    token TEXT NOT NULL,
    redirect_url TEXT,
    expiry_time TIMESTAMPTZ,
    is_used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Add indexes for the snap token table
CREATE INDEX IF NOT EXISTS idx_snap_tokens_booking_id ON midtrans_snap_tokens(booking_id);
CREATE INDEX IF NOT EXISTS idx_snap_tokens_invoice_id ON midtrans_snap_tokens(invoice_id);
CREATE INDEX IF NOT EXISTS idx_snap_tokens_token ON midtrans_snap_tokens(token);

-- Create a view for payment summary report
CREATE OR REPLACE VIEW payment_summary AS
SELECT 
    p.payment_id,
    p.booking_id,
    p.invoice_id,
    t.user_id,
    u.full_name AS tenant_name,
    b.room_id,
    r.name AS room_name,
    p.amount,
    p.payment_method,
    p.payment_channel,
    p.status,
    p.payment_date,
    p.created_at,
    i.invoice_number,
    i.total_amount AS invoice_total,
    v.full_name AS verified_by_name,
    EXISTS (SELECT 1 FROM payment_proofs WHERE payment_id = p.payment_id) AS has_proof
FROM 
    payments p
    LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON p.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
    LEFT JOIN invoices i ON p.invoice_id = i.invoice_id
    LEFT JOIN users v ON p.verified_by = v.user_id;

-- Create a view for invoice summary report
CREATE OR REPLACE VIEW invoice_summary AS
SELECT 
    i.invoice_id,
    i.invoice_number,
    i.booking_id,
    i.tenant_id,
    t.user_id,
    u.full_name AS tenant_name,
    b.room_id,
    r.name AS room_name,
    i.total_amount,
    i.status,
    i.issue_date,
    i.due_date,
    i.paid_date,
    COALESCE(SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END), 0) AS total_paid_amount,
    COUNT(p.payment_id) AS payment_count,
    i.created_at
FROM 
    invoices i
    LEFT JOIN payments p ON i.invoice_id = p.invoice_id
    LEFT JOIN tenants t ON i.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON i.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
GROUP BY 
    i.invoice_id, i.invoice_number, i.booking_id, i.tenant_id, t.user_id, 
    u.full_name, b.room_id, r.name, i.total_amount, i.status, 
    i.issue_date, i.due_date, i.paid_date, i.created_at;

-- Add a column to store server status message from Midtrans
ALTER TABLE midtrans_transactions ADD COLUMN IF NOT EXISTS status_message TEXT;

-- Add a function to generate a unique random order ID for Midtrans
CREATE OR REPLACE FUNCTION generate_order_id() 
RETURNS TEXT AS $$
DECLARE
    result TEXT;
    unique_id BOOLEAN;
BEGIN
    unique_id := FALSE;
    
    WHILE NOT unique_id LOOP
        -- Generate pattern: 'RUSUNAWA-' + timestamp + random 4 digits
        result := 'RUSUNAWA-' || 
                  TO_CHAR(NOW(), 'YYYYMMDDHH24MISS') || 
                  LPAD(FLOOR(RANDOM() * 10000)::TEXT, 4, '0');
        
        -- Check if this order_id already exists
        PERFORM 1 FROM midtrans_transactions WHERE order_id = result;
        
        IF NOT FOUND THEN
            unique_id := TRUE;
        END IF;
    END LOOP;
    
    RETURN result;
END;
$$ LANGUAGE plpgsql;

-- Add image optimization support to the database

-- Add image metadata columns to tenant_documents table if they don't exist
ALTER TABLE tenant_documents 
ADD COLUMN IF NOT EXISTS image_format VARCHAR(10),
ADD COLUMN IF NOT EXISTS image_size_bytes INTEGER,
ADD COLUMN IF NOT EXISTS compressed_content BYTEA,
ADD COLUMN IF NOT EXISTS base64_thumbnail TEXT;

-- Add image metadata columns to payment_proofs table
ALTER TABLE payment_proofs 
ADD COLUMN IF NOT EXISTS image_format VARCHAR(10),
ADD COLUMN IF NOT EXISTS image_size_bytes INTEGER,
ADD COLUMN IF NOT EXISTS compressed_content BYTEA,
ADD COLUMN IF NOT EXISTS base64_thumbnail TEXT;

-- Create issues_images table to store issue images separately
CREATE TABLE IF NOT EXISTS issue_images (
    image_id SERIAL PRIMARY KEY,
    issue_id INTEGER NOT NULL REFERENCES issues(issue_id) ON DELETE CASCADE,
    content BYTEA,
    compressed_content BYTEA,
    file_type VARCHAR(50),
    image_width INTEGER,
    image_height INTEGER,
    image_format VARCHAR(10),
    image_size_bytes INTEGER,
    base64_thumbnail TEXT,
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Create index for issue images
CREATE INDEX IF NOT EXISTS idx_issue_images_issue_id ON issue_images(issue_id);

-- Add function to generate Base64 thumbnails for images
CREATE OR REPLACE FUNCTION generate_base64_thumbnail(image_content BYTEA, image_type TEXT, max_dimension INTEGER)
RETURNS TEXT AS $$
DECLARE
    base64_output TEXT;
BEGIN
    -- This is a placeholder - actual implementation would require
    -- image processing which is typically done at application level
    -- using libraries like ImageMagick, sharp, etc.
    
    -- In PostgreSQL, you could use pgmagick extension if installed
    -- For now we'll just return NULL as this would be handled by the app
    RETURN NULL;
    
    -- Example pseudo-implementation:
    -- 1. Resize image to max_dimension (preserving aspect ratio)
    -- 2. Compress image
    -- 3. Convert to base64
    -- 4. Prepend data URI scheme: 'data:image/jpeg;base64,'
END;
$$ LANGUAGE plpgsql;

-- Create a trigger to automatically create thumbnails for uploaded images
CREATE OR REPLACE FUNCTION create_image_thumbnail()
RETURNS TRIGGER AS $$
BEGIN
    -- Only process if this is an image
    IF NEW.is_image = true AND NEW.content IS NOT NULL THEN
        -- Generate base64 thumbnail
        NEW.base64_thumbnail := generate_base64_thumbnail(NEW.content, NEW.file_type, 100);
        
        -- In a real implementation, we would also:
        -- 1. Determine image format
        -- 2. Calculate image size in bytes
        -- 3. Generate compressed version
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply the trigger to tenant_documents table
DROP TRIGGER IF EXISTS auto_generate_document_thumbnail ON tenant_documents;
CREATE TRIGGER auto_generate_document_thumbnail
BEFORE INSERT OR UPDATE OF content ON tenant_documents
FOR EACH ROW
WHEN (NEW.is_image = true)
EXECUTE FUNCTION create_image_thumbnail();

-- Apply similar trigger to payment_proofs
DROP TRIGGER IF EXISTS auto_generate_payment_proof_thumbnail ON payment_proofs;
CREATE TRIGGER auto_generate_payment_proof_thumbnail
BEFORE INSERT OR UPDATE OF image_content ON payment_proofs
FOR EACH ROW
WHEN (NEW.image_content IS NOT NULL)
EXECUTE FUNCTION create_image_thumbnail();

-- Add a configuration table for image processing settings
CREATE TABLE IF NOT EXISTS image_config (
    config_id SERIAL PRIMARY KEY,
    config_key VARCHAR(50) NOT NULL UNIQUE,
    config_value VARCHAR(255) NOT NULL,
    description TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Insert default image processing settings
INSERT INTO image_config (config_key, config_value, description) VALUES
('max_upload_size', '5242880', 'Maximum image upload size in bytes (5MB)'),
('thumbnail_size', '200', 'Default thumbnail size in pixels'),
('default_format', 'webp', 'Default image conversion format'),
('quality', '80', 'Default compression quality (0-100)'),
('store_original', 'true', 'Whether to store original image alongside compressed version')
ON CONFLICT (config_key) DO UPDATE
SET config_value = EXCLUDED.config_value,
    description = EXCLUDED.description,
    updated_at = now();

-- Payment Method Types
CREATE TYPE payment_method AS ENUM('manual', 'midtrans');

-- Add additional columns to payment_proofs table to support base64 encoding
ALTER TABLE payment_proofs 
ADD COLUMN IF NOT EXISTS content_encoding VARCHAR(20) CHECK (content_encoding IN ('binary', 'base64')),
ADD COLUMN IF NOT EXISTS image_format VARCHAR(20),
ADD COLUMN IF NOT EXISTS base64_content TEXT;

-- Add a function to handle base64 content decoding
CREATE OR REPLACE FUNCTION decode_base64_content() 
RETURNS TRIGGER AS $$
BEGIN
    -- If content is provided as base64, decode it
    IF NEW.content_encoding = 'base64' AND NEW.base64_content IS NOT NULL THEN
        NEW.image_content = decode(NEW.base64_content, 'base64');
        -- Clear the base64_content after decoding to save space
        NEW.base64_content = NULL;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically decode base64 content
CREATE TRIGGER decode_payment_proof_base64
BEFORE INSERT OR UPDATE OF base64_content ON payment_proofs
FOR EACH ROW
WHEN (NEW.content_encoding = 'base64' AND NEW.base64_content IS NOT NULL)
EXECUTE FUNCTION decode_base64_content();

-- Add midtrans_token field to payments table to link with Snap token
ALTER TABLE payments 
ADD COLUMN IF NOT EXISTS midtrans_token TEXT,
ADD COLUMN IF NOT EXISTS midtrans_redirect_url TEXT;

-- Add a consolidated view for payment info
CREATE OR REPLACE VIEW payment_details AS
SELECT 
    p.payment_id,
    p.booking_id,
    p.invoice_id,
    p.tenant_id,
    t.user_id,
    u.full_name AS tenant_name,
    b.room_id,
    r.name AS room_name,
    p.amount,
    p.status,
    p.payment_method,
    p.payment_channel,
    p.transaction_id,
    p.payment_url,
    p.midtrans_token,
    p.midtrans_redirect_url,
    p.payment_date,
    p.verified_at,
    p.verified_by,
    v.full_name AS verifier_name,
    p.notes,
    p.created_at,
    p.updated_at,
    pp.proof_id,
    pp.file_url,
    pp.file_name,
    pp.file_type,
    pp.thumbnail_url,
    pp.bank_name,
    pp.account_number,
    pp.account_holder_name,
    pp.transfer_date,
    i.invoice_number,
    i.total_amount AS invoice_amount,
    i.status AS invoice_status
FROM 
    payments p
    LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON p.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
    LEFT JOIN users v ON p.verified_by = v.user_id
    LEFT JOIN payment_proofs pp ON p.payment_id = pp.payment_id
    LEFT JOIN invoices i ON p.invoice_id = i.invoice_id;

-- Create a view to display invoice with all related entities
CREATE OR REPLACE VIEW invoice_details AS
SELECT 
    i.invoice_id,
    i.invoice_number,
    i.booking_id,
    i.tenant_id,
    t.user_id,
    u.full_name AS tenant_name,
    u.email AS tenant_email,
    b.room_id,
    r.name AS room_name,
    r.classification_id,
    rc.name AS room_classification,
    r.rental_type_id,
    rt.name AS rental_type,
    b.check_in AS booking_check_in,
    b.check_out AS booking_check_out,
    i.total_amount,
    i.status,
    i.issue_date,
    i.due_date,
    i.paid_date,
    i.payment_method,
    i.notes,
    i.created_at,
    i.updated_at,
    COALESCE(SUM(CASE WHEN p.status = 'verified' THEN p.amount ELSE 0 END), 0) AS total_paid_amount,
    COUNT(p.payment_id) AS payment_count
FROM 
    invoices i
    LEFT JOIN tenants t ON i.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON i.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
    LEFT JOIN room_classifications rc ON r.classification_id = rc.classification_id
    LEFT JOIN rental_types rt ON r.rental_type_id = rt.rental_type_id
    LEFT JOIN payments p ON i.invoice_id = p.invoice_id
GROUP BY 
    i.invoice_id, i.invoice_number, i.booking_id, i.tenant_id, t.user_id, 
    u.full_name, u.email, b.room_id, r.name, r.classification_id, rc.name,
    r.rental_type_id, rt.name, b.check_in, b.check_out, i.total_amount, 
    i.status, i.issue_date, i.due_date, i.paid_date, i.payment_method,
    i.notes, i.created_at, i.updated_at;
