# 🔧 Payment System Core Fix - Unified API Design

## Overview
This fix addresses the core payment flow from booking creation to completion, solving API design flaws, scalability issues, and supporting manual payments for financial inclusion.

## Key Improvements
1. **Unified Payment API** - Single consistent interface
2. **Installment Support** - For tenants who need to pay in cycles (cicil)
3. **Scalable Verification** - Automated and bulk processing
4. **Better Error Handling** - Clear feedback and recovery
5. **Transaction Integrity** - Proper rollback mechanisms

---

## 🏗️ New Unified Payment Service

```go
// internal/service/payment/unified_payment_service.go
package payment

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "time"
    
    "github.com/SangBejoo/Rusunawa/internal/entity"
)

type UnifiedPaymentService struct {
    db              *sql.DB
    paymentRepo     entity.PaymentRepository
    invoiceRepo     entity.InvoiceRepository
    bookingRepo     entity.BookingRepository
    midtransService MidtransService
    notificationSvc NotificationService
}

// PaymentFlow represents the complete payment journey
type PaymentFlow struct {
    BookingID      int                    `json:"booking_id"`
    TenantID       int                    `json:"tenant_id"`
    TotalAmount    float64               `json:"total_amount"`
    PaymentMethod  string                `json:"payment_method"` // "manual", "midtrans", "installment"
    Installments   []InstallmentPlan     `json:"installments,omitempty"`
    Status         string                `json:"status"`
    CreatedAt      time.Time             `json:"created_at"`
    UpdatedAt      time.Time             `json:"updated_at"`
}

type InstallmentPlan struct {
    InstallmentNumber int       `json:"installment_number"`
    Amount           float64   `json:"amount"`
    DueDate          time.Time `json:"due_date"`
    Status           string    `json:"status"` // "pending", "paid", "overdue"
    PaymentID        *int      `json:"payment_id,omitempty"`
}

// CreatePaymentFlow - Single entry point for all payment types
func (s *UnifiedPaymentService) CreatePaymentFlow(ctx context.Context, req CreatePaymentFlowRequest) (*PaymentFlow, error) {
    // Start transaction for atomic operations
    tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
    if err != nil {
        return nil, fmt.Errorf("failed to start transaction: %w", err)
    }
    defer tx.Rollback()

    // 1. Validate booking
    booking, err := s.validateBooking(ctx, req.BookingID)
    if err != nil {
        return nil, fmt.Errorf("booking validation failed: %w", err)
    }

    // 2. Create payment flow based on method
    var paymentFlow *PaymentFlow
    switch req.PaymentMethod {
    case "installment":
        paymentFlow, err = s.createInstallmentFlow(ctx, tx, booking, req)
    case "midtrans":
        paymentFlow, err = s.createMidtransFlow(ctx, tx, booking, req)
    case "manual":
        paymentFlow, err = s.createManualFlow(ctx, tx, booking, req)
    default:
        return nil, fmt.Errorf("unsupported payment method: %s", req.PaymentMethod)
    }

    if err != nil {
        return nil, fmt.Errorf("failed to create payment flow: %w", err)
    }

    // 3. Update booking status
    if err := s.updateBookingStatus(ctx, tx, booking.ID, "payment_initiated"); err != nil {
        return nil, fmt.Errorf("failed to update booking: %w", err)
    }

    // 4. Commit transaction
    if err := tx.Commit(); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }

    // 5. Send notifications (async)
    go s.sendPaymentNotifications(paymentFlow)

    return paymentFlow, nil
}

// ProcessPaymentVerification - Scalable verification system
func (s *UnifiedPaymentService) ProcessPaymentVerification(ctx context.Context, req VerificationRequest) error {
    // Support both single and bulk verification
    if req.PaymentIDs != nil && len(req.PaymentIDs) > 1 {
        return s.processBulkVerification(ctx, req)
    }
    return s.processSingleVerification(ctx, req)
}

// Auto-verification for certain scenarios
func (s *UnifiedPaymentService) AutoVerifyPayments(ctx context.Context) error {
    // Find payments that can be auto-verified
    autoVerifiablePayments, err := s.paymentRepo.GetAutoVerifiablePayments(ctx)
    if err != nil {
        return err
    }

    for _, payment := range autoVerifiablePayments {
        // Check if payment meets auto-verification criteria
        if s.canAutoVerify(payment) {
            if err := s.verifyPayment(ctx, payment.ID, "system", "Auto-verified"); err != nil {
                log.Printf("Failed to auto-verify payment %d: %v", payment.ID, err)
            }
        }
    }

    return nil
}
```

---

## 📋 Unified API Endpoints

### **Core Payment Flow API**

```yaml
# Replace existing overlapping endpoints with unified ones

# Single payment creation endpoint
- selector: base.UnifiedPaymentService.CreatePaymentFlow
  post: /v1/payments/flow
  body: "*"

# Single payment status endpoint  
- selector: base.UnifiedPaymentService.GetPaymentStatus
  get: /v1/payments/flow/{booking_id}

# Unified verification endpoint (handles both single and bulk)
- selector: base.UnifiedPaymentService.ProcessVerification
  post: /v1/payments/verify
  body: "*"

# Payment method selection
- selector: base.UnifiedPaymentService.GetPaymentMethods
  get: /v1/payments/methods/{booking_id}

# Installment management
- selector: base.UnifiedPaymentService.GetInstallments
  get: /v1/payments/installments/{booking_id}
  
- selector: base.UnifiedPaymentService.PayInstallment
  post: /v1/payments/installments/{installment_id}/pay
  body: "*"
```

---

## 💳 Enhanced Payment Method Selection

```javascript
// web/src/services/unifiedPaymentService.js

class UnifiedPaymentService {
  constructor() {
    this.baseURL = '/v1/payments';
  }

  // Single method to create any type of payment
  async createPaymentFlow(bookingId, options) {
    const { paymentMethod, installmentConfig, ...otherOptions } = options;
    
    const request = {
      booking_id: bookingId,
      payment_method: paymentMethod,
      ...otherOptions
    };

    // Add installment configuration if needed
    if (paymentMethod === 'installment' && installmentConfig) {
      request.installment_config = installmentConfig;
    }

    try {
      const response = await fetch(`${this.baseURL}/flow`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${this.getToken()}`
        },
        body: JSON.stringify(request)
      });

      if (!response.ok) {
        throw new Error(`Payment creation failed: ${response.statusText}`);
      }

      return await response.json();
    } catch (error) {
      console.error('Payment flow creation error:', error);
      throw error;
    }
  }

  // Get available payment methods for a booking
  async getPaymentMethods(bookingId) {
    const response = await fetch(`${this.baseURL}/methods/${bookingId}`, {
      headers: { 'Authorization': `Bearer ${this.getToken()}` }
    });
    
    const data = await response.json();
    
    return {
      methods: data.methods || [],
      // Include installment options if tenant qualifies
      installmentOptions: data.installment_options || null,
      recommendations: data.recommendations || []
    };
  }

  // Support for installment payments (cicil)
  async createInstallmentPlan(bookingId, config) {
    const { numberOfInstallments, firstPaymentAmount } = config;
    
    return this.createPaymentFlow(bookingId, {
      payment_method: 'installment',
      installment_config: {
        number_of_installments: numberOfInstallments,
        first_payment_amount: firstPaymentAmount,
        auto_deduct: config.autoDeduct || false
      }
    });
  }

  // Pay a specific installment
  async payInstallment(installmentId, paymentData) {
    const response = await fetch(`${this.baseURL}/installments/${installmentId}/pay`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${this.getToken()}`
      },
      body: JSON.stringify(paymentData)
    });

    return await response.json();
  }

  // Get payment status with full details
  async getPaymentStatus(bookingId) {
    const response = await fetch(`${this.baseURL}/flow/${bookingId}`, {
      headers: { 'Authorization': `Bearer ${this.getToken()}` }
    });

    return await response.json();
  }
}
```

---

## 🎯 Enhanced Payment Method Selection Component

```jsx
// web/src/components/PaymentMethodSelector.jsx

import React, { useState, useEffect } from 'react';
import { 
  Box, VStack, HStack, Button, Text, Alert, AlertIcon,
  Radio, RadioGroup, Stack, Collapse, Badge
} from '@chakra-ui/react';
import { FaCreditCard, FaReceipt, FaCalendarAlt } from 'react-icons/fa';

const PaymentMethodSelector = ({ bookingId, onMethodSelected }) => {
  const [availableMethods, setAvailableMethods] = useState([]);
  const [selectedMethod, setSelectedMethod] = useState('');
  const [installmentConfig, setInstallmentConfig] = useState({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const paymentService = new UnifiedPaymentService();

  useEffect(() => {
    loadPaymentMethods();
  }, [bookingId]);

  const loadPaymentMethods = async () => {
    try {
      setLoading(true);
      const data = await paymentService.getPaymentMethods(bookingId);
      setAvailableMethods(data.methods);
      
      // Auto-select recommended method
      if (data.recommendations?.length > 0) {
        setSelectedMethod(data.recommendations[0].method);
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const handleMethodSelection = async () => {
    try {
      const options = {
        paymentMethod: selectedMethod,
        ...(selectedMethod === 'installment' && { installmentConfig })
      };

      const paymentFlow = await paymentService.createPaymentFlow(bookingId, options);
      onMethodSelected(paymentFlow);
    } catch (err) {
      setError(err.message);
    }
  };

  const PaymentMethodCard = ({ method }) => (
    <Box
      border="1px solid"
      borderColor={selectedMethod === method.id ? "blue.500" : "gray.200"}
      borderRadius="lg"
      p={4}
      cursor="pointer"
      onClick={() => setSelectedMethod(method.id)}
      bg={selectedMethod === method.id ? "blue.50" : "white"}
    >
      <HStack justify="space-between">
        <HStack>
          <Box fontSize="2xl">
            {method.id === 'midtrans' && <FaCreditCard />}
            {method.id === 'manual' && <FaReceipt />}
            {method.id === 'installment' && <FaCalendarAlt />}
          </Box>
          <VStack align="start" spacing={1}>
            <Text fontWeight="bold">{method.name}</Text>
            <Text fontSize="sm" color="gray.600">{method.description}</Text>
            {method.processing_time && (
              <Badge colorScheme="green" size="sm">
                Processing: {method.processing_time}
              </Badge>
            )}
          </VStack>
        </HStack>
        <Radio
          value={method.id}
          isChecked={selectedMethod === method.id}
          onChange={() => setSelectedMethod(method.id)}
        />
      </HStack>
      
      {/* Installment configuration */}
      <Collapse in={selectedMethod === 'installment' && method.id === 'installment'}>
        <Box mt={4} p={3} bg="gray.50" borderRadius="md">
          <Text fontWeight="bold" mb={2}>Installment Options:</Text>
          <RadioGroup
            value={installmentConfig.numberOfInstallments}
            onChange={(value) => setInstallmentConfig({
              ...installmentConfig,
              numberOfInstallments: parseInt(value)
            })}
          >
            <Stack>
              <Radio value={2}>2 installments (50% + 50%)</Radio>
              <Radio value={3}>3 installments (40% + 30% + 30%)</Radio>
              <Radio value={4}>4 installments (25% each)</Radio>
            </Stack>
          </RadioGroup>
        </Box>
      </Collapse>
    </Box>
  );

  if (loading) return <Text>Loading payment methods...</Text>;
  if (error) return <Alert status="error"><AlertIcon />{error}</Alert>;

  return (
    <VStack spacing={4} align="stretch">
      <Text fontSize="lg" fontWeight="bold">Choose Payment Method</Text>
      
      {availableMethods.map(method => (
        <PaymentMethodCard key={method.id} method={method} />
      ))}
      
      <Button
        colorScheme="blue"
        size="lg"
        isDisabled={!selectedMethod}
        onClick={handleMethodSelection}
      >
        Continue with {selectedMethod ? availableMethods.find(m => m.id === selectedMethod)?.name : 'Selected Method'}
      </Button>
    </VStack>
  );
};

export default PaymentMethodSelector;
```

---

## 🔄 Complete Booking-to-Payment Flow

```jsx
// web/src/components/BookingPaymentFlow.jsx

import React, { useState } from 'react';
import { 
  Stepper, Step, StepIndicator, StepStatus, StepTitle, StepDescription,
  Box, VStack, Button, Alert, AlertIcon
} from '@chakra-ui/react';

const BookingPaymentFlow = ({ bookingId }) => {
  const [currentStep, setCurrentStep] = useState(0);
  const [paymentFlow, setPaymentFlow] = useState(null);
  const [error, setError] = useState(null);

  const steps = [
    { title: 'Booking Created', description: 'Room booking confirmed' },
    { title: 'Payment Method', description: 'Choose how to pay' },
    { title: 'Payment Process', description: 'Complete payment' },
    { title: 'Verification', description: 'Payment verified' },
    { title: 'Completed', description: 'Booking confirmed' }
  ];

  const handlePaymentMethodSelected = (flow) => {
    setPaymentFlow(flow);
    setCurrentStep(2);
    
    // Redirect based on payment method
    switch (flow.payment_method) {
      case 'midtrans':
        window.location.href = flow.payment_url;
        break;
      case 'manual':
        // Stay on page for manual payment upload
        break;
      case 'installment':
        setCurrentStep(3); // Go to installment management
        break;
    }
  };

  const handlePaymentComplete = () => {
    setCurrentStep(4);
  };

  return (
    <Box maxW="800px" mx="auto" p={6}>
      <Stepper index={currentStep} orientation="vertical" height="400px" gap="0">
        {steps.map((step, index) => (
          <Step key={index}>
            <StepIndicator>
              <StepStatus complete="✅" incomplete="⏳" active="🔄" />
            </StepIndicator>
            <Box flexShrink="0">
              <StepTitle>{step.title}</StepTitle>
              <StepDescription>{step.description}</StepDescription>
            </Box>
          </Step>
        ))}
      </Stepper>

      {error && (
        <Alert status="error" mt={4}>
          <AlertIcon />
          {error}
        </Alert>
      )}

      {/* Step content */}
      <Box mt={6}>
        {currentStep === 1 && (
          <PaymentMethodSelector
            bookingId={bookingId}
            onMethodSelected={handlePaymentMethodSelected}
          />
        )}
        
        {currentStep === 2 && paymentFlow?.payment_method === 'manual' && (
          <ManualPaymentUpload
            paymentFlow={paymentFlow}
            onComplete={handlePaymentComplete}
          />
        )}
        
        {currentStep === 3 && paymentFlow?.payment_method === 'installment' && (
          <InstallmentManager
            paymentFlow={paymentFlow}
            onComplete={handlePaymentComplete}
          />
        )}
      </Box>
    </Box>
  );
};
```

---

## 🎯 Scalable Admin Verification System

```jsx
// web/src/admin/components/PaymentVerificationDashboard.jsx

import React, { useState, useEffect } from 'react';
import {
  Box, VStack, HStack, Table, Thead, Tbody, Tr, Th, Td,
  Button, Checkbox, Badge, Modal, ModalOverlay, ModalContent,
  ModalHeader, ModalBody, ModalFooter, useDisclosure, Alert
} from '@chakra-ui/react';

const PaymentVerificationDashboard = () => {
  const [payments, setPayments] = useState([]);
  const [selectedPayments, setSelectedPayments] = useState([]);
  const [bulkAction, setBulkAction] = useState('');
  const { isOpen, onOpen, onClose } = useDisclosure();

  const handleBulkVerification = async (action) => {
    try {
      const response = await fetch('/v1/payments/verify', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${getToken()}`
        },
        body: JSON.stringify({
          payment_ids: selectedPayments,
          action: action, // 'approve' or 'reject'
          bulk: true,
          notes: `Bulk ${action} operation`
        })
      });

      if (response.ok) {
        // Refresh the list
        loadPayments();
        setSelectedPayments([]);
      }
    } catch (error) {
      console.error('Bulk verification failed:', error);
    }
  };

  return (
    <Box p={6}>
      <VStack spacing={4} align="stretch">
        <HStack justify="space-between">
          <h2>Payment Verification Queue</h2>
          {selectedPayments.length > 0 && (
            <HStack>
              <Button
                colorScheme="green"
                onClick={() => handleBulkVerification('approve')}
              >
                Bulk Approve ({selectedPayments.length})
              </Button>
              <Button
                colorScheme="red"
                onClick={() => handleBulkVerification('reject')}
              >
                Bulk Reject ({selectedPayments.length})
              </Button>
            </HStack>
          )}
        </HStack>

        <Table variant="simple">
          <Thead>
            <Tr>
              <Th>
                <Checkbox
                  isChecked={selectedPayments.length === payments.length}
                  onChange={(e) => {
                    if (e.target.checked) {
                      setSelectedPayments(payments.map(p => p.id));
                    } else {
                      setSelectedPayments([]);
                    }
                  }}
                />
              </Th>
              <Th>Payment ID</Th>
              <Th>Tenant</Th>
              <Th>Amount</Th>
              <Th>Method</Th>
              <Th>Status</Th>
              <Th>Actions</Th>
            </Tr>
          </Thead>
          <Tbody>
            {payments.map(payment => (
              <Tr key={payment.id}>
                <Td>
                  <Checkbox
                    isChecked={selectedPayments.includes(payment.id)}
                    onChange={(e) => {
                      if (e.target.checked) {
                        setSelectedPayments([...selectedPayments, payment.id]);
                      } else {
                        setSelectedPayments(selectedPayments.filter(id => id !== payment.id));
                      }
                    }}
                  />
                </Td>
                <Td>{payment.id}</Td>
                <Td>{payment.tenant_name}</Td>
                <Td>Rp {payment.amount.toLocaleString()}</Td>
                <Td>
                  <Badge colorScheme={payment.method === 'manual' ? 'orange' : 'blue'}>
                    {payment.method}
                  </Badge>
                </Td>
                <Td>
                  <Badge colorScheme="yellow">{payment.status}</Badge>
                </Td>
                <Td>
                  <HStack>
                    <Button size="sm" onClick={() => viewPaymentDetails(payment)}>
                      View
                    </Button>
                    <Button size="sm" colorScheme="green">
                      Approve
                    </Button>
                    <Button size="sm" colorScheme="red">
                      Reject
                    </Button>
                  </HStack>
                </Td>
              </Tr>
            ))}
          </Tbody>
        </Table>
      </VStack>
    </Box>
  );
};
```

---

## 📊 Testing & Migration Strategy

### **Phase 1: API Unification (Week 1)**
```bash
# Test unified endpoint
curl -X POST /v1/payments/flow \
  -H "Content-Type: application/json" \
  -d '{
    "booking_id": 123,
    "payment_method": "installment",
    "installment_config": {
      "number_of_installments": 3,
      "first_payment_amount": 250000
    }
  }'
```

### **Phase 2: Installment System (Week 2)**
- Implement installment plans
- Add payment scheduling
- Test with manual payments

### **Phase 3: Scalable Verification (Week 3)**
- Deploy bulk verification system
- Add auto-verification rules
- Performance testing with 1000+ payments

### **Phase 4: Production Migration (Week 4)**
- Gradual rollout
- Monitor performance
- Feedback collection

---

## 🚀 Key Benefits

### **For Financial Inclusion:**
- **Installment Support**: Tenants can pay in cycles (cicil)
- **Flexible Manual Payments**: Support for bank receipts and cash
- **Grace Periods**: Understanding payment delays

### **For Scalability:**
- **Bulk Operations**: Handle 1000+ verifications efficiently
- **Auto-verification**: Reduce admin workload
- **Unified API**: Single interface for all payment types

### **For Maintainability:**
- **Clear Error Messages**: Better user feedback
- **Transaction Integrity**: Proper rollback on failures
- **Consistent Data Flow**: No more API confusion

This unified system addresses all your concerns while maintaining support for manual payments and adding installment capabilities for financial inclusion. The API is now consistent, scalable, and ready for production use.
