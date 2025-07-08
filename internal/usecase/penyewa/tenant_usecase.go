package usecase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/SangBejoo/Rusunawa/internal/entity"
	bookingRepo "github.com/SangBejoo/Rusunawa/internal/repository/booking"
	documentRepo "github.com/SangBejoo/Rusunawa/internal/repository/document"
	paymentRepo "github.com/SangBejoo/Rusunawa/internal/repository/payment"
	tenantRepo "github.com/SangBejoo/Rusunawa/internal/repository/penyewa"
	"golang.org/x/crypto/bcrypt"
)

type TenantUsecase struct {
	tenantRepo   *tenantRepo.TenantRepository
	bookingRepo  *bookingRepo.BookingRepository
	paymentRepo  *paymentRepo.PaymentRepositoryImpl
	invoiceRepo  *paymentRepo.SQLInvoiceRepository
	documentRepo *documentRepo.DocumentRepository
}

func NewTenantUsecase(
	tenantRepo *tenantRepo.TenantRepository,
	bookingRepo *bookingRepo.BookingRepository,
	paymentRepo *paymentRepo.PaymentRepositoryImpl,
	invoiceRepo *paymentRepo.SQLInvoiceRepository,
	documentRepo *documentRepo.DocumentRepository,
) *TenantUsecase {
	return &TenantUsecase{
		tenantRepo:   tenantRepo,
		bookingRepo:  bookingRepo,
		paymentRepo:  paymentRepo,
		invoiceRepo:  invoiceRepo,
		documentRepo: documentRepo,
	}
}

// GetTenant retrieves a tenant by ID
func (u *TenantUsecase) GetTenant(ctx context.Context, id int) (*entity.Tenant, error) {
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
func (u *TenantUsecase) UpdateTenant(ctx context.Context, id int, name, email, password, phone, address, tenantType, gender string, typeID int, isAfirmasi bool, jurusan string) (*entity.Tenant, error) {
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

	// Update typeID if provided
	if typeID > 0 {
		tenant.TypeID = typeID
	}

	if gender != "" {
		tenant.Gender = gender
	}

	// Update academic fields (for mahasiswa)
	if tenantType == "mahasiswa" {
		tenant.IsAfirmasi = isAfirmasi
		if jurusan != "" {
			tenant.Jurusan = jurusan
		}
	} else {
		// Clear academic fields for non-mahasiswa
		tenant.IsAfirmasi = false
		tenant.Jurusan = ""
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
func (u *TenantUsecase) DeleteTenant(ctx context.Context, id int) error {
	// Check if tenant exists
	_, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return errors.New("tenant not found")
	}

	return u.tenantRepo.Delete(ctx, id)
}

// UpdateTenantLocation updates a tenant's home location coordinates and calculates distance to campus
func (u *TenantUsecase) UpdateTenantLocation(ctx context.Context, id int, latitude, longitude float64) (*entity.Tenant, error) {
	// Verify tenant exists - just check if it exists, we don't need to store the tenant here
	_, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Update the location in the repository - this will calculate and store the distance
	err = u.tenantRepo.UpdateTenantLocation(ctx, id, latitude, longitude)
	if err != nil {
		return nil, fmt.Errorf("failed to update location: %v", err)
	}

	// Get the updated tenant with new location data
	updatedTenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return updatedTenant, nil
}

// UpdateTenantNIM updates a tenant's student ID (NIM)
func (u *TenantUsecase) UpdateTenantNIM(ctx context.Context, id int, nim string) (*entity.Tenant, error) {
	// Verify tenant exists
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Business logic validation: Only allow NIM for student tenants
	if tenant.TenantType != "mahasiswa" {
		return nil, errors.New("NIM can only be set for student tenants")
	}

	// Business logic validation: Ensure NIM is not empty for students
	if nim == "" {
		return nil, errors.New("NIM is required for student tenants")
	}

	// Update the NIM
	err = u.tenantRepo.UpdateTenantNIM(ctx, id, nim)
	if err != nil {
		return nil, fmt.Errorf("failed to update NIM: %w", err)
	}

	// Get the updated tenant
	updatedTenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return updatedTenant, nil
}

// CreateTenant creates a new tenant with type-specific validation
func (u *TenantUsecase) CreateTenant(ctx context.Context, data *entity.TenantRegistrationData) (*entity.Tenant, error) {
	// Validate tenant type
	if data.TenantType != "mahasiswa" && data.TenantType != "non_mahasiswa" {
		return nil, errors.New("invalid tenant type: must be 'mahasiswa' or 'non_mahasiswa'")
	}

	// Business logic validation: Enforce NIM for student tenants
	if data.TenantType == "mahasiswa" && data.NIM == "" {
		return nil, errors.New("NIM is required for student tenants")
	}

	// Check for duplicate NIM if this is a mahasiswa
	if data.TenantType == "mahasiswa" && data.NIM != "" {
		exists, err := u.tenantRepo.CheckNIMExists(ctx, data.NIM)
		if err != nil {
			return nil, fmt.Errorf("failed to check NIM uniqueness: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("NIM '%s' is already registered by another student", data.NIM)
		}
	}

	// Hash password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create tenant entity from registration data
	tenant := &entity.Tenant{
		Name:          data.Name,
		Email:         data.Email,
		Password:      string(hashedPassword),
		TenantType:    data.TenantType,
		Gender:        data.Gender,
		Phone:         data.Phone,
		Address:       data.Address,
		NIM:           sql.NullString{String: data.NIM, Valid: data.NIM != ""},
		IsAfirmasi:    data.IsAfirmasi,
		Jurusan:       data.Jurusan,
		HomeLatitude:  data.HomeLatitude,
		HomeLongitude: data.HomeLongitude,
	}
	// Create the tenant in the repository
	err = u.tenantRepo.Create(ctx, tenant)
	if err != nil {
		// Check if this is a NIM uniqueness constraint violation
		if strings.Contains(err.Error(), "idx_tenants_nim_unique") || strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("NIM '%s' is already registered by another student", data.NIM)
		}
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}
	// Remove password from response for security
	tenant.Password = ""

	return tenant, nil
}

// GetTenantWithDetails retrieves a tenant by ID with comprehensive related data
func (u *TenantUsecase) GetTenantWithDetails(ctx context.Context, id int) (*entity.Tenant, error) {
	tenant, err := u.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	// Populate the detailed response with related data
	err = u.populateTenantDetails(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("failed to populate tenant details: %w", err)
	}

	return tenant, nil
}

// GetTenantsWithDetails retrieves a list of tenants with pagination and comprehensive related data
func (u *TenantUsecase) GetTenantsWithDetails(ctx context.Context, page, limit int) ([]*entity.Tenant, int, error) {
	tenants, total, err := u.tenantRepo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	// Populate details for each tenant
	for _, tenant := range tenants {
		err = u.populateTenantDetails(ctx, tenant)
		if err != nil {
			// Log the error but continue with other tenants
			fmt.Printf("Warning: failed to populate details for tenant %d: %v\n", tenant.ID, err)
		}
	}

	return tenants, total, nil
}

// populateTenantDetails fetches and populates all related data for a tenant
func (u *TenantUsecase) populateTenantDetails(ctx context.Context, tenant *entity.Tenant) error {
	// Get current room assignment
	currentRoom, err := u.tenantRepo.GetCurrentRoomAssignment(ctx, tenant.ID)
	if err != nil {
		fmt.Printf("Warning: failed to fetch current room assignment for tenant %d: %v\n", tenant.ID, err)
	}
	tenant.CurrentRoomAssignment = currentRoom

	// Get tenant bookings
	bookings, _, err := u.bookingRepo.GetByTenantID(ctx, fmt.Sprintf("%d", tenant.ID), "", 1, 50)
	if err != nil {
		fmt.Printf("Warning: failed to fetch bookings for tenant %d: %v\n", tenant.ID, err)
	}

	// Get tenant payments
	payments, _, err := u.paymentRepo.GetByTenantID(ctx, tenant.ID, 1, 50)
	if err != nil {
		fmt.Printf("Warning: failed to fetch payments for tenant %d: %v\n", tenant.ID, err)
	}

	// Get tenant invoices
	invoices, _, err := u.invoiceRepo.GetInvoicesByTenantID(ctx, tenant.ID, "", 1, 50)
	if err != nil {
		fmt.Printf("Warning: failed to fetch invoices for tenant %d: %v\n", tenant.ID, err)
	}

	// Get tenant documents
	documents, _, err := u.documentRepo.GetDocumentsByTenantID(ctx, int64(tenant.ID), 0, 1, 50)
	if err != nil {
		fmt.Printf("Warning: failed to fetch documents for tenant %d: %v\n", tenant.ID, err)
	}

	// Store the related data in the tenant entity
	// We'll create a special field to hold this data temporarily
	tenant.RelatedData = &entity.TenantRelatedData{
		Bookings:  bookings,
		Payments:  payments,
		Invoices:  invoices,
		Documents: documents,
	}

	return nil
}
