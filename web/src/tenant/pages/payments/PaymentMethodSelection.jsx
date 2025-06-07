import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  VStack,
  RadioGroup,
  Radio,
  Button,
  Text,
  Alert,
  AlertIcon,
  Divider,
  Flex,
  Spinner,
  useToast
} from '@chakra-ui/react';
import TenantLayout from '../../components/layout/TenantLayout';
import BookingSummary from '../../components/booking/BookingSummary';
import { useTenantAuth } from '../../context/tenantAuthContext';
import bookingService from '../../services/bookingService';
import invoiceService from '../../services/invoiceService';

const PaymentMethodSelection = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { tenant } = useTenantAuth();
  
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [paymentMethods, setPaymentMethods] = useState([]);
  const [selectedMethod, setSelectedMethod] = useState('1'); // Default to Midtrans (ID: 1)
  
  useEffect(() => {
    const fetchBookingAndPaymentMethods = async () => {
      try {
        setLoading(true);
        
        // Fetch booking details
        const bookingResponse = await bookingService.getBooking(bookingId);
        if (!bookingResponse.booking) {
          throw new Error('Booking not found');
        }
        setBooking(bookingResponse.booking);
        
        // Fetch payment methods
        const methodsResponse = await invoiceService.getPaymentMethods();
        if (methodsResponse.methods) {
          setPaymentMethods(methodsResponse.methods);
          
          // Set default selected method to the first available method
          if (methodsResponse.methods.length > 0) {
            setSelectedMethod(methodsResponse.methods[0].method_id.toString());
          }
        }
        
        setError(null);
      } catch (err) {
        console.error('Error fetching data:', err);
        setError(err.message || 'Failed to load booking or payment methods');
      } finally {
        setLoading(false);
      }
    };
    
    fetchBookingAndPaymentMethods();
  }, [bookingId]);
  
  const handleProceedToPayment = async () => {
    try {
      setSubmitting(true);
      
      // Generate an invoice with the selected payment method
      const response = await invoiceService.generateInvoiceWithPaymentLink(
        bookingId,
        parseInt(selectedMethod)
      );
      
      if (!response.invoice) {
        throw new Error('Failed to generate invoice');
      }
      
      toast({
        title: 'Success',
        description: 'Invoice generated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      // Navigate to payment page based on payment method
      if (selectedMethod === '1') { // Midtrans
        // If there's a payment link URL, redirect to it
        if (response.payment_link && response.payment_link.url) {
          window.location.href = response.payment_link.url;
          return;
        }
      }
      
      // Default: navigate to invoice details
      navigate(`/tenant/invoices/${response.invoice.invoice_id}`);
      
    } catch (err) {
      console.error('Payment process error:', err);
      toast({
        title: 'Error',
        description: err.message || 'Failed to process payment',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8} textAlign="center">
          <Spinner size="xl" color="brand.500" />
          <Text mt={4}>Loading payment information...</Text>
        </Container>
      </TenantLayout>
    );
  }
  
  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
          <Button 
            mt={4} 
            onClick={() => navigate('/tenant/bookings')}
            colorScheme="brand"
          >
            Back to Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Heading as="h1" size="xl" mb={6}>Choose Payment Method</Heading>
        
        <Flex direction={{ base: 'column', md: 'row' }} gap={8}>
          {/* Booking Summary */}
          <Box flex="1">
            <Heading as="h2" size="md" mb={4}>Booking Details</Heading>
            <BookingSummary booking={booking} showActions={false} />
          </Box>
          
          {/* Payment Method Selection */}
          <VStack flex="1" align="stretch" spacing={6}>
            <Heading as="h2" size="md">Payment Method</Heading>
            
            <RadioGroup onChange={setSelectedMethod} value={selectedMethod}>
              <VStack align="stretch" spacing={4}>
                {paymentMethods.map(method => (
                  <Box 
                    key={method.method_id}
                    borderWidth="1px"
                    borderRadius="md"
                    p={4}
                    borderColor={selectedMethod === method.method_id.toString() ? "brand.500" : "gray.200"}
                  >
                    <Radio value={method.method_id.toString()}>
                      <Text fontWeight="medium">{method.name === 'midtrans' ? 'Online Payment' : 'Manual Transfer'}</Text>
                      <Text fontSize="sm" color="gray.500">
                        {method.name === 'midtrans' 
                          ? 'Pay using credit card, e-wallet, or virtual account'
                          : 'Transfer manually and upload your payment receipt'
                        }
                      </Text>
                    </Radio>
                  </Box>
                ))}
              </VStack>
            </RadioGroup>
            
            <Divider />
            
            <Button 
              colorScheme="brand" 
              size="lg"
              isLoading={submitting}
              onClick={handleProceedToPayment}
            >
              {selectedMethod === '1' ? 'Proceed to Payment Gateway' : 'Continue'}
            </Button>
          </VStack>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default PaymentMethodSelection;
