import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  VStack,
  HStack,
  Flex,
  Icon,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Spinner,
  Divider,
  Card,
  CardBody,
  CardHeader,
  CardFooter,
  Badge,
  SimpleGrid,
  Image,
  useColorModeValue,
  useToast
} from '@chakra-ui/react';
import {
  FaCheckCircle,
  FaTimesCircle,
  FaExclamationTriangle,
  FaMoneyBillWave,
  FaFileInvoice,
  FaArrowLeft,
  FaHome,
  FaCalendarAlt
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import invoiceService from '../../services/invoiceService';
import { formatCurrency } from '../../components/helpers/typeConverters';
import { formatDate, formatDateTime } from '../../components/helpers/dateFormatter';

const PaymentConfirmation = () => {
  const { paymentId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [payment, setPayment] = useState(null);
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [paymentStatus, setPaymentStatus] = useState('pending'); // pending, success, failed
  
  // Move ALL color mode hooks to the top level - no conditional calls
  const successBg = useColorModeValue('green.50', 'green.900');
  const successColor = useColorModeValue('green.700', 'green.200');
  const failedBg = useColorModeValue('red.50', 'red.900');
  const failedColor = useColorModeValue('red.700', 'red.200');
  const pendingBg = useColorModeValue('yellow.50', 'yellow.900');
  const pendingColor = useColorModeValue('yellow.700', 'yellow.200');
  const cardBg = useColorModeValue('white', 'gray.700');
  const highlightBg = useColorModeValue('gray.50', 'gray.800'); // For the Flex bg that was conditional
  
  // Use regular functions to get colors based on status instead of conditional hook calls
  const getBgColor = () => {
    switch (paymentStatus) {
      case 'success': return successBg;
      case 'failed': return failedBg;
      default: return pendingBg;
    }
  };

  const getTextColor = () => {
    switch (paymentStatus) {
      case 'success': return successColor;
      case 'failed': return failedColor;
      default: return pendingColor;
    }
  };
  
  // Fetch payment details
  useEffect(() => {
    const fetchPaymentData = async () => {
      try {
        setLoading(true);
        
        // Since we don't have a direct API endpoint for payment, check the invoice
        const invoiceData = await findInvoiceByPaymentId(paymentId);
        
        if (invoiceData) {
          setInvoice(invoiceData);
          
          // Check payment status from the invoice status
          if (invoiceData.status === 'paid') {
            setPaymentStatus('success');
          } else if (invoiceData.status === 'failed') {
            setPaymentStatus('failed');
          } else {
            setPaymentStatus('pending');
          }
        } else {
          throw new Error('Payment information not found');
        }
        
      } catch (error) {
        console.error('Error fetching payment data:', error);
        setError(error.message || 'Failed to load payment information');
      } finally {
        setLoading(false);
      }
    };
    
    fetchPaymentData();
    
    // Poll for payment status updates every 5 seconds if payment is pending
    const pollInterval = setInterval(() => {
      if (paymentStatus === 'pending') {
        checkPaymentStatus();
      }
    }, 5000);
    
    return () => clearInterval(pollInterval);
  }, [paymentId]);
  
  // Simulate finding invoice by payment ID
  // In a real implementation, this would be an API call
  const findInvoiceByPaymentId = async (paymentId) => {
    try {
      // This is a simplification - in reality you'd have an API endpoint to get payment info
      // For now we'll just fetch recent invoices and find one with matching payment ID
      const response = await invoiceService.getTenantInvoices();
      
      if (response && response.invoices) {
        return response.invoices.find(inv => 
          inv.midtrans_payment_id === paymentId || 
          (inv.payment && inv.payment.payment_id === parseInt(paymentId))
        );
      }
      return null;
    } catch (error) {
      console.error('Error finding invoice:', error);
      return null;
    }
  };
  
  // Check for payment status updates
  const checkPaymentStatus = async () => {
    try {
      if (!invoice) return;
      
      // Fetch the latest invoice data
      const response = await invoiceService.getInvoice(invoice.invoice_id);
      
      if (response && response.invoice) {
        setInvoice(response.invoice);
        
        // Update payment status
        if (response.invoice.status === 'paid') {
          setPaymentStatus('success');
          
          // Show success toast
          toast({
            title: 'Payment Successful',
            description: 'Your payment has been processed successfully.',
            status: 'success',
            duration: 5000,
            isClosable: true,
          });
        } else if (response.invoice.status === 'failed') {
          setPaymentStatus('failed');
          
          // Show error toast
          toast({
            title: 'Payment Failed',
            description: 'There was an issue with your payment.',
            status: 'error',
            duration: 5000,
            isClosable: true,
          });
        }
      }
    } catch (error) {
      console.error('Error checking payment status:', error);
    }
  };
  
  // Get icon based on payment status
  const getStatusIcon = () => {
    switch (paymentStatus) {
      case 'success': return FaCheckCircle;
      case 'failed': return FaTimesCircle;
      default: return FaExclamationTriangle;
    }
  };
  
  // Get status text based on payment status
  const getStatusText = () => {
    switch (paymentStatus) {
      case 'success': return 'Payment Successful';
      case 'failed': return 'Payment Failed';
      default: return 'Payment Pending';
    }
  };
  
  // Get description text based on payment status
  const getStatusDescription = () => {
    switch (paymentStatus) {
      case 'success':
        return 'Your payment has been processed successfully. Your booking is now confirmed.';
      case 'failed':
        return 'There was an issue with your payment. Please try again or choose another payment method.';
      default:
        return 'Your payment is being processed. This may take a few moments.';
    }
  };

  // Render component based on loading state
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Flex direction="column" align="center" justify="center" minH="60vh">
            <Spinner size="xl" color="brand.500" thickness="4px" mb={4} />
            <Heading size="md">Checking payment status...</Heading>
            <Text mt={2} color="gray.500">
              Please wait while we confirm your payment details.
            </Text>
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Alert status="error" borderRadius="md" mb={6}>
            <AlertIcon />
            <Box>
              <AlertTitle>Payment Error</AlertTitle>
              <AlertDescription>{error}</AlertDescription>
            </Box>
          </Alert>
          <Button leftIcon={<FaArrowLeft />} onClick={() => navigate('/tenant/bookings')}>
            Back to Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Card 
          bg={getBgColor()}
          color={getTextColor()}
          borderRadius="lg"
          mb={6}
          p={6}
        >
          <Flex direction="column" align="center" textAlign="center">
            <Icon as={getStatusIcon()} boxSize={16} mb={4} />
            <Heading size="xl" mb={2}>{getStatusText()}</Heading>
            <Text fontSize="lg">{getStatusDescription()}</Text>
            
            {paymentStatus === 'pending' && (
              <Flex align="center" mt={4}>
                <Spinner size="sm" mr={2} />
                <Text>Checking payment status...</Text>
              </Flex>
            )}
          </Flex>
        </Card>
        
        {invoice && (
          <Card borderRadius="md" boxShadow="md" mb={6}>
            <CardHeader pb={0}>
              <Heading size="md">Payment Details</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                <Box>
                  <Text color="gray.500" fontSize="sm">Invoice Number</Text>
                  <Text fontWeight="medium">{invoice.invoice_no}</Text>
                </Box>
                <Box>
                  <Text color="gray.500" fontSize="sm">Payment Date</Text>
                  <Text fontWeight="medium">
                    {invoice.paid_at && paymentStatus === 'success' 
                      ? formatDateTime(invoice.paid_at) 
                      : 'Not yet paid'}
                  </Text>
                </Box>
                <Box>
                  <Text color="gray.500" fontSize="sm">Payment Method</Text>
                  <Text fontWeight="medium">{invoice.payment_method || 'Online Payment'}</Text>
                </Box>
                <Box>
                  <Text color="gray.500" fontSize="sm">Amount</Text>
                  <Text fontWeight="bold" fontSize="lg" color="brand.500">
                    {formatCurrency(invoice.amount)}
                  </Text>
                </Box>
              </SimpleGrid>
              
              <Divider my={4} />
              
              {invoice.booking && (
                <Box>
                  <Text color="gray.500" fontSize="sm" mb={2}>Booking Information</Text>
                  <Flex 
                    bg={highlightBg} // Use the pre-defined hook value here instead of calling the hook conditionally
                    p={3}
                    borderRadius="md"
                    align="center"
                    gap={3}
                  >
                    <Icon as={FaCalendarAlt} color="brand.500" boxSize={6} />
                    <Box>
                      <Text fontWeight="medium">{invoice.booking.room?.name || 'Room Booking'}</Text>
                      <Text fontSize="sm">
                        {formatDate(invoice.booking.check_in)} to {formatDate(invoice.booking.check_out)}
                      </Text>
                    </Box>
                    <Badge 
                      ml="auto" 
                      colorScheme={paymentStatus === 'success' ? 'green' : 'yellow'}
                    >
                      {paymentStatus === 'success' ? 'Confirmed' : 'Pending'}
                    </Badge>
                  </Flex>
                </Box>
              )}
            </CardBody>
          </Card>
        )}
        
        <Flex gap={4} justify="center">
          <Button 
            leftIcon={<FaHome />} 
            onClick={() => navigate('/tenant')}
            variant="outline"
          >
            Home
          </Button>
          
          {invoice && (
            <>
              <Button
                leftIcon={<FaFileInvoice />}
                onClick={() => navigate(`/tenant/invoices/${invoice.invoice_id}`)}
                colorScheme="blue"
              >
                View Invoice
              </Button>
              
              {invoice.booking && (
                <Button
                  leftIcon={<FaCalendarAlt />}
                  onClick={() => navigate(`/tenant/bookings/${invoice.booking.booking_id}`)}
                  colorScheme="brand"
                >
                  View Booking
                </Button>
              )}
            </>
          )}
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default PaymentConfirmation;
