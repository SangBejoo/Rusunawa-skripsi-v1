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
  Card,
  CardBody,
  CardFooter,
  CardHeader,
  Alert,
  AlertIcon,
  useToast,
  Spinner,
  Image,
  useColorModeValue,
  Icon,
  Code,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { 
  FaArrowLeft, FaMobileAlt, FaQrcode, FaMoneyBillWave, 
  FaCreditCard, FaCopy, FaCheckCircle, FaSync, FaExclamationCircle
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import invoiceService from '../../../services/invoiceService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const PaymentProcess = () => {
  const { paymentId } = useParams();
  const [payment, setPayment] = useState(null);
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState(null);
  const [timeRemaining, setTimeRemaining] = useState(3600); // 1 hour in seconds
  
  const navigate = useNavigate();
  const toast = useToast();
  
  const cardBgColor = useColorModeValue('white', 'gray.700');
  const codeBgColor = useColorModeValue('gray.50', 'gray.600');
  
  // Mock data for demonstration - in a real app, this would come from the payment gateway
  const [paymentDetails] = useState({
    virtualAccount: '1010087612345678',
    qrCode: 'https://upload.wikimedia.org/wikipedia/commons/d/d0/QR_code_for_mobile_English_Wikipedia.svg',
    expiryTime: new Date(Date.now() + 3600000).toISOString(), // 1 hour from now
  });

  useEffect(() => {
    async function fetchData() {
      setLoading(true);
      try {
        // Fetch payment details
        const paymentResponse = await paymentService.getPayment(paymentId);
        setPayment(paymentResponse.payment);
        
        if (paymentResponse.payment?.invoice_id) {
          // Fetch invoice details
          const invoiceResponse = await invoiceService.getInvoice(paymentResponse.payment.invoice_id);
          setInvoice(invoiceResponse.invoice);
        }
        
      } catch (error) {
        console.error('Error fetching payment data:', error);
        setError('Failed to load payment information. Please try again later.');
      } finally {
        setLoading(false);
      }
    }
    
    fetchData();
  }, [paymentId]);
  
  // Update countdown timer
  useEffect(() => {
    if (!payment) return;
    
    const expiryDate = new Date(paymentDetails.expiryTime);
    const interval = setInterval(() => {
      const secondsRemaining = Math.floor((expiryDate - new Date()) / 1000);
      setTimeRemaining(secondsRemaining > 0 ? secondsRemaining : 0);
      
      // If expired, refresh payment status
      if (secondsRemaining <= 0) {
        checkPaymentStatus();
        clearInterval(interval);
      }
    }, 1000);
    
    return () => clearInterval(interval);
  }, [payment, paymentDetails.expiryTime]);
  
  const formatTimeRemaining = () => {
    if (timeRemaining <= 0) return '00:00:00';
    
    const hours = Math.floor(timeRemaining / 3600);
    const minutes = Math.floor((timeRemaining % 3600) / 60);
    const seconds = timeRemaining % 60;
    
    return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
  };
  
  const copyToClipboard = (text) => {
    navigator.clipboard.writeText(text)
      .then(() => {
        toast({
          title: 'Copied to clipboard',
          status: 'success',
          duration: 2000,
          isClosable: true,
        });
      })
      .catch(err => {
        console.error('Failed to copy: ', err);
      });
  };
  
  const checkPaymentStatus = async () => {
    setRefreshing(true);
    try {
      const response = await paymentService.checkMidtransPaymentStatus(paymentId);
      setPayment(response.payment);
      
      if (response.payment.status === 'completed') {
        toast({
          title: 'Payment completed!',
          description: 'Your payment has been received and confirmed.',
          status: 'success',
          duration: 5000,
          isClosable: true,
        });
      }
    } catch (error) {
      console.error('Error checking payment status:', error);
      toast({
        title: 'Failed to check payment status',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setRefreshing(false);
    }
  };

  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex justify="center" align="center" minH="400px">
            <Spinner size="xl" color="brand.500" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error || !payment) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Payment information not found'}
          </Alert>
          <Button 
            mt={4}
            colorScheme="brand"
            leftIcon={<FaArrowLeft />}
            onClick={() => navigate('/tenant/invoices')}
          >
            Back to Invoices
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  // Payment completed view
  if (payment.status === 'completed') {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex direction="column" align="center" justify="center" minH="400px">
            <Icon as={FaCheckCircle} boxSize="80px" color="green.500" mb={6} />
            <Heading as="h1" size="xl" mb={2} textAlign="center">Payment Successful!</Heading>
            <Text mb={6} textAlign="center">
              Your payment has been received and confirmed.
            </Text>
            
            <VStack spacing={4} align="stretch" maxW="400px" width="100%">
              <Box p={4} borderWidth="1px" borderRadius="md">
                <VStack align="start" spacing={2}>
                  <Text color="gray.500">Invoice Number</Text>
                  <Text fontWeight="bold">#{invoice?.invoice_no}</Text>
                </VStack>
              </Box>
              
              <Box p={4} borderWidth="1px" borderRadius="md">
                <VStack align="start" spacing={2}>
                  <Text color="gray.500">Amount Paid</Text>
                  <Text fontWeight="bold" fontSize="xl" color="green.500">
                    {formatCurrency(invoice?.amount || 0)}
                  </Text>
                </VStack>
              </Box>
              
              <Box p={4} borderWidth="1px" borderRadius="md">
                <VStack align="start" spacing={2}>
                  <Text color="gray.500">Payment Date</Text>
                  <Text fontWeight="bold">
                    {new Date(payment.updated_at).toLocaleString()}
                  </Text>
                </VStack>
              </Box>
              
              <Button 
                colorScheme="brand" 
                mt={4}
                onClick={() => navigate(`/tenant/bookings/${invoice?.booking_id}`)}
              >
                View Booking Details
              </Button>
              
              <Button 
                variant="outline"
                onClick={() => navigate('/tenant/invoices')}
              >
                Back to Invoices
              </Button>
            </VStack>
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  // Payment failed view
  if (payment.status === 'failed') {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex direction="column" align="center" justify="center" minH="400px">
            <Icon as={FaExclamationCircle} boxSize="80px" color="red.500" mb={6} />
            <Heading as="h1" size="xl" mb={2} textAlign="center">Payment Failed</Heading>
            <Text mb={6} textAlign="center">
              We couldn't process your payment. Please try again or choose another payment method.
            </Text>
            
            <VStack spacing={4} maxW="400px" width="100%">
              <Button 
                colorScheme="brand" 
                width="full"
                onClick={() => navigate(`/tenant/payments/method/${invoice?.invoice_id}`)}
              >
                Try Again
              </Button>
              
              <Button 
                variant="outline"
                width="full"
                onClick={() => navigate(`/tenant/invoices/${invoice?.invoice_id}`)}
              >
                Back to Invoice
              </Button>
            </VStack>
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  // Payment processing view
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button
          size="sm"
          variant="outline"
          leftIcon={<FaArrowLeft />}
          onClick={() => navigate(`/tenant/invoices/${payment.invoice_id}`)}
          mb={6}
        >
          Back to Invoice
        </Button>
        
        <Heading as="h1" size="xl" mb={2}>Complete Your Payment</Heading>
        <Text mb={6} color="gray.500">
          Follow the instructions below to complete your payment
        </Text>
        
        <SimpleGrid columns={{ base: 1, md: 5 }} spacing={6}>
          {/* Payment instructions area */}
          <Box gridColumn={{ md: "span 3" }}>
            <Card bg={cardBgColor} mb={6}>
              <CardHeader pb={0}>
                <Heading size="md">Payment Instructions</Heading>
              </CardHeader>
              <CardBody>
                <Tabs variant="enclosed" colorScheme="brand">
                  <TabList>
                    <Tab>Bank Transfer</Tab>
                    <Tab>Mobile Banking</Tab>
                    <Tab>Internet Banking</Tab>
                  </TabList>
                  <TabPanels>
                    <TabPanel>
                      <VStack spacing={4} align="stretch">
                        <Alert status="info" borderRadius="md">
                          <AlertIcon />
                          Transfer the exact amount to the virtual account number before the time expires.
                        </Alert>
                        
                        <Box p={4} borderWidth="1px" borderRadius="md">
                          <Text fontWeight="medium" mb={2}>BCA Virtual Account</Text>
                          <Flex 
                            bg={codeBgColor}
                            p={3}
                            borderRadius="md"
                            justify="space-between"
                            align="center"
                          >
                            <Code fontSize="lg" fontWeight="bold">
                              {paymentDetails.virtualAccount}
                            </Code>
                            <Button
                              size="sm"
                              leftIcon={<FaCopy />}
                              onClick={() => copyToClipboard(paymentDetails.virtualAccount)}
                            >
                              Copy
                            </Button>
                          </Flex>
                        </Box>
                        
                        <Divider />
                        
                        <VStack spacing={4} align="stretch">
                          <Heading size="sm">Steps:</Heading>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              1
                            </Flex>
                            <Text>Go to an ATM or open your mobile banking app.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              2
                            </Flex>
                            <Text>Choose "Transfer" and select "To BCA Virtual Account".</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              3
                            </Flex>
                            <Text>Enter the Virtual Account Number shown above.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              4
                            </Flex>
                            <Text>Confirm the payment details and complete the transaction.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              5
                            </Flex>
                            <Text>Your payment will be processed automatically.</Text>
                          </HStack>
                        </VStack>
                      </VStack>
                    </TabPanel>
                    <TabPanel>
                      <VStack spacing={4} align="stretch">
                        <Alert status="info" borderRadius="md">
                          <AlertIcon />
                          Open your mobile banking app and follow these instructions.
                        </Alert>
                        
                        <VStack spacing={4}>
                          <Box width="full">
                            <Text fontWeight="medium" mb={2}>QR Code Payment</Text>
                            <Flex justifyContent="center">
                              <Image 
                                src={paymentDetails.qrCode}
                                alt="Payment QR Code"
                                maxW="200px"
                                border="1px solid"
                                borderColor="gray.200"
                                borderRadius="md"
                              />
                            </Flex>
                          </Box>
                          
                          <Text fontSize="sm" color="gray.500">
                            Scan this QR code with your mobile banking app or e-wallet
                          </Text>
                        </VStack>
                        
                        <Divider />
                        
                        <VStack spacing={4} align="stretch">
                          <Heading size="sm">Steps:</Heading>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              1
                            </Flex>
                            <Text>Open your mobile banking or e-wallet app.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              2
                            </Flex>
                            <Text>Choose the QR code or QRIS scanning option.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              3
                            </Flex>
                            <Text>Scan the QR code displayed above.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              4
                            </Flex>
                            <Text>Confirm the payment amount and complete the transaction.</Text>
                          </HStack>
                        </VStack>
                      </VStack>
                    </TabPanel>
                    <TabPanel>
                      <VStack spacing={4} align="stretch">
                        <Alert status="info" borderRadius="md">
                          <AlertIcon />
                          Log into your internet banking portal and follow these steps.
                        </Alert>
                        
                        <Box p={4} borderWidth="1px" borderRadius="md">
                          <Text fontWeight="medium" mb={2}>BCA Virtual Account</Text>
                          <Flex 
                            bg={codeBgColor}
                            p={3}
                            borderRadius="md"
                            justify="space-between"
                            align="center"
                          >
                            <Code fontSize="lg" fontWeight="bold">
                              {paymentDetails.virtualAccount}
                            </Code>
                            <Button
                              size="sm"
                              leftIcon={<FaCopy />}
                              onClick={() => copyToClipboard(paymentDetails.virtualAccount)}
                            >
                              Copy
                            </Button>
                          </Flex>
                        </Box>
                        
                        <Divider />
                        
                        <VStack spacing={4} align="stretch">
                          <Heading size="sm">Steps:</Heading>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              1
                            </Flex>
                            <Text>Log in to your internet banking account.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              2
                            </Flex>
                            <Text>Go to "Transfer" or "Payments" section.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              3
                            </Flex>
                            <Text>Choose "Virtual Account" payment option.</Text>
                          </HStack>
                          
                          <HStack align="flex-start">
                            <Flex 
                              minW="2rem"
                              h="2rem"
                              borderRadius="full"
                              bg="brand.500"
                              color="white"
                              justify="center"
                              align="center"
                            >
                              4
                            </Flex>
                            <Text>Enter the virtual account number and follow the instructions.</Text>
                          </HStack>
                        </VStack>
                      </VStack>
                    </TabPanel>
                  </TabPanels>
                </Tabs>
              </CardBody>
              <CardFooter>
                <Button
                  leftIcon={<FaSync />}
                  colorScheme="brand"
                  onClick={checkPaymentStatus}
                  isLoading={refreshing}
                  loadingText="Checking..."
                  width="full"
                >
                  Check Payment Status
                </Button>
              </CardFooter>
            </Card>
          </Box>
          
          {/* Payment summary area */}
          <Box gridColumn={{ md: "span 2" }}>
            <Card bg={cardBgColor} position={{ base: 'static', md: 'sticky' }} top="100px">
              <CardHeader pb={0}>
                <Heading size="md">Payment Summary</Heading>
              </CardHeader>
              <CardBody>
                <VStack spacing={4} align="stretch">
                  <Alert status="warning" borderRadius="md">
                    <AlertIcon />
                    <VStack align="start" spacing={0}>
                      <Text fontWeight="bold">Time remaining:</Text>
                      <Text>{formatTimeRemaining()}</Text>
                    </VStack>
                  </Alert>
                  
                  {payment?.payment_method && (
                    <Box>
                      <Text fontSize="sm" color="gray.500">Payment Method</Text>
                      <HStack>
                        <Icon as={
                          payment.payment_method.includes('bank') ? FaMoneyBillWave : 
                          payment.payment_method.includes('qr') ? FaQrcode :
                          payment.payment_method.includes('gopay') ? FaMobileAlt :
                          FaCreditCard
                        } />
                        <Text fontWeight="medium">
                          {payment.payment_method.replace('midtrans_', '').replace('_', ' ').toUpperCase()}
                        </Text>
                      </HStack>
                    </Box>
                  )}
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Invoice Number</Text>
                    <Text fontWeight="medium">#{invoice?.invoice_no}</Text>
                  </Box>
                  
                  <Divider />
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Payment Amount</Text>
                    <Text fontWeight="bold" fontSize="xl" color="green.500">
                      {formatCurrency(invoice?.amount || 0)}
                    </Text>
                  </Box>
                  
                  <Divider />
                  
                  <Text fontSize="sm">
                    After making the payment, it might take a few minutes for our system to receive the confirmation. 
                    Click "Check Payment Status" if you have completed the payment.
                  </Text>
                </VStack>
              </CardBody>
            </Card>
          </Box>
        </SimpleGrid>
      </Container>
    </TenantLayout>
  );
};

// Helper component for the SimpleGrid
const SimpleGrid = ({ children, ...props }) => {
  return (
    <Flex {...props} flexWrap="wrap" gap={props.spacing}>
      {children}
    </Flex>
  );
};

export default PaymentProcess;
