import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  SimpleGrid,
  VStack,
  HStack,
  Badge,
  Divider,
  Select,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  Icon,
} from '@chakra-ui/react';
import { Link } from 'react-router-dom';
import { 
  FaMoneyBillWave, FaCheck, FaTimes, FaClock, FaFileInvoice, FaEye 
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const PaymentHistory = () => {
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const { tenant } = useTenantAuth();
  
  // Move useColorModeValue here to avoid conditional hook call
  const boxBgColor = useColorModeValue('white', 'gray.800');
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'processing', 'completed', 'failed'];
  
  useEffect(() => {
    fetchPayments();
  }, [tabIndex, tenant]);
  
  const fetchPayments = async () => {
    if (!tenant) return;
    
    setLoading(true);
    try {
      const status = statusFilters[tabIndex];
      const response = await paymentService.getTenantPayments(tenant.id, status);
      setPayments(response.payments || []);
    } catch (error) {
      console.error('Failed to fetch payments:', error);
      setError('Failed to load payments. Please try again later.');
    } finally {
      setLoading(false);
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
  
  // Format date
  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    
    // Handle both timestamp object and ISO string
    const date = dateString.seconds
      ? new Date(dateString.seconds * 1000)
      : new Date(dateString);
      
    return date.toLocaleDateString();
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'processing': return 'blue';
      case 'completed': return 'green';
      case 'failed': return 'red';
      default: return 'gray';
    }
  };
  
  // Get status icon
  const getStatusIcon = (status) => {
    switch (status) {
      case 'pending': return FaClock;
      case 'processing': return FaClock;
      case 'completed': return FaCheck;
      case 'failed': return FaTimes;
      default: return FaMoneyBillWave;
    }
  };

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Heading as="h1" size="xl" mb={6}>Payment History</Heading>
        
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => setTabIndex(index)}
          mb={6}
        >
          <TabList>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Processing</Tab>
            <Tab>Completed</Tab>
            <Tab>Failed</Tab>
          </TabList>
        </Tabs>
        
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : payments.length === 0 ? (
          <Box 
            textAlign="center" 
            p={10} 
            bg={boxBgColor}
            borderRadius="lg"
            boxShadow="sm"
          >
            <VStack spacing={4}>
              <Text fontSize="lg">No payments found</Text>
              <Button
                as={Link}
                to="/tenant/invoices"
                colorScheme="brand"
                leftIcon={<FaFileInvoice />}
              >
                View Invoices
              </Button>
            </VStack>
          </Box>
        ) : (
          <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
            {payments.map((payment) => (
              <Card
                key={payment.payment_id}
                variant="outline"
                boxShadow="sm"
              >
                <CardHeader pb={2}>
                  <Flex justifyContent="space-between" alignItems="center">
                    <HStack>
                      <Icon as={getStatusIcon(payment.status)} color={
                        payment.status === 'completed' ? 'green.500' :
                        payment.status === 'failed' ? 'red.500' :
                        payment.status === 'processing' ? 'blue.500' : 
                        'yellow.500'
                      } />
                      <Heading size="md">Payment #{payment.payment_id}</Heading>
                    </HStack>
                    <Badge 
                      colorScheme={getStatusColor(payment.status)}
                      fontSize="sm"
                      py={1}
                      px={2}
                    >
                      {payment.status.toUpperCase()}
                    </Badge>
                  </Flex>
                  {payment.invoice && (
                    <Text color="gray.500" fontSize="sm">
                      Invoice #{payment.invoice.invoice_no}
                    </Text>
                  )}
                </CardHeader>
                <CardBody py={3}>
                  <SimpleGrid columns={2} spacing={4}>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Amount</Text>
                      <Text fontWeight="bold">
                        {formatCurrency(payment.amount)}
                      </Text>
                    </Box>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Payment Method</Text>
                      <Text>{payment.payment_method || 'Bank Transfer'}</Text>
                    </Box>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Date</Text>
                      <Text>{formatDate(payment.created_at)}</Text>
                    </Box>
                    {payment.status === 'completed' && (
                      <Box>
                        <Text fontSize="sm" color="gray.500">Completed On</Text>
                        <Text>{formatDate(payment.updated_at)}</Text>
                      </Box>
                    )}
                  </SimpleGrid>
                </CardBody>
                <CardFooter pt={0}>
                  <HStack spacing={2}>
                    {payment.status === 'pending' && payment.payment_method === 'bank_transfer' && (
                      <Button
                        as={Link}
                        to={`/tenant/payments/manual/${payment.payment_id}`}
                        colorScheme="brand"
                        leftIcon={<FaMoneyBillWave />}
                        size="sm"
                      >
                        Complete Payment
                      </Button>
                    )}
                    
                    {payment.status === 'pending' && payment.payment_method !== 'bank_transfer' && (
                      <Button
                        as={Link}
                        to={`/tenant/payments/process/${payment.payment_id}`}
                        colorScheme="brand"
                        leftIcon={<FaMoneyBillWave />}
                        size="sm"
                      >
                        Complete Payment
                      </Button>
                    )}
                    
                    {payment.invoice && (
                      <Button
                        as={Link}
                        to={`/tenant/invoices/${payment.invoice.invoice_id}`}
                        variant="outline"
                        colorScheme="brand"
                        leftIcon={<FaFileInvoice />}
                        size="sm"
                      >
                        View Invoice
                      </Button>
                    )}
                    
                    {payment.status === 'completed' && (
                      <Button
                        as={Link}
                        to={`/tenant/payments/confirmation/${payment.payment_id}?status=success`}
                        variant="outline"
                        colorScheme="green"
                        leftIcon={<FaEye />}
                        size="sm"
                      >
                        View Details
                      </Button>
                    )}
                  </HStack>
                </CardFooter>
              </Card>
            ))}
          </SimpleGrid>
        )}
      </Container>
    </TenantLayout>
  );
};

export default PaymentHistory;
