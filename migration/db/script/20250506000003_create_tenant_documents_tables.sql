-- Create tenant_documents table
CREATE TABLE IF NOT EXISTS tenant_documents (
  id VARCHAR(36) NOT NULL,
  tenant_id VARCHAR(36) NOT NULL,
  file_name VARCHAR(255) NOT NULL,
  file_type VARCHAR(100) NOT NULL,
  document_type VARCHAR(50) NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  content BYTEA NULL, -- For small documents
  document_url VARCHAR(255) NULL, -- For large documents stored externally
  notes TEXT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  CONSTRAINT tenant_documents_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES tenants (id) ON DELETE CASCADE
);

CREATE INDEX tenant_documents_tenant_id_idx ON tenant_documents (tenant_id);
CREATE INDEX tenant_documents_status_idx ON tenant_documents (status);

-- Create tenant_policy_agreements table
CREATE TABLE IF NOT EXISTS tenant_policy_agreements (
  id VARCHAR(36) NOT NULL,
  tenant_id VARCHAR(36) NOT NULL,
  policy_id VARCHAR(36) NOT NULL,
  policy_name VARCHAR(255) NOT NULL,
  policy_version VARCHAR(20) NOT NULL,
  signed BOOLEAN NOT NULL DEFAULT FALSE,
  signed_at TIMESTAMP NULL,
  expires_at TIMESTAMP NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  CONSTRAINT tenant_policy_agreements_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES tenants (id) ON DELETE CASCADE
);

CREATE INDEX tenant_policy_tenant_id_idx ON tenant_policy_agreements (tenant_id);
CREATE UNIQUE INDEX tenant_policy_version_unique ON tenant_policy_agreements (tenant_id, policy_id, policy_version);

-- Create policies table
CREATE TABLE IF NOT EXISTS policies (
  id VARCHAR(36) NOT NULL,
  name VARCHAR(255) NOT NULL,
  version VARCHAR(20) NOT NULL,
  content TEXT NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  requires_signing BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
);

CREATE UNIQUE INDEX policy_version_unique ON policies (name, version);

-- Migration down
-- DROP TABLE IF EXISTS tenant_policy_agreements;
-- DROP TABLE IF EXISTS tenant_documents;
-- DROP TABLE IF EXISTS policies;
