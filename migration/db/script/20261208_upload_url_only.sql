-- URL-only upload storage: bytes columns are deprecated and no longer written.
-- Existing rows: backfill file_url/image_url from content where possible, or clear.
-- 1. tenant_documents (docs): file_url already exists; drop content usage.
ALTER TABLE tenant_documents DROP COLUMN IF EXISTS content;

-- 2. room_images: image_data BYTEA NOT NULL -> image_url TEXT NOT NULL.
-- New installs (OPTIMIZED_SCHEMA) must use this shape; existing envs migrate:
ALTER TABLE room_images DROP COLUMN IF EXISTS image_data;
ALTER TABLE room_images ADD COLUMN IF NOT EXISTS image_url TEXT NOT NULL DEFAULT '';

-- 3. issue_attachments: content/thumbnail BYTEA -> file_url TEXT.
ALTER TABLE issue_attachments DROP COLUMN IF EXISTS content;
ALTER TABLE issue_attachments DROP COLUMN IF EXISTS thumbnail;
ALTER TABLE issue_attachments ADD COLUMN IF NOT EXISTS file_url TEXT;

-- 4. issue_images (legacy): drop byte column; image_file_url on issues carries the URL.
ALTER TABLE issue_images DROP COLUMN IF EXISTS image_content;

-- 5. payment_proofs: image_content BYTEA NOT NULL -> file_url already exists.
ALTER TABLE payment_proofs DROP COLUMN IF EXISTS image_content;
ALTER TABLE payment_proofs DROP COLUMN IF EXISTS base64_thumbnail;

-- 6. invoices: SQL uses total_amount only; drop dead alias columns.
ALTER TABLE invoices DROP COLUMN IF EXISTS amount;
ALTER TABLE invoices DROP COLUMN IF EXISTS issued_at;
ALTER TABLE invoices DROP COLUMN IF EXISTS paid_at;
DROP TRIGGER IF EXISTS sync_invoice_backward_compatibility ON invoices;
DROP FUNCTION IF EXISTS sync_invoice_compatibility_columns();
