-- Simplified PostgreSQL schema for Rusunawa room rental application

-- Enable required extensions for distance calculation
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

-- CORE USER MANAGEMENT
CREATE TABLE IF NOT EXISTS roles (
    role_id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

-- Users table (admin users)
CREATE TABLE IF NOT EXISTS users (
    user_id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES roles(role_id),
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Tenant types
CREATE TABLE IF NOT EXISTS tenant_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL        -- mahasiswa_putri, mahasiswa_putra, non_mahasiswa
);

-- Insert the tenant types
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa'),
    (2, 'non_mahasiswa');

CREATE TABLE IF NOT EXISTS tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    type_id INTEGER NOT NULL REFERENCES tenant_types(type_id),
    gender CHAR(1) NOT NULL CHECK (gender IN ('L', 'P')),
    phone VARCHAR(20),
    address TEXT,
    home_latitude NUMERIC(10,7),
    home_longitude NUMERIC(10,7),
    distance_to_campus NUMERIC(10,2), -- in kilometers
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Modify the tenants table to ensure students (mahasiswa) must have a NIM
ALTER TABLE tenants ADD CONSTRAINT check_student_nim CHECK (
    (type_id = 3) OR -- non-mahasiswa doesn't need NIM
    (type_id IN (1, 2) AND nim IS NOT NULL) -- mahasiswa must have NIM
);

-- DOCUMENT MANAGEMENT
CREATE TABLE IF NOT EXISTS document_types (
    doc_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL CHECK (name IN ('ktp', 'surat_perjanjian'))
);

-- Only allow these two types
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
    image_width INTEGER,
    image_height INTEGER,
    thumbnail_url TEXT,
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
    name VARCHAR(50) NOT NULL UNIQUE -- mahasiswa, mahasiswi, non_mahasiswa, ruang_rapat
);

-- Rental types
CREATE TABLE IF NOT EXISTS rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE -- harian, bulanan
);

-- Room rates
CREATE TABLE IF NOT EXISTS room_rates (
    rate_id SERIAL PRIMARY KEY,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate NUMERIC(12,2) NOT NULL CHECK (rate > 0),
    UNIQUE(classification_id, rental_type_id)
);

-- Room features
CREATE TABLE IF NOT EXISTS room_features (
    feature_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT
);

-- Rooms table
CREATE TABLE IF NOT EXISTS rooms (
    room_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate_id INTEGER REFERENCES room_rates(rate_id),
    rate NUMERIC(12,2) NOT NULL,     -- Actual rate applied
    capacity INTEGER,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Room features
CREATE TABLE IF NOT EXISTS room_features (
    feature_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS room_amenities (
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    feature_id INTEGER NOT NULL REFERENCES room_features(feature_id),
    quantity INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (room_id, feature_id)
);

-- Room availability tracking
CREATE TABLE IF NOT EXISTS room_availability (
    availability_id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    date DATE NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT true,
    UNIQUE(room_id, date)
);

-- PAYMENT SYSTEM
-- Payment Status Types
CREATE TYPE payment_status AS ENUM('pending', 'verified', 'failed', 'refunded', 'expired');

-- Payment Method Types
CREATE TYPE payment_method AS ENUM('manual', 'midtrans');

-- Invoice Status Types
CREATE TYPE invoice_status AS ENUM('unpaid', 'partially_paid', 'paid');

-- BOOKING SYSTEM
CREATE TYPE booking_status AS ENUM('pending', 'approved', 'rejected', 'cancelled', 'completed');

-- Bookings table stores reservation information
CREATE TABLE IF NOT EXISTS bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,  -- Total booking amount calculated in application logic
    status booking_status DEFAULT 'pending',
    payment_status VARCHAR(20) DEFAULT 'unpaid',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Booking approvals
CREATE TABLE IF NOT EXISTS booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    approver_id INTEGER NOT NULL REFERENCES users(user_id),
    approved BOOLEAN NOT NULL,
    comments TEXT,
    acted_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- ===================================================================
-- Payment System Tables
-- ===================================================================

-- Invoices table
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
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    payment_method VARCHAR(50) DEFAULT 'manual',
    midtrans_payment_id VARCHAR(255) NULL,
    receipt_url VARCHAR(255) NULL,
    issued_at TIMESTAMP NULL
);

-- Invoice items
CREATE TABLE IF NOT EXISTS invoice_items (
    item_id SERIAL PRIMARY KEY,
    invoice_id INTEGER NOT NULL REFERENCES invoices(invoice_id) ON DELETE CASCADE,
    description VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price NUMERIC(12,2) NOT NULL,
    total NUMERIC(12,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Payments table
CREATE TABLE IF NOT EXISTS payments (
    payment_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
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

-- Payment proofs
CREATE TABLE IF NOT EXISTS payment_proofs (
    proof_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    file_url VARCHAR(500),
    file_name VARCHAR(255),
    file_type VARCHAR(50),
    thumbnail_url VARCHAR(500),
    bank_name VARCHAR(100),
    account_number VARCHAR(50),
    account_holder_name VARCHAR(255),
    transfer_date TIMESTAMP WITH TIME ZONE,
    notes TEXT,
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- ===================================================================
-- Midtrans Integration Tables
-- ===================================================================

-- Midtrans transactions
CREATE TABLE IF NOT EXISTS midtrans_transactions (
    transaction_id SERIAL PRIMARY KEY,
    order_id VARCHAR(255) NOT NULL UNIQUE,
    payment_id INTEGER REFERENCES payments(payment_id),
    status_code VARCHAR(10),
    transaction_status VARCHAR(50),
    fraud_status VARCHAR(50),
    payment_type VARCHAR(50),
    gross_amount NUMERIC(12,2),
    transaction_time TIMESTAMP WITH TIME ZONE,
    signature_key VARCHAR(255),
    raw_response JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Midtrans snap tokens
CREATE TABLE IF NOT EXISTS midtrans_snap_tokens (
    token_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    token VARCHAR(255) NOT NULL,
    redirect_url VARCHAR(500),
    expiry_time TIMESTAMP WITH TIME ZONE,
    is_used BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Payment links for different tenant/rental types
CREATE TABLE IF NOT EXISTS payment_links (
    link_id SERIAL PRIMARY KEY,
    tenant_type VARCHAR(50) NOT NULL,
    rental_type VARCHAR(50) NOT NULL,
    payment_link VARCHAR(500) NOT NULL,
    link_code VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    UNIQUE(tenant_type, rental_type)
);

-- ===================================================================
-- Document Management Tables
-- ===================================================================

-- Document types
CREATE TABLE IF NOT EXISTS document_types (
    doc_type_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);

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

-- Create trigger to automatically generate invoice when booking is created
CREATE TRIGGER auto_create_invoice_on_booking
AFTER INSERT ON bookings
FOR EACH ROW
EXECUTE FUNCTION create_invoice_for_booking();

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
    name VARCHAR(100) NOT NULL,
    template TEXT,
    channel VARCHAR(50) -- email, sms, push
);

-- Notifications
CREATE TABLE IF NOT EXISTS notifications (
    notification_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id),
    type_id INTEGER NOT NULL REFERENCES notification_types(type_id),
    content TEXT NOT NULL,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    read_at TIMESTAMP WITH TIME ZONE
);

-- ===================================================================
-- Insert Essential Data
-- ===================================================================

-- Insert default roles
INSERT INTO roles (name) VALUES 
('admin'), 
('staff'), 
('manager')
ON CONFLICT (name) DO NOTHING;

-- Insert tenant types
INSERT INTO tenant_types (name) VALUES 
('mahasiswa'), 
('non_mahasiswa')
ON CONFLICT (name) DO NOTHING;

-- Insert room classifications
INSERT INTO room_classifications (name) VALUES
('mahasiswa'),
('mahasiswi'), 
('non_mahasiswa'),
('ruang_rapat')
ON CONFLICT (name) DO NOTHING;

-- Insert rental types
INSERT INTO rental_types (name) VALUES
('harian'),
('bulanan')
ON CONFLICT (name) DO NOTHING;

-- Insert room rates based on pricing structure
INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES
-- Mahasiswa (Male students)
((SELECT classification_id FROM room_classifications WHERE name = 'mahasiswa'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 300000),
((SELECT classification_id FROM room_classifications WHERE name = 'mahasiswa'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),

-- Mahasiswi (Female students)
((SELECT classification_id FROM room_classifications WHERE name = 'mahasiswi'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 350000),
((SELECT classification_id FROM room_classifications WHERE name = 'mahasiswi'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),

-- Non-mahasiswa (External/Non-students)
((SELECT classification_id FROM room_classifications WHERE name = 'non_mahasiswa'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
((SELECT classification_id FROM room_classifications WHERE name = 'non_mahasiswa'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),

-- Ruang Rapat (Meeting room) - Only daily rate
((SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
 (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 500000)
ON CONFLICT (classification_id, rental_type_id) DO UPDATE SET rate = EXCLUDED.rate;

-- Insert basic room features
INSERT INTO room_features (name, description) VALUES
('AC', 'Air Conditioning'),
('WiFi', 'Wireless Internet'),
('TV', 'Television'),
('Kamar Mandi Dalam', 'Private Bathroom'),
('Lemari', 'Wardrobe'),
('Meja Belajar', 'Study Desk'),
('Kasur', 'Bed'),
('Kursi', 'Chair')
ON CONFLICT (name) DO NOTHING;

-- Insert document types
INSERT INTO document_types (name) VALUES
('KTP'),
('Kartu Mahasiswa'),
('Surat Keterangan'),
('Foto'),
('Surat Perjanjian')
ON CONFLICT (name) DO NOTHING;

-- Insert notification types
INSERT INTO notification_types (name, template, channel) VALUES
('booking_approved', 'Your booking has been approved', 'email'),
('payment_received', 'Payment received successfully', 'email'),
('invoice_generated', 'New invoice generated', 'email'),
('document_approved', 'Document has been approved', 'email')
ON CONFLICT (name) DO NOTHING;

-- ===================================================================
-- Create Essential Indexes
-- ===================================================================

-- Booking indexes
CREATE INDEX IF NOT EXISTS idx_bookings_tenant_id ON bookings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_bookings_room_id ON bookings(room_id);
CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status);
CREATE INDEX IF NOT EXISTS idx_bookings_check_in ON bookings(check_in);

-- Payment indexes
CREATE INDEX IF NOT EXISTS idx_payments_tenant_id ON payments(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payments_booking_id ON payments(booking_id);
CREATE INDEX IF NOT EXISTS idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);

-- Invoice indexes
CREATE INDEX IF NOT EXISTS idx_invoices_tenant_id ON invoices(tenant_id);
CREATE INDEX IF NOT EXISTS idx_invoices_booking_id ON invoices(booking_id);
CREATE INDEX IF NOT EXISTS idx_invoices_status ON invoices(status);

-- Midtrans indexes
CREATE INDEX IF NOT EXISTS idx_midtrans_transactions_order_id ON midtrans_transactions(order_id);
CREATE INDEX IF NOT EXISTS idx_midtrans_transactions_payment_id ON midtrans_transactions(payment_id);

-- Tenant indexes
CREATE INDEX IF NOT EXISTS idx_tenants_user_id ON tenants(user_id);
CREATE INDEX IF NOT EXISTS idx_tenants_type_id ON tenants(type_id);

-- Document indexes
CREATE INDEX IF NOT EXISTS idx_tenant_documents_tenant_id ON tenant_documents(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_documents_status ON tenant_documents(status);

-- ===================================================================
-- Create Room Capacity Validation Function
-- ===================================================================

CREATE OR REPLACE FUNCTION validate_room_capacity()
RETURNS TRIGGER AS $$
DECLARE
    meeting_room_id INTEGER;
BEGIN
    -- Get the classification_id for meeting rooms
    SELECT classification_id INTO meeting_room_id 
    FROM room_classifications 
    WHERE name = 'ruang_rapat' 
    LIMIT 1;

    -- Apply validation logic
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

-- Create trigger
DROP TRIGGER IF EXISTS enforce_room_capacity ON rooms;
CREATE TRIGGER enforce_room_capacity
    BEFORE INSERT OR UPDATE OF classification_id, capacity ON rooms
    FOR EACH ROW EXECUTE FUNCTION validate_room_capacity();

-- ===================================================================
-- Create Update Triggers
-- ===================================================================

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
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
