-- Test Data Setup for RBAC Validation
-- Creates sample bookings, payments, and documents for testing approval permissions

-- Ensure we have a test tenant
INSERT INTO tenants (user_id, tenant_type, full_name, email, phone_number, emergency_contact, status) 
VALUES (1, 'individual', 'Test Tenant', 'test.tenant@example.com', '081234567890', '081234567891', 'active')
ON CONFLICT (email) DO NOTHING;

-- Get the tenant_id for our test tenant
DO $$
DECLARE
    test_tenant_id INT;
    test_room_id INT;
    test_booking_id INT;
    test_payment_id INT;
    test_document_id INT;
    test_invoice_id INT;
BEGIN
    -- Get test tenant ID
    SELECT tenant_id INTO test_tenant_id FROM tenants WHERE email = 'test.tenant@example.com' LIMIT 1;
    
    -- Ensure we have a test room
    INSERT INTO rooms (building_id, room_number, room_type, capacity, monthly_rent, status, description, facilities)
    VALUES (1, 'TEST-101', 'standard', 2, 1500000.00, 'available', 'Test room for RBAC validation', '{"wifi": true, "ac": true}')
    ON CONFLICT (building_id, room_number) DO UPDATE SET description = 'Test room for RBAC validation';
    
    -- Get the room_id
    SELECT room_id INTO test_room_id FROM rooms WHERE room_number = 'TEST-101' AND building_id = 1 LIMIT 1;
    
    -- Create test booking
    INSERT INTO bookings (tenant_id, room_id, check_in_date, check_out_date, total_amount, status, booking_type, special_requests)
    VALUES (test_tenant_id, test_room_id, NOW() + INTERVAL '1 day', NOW() + INTERVAL '31 days', 1500000.00, 'pending', 'monthly', 'RBAC test booking')
    ON CONFLICT DO NOTHING
    RETURNING booking_id INTO test_booking_id;
    
    -- If booking already exists, get its ID
    IF test_booking_id IS NULL THEN
        SELECT booking_id INTO test_booking_id FROM bookings WHERE tenant_id = test_tenant_id AND room_id = test_room_id LIMIT 1;
    END IF;
    
    -- Create test invoice
    INSERT INTO invoices (tenant_id, booking_id, invoice_number, amount, due_date, status, invoice_type)
    VALUES (test_tenant_id, test_booking_id, 'INV-RBAC-' || EXTRACT(EPOCH FROM NOW())::TEXT, 1500000.00, NOW() + INTERVAL '7 days', 'pending', 'rent')
    ON CONFLICT (invoice_number) DO NOTHING
    RETURNING invoice_id INTO test_invoice_id;
    
    -- If invoice already exists, get its ID
    IF test_invoice_id IS NULL THEN
        SELECT invoice_id INTO test_invoice_id FROM invoices WHERE tenant_id = test_tenant_id AND booking_id = test_booking_id LIMIT 1;
    END IF;
    
    -- Create test payment
    INSERT INTO payments (booking_id, tenant_id, invoice_id, amount, status, payment_method, notes)
    VALUES (test_booking_id, test_tenant_id, test_invoice_id, 1500000.00, 'pending', 'bank_transfer', 'RBAC test payment')
    ON CONFLICT DO NOTHING
    RETURNING payment_id INTO test_payment_id;
    
    -- If payment already exists, get its ID
    IF test_payment_id IS NULL THEN
        SELECT payment_id INTO test_payment_id FROM payments WHERE tenant_id = test_tenant_id AND booking_id = test_booking_id LIMIT 1;
    END IF;
    
    -- Create test document
    INSERT INTO tenant_documents (tenant_id, document_type, file_path, original_filename, file_size, status, uploaded_by)
    VALUES (test_tenant_id, 'ktp', '/storage/test_ktp.jpg', 'test_ktp.jpg', 1024, 'pending', test_tenant_id)
    ON CONFLICT DO NOTHING
    RETURNING document_id INTO test_document_id;
    
    -- If document already exists, get its ID
    IF test_document_id IS NULL THEN
        SELECT document_id INTO test_document_id FROM tenant_documents WHERE tenant_id = test_tenant_id AND document_type = 'ktp' LIMIT 1;
    END IF;
    
    -- Create additional test documents for batch testing
    INSERT INTO tenant_documents (tenant_id, document_type, file_path, original_filename, file_size, status, uploaded_by)
    VALUES 
        (test_tenant_id, 'kk', '/storage/test_kk.jpg', 'test_kk.jpg', 1024, 'pending', test_tenant_id),
        (test_tenant_id, 'slip_gaji', '/storage/test_slip.jpg', 'test_slip.jpg', 1024, 'pending', test_tenant_id)
    ON CONFLICT DO NOTHING;
    
    RAISE NOTICE 'Test data created successfully:';
    RAISE NOTICE 'Tenant ID: %', test_tenant_id;
    RAISE NOTICE 'Room ID: %', test_room_id;
    RAISE NOTICE 'Booking ID: %', test_booking_id;
    RAISE NOTICE 'Payment ID: %', test_payment_id;
    RAISE NOTICE 'Document ID: %', test_document_id;
END $$;

-- Display summary of test data
SELECT 'RBAC Test Data Summary' as info;

SELECT 
    'Users' as category,
    u.user_id,
    u.email,
    u.full_name,
    r.name as role
FROM users u 
JOIN roles r ON u.role_id = r.role_id 
WHERE r.name IN ('admin', 'wakil_direktorat', 'super_admin')
ORDER BY r.name;

SELECT 
    'Test Bookings' as category,
    b.booking_id,
    b.status,
    t.email as tenant_email,
    r.room_number
FROM bookings b
JOIN tenants t ON b.tenant_id = t.tenant_id
JOIN rooms r ON b.room_id = r.room_id
WHERE t.email = 'test.tenant@example.com';

SELECT 
    'Test Payments' as category,
    p.payment_id,
    p.status,
    p.amount,
    t.email as tenant_email
FROM payments p
JOIN tenants t ON p.tenant_id = t.tenant_id
WHERE t.email = 'test.tenant@example.com';

SELECT 
    'Test Documents' as category,
    d.document_id,
    d.document_type,
    d.status,
    t.email as tenant_email
FROM tenant_documents d
JOIN tenants t ON d.tenant_id = t.tenant_id
WHERE t.email = 'test.tenant@example.com';
