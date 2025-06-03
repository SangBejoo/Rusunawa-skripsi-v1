# Tenant Type Simplification Guide

## Overview

This document outlines the changes made to simplify the tenant types in the Rusunawa system from three categories (mahasiswa_putri, mahasiswa_putra, non_mahasiswa) to just two (mahasiswa, non_mahasiswa).

## Database Changes

1. The `tenant_types` table has been updated to have only two types:
   - `mahasiswa` (type_id = 1)
   - `non_mahasiswa` (type_id = 2)

2. All existing records have been updated:
   - All records with type_id = 1 or 2 (previously mahasiswa_putri or mahasiswa_putra) are now type_id = 1 (mahasiswa)
   - All records with type_id = 3 (non_mahasiswa) are now type_id = 2 (non_mahasiswa)

## Code Changes

The following files were updated to handle the new tenant type system:

### Entity and Repository Layer
- `entity/penyewa.go`: Updated ToProto and FromProto methods
- `usecase/penyewa/tenant_usecase.go`: Updated NIM validation
- `handler/penyewa/tenant_handler.go`: Updated tenant type mapping

### Frontend
- `web/src/utils/stringUtils.js`: Updated tenant type conversion
- `web/src/tenant/pages/auth/Register.jsx`: Simplified registration process
- `web/src/pages/dashboard/Tenants/EditTenant.jsx`: Updated dropdown options
- `web/src/pages/dashboard/Tenants/TenantsList.jsx`: Updated filter and display
- `web/src/pages/dashboard/Tenants/components/TenantDetailsPanel.jsx`: Updated display
- `web/src/tenant/pages/profile/Profile.jsx`: Updated display
- `web/src/tenant/components/layout/Footer.jsx`: Updated links
- `web/src/pages/dashboard/Users/TenantList.jsx`: Updated filter and display

## Migration Scripts

Two migration scripts were created:
1. `20250601000001_simplify_tenant_types.sql`: Updates the tenant_types table structure
2. `20250601000002_update_existing_tenant_data.sql`: Updates existing tenant records

## How to Apply the Changes

1. Run the PowerShell script `migrate-tenant-types.ps1` for guidance
2. Execute the migration scripts on your database
3. Deploy the updated application code

## Additional Notes

- The gender field is still maintained for demographic purposes
- NIM is now required for all tenants with tenant_type = 'mahasiswa'
- Any new code should use the simplified tenant type system
