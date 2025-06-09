package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

// InvoiceRepository handles database operations for invoices
type InvoiceRepository struct {
	db *sql.DB
}

// NewInvoiceRepository creates a new invoice repository
func NewInvoiceRepository(db *sql.DB) *InvoiceRepository {
	return &InvoiceRepository{
		db: db,
	}
}

// CreateInvoice creates a new invoice
func (r *InvoiceRepository) CreateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	query := `
		INSERT INTO invoices (
			booking_id, tenant_id, invoice_number, total_amount, 
			status, issue_date, due_date, notes, payment_method,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING invoice_id
	`

	now := time.Now()
	if invoice.CreatedAt.IsZero() {
		invoice.CreatedAt = now
	}
	if invoice.UpdatedAt.IsZero() {
		invoice.UpdatedAt = now
	}
	if invoice.IssueDate.IsZero() {
		invoice.IssueDate = now
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		invoice.BookingID,
		invoice.TenantID,
		invoice.InvoiceNumber,
		invoice.TotalAmount,
		invoice.Status,
		invoice.IssueDate,
		invoice.DueDate,
		invoice.Notes,
		invoice.PaymentMethod,
		invoice.CreatedAt,
		invoice.UpdatedAt,
	).Scan(&invoice.ID)

	if err != nil {
		return fmt.Errorf("error creating invoice: %w", err)
	}

	return nil
}

// GetInvoiceByID retrieves an invoice by ID
func (r *InvoiceRepository) GetInvoiceByID(ctx context.Context, id int) (*entity.Invoice, error) {
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, total_amount,
			status, issue_date, due_date, paid_date, COALESCE(notes, '') as notes, payment_method,
			created_at, updated_at, midtrans_payment_id, receipt_url
		FROM invoices 
		WHERE invoice_id = $1
	`

	invoice := &entity.Invoice{}
	var paidDate sql.NullTime
	var midtransID, receiptURL sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&invoice.ID,
		&invoice.BookingID,
		&invoice.TenantID,
		&invoice.InvoiceNumber,
		&invoice.TotalAmount,
		&invoice.Status,
		&invoice.IssueDate,
		&invoice.DueDate,
		&paidDate,
		&invoice.Notes,
		&invoice.PaymentMethod,
		&invoice.CreatedAt,
		&invoice.UpdatedAt,
		&midtransID,
		&receiptURL,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("invoice with ID %d not found", id)
		}
		return nil, fmt.Errorf("error retrieving invoice: %w", err)
	}

	// Handle nullable fields
	if paidDate.Valid {
		invoice.PaidDate = &paidDate.Time
	}

	if midtransID.Valid {
		invoice.MidtransPaymentID = &midtransID.String
	}

	if receiptURL.Valid {
		invoice.ReceiptURL = &receiptURL.String
	}

	// Load invoice items
	items, err := r.GetInvoiceItems(ctx, invoice.ID)
	if err == nil && len(items) > 0 {
		invoice.Items = items
	}

	return invoice, nil
}

// GetInvoices retrieves all invoices with pagination
func (r *InvoiceRepository) GetInvoices(ctx context.Context, page, limit int) ([]entity.Invoice, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoices").Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting invoices: %w", countErr)
	}
	
	// Get invoices
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, total_amount,
			status, issue_date, due_date, paid_date, COALESCE(notes, '') as notes, payment_method,
			created_at, updated_at, midtrans_payment_id, receipt_url
		FROM invoices 
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying invoices: %w", err)
	}
	defer rows.Close()

	invoices := []entity.Invoice{}
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var midtransID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID,
			&invoice.BookingID,
			&invoice.TenantID,
			&invoice.InvoiceNumber,
			&invoice.TotalAmount,
			&invoice.Status,
			&invoice.IssueDate,
			&invoice.DueDate,
			&paidDate,
			&invoice.Notes,
			&invoice.PaymentMethod,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
			&midtransID,
			&receiptURL,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if midtransID.Valid {
			invoice.MidtransPaymentID = &midtransID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = &receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over invoice rows: %w", err)
	}

	return invoices, totalCount, nil
}

// GetInvoicesByTenantID retrieves invoices for a specific tenant
func (r *InvoiceRepository) GetInvoicesByTenantID(ctx context.Context, tenantID int, page, limit int) ([]entity.Invoice, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoices WHERE tenant_id = $1", tenantID).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting tenant invoices: %w", countErr)
	}
	
	// Get invoices
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, total_amount,
			status, issue_date, due_date, paid_date, COALESCE(notes, '') as notes, payment_method,
			created_at, updated_at, midtrans_payment_id, receipt_url
		FROM invoices 
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying tenant invoices: %w", err)
	}
	defer rows.Close()

	invoices := []entity.Invoice{}
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var midtransID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID,
			&invoice.BookingID,
			&invoice.TenantID,
			&invoice.InvoiceNumber,
			&invoice.TotalAmount,
			&invoice.Status,
			&invoice.IssueDate,
			&invoice.DueDate,
			&paidDate,
			&invoice.Notes,
			&invoice.PaymentMethod,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
			&midtransID,
			&receiptURL,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if midtransID.Valid {
			invoice.MidtransPaymentID = &midtransID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = &receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over invoice rows: %w", err)
	}

	return invoices, totalCount, nil
}

// GetInvoicesByTenantIDAndStatus retrieves invoices for a specific tenant filtered by status
func (r *InvoiceRepository) GetInvoicesByTenantIDAndStatus(ctx context.Context, tenantID int, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoices WHERE tenant_id = $1 AND status = $2",
		tenantID, status).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting tenant invoices with status: %w", countErr)
	}
	
	// Get invoices
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, total_amount,
			status, issue_date, due_date, paid_date, COALESCE(notes, '') as notes, payment_method,
			created_at, updated_at, midtrans_payment_id, receipt_url
		FROM invoices 
		WHERE tenant_id = $1 AND status = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying tenant invoices with status: %w", err)
	}
	defer rows.Close()

	invoices := []entity.Invoice{}
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var midtransID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID,
			&invoice.BookingID,
			&invoice.TenantID,
			&invoice.InvoiceNumber,
			&invoice.TotalAmount,
			&invoice.Status,
			&invoice.IssueDate,
			&invoice.DueDate,
			&paidDate,
			&invoice.Notes,
			&invoice.PaymentMethod,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
			&midtransID,
			&receiptURL,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if midtransID.Valid {
			invoice.MidtransPaymentID = &midtransID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = &receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over invoice rows: %w", err)
	}

	return invoices, totalCount, nil
}

// GetInvoicesByStatus retrieves invoices by status
func (r *InvoiceRepository) GetInvoicesByStatus(ctx context.Context, status entity.InvoiceStatus, page, limit int) ([]entity.Invoice, int, error) {
	offset := (page - 1) * limit

	// Get total count
	var totalCount int
	countErr := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM invoices WHERE status = $1", status).Scan(&totalCount)
	if countErr != nil {
		return nil, 0, fmt.Errorf("error counting invoices by status: %w", countErr)
	}
	
	// Get invoices
	query := `
		SELECT 
			invoice_id, booking_id, tenant_id, invoice_number, total_amount,
			status, issue_date, due_date, paid_date, COALESCE(notes, '') as notes, payment_method,
			created_at, updated_at, midtrans_payment_id, receipt_url
		FROM invoices 
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("error querying invoices by status: %w", err)
	}
	defer rows.Close()

	invoices := []entity.Invoice{}
	for rows.Next() {
		var invoice entity.Invoice
		var paidDate sql.NullTime
		var midtransID, receiptURL sql.NullString

		err := rows.Scan(
			&invoice.ID,
			&invoice.BookingID,
			&invoice.TenantID,
			&invoice.InvoiceNumber,
			&invoice.TotalAmount,
			&invoice.Status,
			&invoice.IssueDate,
			&invoice.DueDate,
			&paidDate,
			&invoice.Notes,
			&invoice.PaymentMethod,
			&invoice.CreatedAt,
			&invoice.UpdatedAt,
			&midtransID,
			&receiptURL,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("error scanning invoice row: %w", err)
		}

		// Handle nullable fields
		if paidDate.Valid {
			invoice.PaidDate = &paidDate.Time
		}

		if midtransID.Valid {
			invoice.MidtransPaymentID = &midtransID.String
		}

		if receiptURL.Valid {
			invoice.ReceiptURL = &receiptURL.String
		}

		invoices = append(invoices, invoice)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over invoice rows: %w", err)
	}

	return invoices, totalCount, nil
}

// UpdateInvoice updates an invoice
func (r *InvoiceRepository) UpdateInvoice(ctx context.Context, invoice *entity.Invoice) error {
	query := `
		UPDATE invoices 
		SET 
			total_amount = $1,
			status = $2,
			due_date = $3,
			paid_date = $4,
			notes = $5,
			payment_method = $6,
			midtrans_payment_id = $7,
			receipt_url = $8,
			updated_at = $9
		WHERE invoice_id = $10
		RETURNING invoice_id
	`

	invoice.UpdatedAt = time.Now()

	var paidDate sql.NullTime
	var midtransID, receiptURL sql.NullString

	// Handle nullable fields
	if invoice.PaidDate != nil {
		paidDate.Time = *invoice.PaidDate
		paidDate.Valid = true
	}

	if invoice.MidtransPaymentID != nil {
		midtransID.String = *invoice.MidtransPaymentID
		midtransID.Valid = true
	}

	if invoice.ReceiptURL != nil {
		receiptURL.String = *invoice.ReceiptURL
		receiptURL.Valid = true
	}

	var id int
	err := r.db.QueryRowContext(
		ctx,
		query,
		invoice.TotalAmount,
		invoice.Status,
		invoice.DueDate,
		paidDate,
		invoice.Notes,
		invoice.PaymentMethod,
		midtransID,
		receiptURL,
		invoice.UpdatedAt,
		invoice.ID,
	).Scan(&id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("invoice with ID %d not found", invoice.ID)
		}
		return fmt.Errorf("error updating invoice: %w", err)
	}

	return nil
}

// AddInvoiceItem adds an item to an invoice
func (r *InvoiceRepository) AddInvoiceItem(ctx context.Context, item *entity.InvoiceItem) error {
	query := `
		INSERT INTO invoice_items (
			invoice_id, description, quantity, unit_price, total, created_at
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING item_id
	`

	now := time.Now()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}

	// Calculate total if not set
	if item.Total == 0 {
		item.Total = item.UnitPrice * float64(item.Quantity)
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		item.InvoiceID,
		item.Description,
		item.Quantity,
		item.UnitPrice,
		item.Total,
		item.CreatedAt,
	).Scan(&item.ID)

	if err != nil {
		return fmt.Errorf("error creating invoice item: %w", err)
	}

	return nil
}

// GetInvoiceItems retrieves items for an invoice
func (r *InvoiceRepository) GetInvoiceItems(ctx context.Context, invoiceID int) ([]entity.InvoiceItem, error) {
	query := `
		SELECT 
			item_id, invoice_id, description, quantity, unit_price, total, created_at
		FROM invoice_items 
		WHERE invoice_id = $1
		ORDER BY item_id
	`

	rows, err := r.db.QueryContext(ctx, query, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("error querying invoice items: %w", err)
	}
	defer rows.Close()

	items := []entity.InvoiceItem{}
	for rows.Next() {
		var item entity.InvoiceItem
		err := rows.Scan(
			&item.ID,
			&item.InvoiceID,
			&item.Description,
			&item.Quantity,
			&item.UnitPrice,
			&item.Total,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning invoice item row: %w", err)
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over invoice item rows: %w", err)
	}

	return items, nil
}
