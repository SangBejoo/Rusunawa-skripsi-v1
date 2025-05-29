package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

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
func (u *TenantUsecase) UpdateTenant(ctx context.Context, id, name, email, password, phone, address, tenantType, gender string, _ string) (*entity.Tenant, error) {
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

	// Update tenant type and handle NIM requirements
	if tenantType != "" {
		tenant.TenantType = tenantType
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

// UpdateTenantLocation updates a tenant's home location coordinates and calculates distance to campus
func (u *TenantUsecase) UpdateTenantLocation(ctx context.Context, id string, latitude, longitude float64) (*entity.Tenant, error) {
	// Verify tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Update the location in the repository - this will calculate and store the distance
	err = u.tenantRepo.UpdateTenantLocation(ctx, id, latitude, longitude)
	if err != nil {
		return nil, fmt.Errorf("failed to update location: %v", err)
	}

	// Check if tenant is a student type
	if tenant.TenantType == "mahasiswa_putri" || tenant.TenantType == "mahasiswa_putra" {
		// Trigger qualification calculation if tenant is a student
		tenantID, _ := strconv.Atoi(id)

		// Calculate qualification score asynchronously
		go func() {
			qualCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			// Use the tenantRepo directly instead of creating a new repository instance
			qualificationRepo := tenantRepo.NewQualificationRepository(u.tenantRepo.GetDB())
			_, err := qualificationRepo.CalculateQualificationScore(qualCtx, tenantID)
			if err != nil {
				log.Printf("Error calculating qualification score: %v", err)
			}
		}()
	}

	// Get the updated tenant with new location data
	updatedTenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return updatedTenant, nil
}

// UpdateTenantNIM updates a tenant's student ID (NIM)
func (u *TenantUsecase) UpdateTenantNIM(ctx context.Context, id string, nim string) (*entity.Tenant, error) {
	// Verify tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Verify this is a student tenant
	if tenant.TenantType != "mahasiswa_putri" && tenant.TenantType != "mahasiswa_putra" {
		return nil, errors.New("NIM can only be set for student tenants")
	}

	// Update the NIM
	err = u.tenantRepo.UpdateTenantNIM(ctx, id, nim)
	if err != nil {
		return nil, fmt.Errorf("failed to update NIM: %v", err)
	}

	// Get the updated tenant
	updatedTenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return updatedTenant, nil
}
