import React, { useState, useEffect } from 'react';
import { 
  Box, Container, Heading, Text, Button, VStack, HStack,
  Spinner, Alert, AlertIcon, SimpleGrid, Card, CardBody,
  Image, Radio, RadioGroup, Stack, Badge, Divider,
  useToast, useDisclosure, Icon, Modal, ModalOverlay, 
  ModalContent, ModalHeader, ModalBody, ModalCloseButton
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { FaCheck, FaArrowLeft, FaCreditCard, FaMobileAlt, FaStore, FaWallet } from 'react-icons/fa';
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
      
      // Fetch payment methods
      const methodsResponse = await paymentService.getPaymentMethods();
      setPaymentMethods(methodsResponse.methods || []);
      
      // Set default payment method if available
      if (methodsResponse.methods && methodsResponse.methods.length > 0) {
        setSelectedMethod(methodsResponse.methods[0].methodId.toString());
      }
      
    } catch (err) {
      console.error('Error fetching data:', err);
      setError(err.message || 'Failed to load payment information');
    } finally {
      setLoading(false);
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
      
      // Generate invoice with payment link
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
      
      // Parse out the invoice ID from the response
      let invoiceId = response.invoice?.invoiceId;
      
      // If invoiceId is 0, try to use the invoiceNo to extract the ID
      if (!invoiceId || invoiceId === 0) {
        const invoiceNo = response.invoice?.invoiceNo;
        if (invoiceNo) {
          // Try to parse ID from invoice number (e.g., "INV-1-1749382135" => 1)
          const matches = invoiceNo.match(/INV-(\d+)-/);
          if (matches && matches[1]) {
            invoiceId = parseInt(matches[1], 10);
            console.log(`Extracted invoice ID ${invoiceId} from invoice number ${invoiceNo}`);
          }
        }
      }
      
      // As a last resort, try to use the booking ID if we still don't have an invoice ID
      if (!invoiceId && bookingId) {
        // For manual payments, we can proceed with just the booking ID
        if (parseInt(selectedMethod) === 2) {
          console.log("Using booking ID for manual payment:", bookingId);
          
          // Redirect to manual payment page with the booking ID
          navigate(`/bookings/${bookingId}/manual-payment`);
          return;
        }
      }
      
      // Handle based on payment method
      if (parseInt(selectedMethod) === 2) {
        // Manual payment
        if (invoiceId) {
          navigate(`/invoices/${invoiceId}/manual-payment`);
        } else {
          console.log("Invoice ID not found in response:", response);
          toast({
            title: "Warning",
            description: "Invoice created but ID not found. Redirecting to bookings.",
            status: "warning",
            duration: 5000,
            isClosable: true,
          });
          
          // Fallback to bookings list
          navigate("/tenant/bookings");
        }
      } else {
        // Online payment via Midtrans
        // Store payment URL for the modal
        const paymentUrl = response.paymentLink?.url || response.payment_url;
        
        if (paymentUrl) {
          setMidtransUrl(paymentUrl);
          onOpen(); // Open the Midtrans payment modal
        } else {
          console.error("Payment URL not found in response:", response);
          toast({
            title: 'Error',
            description: 'Failed to get payment URL. Please try again.',
            status: 'error',
            duration: 5000,
            isClosable: true,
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
    // Navigate back to booking details
    navigate(`/tenant/bookings/${booking.bookingId}`);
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
        <Container maxW="container.md" py={8}>
          <VStack spacing={4} align="stretch">
            <Button 
              leftIcon={<FaArrowLeft />} 
              variant="outline" 
              onClick={() => navigate('/tenant/bookings')}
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
        <VStack spacing={8} align="stretch">
          <Button 
            leftIcon={<FaArrowLeft />} 
            variant="outline" 
            onClick={() => navigate(`/tenant/bookings/${booking.bookingId}`)}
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
