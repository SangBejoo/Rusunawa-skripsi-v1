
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

-- Password reset system for admin users
CREATE TABLE password_resets (
    reset_id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    used_at TIMESTAMPTZ NULL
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
    nim TEXT, -- Required for mahasiswa only, empty string for non-mahasiswa
    is_afirmasi BOOLEAN DEFAULT FALSE, -- Afirmasi status for mahasiswa only
    jurusan VARCHAR(255), -- Major/Department for mahasiswa only, e.g., "Teknik Informatika", "Teknik Sipil"
    home_latitude NUMERIC(10,7),
    home_longitude NUMERIC(10,7),
    distance_to_campus NUMERIC(10,2), -- Auto-calculated via trigger
    is_verified BOOLEAN DEFAULT FALSE,
    verification_token VARCHAR(255),
    token_expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints for NIM handling (fixed 2025-07-06)
    CONSTRAINT check_student_nim CHECK (
        -- Non-mahasiswa: type_id = 2, NIM can be NULL or empty string
        (type_id = 2) OR 
        -- Mahasiswa: type_id = 1, NIM must not be NULL and not empty
        (type_id = 1 AND nim IS NOT NULL AND trim(nim) != '')
    ),
    -- Only mahasiswa can have afirmasi status
    CONSTRAINT check_afirmasi_mahasiswa CHECK (
        (type_id != 1) OR 
        (type_id = 1 AND is_afirmasi IS NOT NULL)
    ),
    -- Only mahasiswa can have jurusan
    CONSTRAINT check_jurusan_mahasiswa CHECK (
        (type_id != 1) OR 
        (type_id = 1 AND jurusan IS NOT NULL)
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

-- Password reset system for tenants
CREATE TABLE tenant_password_resets (
    reset_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    used_at TIMESTAMPTZ NULL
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
    reviewed_by_user_id INTEGER REFERENCES users(user_id),
    reviewed_by_role user_role,
    review_notes TEXT,
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE(tenant_id, doc_type_id)
);

-- ============================================================================
-- BUILDING AND FLOOR MANAGEMENT (Enhanced)
-- ============================================================================

-- Buildings table (Gedung management)
CREATE TABLE buildings (
    building_id SERIAL PRIMARY KEY,
    building_code VARCHAR(10) UNIQUE NOT NULL, -- GP1, GL1, ADM, etc.
    building_name VARCHAR(100) NOT NULL, -- "Gedung Perempuan Pusat 1"
    gender_type VARCHAR(20) NOT NULL CHECK (gender_type IN ('perempuan', 'laki_laki', 'mixed')),
    address TEXT,
    description TEXT,
    total_floors INTEGER NOT NULL DEFAULT 1 CHECK (total_floors >= 1 AND total_floors <= 10),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Floors table for detailed floor management
CREATE TABLE building_floors (
    floor_id SERIAL PRIMARY KEY,
    building_id INTEGER NOT NULL REFERENCES buildings(building_id) ON DELETE CASCADE,
    floor_number INTEGER NOT NULL CHECK (floor_number >= 1 AND floor_number <= 10),
    floor_name VARCHAR(50), -- "Lantai 1", "Ground Floor", etc.
    description TEXT,
    total_rooms INTEGER DEFAULT 0,
    is_available BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE(building_id, floor_number) -- Prevent duplicate floor numbers per building
);

-- ============================================================================
-- ROOM MANAGEMENT (Optimized with Building/Floor Integration)
-- ============================================================================
CREATE TABLE room_classifications (
    classification_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- perempuan, laki_laki, VIP, ruang_rapat
);

CREATE TABLE rental_types (
    rental_type_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL -- harian, bulanan
);

-- LEGACY: room_rates table (DEPRECATED - using dynamic rates instead)
-- CREATE TABLE room_rates (
--     rate_id SERIAL PRIMARY KEY,
--     classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
--     rental_type_id INTEGER NOT NULL REFERENCES rental_types(rental_type_id),
--     rate NUMERIC(12,2) NOT NULL CHECK (rate > 0),
--     
--     UNIQUE(classification_id, rental_type_id)
-- );

CREATE TABLE rooms (
    room_id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL, -- Unique room names enforced
    classification_id INTEGER NOT NULL REFERENCES room_classifications(classification_id),
    building_id INTEGER REFERENCES buildings(building_id), -- Building reference
    floor_id INTEGER REFERENCES building_floors(floor_id), -- Floor reference  
    room_number VARCHAR(10), -- Room number on floor (e.g., "01", "02", "A1")
    full_room_code VARCHAR(20) UNIQUE, -- Generated code like "GP1-201" 
    floor_number INTEGER, -- Denormalized for easy queries
    capacity INTEGER DEFAULT 4 CHECK (capacity >= 1 AND capacity <= 4), -- All rooms including ruang_rapat have capacity
    description TEXT,
    is_available BOOLEAN DEFAULT TRUE NOT NULL, -- Room availability status
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- IMPORTANT: DO NOT CREATE enforce_room_capacity TRIGGER
-- Previous trigger set capacity=NULL for ruang_rapat rooms which conflicts with NOT NULL constraint
-- All rooms including meeting rooms should have valid capacity (1-4 people)

-- Room images storage (for preview functionality)
CREATE TABLE room_images (
    image_id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    image_data BYTEA NOT NULL, -- Store image binary data directly
    image_name TEXT NOT NULL,
    content_type TEXT NOT NULL, -- image/jpeg, image/png, etc.
    file_size INTEGER NOT NULL CHECK (file_size > 0),
    is_primary BOOLEAN DEFAULT FALSE, -- Mark primary display image
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(room_id, is_primary) DEFERRABLE INITIALLY DEFERRED -- Only one primary image per room
);

-- Simplified amenities table - no more room_features dependency
CREATE TABLE room_amenities (
    amenity_id SERIAL PRIMARY KEY,
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    name TEXT NOT NULL, -- e.g., "AC", "WiFi", "Kasur Single", "Meja Belajar"
    custom_feature_name TEXT, -- Support for custom amenities
    description TEXT, -- Optional description
    quantity INTEGER DEFAULT 1 CHECK (quantity > 0),
    added_at TIMESTAMPTZ DEFAULT NOW()
);

-- Note: Removed unique constraint to allow multiple rooms to have the same amenities
-- Multiple rooms can have the same amenity types (wifi, ac, etc.)

-- ============================================================================
-- BOOKING SYSTEM (Streamlined)
-- ============================================================================
CREATE TABLE bookings (
    booking_id SERIAL PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(tenant_id),
    room_id INTEGER NOT NULL REFERENCES rooms(room_id),
    rental_type_id INTEGER NOT NULL DEFAULT 1 REFERENCES rental_types(rental_type_id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    total_amount NUMERIC(12,2) NOT NULL CHECK (total_amount > 0),
    status booking_status DEFAULT 'pending',
    payment_status payment_status DEFAULT 'pending',
    approved_by_user_id INTEGER REFERENCES users(user_id),
    approved_by_role user_role,
    approval_notes TEXT,
    approved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT check_dates CHECK (check_out > check_in)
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
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    status payment_status DEFAULT 'pending',
    payment_method payment_method NOT NULL,
    payment_channel VARCHAR(50) DEFAULT 'unknown',
    transaction_id VARCHAR(100) UNIQUE,
    payment_url TEXT,
    payment_date TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by INTEGER REFERENCES users(user_id),
    verified_by_user_id INTEGER REFERENCES users(user_id),
    verified_by_role user_role,
    verification_notes TEXT,
    notes TEXT,
      -- Midtrans integration fields
    midtrans_token TEXT,
    midtrans_redirect_url TEXT,
    
    -- Payment flow integration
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
-- MIDTRANS INTEGRATION (Simplified)
-- ============================================================================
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

-- Additional Midtrans tables for compatibility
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
-- SUPPORTING SYSTEMS
-- ============================================================================
CREATE TABLE campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    latitude NUMERIC(10,7) NOT NULL,
    longitude NUMERIC(10,7) NOT NULL,
    is_default BOOLEAN DEFAULT FALSE
);

-- ============================================================================
-- ISSUE MANAGEMENT SYSTEM (Enhanced with proper status tracking)
-- ============================================================================
-- Status history is handled by UpdateIssueWithTracking repository method
-- instead of database triggers to ensure proper validation and column mapping

CREATE TABLE issues (
    issue_id SERIAL PRIMARY KEY,
    booking_id INTEGER REFERENCES bookings(booking_id), -- Can be NULL for general issues
    tenant_id INTEGER REFERENCES tenants(tenant_id), -- Can be NULL for admin-reported issues
    reported_by INTEGER NOT NULL REFERENCES users(user_id),
    description TEXT NOT NULL,
    status issue_status DEFAULT 'open',
    reported_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    
    -- Enhanced issue management fields
    priority VARCHAR(20) DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    category VARCHAR(100),
    estimated_resolution_hours INTEGER,
    actual_resolution_hours INTEGER,
    
    -- Tracking fields
    last_updated_by INTEGER REFERENCES users(user_id),
    last_update_notes TEXT,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Assignment fields  
    assigned_to INTEGER REFERENCES users(user_id),
    assigned_at TIMESTAMPTZ,    
    -- Quality control
    completion_verified_by INTEGER REFERENCES users(user_id),
    completion_verified_at TIMESTAMPTZ,
    tenant_satisfaction_rating INTEGER CHECK (tenant_satisfaction_rating >= 1 AND tenant_satisfaction_rating <= 5),
    tenant_feedback TEXT,
    
    -- Deprecated single image fields (keeping for backward compatibility)
    image_file_url TEXT, -- DEPRECATED: Use issue_attachments table instead
    image_file_type VARCHAR(50), -- DEPRECATED: Use issue_attachments table instead
    has_image_attachment BOOLEAN DEFAULT FALSE -- DEPRECATED: Use attachment_count view instead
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

-- Issue attachments table for storing images/files directly as bytes
-- Enhanced multi-image attachment system for issues
-- SMART PRIMARY ATTACHMENT LOGIC:
-- - First attachment of each type automatically becomes primary (is_primary = true)
-- - Multiple non-primary attachments of the same type are allowed
-- - Constraint ensures only ONE primary attachment per (issue_id, attachment_type)
-- - Supports status-based attachment flow: report -> progress -> completion -> feedback
CREATE TABLE issue_attachments (
    attachment_id SERIAL PRIMARY KEY,
    issue_id INTEGER NOT NULL REFERENCES issues(issue_id) ON DELETE CASCADE,
    filename VARCHAR(255) NOT NULL,
    file_type VARCHAR(100) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_size_bytes INTEGER NOT NULL,
    content BYTEA NOT NULL, -- Store image/file content directly as bytes for instant preview
    thumbnail BYTEA, -- Optional thumbnail for large images
    attachment_type VARCHAR(50) NOT NULL DEFAULT 'report', -- Primary types: 'report', 'progress', 'completion', 'feedback'
    status_when_uploaded VARCHAR(50) NOT NULL, -- The issue status when this was uploaded
    is_primary BOOLEAN DEFAULT FALSE, -- Primary/featured attachment per type (first attachment of each type becomes primary)
    is_deleted BOOLEAN DEFAULT FALSE, -- Soft delete flag - CRITICAL for attachment retrieval
    image_width INTEGER, -- For image files
    image_height INTEGER, -- For image files
    uploaded_at TIMESTAMPTZ DEFAULT NOW(),
    uploaded_by INTEGER REFERENCES users(user_id),
    deleted_at TIMESTAMPTZ, -- When the attachment was soft deleted
    deleted_by INTEGER REFERENCES users(user_id), -- Who deleted the attachment
    context_description TEXT, -- Description of the attachment context
    metadata JSONB, -- Additional metadata like EXIF data, compression info, etc.
    CONSTRAINT check_file_size CHECK (file_size_bytes > 0 AND file_size_bytes <= 104857600), -- Max 100MB
    CONSTRAINT check_attachment_type CHECK (attachment_type IN ('report', 'progress', 'completion', 'feedback'))
);

-- Issue status history for tracking status changes
-- 🚀 FUTURE-READY: Database table prepared, APIs stubbed in frontend
-- Frontend gracefully degrades to fallback history if API not implemented
CREATE TABLE issue_status_history (
    history_id SERIAL PRIMARY KEY,
    issue_id INTEGER NOT NULL REFERENCES issues(issue_id) ON DELETE CASCADE,
    old_status VARCHAR(50),
    new_status VARCHAR(50) NOT NULL,
    changed_by INTEGER NOT NULL REFERENCES users(user_id),
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    change_reason TEXT,
    metadata JSONB
);

-- Issue comments for communication
-- 🚀 FUTURE-READY: Database table prepared, APIs stubbed in frontend
-- Frontend gracefully handles missing comment functionality
CREATE TABLE issue_comments (
    comment_id SERIAL PRIMARY KEY,
    issue_id INTEGER NOT NULL REFERENCES issues(issue_id) ON DELETE CASCADE,
    commented_by INTEGER NOT NULL REFERENCES users(user_id),
    comment_text TEXT NOT NULL,
    is_internal BOOLEAN DEFAULT FALSE, -- Internal comments not visible to tenants
    parent_comment_id INTEGER REFERENCES issue_comments(comment_id),
    commented_at TIMESTAMPTZ DEFAULT NOW(),
    metadata JSONB
);

-- Legacy issue_images table (deprecated but kept for backward compatibility)
CREATE TABLE issue_images (
    image_id SERIAL PRIMARY KEY,
    issue_id INTEGER NOT NULL REFERENCES issues(issue_id) ON DELETE CASCADE,
    image_filename VARCHAR(255) NOT NULL,
    image_content BYTEA NOT NULL, -- Direct byte storage
    image_width INTEGER,
    image_height INTEGER,
    upload_time TIMESTAMPTZ DEFAULT NOW(),
    file_size INTEGER,
    mime_type VARCHAR(100),
    UNIQUE(issue_id) -- Ensure only one image per issue for legacy compatibility
);

-- Image configuration table for storing image processing settings
CREATE TABLE image_config (
    config_id SERIAL PRIMARY KEY,
    config_key VARCHAR(100) NOT NULL UNIQUE,
    config_value TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================================
-- ENHANCED APPROVAL SYSTEM WITH ROLE-BASED ACCESS CONTROL
-- ============================================================================

-- Enhanced booking approvals with detailed tracking
CREATE TABLE booking_approvals (
    approval_id SERIAL PRIMARY KEY,
    booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
    approver_id INTEGER NOT NULL REFERENCES users(user_id),
    approved_by_user_id INTEGER REFERENCES users(user_id), -- Alias for backward compatibility (nullable)
    approved_by_role TEXT, -- Nullable - will be populated by trigger if needed
    approved BOOLEAN NOT NULL, -- true = approved, false = rejected
    approval_status BOOLEAN, -- Alias for backward compatibility (nullable)
    comments TEXT,
    approval_reason TEXT, -- Alias for backward compatibility
    approval_notes TEXT, -- Alias for backward compatibility
    approved_at TIMESTAMPTZ DEFAULT NOW(),
    acted_at TIMESTAMPTZ DEFAULT NOW(), -- Alias for backward compatibility
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(booking_id) -- Only one approval record per booking
);

-- Enhanced payment verifications with role tracking
CREATE TABLE payment_verifications (
    verification_id SERIAL PRIMARY KEY,
    payment_id INTEGER NOT NULL REFERENCES payments(payment_id) ON DELETE CASCADE,
    verified_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    verified_by_role TEXT NOT NULL CHECK (verified_by_role IN ('wakil_direktorat', 'super_admin')),
    verification_status BOOLEAN NOT NULL, -- true = verified, false = rejected
    verification_reason TEXT,
    verification_notes TEXT,
    verified_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(payment_id) -- Only one verification record per payment
);

-- Enhanced document reviews with role tracking
CREATE TABLE document_reviews (
    review_id SERIAL PRIMARY KEY,
    doc_id INTEGER NOT NULL REFERENCES tenant_documents(doc_id) ON DELETE CASCADE,
    reviewed_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    reviewed_by_role TEXT NOT NULL CHECK (reviewed_by_role IN ('wakil_direktorat', 'super_admin')),
    review_status BOOLEAN NOT NULL, -- true = approved, false = rejected
    review_reason TEXT,
    review_notes TEXT,
    reviewed_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(doc_id) -- Only one review record per document
);

-- Role-based audit log for all approval actions
CREATE TABLE approval_audit_log (
    log_id SERIAL PRIMARY KEY,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('booking', 'payment', 'document')),
    entity_id INTEGER NOT NULL,
    action_type TEXT NOT NULL CHECK (action_type IN ('approve', 'reject', 'review')),
    performed_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
    performed_by_role TEXT NOT NULL,
    old_status TEXT,
    new_status TEXT,
    reason TEXT,
    notes TEXT,
    ip_address INET,
    user_agent TEXT,
    performed_at TIMESTAMPTZ DEFAULT NOW()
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
-- NIM uniqueness for mahasiswa only (partial unique index ignores NULL values)
CREATE UNIQUE INDEX idx_tenants_nim_unique ON tenants(nim) WHERE nim IS NOT NULL;

-- Building and floor indexes
CREATE INDEX idx_buildings_code ON buildings(building_code);
CREATE INDEX idx_buildings_gender_type ON buildings(gender_type);
CREATE INDEX idx_buildings_active ON buildings(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_building_floors_building_id ON building_floors(building_id);
CREATE INDEX idx_building_floors_floor_number ON building_floors(floor_number);
CREATE INDEX idx_building_floors_available ON building_floors(is_available) WHERE is_available = TRUE;

-- Room indexes (enhanced with building/floor support)
CREATE INDEX idx_rooms_building_id ON rooms(building_id);
CREATE INDEX idx_rooms_floor_id ON rooms(floor_id);
CREATE INDEX idx_rooms_classification_id ON rooms(classification_id);
CREATE INDEX idx_rooms_available ON rooms(is_available) WHERE is_available = TRUE;
CREATE INDEX idx_rooms_full_code ON rooms(full_room_code) WHERE full_room_code IS NOT NULL;
CREATE INDEX idx_rooms_floor_number ON rooms(floor_number) WHERE floor_number IS NOT NULL;
CREATE INDEX idx_rooms_room_number ON rooms(room_number);
CREATE INDEX idx_rooms_building_floor ON rooms(building_id, floor_number);
CREATE INDEX idx_rooms_name_unique ON rooms(name);

-- Email verification indexes
CREATE INDEX idx_email_verifications_tenant_id ON tenant_email_verifications(tenant_id);
CREATE INDEX idx_email_verifications_email ON tenant_email_verifications(email);
CREATE INDEX idx_email_verifications_token ON tenant_email_verifications(token);

-- Tenant password reset indexes
CREATE INDEX idx_tenant_password_resets_tenant_id ON tenant_password_resets(tenant_id);
CREATE INDEX idx_tenant_password_resets_token ON tenant_password_resets(token);
CREATE INDEX idx_tenant_password_resets_expires_at ON tenant_password_resets(expires_at);

-- User password reset indexes
CREATE INDEX idx_user_password_resets_user_id ON password_resets(user_id);
CREATE INDEX idx_user_password_resets_token ON password_resets(token);
CREATE INDEX idx_user_password_resets_expires_at ON password_resets(expires_at);

-- Booking indexes
CREATE INDEX idx_bookings_tenant_id ON bookings(tenant_id);
CREATE INDEX idx_bookings_room_id ON bookings(room_id);
CREATE INDEX idx_bookings_rental_type_id ON bookings(rental_type_id);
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
CREATE INDEX idx_payments_created_at ON payments(created_at);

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

-- Midtrans indexes
CREATE INDEX idx_midtrans_transactions_order_id ON midtrans_transactions(order_id);
CREATE INDEX idx_midtrans_transactions_payment_id ON midtrans_transactions(payment_id);
CREATE INDEX idx_midtrans_transactions_status ON midtrans_transactions(transaction_status);

-- Midtrans callback log indexes
CREATE INDEX idx_callback_logs_request_time ON midtrans_callback_logs(request_time);
CREATE INDEX idx_callback_logs_successful ON midtrans_callback_logs(is_successful);

-- Image config indexes
CREATE INDEX idx_image_config_key ON image_config(config_key);

-- Room amenities indexes (simplified)
CREATE INDEX idx_room_amenities_room_id ON room_amenities(room_id);
CREATE INDEX idx_room_amenities_name ON room_amenities(name);

-- Room images indexes
CREATE INDEX idx_room_images_room_id ON room_images(room_id);
CREATE INDEX idx_room_images_primary ON room_images(is_primary) WHERE is_primary = TRUE;
CREATE INDEX idx_room_images_content_type ON room_images(content_type);

-- Additional indexes for direct byte storage and instant preview
CREATE INDEX idx_issue_attachments_issue_id ON issue_attachments(issue_id);
CREATE INDEX idx_issue_attachments_type ON issue_attachments(attachment_type);
CREATE INDEX idx_issue_attachments_primary ON issue_attachments(is_primary) WHERE is_primary = TRUE;
CREATE INDEX idx_issue_attachments_not_deleted ON issue_attachments(is_deleted) WHERE is_deleted = FALSE; -- CRITICAL for retrieval
CREATE INDEX idx_issue_attachments_active ON issue_attachments(issue_id, attachment_type) WHERE is_deleted = FALSE; -- Composite for active attachments
CREATE INDEX idx_issue_attachments_content_type ON issue_attachments(file_type, mime_type);
CREATE INDEX idx_issue_attachments_size ON issue_attachments(file_size_bytes);
CREATE INDEX idx_issue_attachments_filename ON issue_attachments(filename);
CREATE INDEX idx_issue_attachments_status_context ON issue_attachments(status_when_uploaded, attachment_type);
CREATE INDEX idx_issue_attachments_uploaded_by ON issue_attachments(uploaded_by);
CREATE INDEX idx_issue_attachments_uploaded_at ON issue_attachments(uploaded_at);

-- Index for efficient content retrieval (partial index for non-null content)
CREATE INDEX idx_issue_attachments_content_exists ON issue_attachments(attachment_id) WHERE content IS NOT NULL AND is_deleted = FALSE;

-- Index for image dimensions (useful for preview scaling)
CREATE INDEX idx_issue_attachments_dimensions ON issue_attachments(image_width, image_height) WHERE image_width IS NOT NULL;

-- Approval system indexes
CREATE INDEX IF NOT EXISTS idx_booking_approvals_booking_id ON booking_approvals(booking_id);
CREATE INDEX IF NOT EXISTS idx_booking_approvals_approver ON booking_approvals(approver_id);
CREATE INDEX IF NOT EXISTS idx_payment_verifications_payment_id ON payment_verifications(payment_id);
CREATE INDEX IF NOT EXISTS idx_payment_verifications_verified_by ON payment_verifications(verified_by_user_id);
CREATE INDEX IF NOT EXISTS idx_document_reviews_doc_id ON document_reviews(doc_id);
CREATE INDEX IF NOT EXISTS idx_document_reviews_reviewed_by ON document_reviews(reviewed_by_user_id);
CREATE INDEX IF NOT EXISTS idx_approval_audit_log_entity ON approval_audit_log(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_approval_audit_log_user ON approval_audit_log(performed_by_user_id, performed_by_role);
CREATE INDEX IF NOT EXISTS idx_approval_audit_log_timestamp ON approval_audit_log(performed_at);


-- ============================================================================
-- ESSENTIAL TRIGGERS (Simplified)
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
    ELSIF NEW.capacity < 1 OR NEW.capacity > 4 THEN
        -- Enforce capacity limit between 1 and 4 for regular rooms
        RAISE EXCEPTION 'Room capacity must be between 1 and 4 people, got: %', NEW.capacity;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER enforce_room_capacity
    BEFORE INSERT OR UPDATE OF classification_id, capacity ON rooms
    FOR EACH ROW 
    EXECUTE FUNCTION validate_room_capacity();

-- ============================================================================
-- ENHANCED ROOM CODE GENERATION AND MANAGEMENT FUNCTIONS
-- ============================================================================

-- Function to generate room code with parameters (from enhanced room management)
CREATE OR REPLACE FUNCTION generate_room_code(
    p_building_code VARCHAR(10),
    p_floor_number INTEGER,
    p_room_number VARCHAR(10)
) RETURNS VARCHAR(20) AS $$
BEGIN
    RETURN p_building_code || p_floor_number || '-' || p_room_number;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to auto-generate room number for a floor
CREATE OR REPLACE FUNCTION get_next_room_number(p_floor_id INTEGER) RETURNS VARCHAR(10) AS $$
DECLARE
    next_num INTEGER;
BEGIN
    SELECT COALESCE(MAX(CAST(room_number AS INTEGER)), 0) + 1
    INTO next_num
    FROM rooms 
    WHERE floor_id = p_floor_id 
      AND room_number ~ '^\d+$'; -- Only numeric room numbers
      
    RETURN LPAD(next_num::TEXT, 2, '0'); -- Return as "01", "02", etc.
END;
$$ LANGUAGE plpgsql;

-- Enhanced trigger function to automatically update room codes
CREATE OR REPLACE FUNCTION update_room_codes() RETURNS TRIGGER AS $$
DECLARE
    v_building_code VARCHAR(10);
    v_floor_number INTEGER;
BEGIN
    -- If building_id or floor_id changed, update related fields
    IF NEW.building_id IS NOT NULL AND NEW.floor_id IS NOT NULL THEN
        -- Get building info
        SELECT building_code INTO v_building_code
        FROM buildings WHERE building_id = NEW.building_id;
        
        -- Get floor info
        SELECT floor_number INTO v_floor_number
        FROM building_floors WHERE floor_id = NEW.floor_id;
        
        -- Update floor_number (denormalized)
        NEW.floor_number := v_floor_number;
        
        -- Auto-generate room_number if not provided
        IF NEW.room_number IS NULL OR NEW.room_number = '' THEN
            NEW.room_number := get_next_room_number(NEW.floor_id);
        END IF;
        
        -- Generate full_room_code
        NEW.full_room_code := generate_room_code(
            v_building_code,
            v_floor_number,
            NEW.room_number
        );
        
        -- Auto-generate name if not provided or if it's generic
        IF NEW.name IS NULL OR NEW.name = '' OR NEW.name = 'New Room' THEN
            NEW.name := 'Kamar ' || NEW.full_room_code;
        END IF;
    END IF;
    
    -- Update updated_at timestamp
    NEW.updated_at := NOW();
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create room code update trigger
CREATE TRIGGER trigger_update_room_codes
    BEFORE INSERT OR UPDATE ON rooms
    FOR EACH ROW
    EXECUTE FUNCTION update_room_codes();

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

-- Function to synchronize booking approval columns for backward compatibility
CREATE OR REPLACE FUNCTION sync_booking_approval_compatibility_columns()
RETURNS TRIGGER AS $$
BEGIN
    -- Sync approver_id with approved_by_user_id
    IF NEW.approver_id IS DISTINCT FROM COALESCE(OLD.approver_id, 0) OR TG_OP = 'INSERT' THEN
        NEW.approved_by_user_id := NEW.approver_id;
        
        -- Auto-populate approved_by_role from users table if not provided
        IF NEW.approved_by_role IS NULL AND NEW.approver_id IS NOT NULL THEN
            SELECT r.name INTO NEW.approved_by_role 
            FROM users u 
            JOIN roles r ON u.role_id = r.role_id 
            WHERE u.user_id = NEW.approver_id;
        END IF;
        
    ELSIF NEW.approved_by_user_id IS DISTINCT FROM COALESCE(OLD.approved_by_user_id, 0) THEN
        NEW.approver_id := NEW.approved_by_user_id;
    END IF;
    
    -- Sync approved with approval_status
    IF NEW.approved IS DISTINCT FROM COALESCE(OLD.approved, FALSE) OR TG_OP = 'INSERT' THEN
        NEW.approval_status := NEW.approved;
    ELSIF NEW.approval_status IS DISTINCT FROM COALESCE(OLD.approval_status, FALSE) THEN
        NEW.approved := NEW.approval_status;
    END IF;
    
    -- Sync comments with approval_reason and approval_notes
    IF NEW.comments IS DISTINCT FROM OLD.comments OR TG_OP = 'INSERT' THEN
        NEW.approval_reason := NEW.comments;
        NEW.approval_notes := NEW.comments;
    ELSIF NEW.approval_reason IS DISTINCT FROM OLD.approval_reason THEN
        NEW.comments := NEW.approval_reason;
        NEW.approval_notes := NEW.approval_reason;
    ELSIF NEW.approval_notes IS DISTINCT FROM OLD.approval_notes THEN
        NEW.comments := NEW.approval_notes;
        NEW.approval_reason := NEW.approval_notes;
    END IF;
    
    -- Sync approved_at with acted_at
    IF NEW.approved_at IS DISTINCT FROM OLD.approved_at OR TG_OP = 'INSERT' THEN
        NEW.acted_at := NEW.approved_at;
    ELSIF NEW.acted_at IS DISTINCT FROM OLD.acted_at THEN
        NEW.approved_at := NEW.acted_at;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- AUTOMATIC BOOKING PAYMENT STATUS SYNCHRONIZATION TRIGGER
-- ============================================================================
-- This trigger ensures that when a payment is verified or an invoice is paid,
-- the corresponding booking's payment_status is automatically updated.
-- This eliminates the need for manual sync scripts and ensures real-time consistency.

-- Function to sync booking payment status when payments or invoices are updated
CREATE OR REPLACE FUNCTION sync_booking_payment_status()
RETURNS TRIGGER AS $$
DECLARE
    target_booking_id INTEGER;
    invoice_status invoice_status;
    payment_status payment_status;
    new_booking_status payment_status := 'pending';
BEGIN
    -- Handle payments table updates
    IF TG_TABLE_NAME = 'payments' THEN
        target_booking_id := NEW.booking_id;
        
        -- If payment is verified, update booking to verified
        IF NEW.status = 'verified' THEN
            new_booking_status := 'verified';
        ELSIF NEW.status = 'pending' THEN
            new_booking_status := 'pending';
        ELSIF NEW.status = 'failed' THEN
            new_booking_status := 'failed';
        END IF;
        
        -- Update the booking payment status
        UPDATE bookings 
        SET payment_status = new_booking_status,
            updated_at = NOW()
        WHERE booking_id = target_booking_id;
        
        RAISE NOTICE 'Booking % payment status updated to % due to payment status change', target_booking_id, new_booking_status;
    END IF;
    
    -- Handle invoices table updates
    IF TG_TABLE_NAME = 'invoices' THEN
        target_booking_id := NEW.booking_id;
        
        -- If invoice is paid, update booking payment status to verified
        -- (assuming paid invoice means payment is verified)
        IF NEW.status = 'paid' THEN
            new_booking_status := 'verified';
        ELSIF NEW.status = 'unpaid' THEN
            new_booking_status := 'pending';
        ELSIF NEW.status = 'cancelled' THEN
            new_booking_status := 'failed';
        END IF;
        
        -- Update the booking payment status
        UPDATE bookings 
        SET payment_status = new_booking_status,
            updated_at = NOW()
        WHERE booking_id = target_booking_id;
        
        RAISE NOTICE 'Booking % payment status updated to % due to invoice status change', target_booking_id, new_booking_status;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for automatic synchronization
CREATE TRIGGER sync_booking_payment_status_from_payments
    AFTER UPDATE OF status ON payments
    FOR EACH ROW 
    WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION sync_booking_payment_status();

CREATE TRIGGER sync_booking_payment_status_from_invoices
    AFTER UPDATE OF status ON invoices
    FOR EACH ROW 
    WHEN (OLD.status IS DISTINCT FROM NEW.status)
    EXECUTE FUNCTION sync_booking_payment_status();

-- Also create an INSERT trigger for new payments/invoices
CREATE TRIGGER sync_booking_payment_status_from_new_payments
    AFTER INSERT ON payments
    FOR EACH ROW 
    EXECUTE FUNCTION sync_booking_payment_status();

CREATE TRIGGER sync_booking_payment_status_from_new_invoices
    AFTER INSERT ON invoices
    FOR EACH ROW 
    EXECUTE FUNCTION sync_booking_payment_status();

-- ============================================================================
-- DATA MIGRATION AND VALIDATION FUNCTIONS
-- ============================================================================

-- Function to migrate existing rooms to new structure
CREATE OR REPLACE FUNCTION migrate_existing_rooms_to_buildings() RETURNS VOID AS $$
DECLARE
    room_rec RECORD;
    default_building_id INTEGER;
    default_floor_id INTEGER;
BEGIN
    -- Get default building based on room classification
    FOR room_rec IN 
        SELECT r.room_id, r.name, r.classification_id, rc.name as classification_name
        FROM rooms r
        JOIN room_classifications rc ON r.classification_id = rc.classification_id
        WHERE r.building_id IS NULL
    LOOP
        -- Assign building based on classification
        IF room_rec.classification_name = 'perempuan' THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GP1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 2;
        ELSIF room_rec.classification_name = 'laki_laki' THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GL1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 2;
        ELSIF room_rec.classification_name IN ('VIP', 'ruang_rapat') THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'ADM';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 1;
        ELSE
            -- Default to GP1 Floor 1
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GP1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 1;
        END IF;
        
        -- Update room with building and floor information
        UPDATE rooms 
        SET 
            building_id = default_building_id,
            floor_id = default_floor_id
        WHERE room_id = room_rec.room_id;
        
        RAISE NOTICE 'Migrated room % to building % floor %', 
            room_rec.name, default_building_id, default_floor_id;
    END LOOP;
END;
$$ LANGUAGE plpgsql;

-- Function to create sample rooms for testing
CREATE OR REPLACE FUNCTION create_sample_rooms() RETURNS VOID AS $$
DECLARE
    gp1_building_id INTEGER;
    gl1_building_id INTEGER;
    adm_building_id INTEGER;
    floor_rec RECORD;
    room_count INTEGER := 0;
BEGIN
    -- Get building IDs
    SELECT building_id INTO gp1_building_id FROM buildings WHERE building_code = 'GP1';
    SELECT building_id INTO gl1_building_id FROM buildings WHERE building_code = 'GL1';
    SELECT building_id INTO adm_building_id FROM buildings WHERE building_code = 'ADM';
    
    -- Check if we already have rooms, skip if we do
    SELECT COUNT(*) INTO room_count FROM rooms WHERE building_id IS NOT NULL;
    IF room_count > 0 THEN
        RAISE NOTICE 'Sample rooms already exist, skipping creation';
        RETURN;
    END IF;
    
    -- Create sample rooms for Gedung Perempuan (GP1)
    FOR floor_rec IN 
        SELECT floor_id, floor_number 
        FROM building_floors 
        WHERE building_id = gp1_building_id 
        ORDER BY floor_number
    LOOP
        -- Create 4 rooms per floor for female building
        FOR i IN 1..4 LOOP
            INSERT INTO rooms (
                name, classification_id, building_id, floor_id, 
                room_number, capacity, description, is_available
            ) VALUES (
                'Kamar Perempuan ' || floor_rec.floor_number || LPAD(i::TEXT, 2, '0'),
                (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'),
                gp1_building_id,
                floor_rec.floor_id,
                LPAD(i::TEXT, 2, '0'),
                4,
                'Kamar untuk mahasiswi di lantai ' || floor_rec.floor_number,
                true
            );
        END LOOP;
    END LOOP;
    
    -- Create sample rooms for Gedung Laki-laki (GL1)
    FOR floor_rec IN 
        SELECT floor_id, floor_number 
        FROM building_floors 
        WHERE building_id = gl1_building_id 
        ORDER BY floor_number
    LOOP
        -- Create 4 rooms per floor for male building
        FOR i IN 1..4 LOOP
            INSERT INTO rooms (
                name, classification_id, building_id, floor_id, 
                room_number, capacity, description, is_available
            ) VALUES (
                'Kamar Laki-laki ' || floor_rec.floor_number || LPAD(i::TEXT, 2, '0'),
                (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'),
                gl1_building_id,
                floor_rec.floor_id,
                LPAD(i::TEXT, 2, '0'),
                4,
                'Kamar untuk mahasiswa di lantai ' || floor_rec.floor_number,
                true
            );
        END LOOP;
    END LOOP;
    
    -- Create sample meeting rooms in Admin building
    INSERT INTO rooms (
        name, classification_id, building_id, floor_id, 
        room_number, capacity, description, is_available
    ) VALUES 
    (
        'Ruang Rapat Utama',
        (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'),
        adm_building_id,
        (SELECT floor_id FROM building_floors WHERE building_id = adm_building_id AND floor_number = 1),
        '01',
        4,
        'Ruang rapat utama untuk pertemuan resmi',
        true
    ),
    (
        'Ruang VIP Executive',
        (SELECT classification_id FROM room_classifications WHERE name = 'VIP'),
        adm_building_id,
        (SELECT floor_id FROM building_floors WHERE building_id = adm_building_id AND floor_number = 2),
        '01',
        2,
        'Kamar VIP untuk tamu khusus',
        true
    );
    
    RAISE NOTICE 'Sample rooms created successfully';
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- ROOM CONSTRAINTS CLEANUP
-- ============================================================================
-- NOTE: Subquery constraints are not supported in PostgreSQL CHECK constraints
-- Room classification and building gender matching is enforced at the application level
-- Floor-building relationship validation is also handled by application logic

-- These constraints have been moved to application layer for better flexibility:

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

-- Insert only two buildings: Gedung Putra (male) and Gedung Putri (female)
INSERT INTO buildings (building_code, building_name, gender_type, total_floors, description) VALUES
    ('GP', 'Gedung Putri', 'perempuan', 4, 'Gedung utama untuk mahasiswi perempuan dengan 4 lantai'),
    ('GL', 'Gedung Putra', 'laki_laki', 4, 'Gedung utama untuk mahasiswa laki-laki dengan 4 lantai')
ON CONFLICT (building_code) DO NOTHING;

-- Insert floors for each building
INSERT INTO building_floors (building_id, floor_number, floor_name, description, total_rooms) 
SELECT 
    b.building_id,
    floor_num,
    CASE 
        WHEN floor_num = 1 THEN 'Lantai Dasar'
        ELSE 'Lantai ' || floor_num
    END,
    CASE 
        WHEN floor_num = 1 THEN 'Lantai dasar dengan lobby dan fasilitas umum'
        ELSE 'Lantai ' || floor_num || ' dengan kamar mahasiswa'
    END,
    CASE 
        WHEN floor_num = 1 THEN 5  -- Lantai dasar biasanya ada ruang admin/lobby
        ELSE 10  -- Lantai atas biasanya full kamar
    END
FROM buildings b
CROSS JOIN generate_series(1, b.total_floors) AS floor_num
ON CONFLICT (building_id, floor_number) DO NOTHING;

-- LEGACY: Static room rates (DEPRECATED - using dynamic rates instead)
-- INSERT INTO room_rates (classification_id, rental_type_id, rate) VALUES
--     ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 350000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'perempuan'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 300000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 100000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'bulanan'), 500000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'VIP'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 150000),
--     ((SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'), 
--      (SELECT rental_type_id FROM rental_types WHERE name = 'harian'), 500000)
-- ON CONFLICT (classification_id, rental_type_id) DO NOTHING;

-- NOTE: All rates are now calculated dynamically using get_dynamic_rate() function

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
-- ENHANCED VIEWS FOR ROOM MANAGEMENT
-- ============================================================================

-- Enhanced room view with all building and floor information
CREATE OR REPLACE VIEW v_rooms_enhanced AS
SELECT 
    r.room_id,
    r.name,
    r.room_number,
    r.full_room_code,
    r.classification_id,
    r.capacity,
    r.description,
    r.is_available,
    r.created_at,
    r.updated_at,
    
    -- Building information
    b.building_id,
    b.building_code,
    b.building_name,
    b.gender_type as building_gender,
    
    -- Floor information
    f.floor_id,
    f.floor_number,
    f.floor_name,
    
    -- Classification information
    rc.name as classification_name,
    
    -- Stats
    (SELECT COUNT(*) FROM room_amenities ra WHERE ra.room_id = r.room_id) as amenity_count,
    (SELECT COUNT(*) FROM room_images ri WHERE ri.room_id = r.room_id) as image_count,
    (SELECT COUNT(*) FROM bookings bk WHERE bk.room_id = r.room_id AND bk.status = 'approved') as booking_count
    
FROM rooms r
LEFT JOIN buildings b ON r.building_id = b.building_id
LEFT JOIN building_floors f ON r.floor_id = f.floor_id
LEFT JOIN room_classifications rc ON r.classification_id = rc.classification_id
ORDER BY b.building_code, f.floor_number, r.room_number;

-- View for building statistics
CREATE OR REPLACE VIEW v_building_stats AS
SELECT 
    b.building_id,
    b.building_code,
    b.building_name,
    b.gender_type,
    b.total_floors,
    
    -- Room statistics
    COUNT(r.room_id) as total_rooms,
    COUNT(CASE WHEN r.is_available THEN 1 END) as available_rooms,
    COUNT(CASE WHEN NOT r.is_available THEN 1 END) as occupied_rooms,
    SUM(r.capacity) as total_capacity,
    
    -- Classification breakdown
    COUNT(CASE WHEN rc.name = 'perempuan' THEN 1 END) as female_rooms,
    COUNT(CASE WHEN rc.name = 'laki_laki' THEN 1 END) as male_rooms,
    COUNT(CASE WHEN rc.name = 'VIP' THEN 1 END) as vip_rooms,
    COUNT(CASE WHEN rc.name = 'ruang_rapat' THEN 1 END) as meeting_rooms
    
FROM buildings b
LEFT JOIN rooms r ON b.building_id = r.building_id
LEFT JOIN room_classifications rc ON r.classification_id = rc.classification_id
WHERE b.is_active = true
GROUP BY b.building_id, b.building_code, b.building_name, b.gender_type, b.total_floors
ORDER BY b.building_code;

-- View for floor statistics
CREATE OR REPLACE VIEW v_floor_stats AS
SELECT 
    f.floor_id,
    f.building_id,
    f.floor_number,
    f.floor_name,
    b.building_code,
    b.building_name,
    
    -- Room statistics for this floor
    COUNT(r.room_id) as total_rooms,
    COUNT(CASE WHEN r.is_available THEN 1 END) as available_rooms,
    SUM(r.capacity) as total_capacity,
    
    -- Update floor total_rooms if needed
    f.total_rooms as recorded_total_rooms
    
FROM building_floors f
JOIN buildings b ON f.building_id = b.building_id
LEFT JOIN rooms r ON f.floor_id = r.floor_id
GROUP BY f.floor_id, f.building_id, f.floor_number, f.floor_name, 
         b.building_code, b.building_name, f.total_rooms
ORDER BY b.building_code, f.floor_number;

-- ============================================================================
-- ENHANCED VIEWS FOR BACKWARDS COMPATIBILITY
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
-- ENHANCED VIEWS FOR ISSUE MANAGEMENT WITH DIRECT BYTE STORAGE
-- ============================================================================

-- Attachment count view for backward compatibility
CREATE OR REPLACE VIEW issue_attachment_summary AS
SELECT 
    i.issue_id,
    COUNT(ia.attachment_id) as attachment_count,
    COUNT(ia.attachment_id) > 0 as has_image_attachment,
    MAX(ia.uploaded_at) as last_attachment_date,
    array_agg(DISTINCT ia.attachment_type) FILTER (WHERE ia.attachment_type IS NOT NULL) as attachment_types,
    array_agg(DISTINCT ia.file_type) FILTER (WHERE ia.file_type IS NOT NULL) as file_types,
    SUM(ia.file_size_bytes) as total_attachment_size,
    COUNT(ia.attachment_id) FILTER (WHERE ia.is_primary = TRUE) as primary_attachments
FROM issues i
LEFT JOIN issue_attachments ia ON i.issue_id = ia.issue_id
GROUP BY i.issue_id;

-- Issue preview view with attachment info for instant preview
CREATE OR REPLACE VIEW issue_preview AS
SELECT 
    i.issue_id,
    i.booking_id,
    i.tenant_id,
    i.reported_by,
    i.description,
    i.status,
    i.priority,
    i.category,
    i.reported_at,
    i.resolved_at,
    i.assigned_to,
    
    -- Attachment summary for instant access
    COALESCE(ias.attachment_count, 0) as attachment_count,
    COALESCE(ias.has_image_attachment, false) as has_image_attachment,
    ias.attachment_types,
    ias.file_types,
    ias.total_attachment_size,
    
    -- Primary attachment for quick preview
    pa.attachment_id as primary_attachment_id,
    pa.filename as primary_filename,
    pa.file_type as primary_file_type,
    pa.mime_type as primary_mime_type,
    pa.image_width as primary_image_width,
    pa.image_height as primary_image_height,
    
    -- Reporter and assignee info
    u_reporter.full_name as reporter_name,
    u_reporter.email as reporter_email,
    u_assigned.full_name as assigned_name,
    u_assigned.email as assigned_email
    
FROM issues i
LEFT JOIN issue_attachment_summary ias ON i.issue_id = ias.issue_id
LEFT JOIN issue_attachments pa ON i.issue_id = pa.issue_id AND pa.is_primary = TRUE
LEFT JOIN users u_reporter ON i.reported_by = u_reporter.user_id
LEFT JOIN users u_assigned ON i.assigned_to = u_assigned.user_id;

-- ============================================================================
-- PERFORMANCE OPTIMIZATION FUNCTIONS
-- ============================================================================

COMMENT ON TABLE payments IS 'Unified payment tracking with support for manual and Midtrans payments';

-- ============================================================================
-- ENHANCED APPROVAL SYSTEM WITH ROLE-BASED ACCESS CONTROL (Duplicate - Safe Skip)
-- ============================================================================

-- Enhanced booking approvals with detailed tracking (SKIP - Already exists)
-- CREATE TABLE IF NOT EXISTS booking_approvals (
--     approval_id SERIAL PRIMARY KEY,
--     booking_id INTEGER NOT NULL REFERENCES bookings(booking_id) ON DELETE CASCADE,
--     approver_id INTEGER NOT NULL REFERENCES users(user_id),
--     approved_by_user_id INTEGER REFERENCES users(user_id), -- Alias for backward compatibility (nullable)
--     approved_by_role TEXT, -- Nullable - will be populated by trigger if needed
--     approved BOOLEAN NOT NULL, -- true = approved, false = rejected
--     approval_status BOOLEAN, -- Alias for backward compatibility (nullable)
--     comments TEXT,
--     approval_reason TEXT, -- Alias for backward compatibility
--     approval_notes TEXT, -- Alias for backward compatibility
--     approved_at TIMESTAMPTZ DEFAULT NOW(),
--     acted_at TIMESTAMPTZ DEFAULT NOW(), -- Alias for backward compatibility
--     created_at TIMESTAMPTZ DEFAULT NOW(),
--     UNIQUE(booking_id) -- Only one approval record per booking
-- );

-- Create trigger for booking approval column synchronization (SKIP - Already exists)
-- CREATE TRIGGER sync_booking_approval_backward_compatibility
--     BEFORE INSERT OR UPDATE ON booking_approvals
--     FOR EACH ROW 
--     EXECUTE FUNCTION sync_booking_approval_compatibility_columns();

-- Role-based audit log for all approval actions (SKIP - Already exists)
-- CREATE TABLE approval_audit_log (
--     log_id SERIAL PRIMARY KEY,
--     entity_type TEXT NOT NULL CHECK (entity_type IN ('booking', 'payment', 'document')),
--     entity_id INTEGER NOT NULL,
--     action_type TEXT NOT NULL CHECK (action_type IN ('approve', 'reject', 'review')),
--     performed_by_user_id INTEGER NOT NULL REFERENCES users(user_id),
--     performed_by_role TEXT NOT NULL,
--     old_status TEXT,
--     new_status TEXT,
--     reason TEXT,
--     notes TEXT,
--     ip_address INET,
--     user_agent TEXT,
--     performed_at TIMESTAMPTZ DEFAULT NOW()
-- );

-- ============================================================================
-- UPDATED CORE TABLES WITH APPROVAL REFERENCES
-- ============================================================================

-- Update bookings table to reference approval
DO $$ 
BEGIN
    -- Add approved_by_user_id if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'bookings' AND column_name = 'approved_by_user_id') THEN
        ALTER TABLE bookings ADD COLUMN approved_by_user_id INTEGER REFERENCES users(user_id);
    END IF;
    
    -- Add approved_by_role if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'bookings' AND column_name = 'approved_by_role') THEN
        ALTER TABLE bookings ADD COLUMN approved_by_role TEXT;
    END IF;
    
    -- Add approved_at if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'bookings' AND column_name = 'approved_at') THEN
        ALTER TABLE bookings ADD COLUMN approved_at TIMESTAMPTZ;
    END IF;
    
    -- Add approval_notes if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'bookings' AND column_name = 'approval_notes') THEN
        ALTER TABLE bookings ADD COLUMN approval_notes TEXT;
    END IF;
END $$;

-- Update payments table to reference verification
DO $$ 
BEGIN
    -- Add verified_by_user_id if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'payments' AND column_name = 'verified_by_user_id') THEN
        ALTER TABLE payments ADD COLUMN verified_by_user_id INTEGER REFERENCES users(user_id);
    END IF;
    
    -- Add verified_by_role if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'payments' AND column_name = 'verified_by_role') THEN
        ALTER TABLE payments ADD COLUMN verified_by_role TEXT;
    END IF;
    
    -- verified_at already exists, skip adding it
    
    -- Add verification_notes if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'payments' AND column_name = 'verification_notes') THEN
        ALTER TABLE payments ADD COLUMN verification_notes TEXT;
    END IF;
END $$;

-- Update tenant_documents table to reference review
DO $$ 
BEGIN
    -- Add reviewed_by_user_id if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tenant_documents' AND column_name = 'reviewed_by_user_id') THEN
        ALTER TABLE tenant_documents ADD COLUMN reviewed_by_user_id INTEGER REFERENCES users(user_id);
    END IF;
    
    -- Add reviewed_by_role if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tenant_documents' AND column_name = 'reviewed_by_role') THEN
        ALTER TABLE tenant_documents ADD COLUMN reviewed_by_role TEXT;
    END IF;
    
    -- Add reviewed_at if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tenant_documents' AND column_name = 'reviewed_at') THEN
        ALTER TABLE tenant_documents ADD COLUMN reviewed_at TIMESTAMPTZ;
    END IF;
    
    -- Add review_notes if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'tenant_documents' AND column_name = 'review_notes') THEN
        ALTER TABLE tenant_documents ADD COLUMN review_notes TEXT;
    END IF;
END $$;

-- ============================================================================
-- ROLE-BASED ACCESS CONTROL INDEXES
-- ============================================================================

-- Approval tracking indexes (on main tables, not separate approval tables)
CREATE INDEX IF NOT EXISTS idx_bookings_approved_by_user_role ON bookings(approved_by_user_id, approved_by_role);
CREATE INDEX IF NOT EXISTS idx_payments_verified_by_user_role ON payments(verified_by_user_id, verified_by_role);
CREATE INDEX IF NOT EXISTS idx_documents_reviewed_by_user_role ON tenant_documents(reviewed_by_user_id, reviewed_by_role);

-- Status and approval indexes on main tables
CREATE INDEX IF NOT EXISTS idx_bookings_status_approval ON bookings(status, approved_by_role);
CREATE INDEX IF NOT EXISTS idx_payments_status_verification ON payments(status, verified_by_role);
CREATE INDEX IF NOT EXISTS idx_documents_status_review ON tenant_documents(status, reviewed_by_role);

-- ============================================================================
-- ROLE-BASED SECURITY FUNCTIONS
-- ============================================================================

-- Function to log approval actions
CREATE OR REPLACE FUNCTION log_approval_action(
    p_entity_type TEXT,
    p_entity_id INTEGER,
    p_action_type TEXT,
    p_user_id INTEGER,
    p_user_role TEXT,
    p_old_status TEXT,
    p_new_status TEXT,
    p_reason TEXT DEFAULT NULL,
    p_notes TEXT DEFAULT NULL,
    p_ip_address INET DEFAULT NULL,
    p_user_agent TEXT DEFAULT NULL
) RETURNS VOID AS $$
BEGIN
    INSERT INTO approval_audit_log (
        entity_type, entity_id, action_type, 
        performed_by_user_id, performed_by_role,
        old_status, new_status, reason, notes,
        ip_address, user_agent
    ) VALUES (
        p_entity_type, p_entity_id, p_action_type,
        p_user_id, p_user_role,
        p_old_status, p_new_status, p_reason, p_notes,
        p_ip_address, p_user_agent
    );
END;
$$ LANGUAGE plpgsql;

-- Function to check if user can approve entity type
CREATE OR REPLACE FUNCTION can_user_approve(
    p_user_role TEXT,
    p_entity_type TEXT
) RETURNS BOOLEAN AS $$
BEGIN
    -- Only wakil_direktorat and super_admin can approve
    IF p_user_role IN ('wakil_direktorat', 'super_admin') THEN
        RETURN TRUE;
    END IF;
    
    -- All other roles (including admin) cannot approve
    RETURN FALSE;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- TRIGGERS FOR AUTOMATIC AUDIT LOGGING
-- ============================================================================

-- Trigger function for booking status changes
CREATE OR REPLACE FUNCTION trigger_booking_approval_audit() RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status != OLD.status AND NEW.approved_by_user_id IS NOT NULL THEN
        PERFORM log_approval_action(
            'booking', 
            NEW.booking_id,
            CASE WHEN NEW.status = 'approved' THEN 'approve' ELSE 'reject' END,
            NEW.approved_by_user_id,
            NEW.approved_by_role::TEXT,
            OLD.status::TEXT,
            NEW.status::TEXT,
            NULL,
            NEW.approval_notes,
            NULL,
            NULL
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for booking approvals
CREATE TRIGGER booking_approval_audit_trigger
    AFTER UPDATE ON bookings
    FOR EACH ROW
    EXECUTE FUNCTION trigger_booking_approval_audit();

-- Similar triggers for payments and documents would go here...

-- ============================================================================
-- ROLE-BASED VIEW PERMISSIONS
-- ============================================================================

-- View for wakil_direktorat approval dashboard
CREATE OR REPLACE VIEW wakil_direktorat_approval_dashboard AS
SELECT 
    'booking' as entity_type,
    b.booking_id as entity_id,
    u.full_name as tenant_name,
    r.name as room_number,
    b.status::text as status,
    b.created_at,
    b.check_in,
    b.check_out,
    b.approved_by_role::text as approved_by_role,
    CASE WHEN b.status = 'pending' THEN TRUE ELSE FALSE END as needs_approval
FROM bookings b
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
JOIN rooms r ON b.room_id = r.room_id
WHERE b.status IN ('pending', 'approved', 'rejected')

UNION ALL

SELECT 
    'payment' as entity_type,
    p.payment_id as entity_id,
    u.full_name as tenant_name,
    CONCAT('Payment #', p.payment_id) as room_number,
    p.status::text as status,
    p.created_at,
    NULL as check_in,
    NULL as check_out,
    p.verified_by_role::text as approved_by_role,
    CASE WHEN p.status = 'pending' THEN TRUE ELSE FALSE END as needs_approval
FROM payments p
JOIN invoices i ON p.invoice_id = i.invoice_id
JOIN bookings b ON i.booking_id = b.booking_id
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
WHERE p.payment_method = 'manual' AND p.status IN ('pending', 'verified', 'failed')

UNION ALL

SELECT 
    'document' as entity_type,
    d.doc_id as entity_id,
    u.full_name as tenant_name,
    dt.name as room_number,
    d.status::text as status,
    d.created_at,
    NULL as check_in,
    NULL as check_out,
    d.reviewed_by_role::text as approved_by_role,
    CASE WHEN d.status = 'pending' THEN TRUE ELSE FALSE END as needs_approval
FROM tenant_documents d
JOIN tenants t ON d.tenant_id = t.tenant_id
JOIN users u ON t.user_id = u.user_id
JOIN document_types dt ON d.doc_type_id = dt.doc_type_id
WHERE d.status IN ('pending', 'approved', 'rejected');

-- ============================================================================
-- ENHANCED ISSUE ANALYTICS AND PERFORMANCE VIEWS
-- ============================================================================

-- Comprehensive issue metrics view
CREATE VIEW issue_analytics AS
SELECT 
    i.issue_id,
    i.priority,
    i.category,
    i.status,
    i.reported_at,
    i.resolved_at,
    i.estimated_resolution_hours,
    i.actual_resolution_hours,
    i.tenant_satisfaction_rating,
    
    -- Performance metrics
    CASE 
        WHEN i.resolved_at IS NOT NULL THEN 
            EXTRACT(EPOCH FROM (i.resolved_at - i.reported_at))/3600
        ELSE 
            EXTRACT(EPOCH FROM (NOW() - i.reported_at))/3600
    END as actual_hours_elapsed,
    
    -- Progress indicators
    CASE 
        WHEN i.status = 'closed' THEN 100
        WHEN i.status = 'resolved' THEN 90
        WHEN i.status = 'in_progress' THEN 50
        ELSE 10
    END as status_progress_percentage,
    
    -- Attachment metrics
    (SELECT COUNT(*) FROM issue_attachments WHERE issue_id = i.issue_id) as attachment_count,
    (SELECT COUNT(*) FROM issue_attachments WHERE issue_id = i.issue_id AND attachment_type = 'before') as before_images_count,
    (SELECT COUNT(*) FROM issue_attachments WHERE issue_id = i.issue_id AND attachment_type = 'after') as after_images_count,
    (SELECT COUNT(*) FROM issue_attachments WHERE issue_id = i.issue_id AND attachment_type = 'progress') as progress_images_count,
    
    -- Communication metrics
    (SELECT COUNT(*) FROM issue_comments WHERE issue_id = i.issue_id) as comment_count,
    (SELECT COUNT(*) FROM issue_status_history WHERE issue_id = i.issue_id) as status_change_count,
    
    -- Team metrics
    u_reporter.full_name as reporter_name,
    u_assigned.full_name as assigned_to_name,
    u_verifier.full_name as verifier_name,
    
    -- Quality metrics
    CASE 
        WHEN i.actual_resolution_hours IS NOT NULL AND i.estimated_resolution_hours IS NOT NULL THEN
            ((i.estimated_resolution_hours::FLOAT - i.actual_resolution_hours::FLOAT) / i.estimated_resolution_hours::FLOAT) * 100
        ELSE NULL
    END as estimation_accuracy_percentage

FROM issues i
LEFT JOIN users u_reporter ON i.reported_by = u_reporter.user_id
LEFT JOIN users u_assigned ON i.assigned_to = u_assigned.user_id
LEFT JOIN users u_verifier ON i.completion_verified_by = u_verifier.user_id;

-- Performance dashboard view
CREATE VIEW issue_performance_dashboard AS
SELECT 
    COUNT(*) as total_issues,
    COUNT(*) FILTER (WHERE status = 'open') as open_issues,
    COUNT(*) FILTER (WHERE status = 'in_progress') as in_progress_issues,
    COUNT(*) FILTER (WHERE status = 'resolved') as resolved_issues,
    COUNT(*) FILTER (WHERE status = 'closed') as closed_issues,
    
    -- Resolution time metrics
    AVG(actual_resolution_hours) FILTER (WHERE status IN ('resolved', 'closed')) as avg_resolution_hours,
    PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY actual_resolution_hours) FILTER (WHERE status IN ('resolved', 'closed')) as median_resolution_hours,
    
    -- Quality metrics
    AVG(tenant_satisfaction_rating) FILTER (WHERE tenant_satisfaction_rating IS NOT NULL) as avg_satisfaction,
    COUNT(*) FILTER (WHERE tenant_satisfaction_rating >= 4) * 100.0 / NULLIF(COUNT(*) FILTER (WHERE tenant_satisfaction_rating IS NOT NULL), 0) as satisfaction_percentage,
    
    -- Efficiency metrics
    AVG(
        CASE 
            WHEN estimated_resolution_hours IS NOT NULL AND actual_resolution_hours IS NOT NULL THEN
                ABS(estimated_resolution_hours - actual_resolution_hours)
        END
    ) as avg_estimation_error_hours,
    
    -- Recent activity
    COUNT(*) FILTER (WHERE reported_at >= NOW() - INTERVAL '7 days') as issues_this_week,
    COUNT(*) FILTER (WHERE resolved_at >= NOW() - INTERVAL '7 days') as resolved_this_week
FROM issues;

-- ============================================================================
-- ENHANCED ISSUE MANAGEMENT INDEXES FOR PERFORMANCE
-- ============================================================================

-- Core performance indexes
CREATE INDEX idx_issues_status_priority ON issues(status, priority);
CREATE INDEX idx_issues_assigned_status ON issues(assigned_to, status) WHERE assigned_to IS NOT NULL;
CREATE INDEX idx_issues_category_status ON issues(category, status) WHERE category IS NOT NULL;
CREATE INDEX idx_issues_reported_at_desc ON issues(reported_at DESC);
CREATE INDEX idx_issues_tenant_booking ON issues(tenant_id, booking_id);

-- Attachment indexes
CREATE INDEX idx_issue_attachments_issue_type ON issue_attachments(issue_id, attachment_type);
CREATE INDEX idx_issue_attachments_upload_date ON issue_attachments(uploaded_at DESC);
CREATE INDEX idx_issue_attachments_composite_primary ON issue_attachments(issue_id, is_primary) WHERE is_primary = TRUE;

-- Status history indexes
CREATE INDEX idx_issue_status_history_issue_date ON issue_status_history(issue_id, changed_at DESC);
CREATE INDEX idx_issue_status_history_changed_by ON issue_status_history(changed_by);

-- Comments indexes
CREATE INDEX idx_issue_comments_issue_date ON issue_comments(issue_id, commented_at DESC);
CREATE INDEX idx_issue_comments_author ON issue_comments(commented_by);
CREATE INDEX idx_issue_comments_parent ON issue_comments(parent_comment_id) WHERE parent_comment_id IS NOT NULL;

-- Function to update issue resolution times
CREATE OR REPLACE FUNCTION update_issue_resolution_time()
RETURNS TRIGGER AS $$
BEGIN
    -- When status changes to resolved or closed, set resolved_at if not set
    IF NEW.status IN ('resolved', 'closed') AND OLD.status NOT IN ('resolved', 'closed') THEN
        IF NEW.resolved_at IS NULL THEN
            NEW.resolved_at = NOW();
        END IF;
        
        -- Calculate actual resolution hours
        NEW.actual_resolution_hours = EXTRACT(EPOCH FROM (NEW.resolved_at - NEW.reported_at))/3600;
    END IF;
    
    -- When status changes back to open/in_progress, clear resolved_at
    IF NEW.status IN ('open', 'in_progress') AND OLD.status IN ('resolved', 'closed') THEN
        NEW.resolved_at = NULL;
        NEW.actual_resolution_hours = NULL;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for resolution time updates (SAFE - handles timing calculations)
-- This trigger automatically manages resolved_at timestamps and calculates resolution hours
-- It does NOT interfere with status history creation (handled by repository method)
CREATE TRIGGER trigger_issue_resolution_time
    BEFORE UPDATE ON issues
    FOR EACH ROW
    EXECUTE FUNCTION update_issue_resolution_time();

-- ============================================================================
-- SAMPLE DATA FOR ROLE TESTING
-- ============================================================================

-- Insert role data
INSERT INTO roles (name) VALUES 
    ('admin'),
    ('penyewa'), 
    ('super_admin'),
    ('wakil_direktorat')
ON CONFLICT (name) DO NOTHING;

-- Sample admin users for testing
INSERT INTO users (full_name, email, password_hash, role_id) VALUES
    ('Super Admin', 'superadmin@rusunawa.com', '$2a$10$hash', (SELECT role_id FROM roles WHERE name = 'super_admin')),
    ('Wakil Direktorat', 'wakil@rusunawa.com', '$2a$10$hash', (SELECT role_id FROM roles WHERE name = 'wakil_direktorat')),
    ('Admin Manager', 'admin@rusunawa.com', '$2a$10$hash', (SELECT role_id FROM roles WHERE name = 'admin'))
ON CONFLICT (email) DO NOTHING;

-- ============================================================================
-- SAMPLE DATA FOR DYNAMIC RATE SYSTEM
-- ============================================================================

-- Insert tenant types
INSERT INTO tenant_types (type_id, name) VALUES 
    (1, 'mahasiswa'),
    (2, 'non_mahasiswa')
ON CONFLICT (type_id) DO NOTHING;

-- Insert room classifications (gender-based only)
INSERT INTO room_classifications (classification_id, name) VALUES 
    (1, 'perempuan'),
    (2, 'laki_laki'),
    (3, 'VIP'),
    (4, 'ruang_rapat')
ON CONFLICT (name) DO NOTHING;

-- Insert rental types
INSERT INTO rental_types (rental_type_id, name) VALUES 
    (1, 'harian'),
    (2, 'bulanan')
ON CONFLICT (name) DO NOTHING;

-- Set default capacity to 4 for any future room inserts
ALTER TABLE rooms ALTER COLUMN capacity SET DEFAULT 4;

-- Set NOT NULL constraint (since we're not inserting any sample data)
ALTER TABLE rooms ALTER COLUMN capacity SET NOT NULL;