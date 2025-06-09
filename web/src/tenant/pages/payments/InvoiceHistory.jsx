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
import { Link as RouterLink } from 'react-router-dom';
import { 
  FaFileInvoice, FaCheck, FaTimesCircle, FaClock, 
  FaCalendarAlt, FaDownload, FaMoneyBillWave, FaEye
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import { formatDateTime, formatDate } from '../../utils/dateUtils';
import { useTenantAuth } from '../../context/tenantAuthContext';

const InvoiceHistory = () => {
  const [invoices, setInvoices] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const { tenant } = useTenantAuth();
  
  const boxBgColor = useColorModeValue('white', 'gray.800');
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  // Status filter based on tab index
  const statusFilters = ['', 'unpaid', 'paid'];
  
  useEffect(() => {
    if (!tenant?.id) return;
    
    const fetchInvoices = async () => {
      setLoading(true);
      try {
        // Get tenant invoices
        const response = await paymentService.getTenantInvoices(tenant.id);
        
        if (response.invoices) {
          // Filter based on current tab if needed
          const filteredInvoices = statusFilters[tabIndex] 
            ? response.invoices.filter(i => i.status.toLowerCase() === statusFilters[tabIndex])
            : response.invoices;
          
          setInvoices(filteredInvoices);
        } else {
          setInvoices([]);
        }
      } catch (error) {
        console.error('Failed to fetch invoices:', error);
        setError('Failed to load invoice data. Please try again later.');
      } finally {
        setLoading(false);
      }
    };
    
    fetchInvoices();
  }, [tabIndex, tenant?.id]);
  
  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };
  
  // Get appropriate badge color for invoice status
  const getStatusColor = (status) => {
    switch(status?.toLowerCase()) {
      case 'paid':
        return 'green';
      case 'unpaid':
      case 'partially_paid':
        return 'yellow';
      case 'cancelled':
      case 'expired':
        return 'red';
      default:
        return 'gray';
    }
  };
  
  // Check if invoice is overdue
  const isOverdue = (invoice) => {
    if (invoice.status?.toLowerCase() !== 'unpaid') return false;
    
    const dueDate = new Date(invoice.dueDate || invoice.due_date);
    return dueDate < new Date();
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Heading size="xl" mb={6}>Invoice History</Heading>
        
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
            <Tab>Unpaid</Tab>
            <Tab>Paid</Tab>
          </TabList>
          
          <TabPanels>
            {/* All Invoices Panel */}
            <TabPanel p={0} pt={4}>
              {renderInvoiceList()}
            </TabPanel>
            
            {/* Unpaid Invoices Panel */}
            <TabPanel p={0} pt={4}>
              {renderInvoiceList()}
            </TabPanel>
            
            {/* Paid Invoices Panel */}
            <TabPanel p={0} pt={4}>
              {renderInvoiceList()}
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Container>
    </TenantLayout>
  );
  
  function renderInvoiceList() {
    if (loading) {
      return (
        <Flex justify="center" py={8}>
          <Spinner size="lg" color="blue.500" />
        </Flex>
      );
    }
    
    if (!invoices || invoices.length === 0) {
      return (
        <Box p={4} bg={boxBgColor} borderRadius="md" textAlign="center">
          <Text>No invoices found</Text>
        </Box>
      );
    }
    
    return (
      <VStack spacing={4} align="stretch">
        {invoices.map((invoice) => (
          <Card 
            key={invoice.invoiceId} 
            bg={cardBg} 
            borderColor={isOverdue(invoice) ? 'red.300' : borderColor}
            borderWidth="1px"
          >
            <CardHeader borderBottomWidth="1px" borderColor={borderColor} pb={3}>
              <Flex 
                direction={{ base: 'column', md: 'row' }} 
                justify="space-between"
                align={{ base: 'flex-start', md: 'center' }}
              >
                <HStack spacing={3}>
                  <Icon as={FaFileInvoice} boxSize="1.5em" color="blue.500" />
                  <VStack align="start" spacing={0}>
                    <Text fontWeight="bold">{invoice.invoiceNumber}</Text>
                    <Text fontSize="sm" color="gray.500">
                      Issued: {formatDateTime(invoice.issueDate || invoice.issue_date)}
                    </Text>
                  </VStack>
                </HStack>
                
                <HStack spacing={2} mt={{ base: 2, md: 0 }}>
                  <Badge colorScheme={getStatusColor(invoice.status)}>
                    {invoice.status.charAt(0).toUpperCase() + invoice.status.slice(1)}
                  </Badge>
                  
                  {isOverdue(invoice) && (
                    <Badge colorScheme="red">Overdue</Badge>
                  )}
                </HStack>
              </Flex>
            </CardHeader>
            
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                <Box>
                  <Text fontSize="sm" color="gray.500" mb={1}>Amount Due</Text>
                  <Text fontSize="xl" fontWeight="bold">
                    {formatCurrency(invoice.totalAmount || invoice.total_amount || invoice.amount)}
                  </Text>
                  
                  <HStack mt={2} spacing={4}>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Due Date</Text>
                      <Text fontWeight="medium" color={isOverdue(invoice) ? "red.500" : undefined}>
                        {formatDate(invoice.dueDate || invoice.due_date)}
                      </Text>
                    </Box>
                    
                    {invoice.paidDate && (
                      <Box>
                        <Text fontSize="sm" color="gray.500">Paid Date</Text>
                        <Text fontWeight="medium">
                          {formatDate(invoice.paidDate || invoice.paid_at)}
                        </Text>
                      </Box>
                    )}
                  </HStack>
                </Box>
                
                <Box>
                  {invoice.booking && (
                    <VStack align="start" spacing={1}>
                      <Text fontSize="sm" color="gray.500">Booking Reference</Text>
                      <Text fontWeight="medium">
                        {invoice.booking.room?.name || `Room #${invoice.booking.roomId}`}
                      </Text>
                      {invoice.booking.checkInDate && invoice.booking.checkOutDate && (
                        <Text fontSize="sm">
                          {formatDate(invoice.booking.checkInDate)} - {formatDate(invoice.booking.checkOutDate)}
                        </Text>
                      )}
                    </VStack>
                  )}
                </Box>
              </SimpleGrid>
            </CardBody>
            
            <CardFooter pt={0} justifyContent="space-between" flexWrap="wrap">
              <Button
                as={RouterLink}
                to={`/tenant/invoices/${invoice.invoiceId}`}
                size="sm"
                leftIcon={<FaEye />}
                variant="outline"
                colorScheme="blue"
                mr={2}
                mb={{ base: 2, md: 0 }}
              >
                View Details
              </Button>
              
              {invoice.status.toLowerCase() === 'unpaid' && (
                <Button
                  as={RouterLink}
                  to={`/tenant/invoices/${invoice.invoiceId}/pay`}
                  size="sm"
                  leftIcon={<FaMoneyBillWave />}
                  colorScheme="green"
                  mb={{ base: 2, md: 0 }}
                >
                  Pay Now
                </Button>
              )}
              
              {invoice.status.toLowerCase() === 'paid' && (
                <Button
                  size="sm"
                  leftIcon={<FaDownload />}
                  variant="outline"
                  colorScheme="green"
                  onClick={() => handleDownloadInvoice(invoice.invoiceId)}
                  mb={{ base: 2, md: 0 }}
                >
                  Download Receipt
                </Button>
              )}
            </CardFooter>
          </Card>
        ))}
      </VStack>
    );
  }
  
  function handleDownloadInvoice(invoiceId) {
    // Implementation for downloading invoice receipt
    console.log(`Downloading invoice ${invoiceId}`);
    // Implement actual download logic here
  }
};

export default InvoiceHistory;
