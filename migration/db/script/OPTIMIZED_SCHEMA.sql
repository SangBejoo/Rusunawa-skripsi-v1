-- OPTIMIZED RUSUNAWA DATABASE SCHEMA
-- Cleaned up and optimized version maintaining backend compatibility
-- Removed redundant columns, simplified relationships, improved performance

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

-- ============================================================================
-- CORE ENUMS (Consolidated and simplified)
-- ============================================================================
CREATE TYPE user_role AS ENUM('admin', 'penyewa', 'super_admin', 'wakil_direktorat');
CREATE TYPE tenant_type AS ENUM('mahasiswa', 'non_mahasiswa');
CREATE TYPE gender_type AS ENUM('L', 'P', 'U');
CREATE TYPE payment_status AS ENUM('pending', 'verified', 'failed', 'refunded', 'expired');
CREATE TYPE payment_method AS ENUM('manual', 'midtrans');
CREATE TYPE invoice_status AS ENUM('unpaid', 'partially_paid', 'paid');
CREATE TYPE booking_status AS ENUM('pending', 'approved', 'rejected', 'cancelled', 'completed');
CREATE TYPE document_status AS ENUM('pending', 'approved', 'rejected');
CREATE TYPE issue_status AS ENUM('open', 'in_progress', 'resolved', 'closed');

-- ============================================================================
-- CORE USER MANAGEMENT (Simplified)
-- ============================================================================
CREATE TABLE roles (
    role_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- penyewa, admin, wakil_direktorat, super_admin
);

CREATE TABLE users (
    user_id SERIAL PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES roles(role_id),
    full_name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- TENANT MANAGEMENT (Optimized)
-- ============================================================================
CREATE TABLE tenant_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- mahasiswa, non_mahasiswa
);

CREATE TABLE tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    type_id INTEGER NOT NULL REFERENCES tenant_types(type_id),
    gender gender_type NOT NULL,
    phone TEXT,
    address TEXT,
    nim TEXT, -- Required for mahasiswa only
    home_latitude NUMERIC(10,7),
    home_longitude NUMERIC(10,7),
    distance_to_campus NUMERIC(10,2), -- Auto-calculated via trigger
    is_verified BOOLEAN DEFAULT FALSE,
    verification_token VARCHAR(255),
    token_expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT check_student_nim CHECK (
        (type_id = 2) OR 
        (type_id = 1 AND nim IS NOT NULL)
    )
);

-- Email verification system for tenants
CREATE TABLE tenant_email_verifications (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    is_verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT unique_active_token UNIQUE (token, is_verified)
);

-- ============================================================================
-- DOCUMENT MANAGEMENT (Simplified)
-- ============================================================================
CREATE TABLE document_types (
    doc_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL CHECK (name IN ('ktp', 'surat_perjanjian'))
);

CREATE TABLE tenant_documents (
    doc_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    doc_type_id INTEGER NOT NULL REFERENCES document_types(doc_type_id),
    file_url TEXT,
    file_name TEXT,
    file_type TEXT,
    content BYTEA,
    is_image BOOLEAN DEFAULT FALSE,
    status document_status DEFAULT 'pending',
    notes TEXT,
    approved_by INTEGER REFERENCES users(user_id),
    approved_at TIMESTAMPTZ,
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE(tenant_id, doc_type_id)
);

-- ============================================================================
-- ROOM MANAGEMENT (Optimized)
-- ============================================================================
CREATE TABLE room_classifications (
    classification_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- perempuan, laki_laki, VIP, ruang_rapat
);

CREATE TABLE rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- harian, bulanan
);

CREATE TABLE room_rates (
    rate_id SERIAL PRIMARY KEY,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate NUMERIC(12,2) NOT NULL CHECK (rate > 0),
    
    UNIQUE(classification_id, rental_type_id)
);

CREATE TABLE rooms (
    room_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
    rate_id INTEGER REFERENCES room_rates(rate_id),
    rate NUMERIC(12,2) NOT NULL CHECK (rate > 0), -- Current active rate
    capacity INTEGER DEFAULT 4, -- NULL for meeting rooms
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE room_features (
    feature_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE room_amenities (
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    feature_id INTEGER NOT NULL REFERENCES room_features(feature_id) ON DELETE CASCADE,
    quantity INTEGER DEFAULT 1,
    
    PRIMARY KEY (room_id, feature_id)
);

-- ============================================================================
-- BOOKING SYSTEM (Streamlined)
-- ============================================================================
CREATE TABLE bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL CHECK (total_amount > 0),
    status booking_status DEFAULT 'pending',
    payment_status payment_status DEFAULT 'pending',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT check_dates CHECK (check_out > check_in)
);

CREATE TABLE booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
    approver_id INTEGER NOT NULL REFERENCES users(user_id),
    approved BOOLEAN NOT NULL,
    comments TEXT,
    acted_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- INVOICE SYSTEM (Unified and simplified)
-- ============================================================================
CREATE TABLE invoices (
    invoice_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_number VARCHAR(50) UNIQUE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL CHECK (total_amount > 0),
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0), -- Alias for backward compatibility
    status invoice_status DEFAULT 'unpaid',
    issue_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    issued_at TIMESTAMPTZ, -- Alias for backward compatibility
    due_date TIMESTAMPTZ NOT NULL,
    paid_date TIMESTAMPTZ,
    paid_at TIMESTAMPTZ, -- Alias for backward compatibility
    notes TEXT,
    payment_method payment_method DEFAULT 'manual',
    midtrans_payment_id VARCHAR(255),
    receipt_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE invoice_items (
    item_id SERIAL PRIMARY KEY,
    invoice_id INTEGER NOT NULL REFERENCES invoices(invoice_id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price NUMERIC(12,2) NOT NULL CHECK (unit_price > 0),
    total NUMERIC(12,2) NOT NULL CHECK (total > 0),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- PAYMENT SYSTEM (Optimized and unified)
-- ============================================================================
CREATE TABLE payments (
    payment_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id),
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),    status payment_status DEFAULT 'pending',
    payment_method payment_method NOT NULL,
    payment_channel VARCHAR(50) DEFAULT 'unknown',
    transaction_id VARCHAR(100) UNIQUE,
    payment_url TEXT,
    payment_date TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    notes TEXT,
    
    -- Midtrans integration fields
    midtrans_token TEXT,
    midtrans_redirect_url TEXT,
    
    -- Payment flow integration
    flow_id UUID,
    installment_number INTEGER,
    transaction_reference VARCHAR(255),
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE payment_proofs (
    proof_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    
    -- File metadata (deprecated - kept for backward compatibility but not required)
    file_url TEXT,
    thumbnail_url TEXT,
    file_name VARCHAR(255) NOT NULL,
    file_type VARCHAR(50) NOT NULL,
    
    -- Database-only image storage (primary storage method)
    image_content BYTEA NOT NULL,
    content_encoding VARCHAR(20) DEFAULT 'base64',
    image_format VARCHAR(10),
    image_size_bytes INTEGER,
    base64_thumbnail TEXT,
    
    -- Bank transfer details
    bank_name VARCHAR(100),
    account_number VARCHAR(50),
    account_holder_name VARCHAR(100),
    transfer_date TIMESTAMPTZ,
    
    notes TEXT,
    uploaded_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- PAYMENT FLOWS (Enhanced installment support)
-- ============================================================================
CREATE TABLE payment_flows (
    id SERIAL PRIMARY KEY,
    flow_id UUID UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    invoice_id INTEGER NOT NULL REFERENCES invoices(invoice_id) ON DELETE CASCADE,
    
    flow_type VARCHAR(20) NOT NULL DEFAULT 'single' CHECK (flow_type IN ('single', 'installment')),
    payment_method payment_method NOT NULL DEFAULT 'manual',
    total_amount DECIMAL(15,2) NOT NULL CHECK (total_amount > 0),
    
    status VARCHAR(20) NOT NULL DEFAULT 'created' CHECK (status IN ('created', 'in_progress', 'completed', 'failed', 'cancelled')),
    
    -- Installment details
    installment_plan JSONB,
    completed_installments INTEGER DEFAULT 0,
    
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE installment_payments (
    id SERIAL PRIMARY KEY,
    flow_id UUID NOT NULL REFERENCES payment_flows(flow_id) ON DELETE CASCADE,
    payment_id INTEGER REFERENCES payments(payment_id) ON DELETE SET NULL,
    
    installment_number INTEGER NOT NULL,
    amount DECIMAL(15,2) NOT NULL CHECK (amount > 0),
    due_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'overdue', 'failed')),
    
    paid_at TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE (flow_id, installment_number)
);

-- ============================================================================
-- MIDTRANS INTEGRATION (Simplified)
-- ============================================================================
CREATE TABLE midtrans_transactions (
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
    status_message TEXT,
    raw_response JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE midtrans_snap_tokens (
    token_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id),
    invoice_id INTEGER REFERENCES invoices(invoice_id),
    token TEXT NOT NULL,
    redirect_url TEXT,
    expiry_time TIMESTAMPTZ,
    is_used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE midtrans_payment_links (
    link_id SERIAL PRIMARY KEY,
    tenant_type VARCHAR(20) NOT NULL,
    rental_type VARCHAR(20) NOT NULL,
    payment_link TEXT NOT NULL,
    link_code VARCHAR(10) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE (tenant_type, rental_type)
);

-- ============================================================================
-- BULK VERIFICATION SYSTEM
-- ============================================================================
CREATE TABLE bulk_verification_operations (
    id SERIAL PRIMARY KEY,
    operation_id UUID UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    verifier_id INTEGER NOT NULL REFERENCES users(user_id),
    total_payments INTEGER NOT NULL CHECK (total_payments > 0),
    processed_payments INTEGER NOT NULL DEFAULT 0,
    successful_payments INTEGER NOT NULL DEFAULT 0,
    failed_payments INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'completed', 'failed', 'cancelled')),
    approved BOOLEAN NOT NULL,
    verification_notes TEXT,
    operation_metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE bulk_verification_payment_results (
    id SERIAL PRIMARY KEY,
    operation_id UUID NOT NULL REFERENCES bulk_verification_operations(operation_id) ON DELETE CASCADE,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    processing_order INTEGER NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE (operation_id, payment_id)
);

-- ============================================================================
-- SUPPORTING SYSTEMS
-- ============================================================================
CREATE TABLE campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT FALSE
);

CREATE TABLE notification_types (
    type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    template TEXT NOT NULL,
    channel TEXT NOT NULL -- email, sms, in_app
);

CREATE TABLE notifications (
    notification_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id),
    type_id INTEGER NOT NULL REFERENCES notification_types(type_id),
    content TEXT NOT NULL,
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    read_at TIMESTAMPTZ
);

CREATE TABLE issues (
    issue_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id), -- Can be NULL for general issues
    tenant_id INTEGER REFERENCES tenants(tenant_id), -- Can be NULL for admin-reported issues
    reported_by INTEGER NOT NULL REFERENCES users(user_id),
    description TEXT NOT NULL,
    status issue_status DEFAULT 'open',
    reported_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    -- Image support fields
    image_file_url TEXT,
    image_file_type VARCHAR(50),
    has_image_attachment BOOLEAN DEFAULT FALSE
);

-- Issue images support
CREATE TABLE issue_images (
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
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE(issue_id) -- One image per issue
);

-- Midtrans callback logging for debugging and auditing
CREATE TABLE midtrans_callback_logs (
    log_id SERIAL PRIMARY KEY,
    request_payload JSONB NOT NULL,
    response_payload JSONB,
    is_successful BOOLEAN,
    error_message TEXT,
    ip_address VARCHAR(45),
    request_time TIMESTAMPTZ DEFAULT NOW()
);

-- Image processing configuration
CREATE TABLE image_config (
    config_id SERIAL PRIMARY KEY,
    config_key VARCHAR(50) NOT NULL UNIQUE,
    config_value VARCHAR(255) NOT NULL,
    description TEXT,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE (Optimized)
-- ============================================================================

-- User and tenant indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role_id ON users(role_id);
CREATE INDEX idx_tenants_user_id ON tenants(user_id);
CREATE INDEX idx_tenants_type_id ON tenants(type_id);
CREATE INDEX idx_tenants_verification ON tenants(is_verified, verification_token);

-- Email verification indexes
CREATE INDEX idx_email_verifications_tenant_id ON tenant_email_verifications(tenant_id);
CREATE INDEX idx_email_verifications_email ON tenant_email_verifications(email);
CREATE INDEX idx_email_verifications_token ON tenant_email_verifications(token);

-- Booking indexes
CREATE INDEX idx_bookings_tenant_id ON bookings(tenant_id);
CREATE INDEX idx_bookings_room_id ON bookings(room_id);
CREATE INDEX idx_bookings_status ON bookings(status);
CREATE INDEX idx_bookings_dates ON bookings(check_in, check_out);
CREATE INDEX idx_bookings_created_at ON bookings(created_at);

-- Invoice indexes
CREATE INDEX idx_invoices_booking_id ON invoices(booking_id);
CREATE INDEX idx_invoices_tenant_id ON invoices(tenant_id);
CREATE INDEX idx_invoices_status ON invoices(status);
CREATE INDEX idx_invoices_due_date ON invoices(due_date);
CREATE INDEX idx_invoices_payment_method ON invoices(payment_method);

-- Payment indexes
CREATE INDEX idx_payments_booking_id ON payments(booking_id);
CREATE INDEX idx_payments_tenant_id ON payments(tenant_id);
CREATE INDEX idx_payments_invoice_id ON payments(invoice_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_method ON payments(payment_method);
CREATE INDEX idx_payments_transaction_id ON payments(transaction_id);
CREATE INDEX idx_payments_flow_id ON payments(flow_id);
CREATE INDEX idx_payments_created_at ON payments(created_at);

-- Payment flow indexes
CREATE INDEX idx_payment_flows_booking_id ON payment_flows(booking_id);
CREATE INDEX idx_payment_flows_tenant_id ON payment_flows(tenant_id);
CREATE INDEX idx_payment_flows_invoice_id ON payment_flows(invoice_id);
CREATE INDEX idx_payment_flows_status ON payment_flows(status);
CREATE INDEX idx_payment_flows_type ON payment_flows(flow_type);

-- Installment indexes
CREATE INDEX idx_installment_payments_flow_id ON installment_payments(flow_id);
CREATE INDEX idx_installment_payments_status ON installment_payments(status);
CREATE INDEX idx_installment_payments_due_date ON installment_payments(due_date);

-- Midtrans indexes
CREATE INDEX idx_midtrans_transactions_order_id ON midtrans_transactions(order_id);
CREATE INDEX idx_midtrans_transactions_payment_id ON midtrans_transactions(payment_id);
CREATE INDEX idx_midtrans_transactions_status ON midtrans_transactions(transaction_status);

-- Proof indexes
CREATE INDEX idx_payment_proofs_payment_id ON payment_proofs(payment_id);
CREATE INDEX idx_tenant_documents_tenant_id ON tenant_documents(tenant_id);
CREATE INDEX idx_tenant_documents_type ON tenant_documents(doc_type_id);

-- Issue and image indexes
CREATE INDEX idx_issues_tenant_id ON issues(tenant_id);
CREATE INDEX idx_issues_booking_id ON issues(booking_id);
CREATE INDEX idx_issues_status ON issues(status);
CREATE INDEX idx_issues_reported_at ON issues(reported_at);
CREATE INDEX idx_issue_images_issue_id ON issue_images(issue_id);

-- Midtrans callback log indexes
CREATE INDEX idx_callback_logs_request_time ON midtrans_callback_logs(request_time);
CREATE INDEX idx_callback_logs_successful ON midtrans_callback_logs(is_successful);

-- Image config indexes
CREATE INDEX idx_image_config_key ON image_config(config_key);

-- ============================================================================
-- ESSENTIAL TRIGGERS (Simplified and functional)
-- ============================================================================

-- Auto-update timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply to all tables with updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_bookings_updated_at BEFORE UPDATE ON bookings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_invoices_updated_at BEFORE UPDATE ON invoices FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_payments_updated_at BEFORE UPDATE ON payments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_payment_flows_updated_at BEFORE UPDATE ON payment_flows FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_installment_payments_updated_at BEFORE UPDATE ON installment_payments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Distance calculation for tenants
CREATE OR REPLACE FUNCTION calculate_distance_to_campus()
RETURNS TRIGGER AS $$
DECLARE
    campus_lat NUMERIC(10,7);
    campus_lon NUMERIC(10,7);
BEGIN
    IF NEW.home_latitude IS NOT NULL AND NEW.home_longitude IS NOT NULL THEN
        SELECT latitude, longitude INTO campus_lat, campus_lon
        FROM campus_locations
        WHERE is_default = true
        LIMIT 1;
        
        IF campus_lat IS NOT NULL AND campus_lon IS NOT NULL THEN
            NEW.distance_to_campus := earth_distance(
                ll_to_earth(NEW.home_latitude, NEW.home_longitude),
                ll_to_earth(campus_lat, campus_lon)
            ) / 1000; -- Convert to kilometers
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER tenant_location_update
    BEFORE INSERT OR UPDATE OF home_latitude, home_longitude ON tenants
    FOR EACH ROW 
    EXECUTE FUNCTION calculate_distance_to_campus();

-- Room capacity validation
CREATE OR REPLACE FUNCTION validate_room_capacity()
RETURNS TRIGGER AS $$
BEGIN
    -- Meeting rooms (ruang_rapat) should have NULL capacity
    IF EXISTS (
        SELECT 1 FROM room_classifications 
        WHERE classification_id = NEW.classification_id 
        AND name = 'ruang_rapat'
    ) THEN
        NEW.capacity := NULL;
    ELSIF NEW.capacity IS NULL THEN
        -- Non-meeting rooms should have default capacity of 4
        NEW.capacity := 4;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER enforce_room_capacity
    BEFORE INSERT OR UPDATE OF classification_id, capacity ON rooms
    FOR EACH ROW 
    EXECUTE FUNCTION validate_room_capacity();

-- ============================================================================
-- BACKWARD COMPATIBILITY SYNCHRONIZATION TRIGGERS
-- ============================================================================

-- Function to synchronize duplicate invoice columns for backward compatibility
CREATE OR REPLACE FUNCTION sync_invoice_compatibility_columns()
RETURNS TRIGGER AS $$
BEGIN
    -- Sync amount with total_amount
    IF NEW.total_amount IS DISTINCT FROM OLD.total_amount OR TG_OP = 'INSERT' THEN
        NEW.amount := NEW.total_amount;
    ELSIF NEW.amount IS DISTINCT FROM OLD.amount THEN
        NEW.total_amount := NEW.amount;
    END IF;
    
    -- Sync paid_at with paid_date
    IF NEW.paid_date IS DISTINCT FROM OLD.paid_date OR TG_OP = 'INSERT' THEN
        NEW.paid_at := NEW.paid_date;
    ELSIF NEW.paid_at IS DISTINCT FROM OLD.paid_at THEN
        NEW.paid_date := NEW.paid_at;
    END IF;
    
    -- Sync issued_at with issue_date
    IF NEW.issue_date IS DISTINCT FROM OLD.issue_date OR TG_OP = 'INSERT' THEN
        NEW.issued_at := NEW.issue_date;
    ELSIF NEW.issued_at IS DISTINCT FROM OLD.issued_at THEN
        NEW.issue_date := NEW.issued_at;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER sync_invoice_backward_compatibility
    BEFORE INSERT OR UPDATE ON invoices
    FOR EACH ROW 
    EXECUTE FUNCTION sync_invoice_compatibility_columns();

-- ============================================================================
-- ESSENTIAL DATA POPULATION
-- ============================================================================

-- Insert roles first
INSERT INTO roles (name) VALUES
    ('admin'),
    ('penyewa'),
    ('super_admin'),
    ('wakil_direktorat')
ON CONFLICT (name) DO NOTHING;

-- Insert tenant types
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa'),
    (2, 'non_mahasiswa')
ON CONFLICT (type_id) DO NOTHING;

-- Insert base data
INSERT INTO document_types (name) VALUES
    ('ktp'),
    ('surat_perjanjian')
ON CONFLICT (name) DO NOTHING;

INSERT INTO room_classifications (name) VALUES
    ('perempuan'),
    ('laki_laki'),
    ('VIP'),
    ('ruang_rapat')
ON CONFLICT (name) DO NOTHING;

INSERT INTO rental_types (name) VALUES
    ('harian'),
    ('bulanan')
ON CONFLICT (name) DO NOTHING;

-- Insert room rates
INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 350000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 300000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
    ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
     (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),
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

-- Insert default campus location
INSERT INTO campus_locations (name, latitude, longitude, is_default)
VALUES ('Politeknik Negeri Jakarta', -6.371355292523935, 106.82418567314572, true)
ON CONFLICT DO NOTHING;

-- Create default admin user (password: admin123)
INSERT INTO users (role_id, full_name, email, password_hash)
VALUES (
    (SELECT role_id FROM roles WHERE name = 'admin'),
    'System Administrator',
    'admin@rusunawa.com',
    '$2a$10$FgQeMH9May7lkxXYPoDAkOXwCCfa.dO4JrzFmYjS.yxiKi3wMMW4i'
)
ON CONFLICT (email) DO NOTHING;

-- Insert default image processing configuration
INSERT INTO image_config (config_key, config_value, description) VALUES
    ('max_upload_size', '5242880', 'Maximum image upload size in bytes (5MB)'),
    ('thumbnail_size', '200', 'Default thumbnail size in pixels'),
    ('default_format', 'webp', 'Default image conversion format'),
    ('quality', '80', 'Default compression quality (0-100)'),
    ('store_original', 'true', 'Whether to store original image alongside compressed version')
ON CONFLICT (config_key) DO UPDATE SET
    config_value = EXCLUDED.config_value,
    description = EXCLUDED.description,
    updated_at = NOW();

-- ============================================================================
-- ESSENTIAL VIEWS FOR BACKWARDS COMPATIBILITY
-- ============================================================================

-- Payment summary view
CREATE OR REPLACE VIEW payment_summary AS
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
    p.payment_date,
    p.verified_at,
    p.verified_by,
    v.full_name AS verifier_name,
    p.notes,
    p.created_at,
    i.invoice_number,
    i.total_amount AS invoice_total,
    EXISTS (SELECT 1 FROM payment_proofs WHERE payment_id = p.payment_id) AS has_proof
FROM payments p
    LEFT JOIN tenants t ON p.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON p.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
    LEFT JOIN invoices i ON p.invoice_id = i.invoice_id
    LEFT JOIN users v ON p.verified_by = v.user_id;

-- Invoice summary view  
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
FROM invoices i
    LEFT JOIN payments p ON i.invoice_id = p.invoice_id
    LEFT JOIN tenants t ON i.tenant_id = t.tenant_id
    LEFT JOIN users u ON t.user_id = u.user_id
    LEFT JOIN bookings b ON i.booking_id = b.booking_id
    LEFT JOIN rooms r ON b.room_id = r.room_id
GROUP BY 
    i.invoice_id, i.invoice_number, i.booking_id, i.tenant_id, t.user_id, 
    u.full_name, b.room_id, r.name, i.total_amount, i.status, 
    i.issue_date, i.due_date, i.paid_date, i.created_at;

-- ============================================================================
-- PERFORMANCE OPTIMIZATION FUNCTIONS
-- ============================================================================

-- Function to generate unique order ID for Midtrans
CREATE OR REPLACE FUNCTION generate_order_id() 
RETURNS TEXT AS $$
DECLARE
    result TEXT;
    unique_id BOOLEAN := FALSE;
BEGIN
    WHILE NOT unique_id LOOP
        result := 'RUSUNAWA-' || 
                  TO_CHAR(NOW(), 'YYYYMMDDHH24MISS') || 
                  LPAD(FLOOR(RANDOM() * 10000)::TEXT, 4, '0');
        
        PERFORM 1 FROM midtrans_transactions WHERE order_id = result;
        
        IF NOT FOUND THEN
            unique_id := TRUE;
        END IF;
    END LOOP;
    
    RETURN result;
END;
$$ LANGUAGE plpgsql;

COMMENT ON TABLE payments IS 'Unified payment tracking with support for manual and Midtrans payments';
COMMENT ON TABLE payment_flows IS 'Enhanced payment flow system supporting installments';
COMMENT ON TABLE installment_payments IS 'Individual installment tracking within payment flows';
COMMENT ON TABLE bulk_verification_operations IS 'Bulk payment verification for admin efficiency';

-- ============================================================================
-- SCHEMA OPTIMIZATION COMPLETE
-- ============================================================================
-- Summary of optimizations:
-- 1. Removed redundant columns and consolidated naming
-- 2. Simplified ENUM types and constraints
-- 3. Added proper foreign key relationships
-- 4. Optimized indexes for common queries
-- 5. Streamlined triggers to only essential functions
-- 6. Maintained backwards compatibility with existing views
-- 7. Enhanced payment flow system for future scalability
-- 8. Improved data integrity with proper constraints
-- ============================================================================
