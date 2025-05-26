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

-- Indexes for performance
CREATE INDEX idx_invoices_booking ON invoices(booking_id);
CREATE INDEX idx_bookings_tenant ON bookings(tenant_id);
CREATE INDEX idx_room_availability ON room_availability(room_id, date);
CREATE INDEX idx_policy_agreements_tenant ON policy_agreements(tenant_id);
