import React, { useState, useEffect } from 'react';
import {
  Box, Container, Heading, Text, Spinner, Alert, AlertIcon,
  Tabs, TabList, Tab, TabPanels, TabPanel, VStack, HStack,
  Badge, Card, CardBody, Flex, Button, Icon, IconButton,
  useColorModeValue
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { FaMoneyBillWave, FaCheck, FaClock, FaTimes, 
  FaFileInvoice, FaEye, FaHistory } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import { useTenantAuth } from '../../context/tenantAuthContext';
import { formatDate, formatCurrency } from '../../utils/formatUtils';

const PaymentHistory = () => {
  const [paymentData, setPaymentData] = useState({ payments: [], invoices: [] });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const { tenant } = useTenantAuth();
  
  // Colors for UI
  const boxBgColor = useColorModeValue('white', 'gray.800');
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  // Status filter based on tab index
  const statusFilters = ['all', 'pending', 'verified', 'failed'];
  
  useEffect(() => {
    fetchPaymentHistory();
  }, [tenant?.id]);
  
  const fetchPaymentHistory = async () => {
    if (!tenant?.id) return;
    
    setLoading(true);
    try {
      const response = await paymentService.getTenantPaymentHistory(tenant.id);
      setPaymentData(response);
    } catch (err) {
      console.error('Failed to fetch payment history:', err);
      setError('Failed to load payment history. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  // Get appropriate badge color for payment status
  const getStatusColor = (status) => {
    switch(status?.toLowerCase()) {
      case 'verified':
      case 'success':
      case 'paid':
        return 'green';
      case 'pending':
        return 'yellow';
      case 'failed':
      case 'expired':
        return 'red';
      default:
        return 'gray';
    }
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Heading size="xl" mb={6}>Payment History</Heading>
        
        {error && (
          <Alert status="error" mb={4} borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        <Tabs 
          index={tabIndex} 
          onChange={setTabIndex} 
          colorScheme="blue" 
          mb={6}
          variant="enclosed"
        >
          <TabList>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Completed</Tab>
            <Tab>Failed</Tab>
          </TabList>
          
          <TabPanels>
            {/* Payment Panels */}
            {statusFilters.map((status, idx) => (
              <TabPanel key={idx} p={0} pt={4}>
                {renderPaymentList(status)}
              </TabPanel>
            ))}
          </TabPanels>
        </Tabs>
        
        {/* Active Invoices Section */}
        <Box mb={8}>
          <Heading size="md" mb={4}>
            <Flex align="center">
              <Icon as={FaFileInvoice} mr={2} />
              Active Invoices
            </Flex>
          </Heading>
          
          {renderInvoiceList()}
        </Box>
      </Container>
    </TenantLayout>
  );
  
  function renderPaymentList(statusFilter) {
    if (loading) {
      return (
        <Flex justify="center" py={8}>
          <Spinner size="lg" color="blue.500" />
        </Flex>
      );
    }
    
    const filteredPayments = statusFilter === 'all' 
      ? paymentData.payments 
      : paymentData.payments?.filter(p => p.status.toLowerCase() === statusFilter);
    
    if (!filteredPayments?.length) {
      return (
        <Box p={4} bg={boxBgColor} borderRadius="md" textAlign="center">
          <Text>No payment records found</Text>
        </Box>
      );
    }
    
    return (
      <VStack spacing={4} align="stretch">
        {filteredPayments.map((payment) => (
          <Card key={payment.paymentId} bg={cardBg} borderColor={borderColor} borderWidth="1px">
            <CardBody>
              <Flex direction={{ base: 'column', md: 'row' }} justify="space-between">
                <HStack spacing={4} flex="1">
                  <Icon 
                    as={
                      payment.status === 'verified' ? FaCheck :
                      payment.status === 'pending' ? FaClock :
                      payment.status === 'failed' ? FaTimes :
                      FaMoneyBillWave
                    } 
                    boxSize="1.5em" 
                    color={
                      payment.status === 'verified' ? 'green.500' :
                      payment.status === 'pending' ? 'yellow.500' :
                      payment.status === 'failed' ? 'red.500' :
                      'gray.500'
                    }
                  />
                  <Box flex="1">
                    <Text fontWeight="bold">
                      {payment.invoice?.invoiceNumber || `Payment #${payment.paymentId}`}
                    </Text>
                    <Text fontSize="sm" color="gray.500">
                      {formatDate(payment.createdAt)}
                    </Text>
                    <Badge colorScheme={getStatusColor(payment.status)} mt={1}>
                      {payment.status}
                    </Badge>
                  </Box>
                </HStack>
                
                <VStack align={{ base: 'flex-start', md: 'flex-end' }} mt={{ base: 2, md: 0 }}>
                  <Text fontWeight="bold">
                    {formatCurrency(payment.amount)}
                  </Text>
                  <HStack spacing={2}>
                    <IconButton
                      as={RouterLink}
                      to={`/tenant/payments/${payment.paymentId}`}
                      icon={<FaEye />}
                      size="sm"
                      aria-label="View details"
                      variant="ghost"
                      colorScheme="blue"
                    />
                    {payment.invoice && (
                      <IconButton
                        as={RouterLink}
                        to={`/tenant/invoices/${payment.invoice.invoiceId}`}
                        icon={<FaFileInvoice />}
                        size="sm"
                        aria-label="View invoice"
                        variant="ghost"
                        colorScheme="blue"
                      />
                    )}
                  </HStack>
                </VStack>
              </Flex>
            </CardBody>
          </Card>
        ))}
      </VStack>
    );
  }
  
  function renderInvoiceList() {
    if (loading) {
      return (
        <Flex justify="center" py={8}>
          <Spinner size="lg" color="blue.500" />
        </Flex>
      );
    }
    
    const unpaidInvoices = paymentData.invoices?.filter(inv => inv.status !== 'paid') || [];
    
    if (!unpaidInvoices.length) {
      return (
        <Box p={4} bg={boxBgColor} borderRadius="md" textAlign="center">
          <Text>No active invoices found</Text>
        </Box>
      );
    }
    
    return (
      <VStack spacing={4} align="stretch">
        {unpaidInvoices.map((invoice) => (
          <Card key={invoice.invoiceId} bg={cardBg} borderColor={borderColor} borderWidth="1px">
            <CardBody>
              <Flex justify="space-between" align="center">
                <Box>
                  <Text fontWeight="bold">{invoice.invoiceNumber}</Text>
                  <Text fontSize="sm" color="gray.500">
                    Due: {formatDate(invoice.dueDate)}
                  </Text>
                  <Badge colorScheme={getStatusColor(invoice.status)}>
                    {invoice.status.toUpperCase()}
                  </Badge>
                </Box>
                <VStack align="flex-end">
                  <Text fontWeight="bold">{formatCurrency(invoice.totalAmount)}</Text>
                  <Button
                    as={RouterLink}
                    to={`/tenant/invoices/${invoice.invoiceId}/pay`}
                    colorScheme="blue"
                    size="sm"
                  >
                    Pay Now
                  </Button>
                </VStack>
              </Flex>
            </CardBody>
          </Card>
        ))}
      </VStack>
    );
  }
};

export default PaymentHistory;
