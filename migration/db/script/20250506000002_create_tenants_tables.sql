-- Create tenants table
CREATE TABLE IF NOT EXISTS tenants (
  id VARCHAR(36) NOT NULL,
  email VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  password VARCHAR(255) NOT NULL,
  phone VARCHAR(20),
  address TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id)
);

CREATE UNIQUE INDEX tenant_email_unique ON tenants (email);

-- Create tenant_password_resets table
CREATE TABLE IF NOT EXISTS tenant_password_resets (
  id SERIAL PRIMARY KEY,
  tenant_id VARCHAR(36) NOT NULL,
  token VARCHAR(255) NOT NULL,
  expires_at TIMESTAMP NOT NULL,
  used BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT tenant_password_resets_tenant_id_foreign FOREIGN KEY (tenant_id) REFERENCES tenants (id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX tenant_token_unique ON tenant_password_resets (token);
CREATE INDEX tenant_password_resets_tenant_id_idx ON tenant_password_resets (tenant_id);

-- Migration down
-- DROP TABLE IF EXISTS tenant_password_resets;
-- DROP TABLE IF EXISTS tenants;
