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
  Stack
} from '@chakra-ui/react';
import { Link } from 'react-router-dom';
import { FaFileInvoiceDollar, FaDownload, FaEye } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import invoiceService from '../../../services/invoiceService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const InvoicesList = () => {
  const [invoices, setInvoices] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const { tenant } = useTenantAuth();
  
  // Move useColorModeValue here to avoid conditional hook call
  const emptyBoxBgColor = useColorModeValue('white', 'gray.700');
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'paid', 'failed', 'refunded'];
  
  useEffect(() => {
    fetchInvoices();
  }, [tabIndex, tenant]);
  
  const fetchInvoices = async () => {
    if (!tenant) return;
    
    setLoading(true);
    try {
      const status = statusFilters[tabIndex];
      const response = await invoiceService.getTenantInvoices(tenant.id, status);
      setInvoices(response.invoices || []);
    } catch (error) {
      console.error('Failed to fetch invoices:', error);
      setError('Failed to load invoices. Please try again later.');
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
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    // Handle both timestamp object and ISO string
    const date = timestamp.seconds
      ? new Date(timestamp.seconds * 1000)
      : new Date(timestamp);
      
    return date.toLocaleDateString();
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'paid': return 'green';
      case 'failed': return 'red';
      case 'refunded': return 'purple';
      default: return 'gray';
    }
  };
  
  // Check if invoice is overdue
  const isOverdue = (invoice) => {
    if (invoice.status !== 'pending') return false;
    const dueDate = invoice.due_date?.seconds 
      ? new Date(invoice.due_date.seconds * 1000)
      : new Date(invoice.due_date);
    return new Date() > dueDate;
  };

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Heading as="h1" size="xl" mb={6}>My Invoices</Heading>
        
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => setTabIndex(index)}
          mb={6}
        >
          <TabList>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Paid</Tab>
            <Tab>Failed</Tab>
            <Tab>Refunded</Tab>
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
        ) : invoices.length === 0 ? (
          <Box 
            textAlign="center" 
            p={10} 
            bg={emptyBoxBgColor} // Use the variable defined at the top
            borderRadius="lg"
            boxShadow="sm"
          >
            <VStack spacing={4}>
              <Text fontSize="lg">No invoices found</Text>
              <Button
                as={Link}
                to="/tenant/bookings"
                colorScheme="brand"
                leftIcon={<FaFileInvoiceDollar />}
              >
                View Bookings
              </Button>
            </VStack>
          </Box>
        ) : (
          <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
            {invoices.map((invoice) => (
              <Card 
                key={invoice.invoice_id} 
                variant="outline" 
                boxShadow="sm"
                borderColor={isOverdue(invoice) ? 'red.300' : undefined}
              >
                <CardHeader pb={2}>
                  <Flex justifyContent="space-between" alignItems="center">
                    <Heading size="md">Invoice #{invoice.invoice_no}</Heading>
                    <Badge 
                      colorScheme={getStatusColor(invoice.status)}
                      fontSize="sm"
                      py={1}
                      px={2}
                    >
                      {invoice.status.toUpperCase()}
                    </Badge>
                  </Flex>
                  <Text color="gray.500" fontSize="sm">
                    {invoice.booking?.room?.name || 'Room Booking'}
                  </Text>
                </CardHeader>
                <CardBody py={3}>
                  <SimpleGrid columns={2} spacing={4}>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Amount</Text>
                      <Text fontWeight="bold">
                        {formatCurrency(invoice.amount)}
                      </Text>
                    </Box>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Issued Date</Text>
                      <Text>{formatDate(invoice.issued_at)}</Text>
                    </Box>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Due Date</Text>
                      <Text color={isOverdue(invoice) ? "red.500" : "inherit"}>
                        {formatDate(invoice.due_date)}
                        {isOverdue(invoice) && " (Overdue)"}
                      </Text>
                    </Box>
                    <Box>
                      <Text fontSize="sm" color="gray.500">Payment Method</Text>
                      <Text>{invoice.payment_method || 'Bank Transfer'}</Text>
                    </Box>
                  </SimpleGrid>
                  
                  {isOverdue(invoice) && (
                    <Alert status="warning" size="sm" mt={3} borderRadius="md">
                      <AlertIcon />
                      <Text fontSize="xs">
                        This invoice is past due. Please make payment immediately.
                      </Text>
                    </Alert>
                  )}
                </CardBody>
                <CardFooter pt={0}>
                  <Flex w="100%" justifyContent="space-between">
                    {invoice.status === 'pending' ? (
                      <Button
                        colorScheme="green"
                        as={Link}
                        to={`/tenant/invoices/${invoice.invoice_id}`}
                        size="sm"
                        width="full"
                      >
                        Make Payment
                      </Button>
                    ) : (
                      <HStack spacing={2}>
                        <Button
                          as={Link}
                          to={`/tenant/invoices/${invoice.invoice_id}`}
                          variant="outline"
                          colorScheme="brand"
                          leftIcon={<FaEye />}
                          size="sm"
                        >
                          View Details
                        </Button>
                        
                        {invoice.status === 'paid' && (
                          <Button
                            onClick={() => invoiceService.downloadInvoice(invoice)}
                            variant="outline"
                            colorScheme="green"
                            leftIcon={<FaDownload />}
                            size="sm"
                          >
                            Download
                          </Button>
                        )}
                      </HStack>
                    )}
                  </Flex>
                </CardFooter>
              </Card>
            ))}
          </SimpleGrid>
        )}
      </Container>
    </TenantLayout>
  );
};

export default InvoicesList;
