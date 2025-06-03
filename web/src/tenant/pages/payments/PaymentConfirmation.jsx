import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  VStack,
  HStack,
  Divider,
  Icon,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { useParams, useNavigate, useLocation } from 'react-router-dom';
import { 
  FaCheckCircle, FaTimesCircle, FaArrowLeft,
  FaMoneyBillWave, FaFileInvoice
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';

const PaymentConfirmation = () => {
  const location = useLocation();
  const { paymentId } = useParams();
  const [payment, setPayment] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const navigate = useNavigate();
  
  const searchParams = new URLSearchParams(location.search);
  const status = searchParams.get('status');
  const isSuccess = status === 'success';
  const isError = status === 'error';
  
  const boxBgColor = useColorModeValue("white", "gray.700");
  
  useEffect(() => {
    async function fetchPayment() {
      if (!paymentId) return;
      
      setLoading(true);
      try {
        const response = await paymentService.getPayment(paymentId);
        setPayment(response.payment);
      } catch (error) {
        console.error('Failed to fetch payment:', error);
        setError('Failed to load payment information');
      } finally {
        setLoading(false);
      }
    }
    
    fetchPayment();
  }, [paymentId]);

  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };

  // Format date
  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleString();
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Flex justify="center" align="center" minH="400px">
            <Spinner size="xl" color="brand.500" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Flex direction="column" align="center" textAlign="center" py={10}>
          <Icon
            as={isError ? FaTimesCircle : FaCheckCircle}
            boxSize="100px"
            color={isError ? "red.500" : "green.500"}
            mb={6}
          />
          
          <Heading as="h1" size="xl" mb={2}>
            {isError
              ? "Payment Failed"
              : "Payment Confirmed!"}
          </Heading>
          
          <Text fontSize="lg" mb={8} maxW="lg">
            {isError
              ? "We couldn't process your payment. Please try again or choose another payment method."
              : "Your payment has been received and confirmed. Thank you for your payment."}
          </Text>
          
          {payment && (
            <Box 
              bg={boxBgColor} 
              p={6} 
              borderRadius="md" 
              boxShadow="md"
              w="100%"
              maxW="400px"
              mb={6}
            >
              <VStack spacing={4} align="stretch">
                <Box>
                  <Text color="gray.500" fontSize="sm">Payment ID</Text>
                  <Text fontWeight="bold">{payment.payment_id}</Text>
                </Box>
                
                <Box>
                  <Text color="gray.500" fontSize="sm">Amount</Text>
                  <Text fontWeight="bold" fontSize="xl">
                    {formatCurrency(payment.amount)}
                  </Text>
                </Box>
                
                <Box>
                  <Text color="gray.500" fontSize="sm">Status</Text>
                  <Text 
                    fontWeight="bold"
                    color={
                      payment.status === 'completed' ? 'green.500' :
                      payment.status === 'failed' ? 'red.500' :
                      'yellow.500'
                    }
                  >
                    {payment.status.toUpperCase()}
                  </Text>
                </Box>
                
                <Box>
                  <Text color="gray.500" fontSize="sm">Payment Date</Text>
                  <Text>{formatDate(payment.updated_at)}</Text>
                </Box>
                
                <Box>
                  <Text color="gray.500" fontSize="sm">Payment Method</Text>
                  <Text>{payment.payment_method}</Text>
                </Box>
              </VStack>
            </Box>
          )}
          
          <HStack spacing={4} mt={4}>
            {isError ? (
              <Button
                leftIcon={<FaMoneyBillWave />}
                colorScheme="brand"
                onClick={() => navigate(`/tenant/invoices/${payment?.invoice_id}`)}
              >
                Try Again
              </Button>
            ) : (
              <Button
                leftIcon={<FaFileInvoice />}
                colorScheme="brand"
                onClick={() => navigate(`/tenant/invoices/${payment?.invoice_id}`)}
              >
                View Invoice
              </Button>
            )}
            
            <Button
              leftIcon={<FaArrowLeft />}
              variant="outline"
              onClick={() => navigate('/tenant/bookings')}
            >
              My Bookings
            </Button>
          </HStack>
          
          {error && (
            <Alert status="error" mt={8}>
              <AlertIcon />
              {error}
            </Alert>
          )}
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default PaymentConfirmation;
