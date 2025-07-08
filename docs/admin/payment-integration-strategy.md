# Payment Service Integration Guide

## TIDAK PERLU Assignment Terpisah di Dependency Files

Berdasarkan analisis arsitektur yang ada, **enhanced payment service TIDAK perlu** diassign terpisah di:
- `internal/dependency/grpc.go` 
- `internal/dependency/rest_gateway.go`

## Alasan:

### 1. **Architecture Pattern Existing**
```go
Repository → UseCase → Handler → gRPC/REST Registration
```

### 2. **Current Registration Structure**
```go
// Di grpc.go - SUDAH ADA
paymentUc := paymentUsecase.NewPaymentUseCase(...)
paymentServer := paymentHandler.NewPaymentGRPCHandler(paymentUc)
base.RegisterPaymentServiceServer(server, paymentServer)

// Di rest_gateway.go - SUDAH ADA  
base.RegisterPaymentServiceHandlerFromEndpoint(ctx, mux, port, opts)
```

## Cara Integrasi yang Benar:

### Option 1: Integration via UseCase (RECOMMENDED)
Modifikasi payment usecase untuk menggunakan enhanced service:

```go
// internal/usecase/payment/payment_usecase.go
type paymentUseCase struct {
    // Existing fields...
    enhancedService *payment.EnhancedPaymentService  // ADD THIS
}

func NewPaymentUseCase(...) PaymentUseCase {
    // Create enhanced service
    enhancedService := payment.NewEnhancedPaymentService(
        db, paymentRepo, invoiceRepo, bookingRepo, midtransRepo,
    )
    
    return &paymentUseCase{
        // existing assignments...
        enhancedService: enhancedService,  // ADD THIS
    }
}

// Use enhanced service in methods
func (uc *paymentUseCase) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
    // Use enhanced service with fallback
    return uc.enhancedService.HandleMidtransCallback(ctx, callback)
}
```

### Option 2: Service Layer Pattern (ADVANCED)
Jika ingin menggunakan service layer pattern:

```go
// internal/dependency/grpc.go - MODIFY EXISTING
func InitGrpcDependency(server *grpc.Server, repo infra.Repository) {
    // ... existing code ...
    
    // CREATE ENHANCED SERVICE
    enhancedPaymentService := payment.NewEnhancedPaymentService(
        repo.DB, paymentRepository, invoiceRepository, 
        bookingRepository, midtransRepository,
    )
    
    // MODIFY PAYMENT USECASE TO USE ENHANCED SERVICE
    paymentUc := paymentUsecase.NewPaymentUseCaseWithEnhanced(
        paymentRepository,
        invoiceRepository, 
        midtransRepository,
        midtransClient,
        bookingRepository,
        tenantRepository,
        storageProvider,
        enhancedPaymentService,  // ADD THIS
    )
    
    // Rest remains the same...
}
```

## Implementation Steps:

### Step 1: Modify PaymentUseCase Constructor
```go
// Tambahkan parameter enhanced service
func NewPaymentUseCaseWithEnhanced(
    // ... existing parameters ...
    enhancedService *payment.EnhancedPaymentService,
) PaymentUseCase {
    return &paymentUseCase{
        // ... existing assignments ...
        enhancedService: enhancedService,
    }
}
```

### Step 2: Update Payment Methods
```go
func (uc *paymentUseCase) CreateMidtransPayment(ctx context.Context, req payment.PaymentRequest) (*entity.Payment, error) {
    return uc.enhancedService.CreateMidtransPayment(ctx, req)
}

func (uc *paymentUseCase) HandleMidtransCallback(ctx context.Context, callback entity.MidtransCallback) (*entity.Payment, *entity.Invoice, error) {
    return uc.enhancedService.HandleMidtransCallback(ctx, callback)
}
```

### Step 3: No Changes Needed in Dependency Files
File-file berikut **TIDAK PERLU DIUBAH**:
- ✅ `internal/dependency/grpc.go` - registration sudah ada
- ✅ `internal/dependency/rest_gateway.go` - registration sudah ada

## Keuntungan Pendekatan Ini:

### 1. **Zero Breaking Changes**
- Handler dan registration tetap sama
- API endpoints tidak berubah
- Backward compatibility terjaga

### 2. **Clean Architecture**
- Enhanced service terintegrasi di layer yang tepat
- Separation of concerns terjaga
- Mudah untuk testing dan maintenance

### 3. **Gradual Migration**
- Bisa migrasi method per method
- Fallback ke legacy service jika ada masalah
- Easy rollback jika diperlukan

## Summary:

**TIDAK PERLU** menambah assignment di dependency files. 

**CUKUP MODIFIKASI** payment usecase untuk menggunakan enhanced service sebagai implementasi internal.

Arsitektur tetap clean dan tidak ada breaking changes!
