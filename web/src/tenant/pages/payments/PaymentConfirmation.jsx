import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Button,
  VStack,
  HStack,
  Alert,
  AlertIcon,
  Spinner,
  Divider,
  Flex,
  useColorModeValue,
  Link
} from '@chakra-ui/react';
import { FaCheckCircle, FaArrowLeft, FaDownload, FaHome, FaFileInvoice } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import BookingTimeline from '../../components/booking/BookingTimeline';
import invoiceService from '../../services/invoiceService';
import paymentService from '../../services/paymentService';
import bookingService from '../../services/bookingService';
import { formatCurrency } from '../../components/helpers/typeConverters';
import { formatDate, formatDateTime } from '../../components/helpers/dateFormatter';

const PaymentConfirmation = () => {
  const { paymentId } = useParams();
  const navigate = useNavigate();
  
  const [payment, setPayment] = useState(null);
  const [invoice, setInvoice] = useState(null);
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchPaymentDetails = async () => {
      try {
        setLoading(true);
        
        // Fetch payment details
        const paymentResponse = await paymentService.getPayment(paymentId);
        if (!paymentResponse || !paymentResponse.payment) {
          throw new Error('Payment not found');
        }
        setPayment(paymentResponse.payment);
        
        // Fetch invoice details
        if (paymentResponse.payment.invoice_id) {
          const invoiceResponse = await invoiceService.getInvoice(paymentResponse.payment.invoice_id);
          if (invoiceResponse && invoiceResponse.invoice) {
            setInvoice(invoiceResponse.invoice);
            
            // Fetch booking details if available
            if (invoiceResponse.invoice.booking_id) {
              // Assuming you have a bookingService with getBooking method
              const bookingResponse = await bookingService.getBooking(invoiceResponse.invoice.booking_id);
              if (bookingResponse && bookingResponse.booking) {
                setBooking(bookingResponse.booking);
              }
            }
          }
        }
        
        setError(null);
      } catch (err) {
        console.error('Error fetching payment details:', err);
        setError(err.message || 'Failed to load payment confirmation');
      } finally {
        setLoading(false);
      }
    };
    
    fetchPaymentDetails();
  }, [paymentId]);
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8} textAlign="center">
          <Spinner size="xl" color="brand.500" />
          <Text mt={4}>Loading payment confirmation...</Text>
        </Container>
      </TenantLayout>
    );
  }
  
  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Alert status="error" borderRadius="md" mb={4}>
            <AlertIcon />
            {error}
          </Alert>
          <Button 
            leftIcon={<FaArrowLeft />} 
            colorScheme="brand" 
            variant="outline"
            onClick={() => navigate('/tenant/bookings')}
          >
            Return to Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  const isPaid = payment?.status === 'success';
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Box mb={8}>
          <BookingTimeline currentStep="CONFIRMATION" />
        </Box>
        
        <Box
          bg={bgColor}
          p={6}
          borderRadius="lg"
          boxShadow="md"
          mb={6}
          textAlign="center"
        >
          <Box
            w="70px"
            h="70px"
            borderRadius="full"
            bg={isPaid ? "green.100" : "yellow.100"}
            color={isPaid ? "green.500" : "yellow.500"}
            display="flex"
            alignItems="center"
            justifyContent="center"
            mx="auto"
            mb={4}
          >
            <FaCheckCircle size={30} />
          </Box>
          
          <Heading size="lg" mb={2}>
            {isPaid ? 'Payment Successful!' : 'Payment Processing'}
          </Heading>
          
          <Text color="gray.500" mb={6}>
            {isPaid 
              ? 'Your payment has been processed successfully' 
              : 'Your payment is being processed. We will notify you once it is confirmed.'}
          </Text>
          
          {isPaid && (
            <Alert status="success" borderRadius="md" mb={6}>
              <AlertIcon />
              Your booking is now confirmed. You can check in on {formatDate(booking?.check_in_date)}.
            </Alert>
          )}
          
          <Divider my={6} />
          
          <VStack spacing={4} align="stretch">
            <Flex justify="space-between">
              <Text fontWeight="medium">Payment ID:</Text>
              <Text>{payment?.payment_id}</Text>
            </Flex>
            
            <Flex justify="space-between">
              <Text fontWeight="medium">Amount Paid:</Text>
              <Text fontWeight="bold">{formatCurrency(payment?.amount)}</Text>
            </Flex>
            
            <Flex justify="space-between">
              <Text fontWeight="medium">Payment Method:</Text>
              <Text>{payment?.payment_method_type || 'Online Payment'}</Text>
            </Flex>
            
            <Flex justify="space-between">
              <Text fontWeight="medium">Payment Date:</Text>
              <Text>{formatDateTime(payment?.paid_at || payment?.created_at)}</Text>
            </Flex>
            
            <Flex justify="space-between">
              <Text fontWeight="medium">Transaction ID:</Text>
              <Text fontFamily="mono">{payment?.transaction_id}</Text>
            </Flex>
            
            {booking && (
              <>
                <Divider my={2} />
                <Flex justify="space-between">
                  <Text fontWeight="medium">Room:</Text>
                  <Text>{booking?.room?.name}</Text>
                </Flex>
                
                <Flex justify="space-between">
                  <Text fontWeight="medium">Check-in Date:</Text>
                  <Text>{formatDate(booking?.check_in_date)}</Text>
                </Flex>
                
                <Flex justify="space-between">
                  <Text fontWeight="medium">Check-out Date:</Text>
                  <Text>{formatDate(booking?.check_out_date)}</Text>
                </Flex>
              </>
            )}
          </VStack>
        </Box>
        
        <Flex 
          gap={4} 
          justify="center"
          direction={{ base: 'column', md: 'row' }}
        >
          <Button
            as={RouterLink}
            to="/tenant/bookings"
            colorScheme="brand"
            variant="outline"
            leftIcon={<FaHome />}
          >
            Go to My Bookings
          </Button>
          
          <Button
            as={RouterLink}
            to={`/tenant/invoices/${payment?.invoice_id}`}
            colorScheme="brand"
            leftIcon={<FaFileInvoice />}
          >
            View Invoice
          </Button>
          
          {isPaid && (
            <Button
              colorScheme="green"
              leftIcon={<FaDownload />}
            >
              Download Receipt
            </Button>
          )}
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default PaymentConfirmation;
