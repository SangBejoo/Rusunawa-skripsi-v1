-- Optimized Rusunawa Database Schema
-- Removed unused tables and functions, kept only essential ones

BEGIN;

-- ===================================================================
-- Core System Tables
-- ===================================================================

-- Roles table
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
    name VARCHAR(50) NOT NULL UNIQUE -- mahasiswa, non_mahasiswa
);

-- Tenants table
CREATE TABLE IF NOT EXISTS tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    type_id INTEGER NOT NULL REFERENCES tenant_types(type_id),
    gender CHAR(1) NOT NULL CHECK (gender IN ('L', 'P')),
    phone VARCHAR(20),
    address TEXT,
    home_latitude NUMERIC(10,7),
    home_longitude NUMERIC(10,7),
    distance_to_campus NUMERIC(8,2),
    nim VARCHAR(20),
    is_verified BOOLEAN DEFAULT false,
    verification_token VARCHAR(255),
    token_expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- ===================================================================
-- Room Management Tables
-- ===================================================================

-- Room classifications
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
    rate NUMERIC(12,2) NOT NULL,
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
    capacity INTEGER,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Room amenities
CREATE TABLE IF NOT EXISTS room_amenities (
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    feature_id INTEGER NOT NULL REFERENCES room_features(feature_id),
    quantity INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (room_id, feature_id)
);

-- ===================================================================
-- Booking System Tables
-- ===================================================================

-- Bookings table
CREATE TABLE IF NOT EXISTS bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in TIMESTAMP WITH TIME ZONE NOT NULL,
    check_out TIMESTAMP WITH TIME ZONE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    payment_status VARCHAR(20) NOT NULL DEFAULT 'unpaid',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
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
    invoice_number VARCHAR(100) NOT NULL UNIQUE,
    total_amount NUMERIC(12,2) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'unpaid',
    issue_date TIMESTAMP WITH TIME ZONE DEFAULT now(),
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    paid_date TIMESTAMP WITH TIME ZONE,
    notes TEXT,
    payment_method VARCHAR(50),
    midtrans_payment_id VARCHAR(255),
    receipt_url VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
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
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    payment_method VARCHAR(50) NOT NULL,
    payment_channel VARCHAR(50),
    transaction_id VARCHAR(255),
    payment_url VARCHAR(500),
    payment_date TIMESTAMP WITH TIME ZONE,
    verified_at TIMESTAMP WITH TIME ZONE,
    verified_by INTEGER REFERENCES users(user_id),
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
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

-- Tenant documents
CREATE TABLE IF NOT EXISTS tenant_documents (
    doc_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    doc_type_id INTEGER NOT NULL REFERENCES document_types(doc_type_id),
    file_url VARCHAR(500),
    file_name VARCHAR(255),
    file_type VARCHAR(50),
    content BYTEA,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    notes TEXT,
    approved_by INTEGER REFERENCES users(user_id),
    approved_at TIMESTAMP WITH TIME ZONE,
    is_image BOOLEAN DEFAULT false,
    image_width INTEGER,
    image_height INTEGER,
    thumbnail_url VARCHAR(500),
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- ===================================================================
-- Issue Reporting Tables
-- ===================================================================

-- Issues table
CREATE TABLE IF NOT EXISTS issues (
    issue_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    tenant_id INTEGER REFERENCES tenants(tenant_id),
    reported_by INTEGER NOT NULL REFERENCES users(user_id),
    description TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    image_file_url VARCHAR(500),
    image_file_type VARCHAR(50),
    image_thumbnail_url VARCHAR(500),
    has_image_attachment BOOLEAN DEFAULT false,
    reported_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- ===================================================================
-- Notification System Tables
-- ===================================================================

-- Notification types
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

-- Apply triggers to tables that need updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_rooms_updated_at BEFORE UPDATE ON rooms FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_bookings_updated_at BEFORE UPDATE ON bookings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_invoices_updated_at BEFORE UPDATE ON invoices FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_payments_updated_at BEFORE UPDATE ON payments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_tenant_documents_updated_at BEFORE UPDATE ON tenant_documents FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_midtrans_transactions_updated_at BEFORE UPDATE ON midtrans_transactions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_payment_links_updated_at BEFORE UPDATE ON payment_links FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

COMMIT;
