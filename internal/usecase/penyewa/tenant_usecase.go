package usecase

import (
	"context"
	"errors"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"golang.org/x/crypto/bcrypt"
)

type TenantUsecase struct {
	tenantRepo *tenantRepo.TenantRepository
}

func NewTenantUsecase(tenantRepo *tenantRepo.TenantRepository) *TenantUsecase {
	return &TenantUsecase{
		tenantRepo: tenantRepo,
	}
}

// GetTenant retrieves a tenant by ID
func (u *TenantUsecase) GetTenant(ctx context.Context, id string) (*entity.Tenant, error) {
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}
	return tenant, nil
}

// GetTenants retrieves a list of tenants with pagination
func (u *TenantUsecase) GetTenants(ctx context.Context, page, limit int) ([]*entity.Tenant, int, error) {
	return u.tenantRepo.List(ctx, page, limit)
}

// UpdateTenant updates tenant information
func (u *TenantUsecase) UpdateTenant(ctx context.Context, id, name, email, password, phone, address, tenantType, gender, nim string) (*entity.Tenant, error) {
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Update fields if provided
	if name != "" {
		tenant.Name = name
	}

	if email != "" && email != tenant.Email {
		// Check if new email is already in use by another tenant
		existingTenant, err := u.tenantRepo.GetByEmail(ctx, email)
		if err == nil && existingTenant != nil && existingTenant.ID != id {
			return nil, errors.New("email already in use")
		}
		tenant.Email = email
	}

	if phone != "" {
		tenant.Phone = phone
	}

	if address != "" {
		tenant.Address = address
	}

	// Update tenant type and validate NIM requirements
	if tenantType != "" {
		// Validate tenant type and NIM
		updatedType := tenantType
		updatedNim := nim
		if nim == "" {
			updatedNim = tenant.NIM // Use existing NIM if not provided
		}

		if (updatedType == "mahasiswa_putri" || updatedType == "mahasiswa_putra") && updatedNim == "" {
			return nil, errors.New("student tenants must provide a valid NIM (student ID)")
		}
		if updatedType == "non_mahasiswa" {
			updatedNim = "" // Clear NIM for non-students
		}

		tenant.TenantType = updatedType
		tenant.NIM = updatedNim
	} else if nim != "" {
		// If only NIM is being updated, validate against existing tenant type
		if tenant.TenantType == "mahasiswa_putri" || tenant.TenantType == "mahasiswa_putra" {
			tenant.NIM = nim
		} else {
			return nil, errors.New("non-student tenants should not provide a NIM")
		}
	}

	if gender != "" {
		tenant.Gender = gender
	}

	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		tenant.Password = string(hashedPassword)
	}

	if err := u.tenantRepo.Update(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// DeleteTenant removes a tenant
func (u *TenantUsecase) DeleteTenant(ctx context.Context, id string) error {
	// Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return errors.New("tenant not found")
	}

	return u.tenantRepo.Delete(ctx, id)
}
