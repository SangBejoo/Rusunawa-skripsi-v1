import React, { useState, useEffect } from 'react';
import { 
  Box, Container, Heading, Text, Button, VStack, HStack,
  Spinner, Alert, AlertIcon, SimpleGrid, Card, CardBody,
  Image, Radio, RadioGroup, Stack, Badge, Divider,
  useToast, useDisclosure, Icon, Modal, ModalOverlay, 
  ModalContent, ModalHeader, ModalBody, ModalCloseButton
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { FaCheck, FaArrowLeft, FaCreditCard, FaMobileAlt, FaStore, FaWallet, FaMoneyBillWave, FaGlobe } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import PaymentSummary from '../../components/payment/PaymentSummary';
import MidtransPaymentRedirect from '../../components/payment/MidtransPaymentRedirect';
import bookingService from '../../services/bookingService';
import paymentService from '../../services/paymentService';
import { validateId } from '../../utils/apiUtils';

const PaymentMethodSelection = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const [selectedMethod, setSelectedMethod] = useState(null);
  const [loading, setLoading] = useState(true);
  const [processing, setProcessing] = useState(false);
  const [booking, setBooking] = useState(null);
  const [paymentMethods, setPaymentMethods] = useState([]);
  const [error, setError] = useState(null);
  const [midtransUrl, setMidtransUrl] = useState(null);
  const [generatedInvoiceId, setGeneratedInvoiceId] = useState(null);

  // Fetch booking and payment methods
  useEffect(() => {
    fetchData();
  }, [bookingId]);

  // Refactored fetchData to properly integrate with backend
  const fetchData = async () => {
    try {
      setLoading(true);
      setError(null);
      
      // Validate booking ID before proceeding
      const validBookingId = validateId(bookingId);
      if (!validBookingId) {
        throw new Error(`Invalid booking ID: ${bookingId}`);
      }
      
      // Fetch booking details
      const bookingResponse = await bookingService.getBooking(validBookingId);
      
      if (!bookingResponse || !bookingResponse.booking) {
        throw new Error('Booking not found');
      }
      
      setBooking(bookingResponse.booking);
      
      // Fetch payment methods from backend
      const methodsResponse = await paymentService.getPaymentMethods();
      
      // Ensure proper structure of payment methods
      if (!methodsResponse.methods || !Array.isArray(methodsResponse.methods)) {
        console.warn("Payment methods response format unexpected:", methodsResponse);
        setPaymentMethods([]);
      } else {
        // Format payment methods for display
        const formattedMethods = methodsResponse.methods.map(method => ({
          methodId: method.methodId?.toString() || method.id?.toString(),
          name: method.name,
          description: method.description,
          icon: getPaymentMethodIcon(method.name),
          enabled: method.enabled ?? true
        }));
        
        setPaymentMethods(formattedMethods);
        
        // Set default payment method if available
        if (formattedMethods.length > 0) {
          // Find first enabled method
          const defaultMethod = formattedMethods.find(m => m.enabled);
          if (defaultMethod) {
            setSelectedMethod(defaultMethod.methodId);
          }
        }
      }
    } catch (err) {
      console.error('Error fetching data:', err);
      setError(err.message || 'Failed to load payment information');
    } finally {
      setLoading(false);
    }
  };

  // Helper function to get icons for payment methods
  const getPaymentMethodIcon = (methodName) => {
    const methodNameLower = methodName?.toLowerCase();
    
    if (methodNameLower?.includes('manual') || methodNameLower?.includes('transfer')) {
      return FaMoneyBillWave;
    } else if (methodNameLower?.includes('credit') || methodNameLower?.includes('card')) {
      return FaCreditCard;
    } else if (methodNameLower?.includes('midtrans')) {
      return FaGlobe;
    } else {
      return FaMoneyBillWave; // Default icon
    }
  };

  // Process payment by generating an invoice
  const handleProceed = async () => {
    if (!selectedMethod) {
      toast({
        title: 'Error',
        description: 'Please select a payment method',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    // Check if booking exists
    if (!booking || !booking.bookingId) {
      toast({
        title: 'Error',
        description: 'Booking information is missing',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      setProcessing(true);
      
      // Generate invoice with payment link using the correct endpoint
      const response = await paymentService.generateInvoice(
        booking.bookingId, 
        parseInt(selectedMethod)
      );
      
      console.log("Payment generation response:", response);
      
      toast({
        title: 'Success',
        description: 'Payment process initiated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });

      // Get payment method details
      const methodDetails = paymentMethods.find(m => m.methodId === parseInt(selectedMethod));
      const isManualPayment = methodDetails?.name?.toLowerCase().includes('manual');
      
      // Parse invoice ID from the response
      const invoiceId = response.invoice?.invoiceId || response.invoice_id;
      
      if (isManualPayment) {
        if (invoiceId) {
          // For manual payments, redirect to manual payment page with invoice ID
          navigate(`/tenant/invoices/${invoiceId}/manual-payment`);
        } else {
          // Fallback to using booking ID
          navigate(`/tenant/bookings/${booking.bookingId}/manual-payment`);
        }
      } else {
        // For Midtrans payments, redirect to Midtrans payment page
        const paymentUrl = response.payment_url || response.paymentLink?.url;
        
        if (invoiceId) {
          // Navigate to Midtrans payment page with payment URL in state
          navigate(`/tenant/invoices/${invoiceId}/midtrans-payment`, {
            state: { paymentUrl }
          });
        } else {
          // Fallback to using booking ID
          navigate(`/tenant/bookings/${booking.bookingId}/midtrans-payment`, {
            state: { paymentUrl }
          });
        }
      }
    } catch (err) {
      console.error('Error processing payment:', err);
      toast({
        title: 'Payment Error',
        description: err.message || 'Failed to process payment',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessing(false);
    }
  };
  // Handle Midtrans payment completion
  const handlePaymentComplete = () => {
    onClose();
    toast({
      title: 'Payment Initiated',
      description: 'Your payment is being processed. You will be notified once it is confirmed.',
      status: 'success',
      duration: 5000,
      isClosable: true,
    });
    
    // Try to extract transaction ID from payment URL
    let transactionId = null;
    if (midtransUrl) {
      const urlTransactionIdMatch = midtransUrl.match(/\/([^/]+)$/);
      transactionId = urlTransactionIdMatch ? urlTransactionIdMatch[1] : null;
    }
    
    // Navigate to payment status page if we have a transaction ID
    if (transactionId) {
      navigate(`/payments/status?transaction_id=${transactionId}`);
    } else {
      // Otherwise, navigate back to booking details
      navigate(`/bookings/${booking.bookingId}`);
    }
  };

  // Handle cancellation of Midtrans payment
  const handlePaymentCancel = () => {
    onClose();
    // Navigate back to booking details
    navigate(`/tenant/bookings/${booking.bookingId}`);
  };

  // Show loading state
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <VStack spacing={8} align="center">
            <Spinner size="xl" thickness="4px" color="brand.500" />
            <Text>Loading payment options...</Text>
          </VStack>
        </Container>
      </TenantLayout>
    );
  }

  // Show error state
  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>      <VStack spacing={4} align="stretch">
            <Button 
              leftIcon={<FaArrowLeft />} 
              variant="outline" 
              onClick={() => navigate('/bookings')}
            >
              Back to Bookings
            </Button>
            
            <Alert status="error" borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
            
            <Button onClick={fetchData} colorScheme="blue">
              Retry
            </Button>
          </VStack>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <VStack spacing={8} align="stretch">          <Button 
            leftIcon={<FaArrowLeft />} 
            variant="outline" 
            onClick={() => navigate(`/bookings/${booking.bookingId}`)}
            alignSelf="flex-start"
          >
            Back to Booking
          </Button>
          
          <Heading size="lg">Choose Payment Method</Heading>
          
          <PaymentSummary booking={booking} />
          
          <Box>
            <Text fontSize="lg" fontWeight="semibold" mb={4}>
              Select your preferred payment method:
            </Text>
            
            <RadioGroup onChange={setSelectedMethod} value={selectedMethod}>
              <Stack direction="column" spacing={4}>
                {paymentMethods.map(method => (
                  <Card 
                    key={method.methodId} 
                    variant={selectedMethod === method.methodId.toString() ? 'filled' : 'outline'}
                    borderWidth={selectedMethod === method.methodId.toString() ? 2 : 1}
                    borderColor={selectedMethod === method.methodId.toString() ? 'brand.500' : 'gray.200'}
                  >
                    <CardBody>
                      <Radio 
                        value={method.methodId.toString()} 
                        isChecked={selectedMethod === method.methodId.toString()}
                        size="lg"
                        colorScheme="brand"
                      >
                        <HStack spacing={3}>
                          <Icon 
                            as={method.name === 'midtrans' ? FaCreditCard : FaMobileAlt} 
                            boxSize={6} 
                            color="brand.500"
                          />
                          <VStack align="start" spacing={0}>
                            <Text fontWeight="bold">
                              {method.name === 'midtrans' ? 'Online Payment' : 'Manual Transfer'}
                            </Text>
                            <Text fontSize="sm" color="gray.600">
                              {method.name === 'midtrans' 
                                ? 'Credit Card, Bank Transfer, E-Wallet, QRIS' 
                                : 'Transfer to our bank account and upload receipt'}
                            </Text>
                          </VStack>
                        </HStack>
                      </Radio>
                    </CardBody>
                  </Card>
                ))}
              </Stack>
            </RadioGroup>
          </Box>
          
          <Divider />
          
          <Button 
            size="lg" 
            colorScheme="brand" 
            onClick={handleProceed}
            isLoading={processing}
            loadingText="Processing"
            isDisabled={!selectedMethod || !booking}
          >
            Proceed to Payment
          </Button>
        </VStack>
      </Container>

      {/* Midtrans Payment Modal */}
      <Modal isOpen={isOpen} onClose={onClose} closeOnOverlayClick={false} size="md">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Complete Payment</ModalHeader>
          <ModalCloseButton />
          <ModalBody pb={6}>
            <MidtransPaymentRedirect
              paymentUrl={midtransUrl}
              onComplete={handlePaymentComplete}
              onCancel={handlePaymentCancel}
            />
          </ModalBody>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

export default PaymentMethodSelection;
