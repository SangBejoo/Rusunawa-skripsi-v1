# 💳 Alur Pembayaran Multi-Method - Detailed Technical Documentation

## 📋 Overview

Sistem pembayaran mendukung dual payment methods: Manual Payment (upload bukti transfer) dan Midtrans Integration (online payment gateway). Dengan automatic invoice generation, real-time status synchronization, dan comprehensive verification workflow.

---

## 🏗️ Arsitektur Payment System

### **Frontend Payment Components**
```
Payment Flow
├── PaymentMethodSelection.jsx (Choose Method)
├── ManualPayment.jsx (Upload Proof)
├── MidtransPayment.jsx (Online Gateway)
├── PaymentStatus.jsx (Real-time Status)
├── PaymentHistory.jsx (Transaction History)
└── MidtransCallback.jsx (Webhook Handler)
```

### **Backend Payment Services**
```
Payment Services
├── PaymentService (gRPC)
│   ├── CreateManualPayment()
│   ├── CreateMidtransPayment()
│   ├── VerifyPayment()
│   └── GetPaymentStatus()
├── InvoiceService (gRPC)
│   ├── GenerateInvoice()
│   ├── UpdateInvoiceStatus()
│   └── GetInvoiceDetail()
└── MidtransService
    ├── CreateTransaction()
    ├── HandleCallback()
    └── GetTransactionStatus()
```

---

## 🎯 Payment Method Selection Flow

### **1. Dynamic Payment Method Selection**
```jsx
// PaymentMethodSelection.jsx - Smart payment method choice
const PaymentMethodSelection = () => {
  const { bookingId, invoiceId } = useParams();
  const [paymentContext, setPaymentContext] = useState(null);
  const [selectedMethod, setSelectedMethod] = useState(null);
  const [loading, setLoading] = useState(true);
  const [processing, setProcessing] = useState(false);
  const [availableMethods, setAvailableMethods] = useState([]);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Determine payment context (booking vs invoice)
  useEffect(() => {
    loadPaymentContext();
  }, [bookingId, invoiceId]);
  
  const loadPaymentContext = async () => {
    try {
      setLoading(true);
      
      let context;
      if (bookingId) {
        // Payment for new booking
        const bookingResponse = await bookingService.getBooking({ bookingId });
        if (!bookingResponse.success) {
          throw new Error('Booking not found');
        }
        
        context = {
          type: 'booking',
          id: bookingId,
          data: bookingResponse.booking,
          amount: bookingResponse.booking.totalAmount,
          description: `Room ${bookingResponse.booking.roomNumber} Booking`,
          dueDate: bookingResponse.booking.paymentDueDate
        };
      } else if (invoiceId) {
        // Payment for existing invoice
        const invoiceResponse = await invoiceService.getInvoice({ invoiceId });
        if (!invoiceResponse.success) {
          throw new Error('Invoice not found');
        }
        
        context = {
          type: 'invoice',
          id: invoiceId,
          data: invoiceResponse.invoice,
          amount: invoiceResponse.invoice.remainingAmount || invoiceResponse.invoice.totalAmount,
          description: `Invoice #${invoiceResponse.invoice.invoiceNumber}`,
          dueDate: invoiceResponse.invoice.dueDate
        };
      } else {
        throw new Error('No payment context provided');
      }
      
      setPaymentContext(context);
      
      // Load available payment methods
      const methodsResponse = await paymentService.getAvailablePaymentMethods({
        amount: context.amount,
        tenantType: context.data.tenant?.tenantType || 'mahasiswa'
      });
      
      if (methodsResponse.success) {
        setAvailableMethods(methodsResponse.methods);
      } else {
        // Fallback to default methods
        setAvailableMethods([
          {
            id: 'manual',
            name: 'Manual Transfer',
            description: 'Bank transfer with proof upload',
            enabled: true,
            processingTime: '1-3 business days',
            fees: 0
          },
          {
            id: 'midtrans',
            name: 'Online Payment',
            description: 'Credit card, e-wallet, bank transfer',
            enabled: true,
            processingTime: 'Instant',
            fees: Math.round(context.amount * 0.025) // 2.5% fee
          }
        ]);
      }
      
    } catch (error) {
      toast({
        title: 'Error Loading Payment Options',
        description: error.message,
        status: 'error',
        duration: 5000,
      });
      navigate(-1);
    } finally {
      setLoading(false);
    }
  };
  
  const handleMethodSelection = async (method) => {
    if (!method.enabled) {
      toast({
        title: 'Payment Method Unavailable',
        description: 'This payment method is currently not available.',
        status: 'warning'
      });
      return;
    }
    
    setSelectedMethod(method);
    
    if (method.id === 'manual') {
      // Navigate to manual payment form
      navigate(`/${paymentContext.type}s/${paymentContext.id}/manual-payment`);
    } else if (method.id === 'midtrans') {
      // Process Midtrans payment
      await processMidtransPayment();
    }
  };
  
  const processMidtransPayment = async () => {
    setProcessing(true);
    try {
      const midtransPayload = {
        [paymentContext.type + 'Id']: paymentContext.id,
        amount: paymentContext.amount,
        description: paymentContext.description,
        customerInfo: {
          name: paymentContext.data.tenant?.name,
          email: paymentContext.data.tenant?.email,
          phone: paymentContext.data.tenant?.phone
        }
      };
      
      const response = await paymentService.createMidtransPayment(midtransPayload);
      
      if (response.success && response.redirectUrl) {
        // Navigate to Midtrans payment page
        navigate(`/${paymentContext.type}s/${paymentContext.id}/midtrans-payment`, {
          state: { 
            midtransUrl: response.redirectUrl,
            paymentToken: response.token,
            orderId: response.orderId
          }
        });
      } else {
        throw new Error(response.error?.message || 'Failed to create payment');
      }
      
    } catch (error) {
      toast({
        title: 'Payment Processing Failed',
        description: error.message,
        status: 'error',
        duration: 5000,
      });
    } finally {
      setProcessing(false);
    }
  };
  
  const formatTimeRemaining = (dueDate) => {
    if (!dueDate) return null;
    
    const now = new Date();
    const due = new Date(dueDate);
    const diff = due - now;
    
    if (diff <= 0) return 'Overdue';
    
    const days = Math.floor(diff / (1000 * 60 * 60 * 24));
    const hours = Math.floor((diff % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60));
    
    if (days > 0) return `${days} day${days > 1 ? 's' : ''} remaining`;
    if (hours > 0) return `${hours} hour${hours > 1 ? 's' : ''} remaining`;
    return 'Due today';
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Center>
            <VStack spacing={4}>
              <Spinner size="xl" color="brand.500" />
              <Text>Loading payment options...</Text>
            </VStack>
          </Center>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <VStack spacing={8} align="stretch">
          {/* Header */}
          <VStack spacing={4} textAlign="center">
            <Heading size="lg">Choose Payment Method</Heading>
            <Text color="gray.600">
              Select your preferred payment method for {paymentContext.description}
            </Text>
          </VStack>
          
          {/* Payment Summary */}
          <Card>
            <CardBody>
              <VStack spacing={4}>
                <HStack justify="space-between" w="100%">
                  <Text fontWeight="semibold">Amount to Pay:</Text>
                  <Text fontSize="xl" fontWeight="bold" color="brand.500">
                    {formatCurrency(paymentContext.amount)}
                  </Text>
                </HStack>
                
                {paymentContext.dueDate && (
                  <HStack justify="space-between" w="100%">
                    <Text>Due Date:</Text>
                    <VStack align="end" spacing={0}>
                      <Text>{formatDate(paymentContext.dueDate)}</Text>
                      <Text fontSize="sm" color={
                        new Date(paymentContext.dueDate) < new Date() ? 'red.500' : 'gray.500'
                      }>
                        {formatTimeRemaining(paymentContext.dueDate)}
                      </Text>
                    </VStack>
                  </HStack>
                )}
                
                <HStack justify="space-between" w="100%">
                  <Text>Payment For:</Text>
                  <Text>{paymentContext.description}</Text>
                </HStack>
              </VStack>
            </CardBody>
          </Card>
          
          {/* Payment Methods */}
          <VStack spacing={4} align="stretch">
            <Text fontWeight="semibold" fontSize="lg">Available Payment Methods</Text>
            
            {availableMethods.map((method) => (
              <Card
                key={method.id}
                cursor={method.enabled ? 'pointer' : 'not-allowed'}
                opacity={method.enabled ? 1 : 0.6}
                border="2px"
                borderColor={selectedMethod?.id === method.id ? 'brand.500' : 'transparent'}
                _hover={method.enabled ? { 
                  borderColor: 'brand.300',
                  shadow: 'md',
                  transform: 'translateY(-2px)'
                } : {}}
                transition="all 0.2s"
                onClick={() => method.enabled && handleMethodSelection(method)}
              >
                <CardBody>
                  <HStack spacing={4}>
                    {/* Method Icon */}
                    <Box
                      p={3}
                      bg={method.enabled ? 'brand.50' : 'gray.50'}
                      borderRadius="lg"
                      color={method.enabled ? 'brand.500' : 'gray.400'}
                    >
                      <Icon 
                        as={method.id === 'manual' ? FaUpload : FaCreditCard} 
                        boxSize={6} 
                      />
                    </Box>
                    
                    {/* Method Details */}
                    <VStack align="start" spacing={1} flex={1}>
                      <HStack justify="space-between" w="100%">
                        <Text fontWeight="semibold" fontSize="lg">
                          {method.name}
                        </Text>
                        {method.fees > 0 && (
                          <Badge colorScheme="orange" fontSize="xs">
                            +{formatCurrency(method.fees)} fee
                          </Badge>
                        )}
                      </HStack>
                      
                      <Text color="gray.600" fontSize="sm">
                        {method.description}
                      </Text>
                      
                      <HStack spacing={4}>
                        <HStack>
                          <Icon as={FaClock} color="gray.400" boxSize={3} />
                          <Text fontSize="xs" color="gray.500">
                            {method.processingTime}
                          </Text>
                        </HStack>
                        
                        {method.enabled ? (
                          <Badge colorScheme="green" fontSize="xs">Available</Badge>
                        ) : (
                          <Badge colorScheme="gray" fontSize="xs">Unavailable</Badge>
                        )}
                      </HStack>
                    </VStack>
                    
                    {/* Selection Indicator */}
                    <Box>
                      <Icon 
                        as={ChevronRightIcon} 
                        color={method.enabled ? 'gray.400' : 'gray.300'} 
                      />
                    </Box>
                  </HStack>
                </CardBody>
              </Card>
            ))}
          </VStack>
          
          {/* Processing State */}
          {processing && (
            <Alert status="info">
              <AlertIcon />
              <VStack align="start" spacing={1}>
                <Text fontWeight="semibold">Processing Payment Request</Text>
                <Text fontSize="sm">
                  Please wait while we prepare your payment session...
                </Text>
              </VStack>
            </Alert>
          )}
          
          {/* Help Text */}
          <Box bg="blue.50" p={4} borderRadius="md" border="1px" borderColor="blue.200">
            <VStack align="start" spacing={2}>
              <HStack>
                <Icon as={FaInfoCircle} color="blue.500" />
                <Text fontWeight="semibold" color="blue.700">Payment Information</Text>
              </HStack>
              <Text fontSize="sm" color="blue.600">
                • Manual transfer requires admin verification (1-3 business days)
              </Text>
              <Text fontSize="sm" color="blue.600">
                • Online payment is processed instantly with additional fees
              </Text>
              <Text fontSize="sm" color="blue.600">
                • All payments are secured and encrypted
              </Text>
            </VStack>
          </Box>
        </VStack>
      </Container>
    </TenantLayout>
  );
};
```

---

## 💰 Manual Payment Flow

### **1. Manual Payment Upload Component**
```jsx
// ManualPayment.jsx - Comprehensive manual payment with validation
const ManualPayment = () => {
  const { bookingId, invoiceId } = useParams();
  const [paymentContext, setPaymentContext] = useState(null);
  const [formData, setFormData] = useState({
    bankName: '',
    accountNumber: '',
    accountHolderName: '',
    transferDate: new Date().toISOString().split('T')[0],
    transferAmount: '',
    notes: '',
    paymentChannel: 'bank_transfer' // bank_transfer, atm, mobile_banking, internet_banking
  });
  const [selectedFile, setSelectedFile] = useState(null);
  const [previewUrl, setPreviewUrl] = useState(null);
  const [uploading, setUploading] = useState(false);
  const [errors, setErrors] = useState({});
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Bank options for dropdown
  const bankOptions = [
    'BCA', 'BNI', 'BRI', 'Mandiri', 'CIMB Niaga', 
    'Danamon', 'Permata', 'OCBC NISP', 'Maybank', 'BSI', 'Other'
  ];
  
  const paymentChannels = [
    { value: 'bank_transfer', label: 'Bank Transfer', icon: FaUniversity },
    { value: 'atm', label: 'ATM Transfer', icon: FaCreditCard },
    { value: 'mobile_banking', label: 'Mobile Banking', icon: FaMobileAlt },
    { value: 'internet_banking', label: 'Internet Banking', icon: FaGlobe }
  ];
  
  useEffect(() => {
    loadPaymentContext();
  }, [bookingId, invoiceId]);
  
  const loadPaymentContext = async () => {
    try {
      let context;
      if (bookingId) {
        const response = await bookingService.getBooking({ bookingId });
        context = {
          type: 'booking',
          id: bookingId,
          data: response.booking,
          amount: response.booking.totalAmount
        };
      } else if (invoiceId) {
        const response = await invoiceService.getInvoice({ invoiceId });
        context = {
          type: 'invoice',
          id: invoiceId,
          data: response.invoice,
          amount: response.invoice.remainingAmount || response.invoice.totalAmount
        };
      }
      
      setPaymentContext(context);
      setFormData(prev => ({
        ...prev,
        transferAmount: context.amount.toString()
      }));
      
    } catch (error) {
      toast({
        title: 'Error Loading Payment Context',
        description: error.message,
        status: 'error'
      });
      navigate(-1);
    }
  };
  
  const handleFileSelect = async (event) => {
    const file = event.target.files[0];
    if (!file) return;
    
    // Validate file
    const validation = validatePaymentProofFile(file);
    if (!validation.isValid) {
      setErrors(prev => ({ ...prev, file: validation.error }));
      return;
    }
    
    setErrors(prev => ({ ...prev, file: null }));
    setSelectedFile(file);
    
    // Create preview for images
    if (file.type.startsWith('image/')) {
      const url = URL.createObjectURL(file);
      setPreviewUrl(url);
    } else {
      setPreviewUrl(null);
    }
  };
  
  const validatePaymentProofFile = (file) => {
    const allowedTypes = [
      'image/jpeg', 'image/jpg', 'image/png', 'image/webp',
      'application/pdf'
    ];
    const maxSize = 5 * 1024 * 1024; // 5MB
    
    if (!allowedTypes.includes(file.type)) {
      return {
        isValid: false,
        error: 'Please upload a valid image (JPG, PNG, WebP) or PDF file'
      };
    }
    
    if (file.size > maxSize) {
      return {
        isValid: false,
        error: 'File size must be less than 5MB'
      };
    }
    
    return { isValid: true };
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.bankName) newErrors.bankName = 'Bank name is required';
    if (!formData.accountNumber) newErrors.accountNumber = 'Account number is required';
    if (!formData.accountHolderName) newErrors.accountHolderName = 'Account holder name is required';
    if (!formData.transferDate) newErrors.transferDate = 'Transfer date is required';
    if (!formData.transferAmount) newErrors.transferAmount = 'Transfer amount is required';
    if (!selectedFile) newErrors.file = 'Payment proof is required';
    
    // Validate transfer amount
    if (formData.transferAmount) {
      const amount = parseFloat(formData.transferAmount.replace(/[^0-9]/g, ''));
      if (isNaN(amount) || amount <= 0) {
        newErrors.transferAmount = 'Please enter a valid amount';
      } else if (Math.abs(amount - paymentContext.amount) > 1000) {
        // Allow small discrepancies for bank fees
        newErrors.transferAmount = `Amount should be ${formatCurrency(paymentContext.amount)} (±Rp 1.000 for bank fees)`;
      }
    }
    
    // Validate transfer date
    if (formData.transferDate) {
      const transferDate = new Date(formData.transferDate);
      const today = new Date();
      const sevenDaysAgo = new Date(today);
      sevenDaysAgo.setDate(today.getDate() - 7);
      
      if (transferDate > today) {
        newErrors.transferDate = 'Transfer date cannot be in the future';
      } else if (transferDate < sevenDaysAgo) {
        newErrors.transferDate = 'Transfer date cannot be more than 7 days ago';
      }
    }
    
    // Validate account number format
    if (formData.accountNumber) {
      const accountNumber = formData.accountNumber.replace(/\D/g, '');
      if (accountNumber.length < 8 || accountNumber.length > 20) {
        newErrors.accountNumber = 'Account number must be 8-20 digits';
      }
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setUploading(true);
    try {
      // Convert file to base64
      const base64Content = await fileToBase64(selectedFile);
      
      const paymentPayload = {
        [paymentContext.type + 'Id']: paymentContext.id,
        amount: parseFloat(formData.transferAmount.replace(/[^0-9]/g, '')),
        paymentMethod: 'manual',
        paymentChannel: formData.paymentChannel,
        
        // Bank transfer details
        bankDetails: {
          bankName: formData.bankName,
          accountNumber: formData.accountNumber.replace(/\D/g, ''),
          accountHolderName: formData.accountHolderName,
          transferDate: formData.transferDate
        },
        
        // Payment proof
        proofOfPayment: {
          fileName: selectedFile.name,
          fileType: selectedFile.type,
          fileSize: selectedFile.size,
          content: base64Content
        },
        
        // Additional info
        notes: formData.notes,
        submittedAt: new Date().toISOString()
      };
      
      const response = await paymentService.createManualPayment(paymentPayload);
      
      if (response.success) {
        toast({
          title: 'Payment Submitted Successfully!',
          description: 'Your payment proof has been uploaded. Admin will verify within 1-3 business days.',
          status: 'success',
          duration: 7000,
        });
        
        // Navigate to payment status or booking detail
        navigate(`/tenant/${paymentContext.type}s/${paymentContext.id}`, {
          state: { 
            message: 'Payment submitted for verification',
            paymentId: response.paymentId 
          }
        });
      } else {
        throw new Error(response.error?.message || 'Payment submission failed');
      }
      
    } catch (error) {
      toast({
        title: 'Payment Submission Failed',
        description: error.message,
        status: 'error',
        duration: 7000,
      });
    } finally {
      setUploading(false);
    }
  };
  
  const formatCurrencyInput = (value) => {
    const numericValue = value.replace(/[^0-9]/g, '');
    return new Intl.NumberFormat('id-ID').format(numericValue);
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <VStack spacing={8} align="stretch">
          {/* Header */}
          <VStack spacing={4} textAlign="center">
            <Heading size="lg">Manual Payment</Heading>
            <Text color="gray.600">
              Upload your payment proof for verification
            </Text>
          </VStack>
          
          {/* Payment Info */}
          <Card bg="blue.50" borderColor="blue.200">
            <CardBody>
              <VStack spacing={4}>
                <HStack justify="space-between" w="100%">
                  <Text fontWeight="semibold">Amount to Pay:</Text>
                  <Text fontSize="xl" fontWeight="bold" color="blue.600">
                    {formatCurrency(paymentContext?.amount || 0)}
                  </Text>
                </HStack>
                
                <Alert status="info" size="sm">
                  <AlertIcon />
                  <VStack align="start" spacing={1}>
                    <Text fontSize="sm" fontWeight="semibold">
                      Bank Transfer Information
                    </Text>
                    <Text fontSize="xs">
                      Account Name: Rusunawa Management<br />
                      Bank: BCA<br />
                      Account Number: 1234567890<br />
                      Please transfer the exact amount above
                    </Text>
                  </VStack>
                </Alert>
              </VStack>
            </CardBody>
          </Card>
          
          {/* Payment Form */}
          <Card>
            <CardBody>
              <form onSubmit={handleSubmit}>
                <VStack spacing={6} align="stretch">
                  {/* Payment Channel */}
                  <FormControl isInvalid={!!errors.paymentChannel}>
                    <FormLabel>Payment Channel</FormLabel>
                    <RadioGroup
                      value={formData.paymentChannel}
                      onChange={(value) => setFormData(prev => ({ ...prev, paymentChannel: value }))}
                    >
                      <SimpleGrid columns={{ base: 1, md: 2 }} spacing={3}>
                        {paymentChannels.map((channel) => (
                          <Box
                            key={channel.value}
                            p={4}
                            border="2px"
                            borderColor={formData.paymentChannel === channel.value ? 'brand.500' : 'gray.200'}
                            borderRadius="md"
                            cursor="pointer"
                            _hover={{ borderColor: 'brand.300' }}
                            onClick={() => setFormData(prev => ({ ...prev, paymentChannel: channel.value }))}
                          >
                            <Radio value={channel.value} colorScheme="brand">
                              <HStack>
                                <Icon as={channel.icon} />
                                <Text>{channel.label}</Text>
                              </HStack>
                            </Radio>
                          </Box>
                        ))}
                      </SimpleGrid>
                    </RadioGroup>
                    <FormErrorMessage>{errors.paymentChannel}</FormErrorMessage>
                  </FormControl>
                  
                  {/* Bank Details */}
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                    <FormControl isInvalid={!!errors.bankName} isRequired>
                      <FormLabel>Bank Name</FormLabel>
                      <Select
                        value={formData.bankName}
                        onChange={(e) => setFormData(prev => ({ ...prev, bankName: e.target.value }))}
                        placeholder="Select your bank"
                      >
                        {bankOptions.map(bank => (
                          <option key={bank} value={bank}>{bank}</option>
                        ))}
                      </Select>
                      <FormErrorMessage>{errors.bankName}</FormErrorMessage>
                    </FormControl>
                    
                    <FormControl isInvalid={!!errors.accountNumber} isRequired>
                      <FormLabel>Account Number</FormLabel>
                      <Input
                        value={formData.accountNumber}
                        onChange={(e) => setFormData(prev => ({ 
                          ...prev, 
                          accountNumber: e.target.value.replace(/\D/g, '') 
                        }))}
                        placeholder="Enter account number"
                        maxLength={20}
                      />
                      <FormErrorMessage>{errors.accountNumber}</FormErrorMessage>
                    </FormControl>
                  </SimpleGrid>
                  
                  <FormControl isInvalid={!!errors.accountHolderName} isRequired>
                    <FormLabel>Account Holder Name</FormLabel>
                    <Input
                      value={formData.accountHolderName}
                      onChange={(e) => setFormData(prev => ({ ...prev, accountHolderName: e.target.value }))}
                      placeholder="Enter account holder name"
                    />
                    <FormErrorMessage>{errors.accountHolderName}</FormErrorMessage>
                  </FormControl>
                  
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                    <FormControl isInvalid={!!errors.transferDate} isRequired>
                      <FormLabel>Transfer Date</FormLabel>
                      <Input
                        type="date"
                        value={formData.transferDate}
                        onChange={(e) => setFormData(prev => ({ ...prev, transferDate: e.target.value }))}
                        max={new Date().toISOString().split('T')[0]}
                        min={new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]}
                      />
                      <FormErrorMessage>{errors.transferDate}</FormErrorMessage>
                    </FormControl>
                    
                    <FormControl isInvalid={!!errors.transferAmount} isRequired>
                      <FormLabel>Transfer Amount</FormLabel>
                      <InputGroup>
                        <InputLeftElement>
                          <Text fontSize="sm" color="gray.500">Rp</Text>
                        </InputLeftElement>
                        <Input
                          value={formatCurrencyInput(formData.transferAmount)}
                          onChange={(e) => setFormData(prev => ({ 
                            ...prev, 
                            transferAmount: e.target.value.replace(/[^0-9]/g, '') 
                          }))}
                          placeholder="0"
                          textAlign="right"
                        />
                      </InputGroup>
                      <FormErrorMessage>{errors.transferAmount}</FormErrorMessage>
                    </FormControl>
                  </SimpleGrid>
                  
                  {/* Payment Proof Upload */}
                  <FormControl isInvalid={!!errors.file} isRequired>
                    <FormLabel>Payment Proof</FormLabel>
                    <VStack spacing={4} align="stretch">
                      <Input
                        type="file"
                        accept=".jpg,.jpeg,.png,.webp,.pdf"
                        onChange={handleFileSelect}
                        p={1}
                      />
                      <Text fontSize="sm" color="gray.500">
                        Upload a clear photo or scan of your transfer receipt (JPG, PNG, WebP, PDF, max 5MB)
                      </Text>
                      
                      {/* File Preview */}
                      {selectedFile && (
                        <Box
                          p={4}
                          border="2px"
                          borderColor="brand.200"
                          borderRadius="md"
                          bg="brand.50"
                        >
                          <HStack spacing={4}>
                            {previewUrl ? (
                              <Image
                                src={previewUrl}
                                alt="Payment proof preview"
                                maxH="100px"
                                maxW="100px"
                                objectFit="cover"
                                borderRadius="md"
                              />
                            ) : (
                              <Box
                                w="100px"
                                h="100px"
                                bg="gray.100"
                                borderRadius="md"
                                display="flex"
                                alignItems="center"
                                justifyContent="center"
                              >
                                <Icon as={FaFilePdf} boxSize={8} color="red.500" />
                              </Box>
                            )}
                            
                            <VStack align="start" spacing={1}>
                              <Text fontWeight="semibold">{selectedFile.name}</Text>
                              <Text fontSize="sm" color="gray.600">
                                {(selectedFile.size / 1024 / 1024).toFixed(2)} MB
                              </Text>
                              <Badge colorScheme="green">Ready to upload</Badge>
                            </VStack>
                            
                            <Spacer />
                            
                            <IconButton
                              icon={<CloseIcon />}
                              size="sm"
                              variant="ghost"
                              onClick={() => {
                                setSelectedFile(null);
                                setPreviewUrl(null);
                              }}
                            />
                          </HStack>
                        </Box>
                      )}
                    </VStack>
                    <FormErrorMessage>{errors.file}</FormErrorMessage>
                  </FormControl>
                  
                  {/* Additional Notes */}
                  <FormControl>
                    <FormLabel>Additional Notes (Optional)</FormLabel>
                    <Textarea
                      value={formData.notes}
                      onChange={(e) => setFormData(prev => ({ ...prev, notes: e.target.value }))}
                      placeholder="Any additional information about this payment..."
                      rows={3}
                    />
                  </FormControl>
                  
                  {/* Submit Button */}
                  <Button
                    type="submit"
                    colorScheme="brand"
                    size="lg"
                    isLoading={uploading}
                    loadingText="Uploading Payment Proof..."
                    w="100%"
                  >
                    Submit Payment Proof
                  </Button>
                </VStack>
              </form>
            </CardBody>
          </Card>
          
          {/* Important Notes */}
          <Alert status="warning">
            <AlertIcon />
            <VStack align="start" spacing={1}>
              <Text fontWeight="semibold">Important Notes:</Text>
              <Text fontSize="sm">
                • Admin verification takes 1-3 business days
              </Text>
              <Text fontSize="sm">
                • Ensure your payment proof is clear and readable
              </Text>
              <Text fontSize="sm">
                • Transfer amount must match the required amount (±Rp 1.000 for bank fees)
              </Text>
              <Text fontSize="sm">
                • You will receive email notification once verified
              </Text>
            </VStack>
          </Alert>
        </VStack>
      </Container>
    </TenantLayout>
  );
};

// Utility function for file to base64 conversion
const fileToBase64 = (file) => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onload = () => {
      // Remove data URL prefix to get pure base64
      const base64 = reader.result.split(',')[1];
      resolve(base64);
    };
    reader.onerror = (error) => reject(error);
  });
};
```

---

## 🌐 Midtrans Integration Flow

### **1. Midtrans Payment Component**
```jsx
// MidtransPayment.jsx - Secure Midtrans integration
const MidtransPayment = () => {
  const { bookingId, invoiceId } = useParams();
  const location = useLocation();
  const [paymentState, setPaymentState] = useState({
    status: 'initializing', // initializing, ready, processing, success, failed
    snapToken: null,
    orderId: null,
    error: null
  });
  
  const navigate = useNavigate();
  const toast = useToast();
  
  useEffect(() => {
    initializeMidtransPayment();
  }, []);
  
  const initializeMidtransPayment = async () => {
    try {
      // Get payment context from state or fetch from API
      let paymentData;
      if (location.state) {
        paymentData = location.state;
      } else {
        // Fetch from API if no state (e.g., page refresh)
        paymentData = await refetchPaymentData();
      }
      
      setPaymentState(prev => ({
        ...prev,
        status: 'ready',
        snapToken: paymentData.paymentToken,
        orderId: paymentData.orderId
      }));
      
      // Load Midtrans Snap
      loadMidtransSnap(paymentData.paymentToken);
      
    } catch (error) {
      setPaymentState(prev => ({
        ...prev,
        status: 'failed',
        error: error.message
      }));
    }
  };
  
  const refetchPaymentData = async () => {
    // Refetch payment data if page was refreshed
    const contextId = bookingId || invoiceId;
    const contextType = bookingId ? 'booking' : 'invoice';
    
    const response = await paymentService.getMidtransPaymentData({
      [contextType + 'Id']: contextId
    });
    
    if (!response.success) {
      throw new Error('Failed to load payment data');
    }
    
    return response.data;
  };
  
  const loadMidtransSnap = (snapToken) => {
    // Load Midtrans Snap script
    const script = document.createElement('script');
    script.src = 'https://app.sandbox.midtrans.com/snap/snap.js'; // Use production URL for live
    script.setAttribute('data-client-key', process.env.REACT_APP_MIDTRANS_CLIENT_KEY);
    
    script.onload = () => {
      // Initialize Snap
      window.snap.pay(snapToken, {
        onSuccess: handlePaymentSuccess,
        onPending: handlePaymentPending,
        onError: handlePaymentError,
        onClose: handlePaymentClosed
      });
    };
    
    script.onerror = () => {
      setPaymentState(prev => ({
        ...prev,
        status: 'failed',
        error: 'Failed to load payment gateway'
      }));
    };
    
    document.head.appendChild(script);
    
    // Cleanup function
    return () => {
      document.head.removeChild(script);
    };
  };
  
  const handlePaymentSuccess = async (result) => {
    setPaymentState(prev => ({ ...prev, status: 'processing' }));
    
    try {
      // Verify payment on backend
      const verificationResponse = await paymentService.verifyMidtransPayment({
        orderId: result.order_id,
        transactionId: result.transaction_id,
        grossAmount: result.gross_amount
      });
      
      if (verificationResponse.success) {
        setPaymentState(prev => ({ ...prev, status: 'success' }));
        
        toast({
          title: 'Payment Successful!',
          description: 'Your payment has been processed successfully.',
          status: 'success',
          duration: 5000,
        });
        
        // Navigate to success page
        setTimeout(() => {
          navigate(`/tenant/${bookingId ? 'bookings' : 'invoices'}/${bookingId || invoiceId}`, {
            state: { paymentSuccess: true }
          });
        }, 2000);
        
      } else {
        throw new Error('Payment verification failed');
      }
    } catch (error) {
      setPaymentState(prev => ({
        ...prev,
        status: 'failed',
        error: error.message
      }));
      
      toast({
        title: 'Payment Verification Failed',
        description: 'Please contact support if amount was deducted.',
        status: 'error',
        duration: 7000,
      });
    }
  };
  
  const handlePaymentPending = (result) => {
    toast({
      title: 'Payment Pending',
      description: 'Your payment is being processed. You will receive confirmation shortly.',
      status: 'info',
      duration: 7000,
    });
    
    navigate(`/tenant/${bookingId ? 'bookings' : 'invoices'}/${bookingId || invoiceId}`, {
      state: { paymentPending: true }
    });
  };
  
  const handlePaymentError = (result) => {
    setPaymentState(prev => ({
      ...prev,
      status: 'failed',
      error: result.status_message || 'Payment failed'
    }));
    
    toast({
      title: 'Payment Failed',
      description: result.status_message || 'An error occurred during payment.',
      status: 'error',
      duration: 7000,
    });
  };
  
  const handlePaymentClosed = () => {
    toast({
      title: 'Payment Cancelled',
      description: 'You can try again or choose a different payment method.',
      status: 'warning',
      duration: 5000,
    });
    
    navigate(-1); // Go back to payment method selection
  };
  
  const retryPayment = () => {
    setPaymentState(prev => ({ ...prev, status: 'ready', error: null }));
    if (paymentState.snapToken) {
      loadMidtransSnap(paymentState.snapToken);
    } else {
      initializeMidtransPayment();
    }
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <VStack spacing={8}>
          {/* Status Display */}
          {paymentState.status === 'initializing' && (
            <VStack spacing={4}>
              <Spinner size="xl" color="brand.500" />
              <Text>Initializing payment gateway...</Text>
            </VStack>
          )}
          
          {paymentState.status === 'ready' && (
            <VStack spacing={4}>
              <Icon as={FaCreditCard} boxSize={12} color="brand.500" />
              <Heading size="lg">Secure Payment</Heading>
              <Text textAlign="center" color="gray.600">
                Click "Pay Now" to proceed with your payment via Midtrans secure gateway
              </Text>
              <Button
                colorScheme="brand"
                size="lg"
                onClick={() => loadMidtransSnap(paymentState.snapToken)}
              >
                Pay Now
              </Button>
            </VStack>
          )}
          
          {paymentState.status === 'processing' && (
            <VStack spacing={4}>
              <Spinner size="xl" color="green.500" />
              <Text>Verifying payment...</Text>
              <Text fontSize="sm" color="gray.600">
                Please wait while we confirm your payment
              </Text>
            </VStack>
          )}
          
          {paymentState.status === 'success' && (
            <VStack spacing={4}>
              <Icon as={CheckCircleIcon} boxSize={16} color="green.500" />
              <Heading size="lg" color="green.600">Payment Successful!</Heading>
              <Text textAlign="center">
                Your payment has been processed successfully. Redirecting...
              </Text>
            </VStack>
          )}
          
          {paymentState.status === 'failed' && (
            <VStack spacing={4}>
              <Icon as={WarningIcon} boxSize={16} color="red.500" />
              <Heading size="lg" color="red.600">Payment Failed</Heading>
              <Text textAlign="center" color="gray.600">
                {paymentState.error}
              </Text>
              <HStack spacing={4}>
                <Button colorScheme="brand" onClick={retryPayment}>
                  Retry Payment
                </Button>
                <Button variant="outline" onClick={() => navigate(-1)}>
                  Choose Different Method
                </Button>
              </HStack>
            </VStack>
          )}
          
          {/* Security Notice */}
          <Box bg="green.50" p={4} borderRadius="md" border="1px" borderColor="green.200">
            <HStack>
              <Icon as={FaShieldAlt} color="green.500" />
              <VStack align="start" spacing={1}>
                <Text fontWeight="semibold" color="green.700">Secure Payment</Text>
                <Text fontSize="sm" color="green.600">
                  Your payment is protected by Midtrans security protocols and SSL encryption
                </Text>
              </VStack>
            </HStack>
          </Box>
        </VStack>
      </Container>
    </TenantLayout>
  );
};
```

---

## 🔄 Real-time Payment Status Synchronization

### **Database Triggers untuk Auto-sync**
```sql
-- Real-time payment status synchronization
CREATE OR REPLACE FUNCTION sync_payment_status()
RETURNS TRIGGER AS $$
BEGIN
    -- Update booking payment status when payment status changes
    IF TG_TABLE_NAME = 'payments' THEN
        UPDATE bookings 
        SET payment_status = NEW.status,
            updated_at = NOW()
        WHERE booking_id = (
            SELECT booking_id 
            FROM invoices 
            WHERE invoice_id = NEW.invoice_id
        );
        
        -- Update invoice status based on payments
        UPDATE invoices 
        SET status = CASE 
            WHEN NEW.status = 'verified' THEN 'paid'
            WHEN NEW.status = 'failed' THEN 'unpaid'
            WHEN NEW.status = 'pending' THEN 'partially_paid'
            ELSE status
        END,
        updated_at = NOW()
        WHERE invoice_id = NEW.invoice_id;
        
        -- Create notification for status change
        INSERT INTO notifications (
            user_id, type, title, message, 
            related_id, related_type, created_at
        ) VALUES (
            (SELECT t.user_id FROM tenants t 
             JOIN invoices i ON t.tenant_id = i.tenant_id 
             WHERE i.invoice_id = NEW.invoice_id),
            'payment_status',
            'Payment Status Updated',
            CASE 
                WHEN NEW.status = 'verified' THEN 'Your payment has been verified and approved.'
                WHEN NEW.status = 'failed' THEN 'Your payment verification failed. Please try again.'
                WHEN NEW.status = 'pending' THEN 'Your payment is being verified by admin.'
                ELSE 'Payment status updated.'
            END,
            NEW.payment_id,
            'payment',
            NOW()
        );
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER payment_status_sync_trigger
    AFTER INSERT OR UPDATE OF status ON payments
    FOR EACH ROW
    EXECUTE FUNCTION sync_payment_status();

-- Invoice amount recalculation trigger
CREATE OR REPLACE FUNCTION recalculate_invoice_amounts()
RETURNS TRIGGER AS $$
DECLARE
    invoice_record RECORD;
    total_paid DECIMAL(15,2);
    remaining_amount DECIMAL(15,2);
BEGIN
    -- Get invoice details
    SELECT * INTO invoice_record 
    FROM invoices 
    WHERE invoice_id = NEW.invoice_id;
    
    -- Calculate total paid amount
    SELECT COALESCE(SUM(amount), 0) INTO total_paid
    FROM payments 
    WHERE invoice_id = NEW.invoice_id 
    AND status = 'verified';
    
    -- Calculate remaining amount
    remaining_amount := invoice_record.total_amount - total_paid;
    
    -- Update invoice with new amounts
    UPDATE invoices 
    SET 
        paid_amount = total_paid,
        remaining_amount = GREATEST(remaining_amount, 0),
        status = CASE 
            WHEN remaining_amount <= 0 THEN 'paid'
            WHEN total_paid > 0 THEN 'partially_paid'
            ELSE 'unpaid'
        END,
        updated_at = NOW()
    WHERE invoice_id = NEW.invoice_id;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER invoice_amount_recalc_trigger
    AFTER INSERT OR UPDATE OR DELETE ON payments
    FOR EACH ROW
    EXECUTE FUNCTION recalculate_invoice_amounts();
```

### **Backend Payment Verification Service**
```go
// Comprehensive payment verification service
type PaymentVerificationService struct {
    repo          PaymentRepository
    midtransRepo  MidtransRepository
    emailService  EmailService
    logger        *log.Logger
}

// Verify manual payment
func (s *PaymentVerificationService) VerifyManualPayment(
    ctx context.Context,
    req *pb.VerifyManualPaymentRequest,
) (*pb.VerifyManualPaymentResponse, error) {
    
    // Get payment details
    payment, err := s.repo.GetPayment(ctx, req.PaymentId)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "payment not found")
    }
    
    // Validate admin permissions
    adminID := ctx.Value("user_id").(int64)
    if !s.hasVerificationPermission(ctx, adminID) {
        return nil, status.Errorf(codes.PermissionDenied, "insufficient permissions")
    }
    
    // Update payment status
    updateData := &entity.PaymentUpdate{
        Status:       req.Status, // 'verified' or 'failed'
        VerifiedBy:   adminID,
        VerifiedAt:   time.Now(),
        AdminNotes:   req.AdminNotes,
    }
    
    err = s.repo.UpdatePaymentStatus(ctx, req.PaymentId, updateData)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to update payment: %v", err)
    }
    
    // Send notification to tenant
    if err := s.sendPaymentStatusNotification(ctx, payment, req.Status); err != nil {
        s.logger.Printf("Failed to send notification: %v", err)
    }
    
    // Log verification action
    s.logVerificationAction(ctx, adminID, req.PaymentId, req.Status, req.AdminNotes)
    
    return &pb.VerifyManualPaymentResponse{
        Success: true,
        Message: fmt.Sprintf("Payment %s successfully", req.Status),
    }, nil
}

// Verify Midtrans callback
func (s *PaymentVerificationService) HandleMidtransCallback(
    ctx context.Context,
    req *pb.MidtransCallbackRequest,
) (*pb.MidtransCallbackResponse, error) {
    
    // Verify signature
    if !s.verifyMidtransSignature(req) {
        return nil, status.Errorf(codes.Unauthenticated, "invalid signature")
    }
    
    // Get transaction details from Midtrans
    transactionDetail, err := s.midtransRepo.GetTransactionStatus(ctx, req.OrderId)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to get transaction status: %v", err)
    }
    
    // Find corresponding payment
    payment, err := s.repo.GetPaymentByOrderId(ctx, req.OrderId)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "payment not found for order: %s", req.OrderId)
    }
    
    // Validate transaction amount
    if transactionDetail.GrossAmount != payment.Amount {
        return nil, status.Errorf(codes.InvalidArgument, "amount mismatch")
    }
    
    // Map Midtrans status to internal status
    internalStatus := s.mapMidtransStatus(transactionDetail.TransactionStatus)
    
    // Update payment status
    updateData := &entity.PaymentUpdate{
        Status:              internalStatus,
        MidtransOrderId:     req.OrderId,
        MidtransTransactionId: transactionDetail.TransactionId,
        PaymentType:         transactionDetail.PaymentType,
        VerifiedAt:          time.Now(),
        ExternalResponse:    transactionDetail.RawResponse,
    }
    
    err = s.repo.UpdatePaymentStatus(ctx, payment.PaymentId, updateData)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to update payment: %v", err)
    }
    
    // Send notification
    if err := s.sendPaymentStatusNotification(ctx, payment, internalStatus); err != nil {
        s.logger.Printf("Failed to send notification: %v", err)
    }
    
    return &pb.MidtransCallbackResponse{
        Success: true,
        Message: "Callback processed successfully",
    }, nil
}

func (s *PaymentVerificationService) mapMidtransStatus(midtransStatus string) string {
    statusMap := map[string]string{
        "capture":    "verified",
        "settlement": "verified",
        "pending":    "pending",
        "deny":       "failed",
        "cancel":     "failed",
        "expire":     "expired",
        "failure":    "failed",
    }
    
    if status, exists := statusMap[midtransStatus]; exists {
        return status
    }
    
    return "pending" // Default fallback
}

func (s *PaymentVerificationService) sendPaymentStatusNotification(
    ctx context.Context,
    payment *entity.Payment,
    status string,
) error {
    
    // Get tenant details
    tenant, err := s.repo.GetTenantByPayment(ctx, payment.PaymentId)
    if err != nil {
        return err
    }
    
    // Prepare email content
    var subject, message string
    switch status {
    case "verified":
        subject = "Payment Verified Successfully"
        message = fmt.Sprintf(
            "Dear %s,\n\nYour payment of %s has been verified and approved.\n\nPayment Details:\n- Amount: %s\n- Payment ID: #%d\n- Verified Date: %s\n\nThank you for your payment!",
            tenant.Name,
            formatCurrency(payment.Amount),
            formatCurrency(payment.Amount),
            payment.PaymentId,
            time.Now().Format("2006-01-02 15:04:05"),
        )
    case "failed":
        subject = "Payment Verification Failed"
        message = fmt.Sprintf(
            "Dear %s,\n\nUnfortunately, your payment verification has failed.\n\nPayment Details:\n- Amount: %s\n- Payment ID: #%d\n\nPlease check your payment proof and try again, or contact our support team.",
            tenant.Name,
            formatCurrency(payment.Amount),
            payment.PaymentId,
        )
    default:
        subject = "Payment Status Update"
        message = fmt.Sprintf(
            "Dear %s,\n\nYour payment status has been updated to: %s\n\nPayment ID: #%d\nAmount: %s",
            tenant.Name,
            status,
            payment.PaymentId,
            formatCurrency(payment.Amount),
        )
    }
    
    // Send email
    emailData := &EmailData{
        To:      tenant.Email,
        Subject: subject,
        Body:    message,
        Type:    "payment_notification",
    }
    
    return s.emailService.SendEmail(ctx, emailData)
}
```

---

**🎯 Summary**: Sistem pembayaran ini menyediakan flexibility dengan dual payment methods, security dengan comprehensive verification, dan user experience yang seamless dengan real-time status updates. Backend mengimplementasikan robust business logic dengan automatic synchronization dan comprehensive error handling, sementara frontend memberikan interface yang intuitif untuk berbagai skenario pembayaran.
