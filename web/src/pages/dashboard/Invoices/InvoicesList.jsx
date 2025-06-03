import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  InputGroup,
  Input,
  InputLeftElement,
  Select,
  Stack,
  Tabs,
  TabList,
  Tab,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  Link as ChakraLink
} from '@chakra-ui/react';
import { Link, useNavigate } from 'react-router-dom';
import { FiSearch, FiMoreVertical, FiFilter, FiDollarSign, FiDownload, FiCheckCircle, FiXCircle, FiEye } from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import invoiceService from '../../../services/invoiceService';
import { useColorModeValue } from '@chakra-ui/react';

const InvoicesList = () => {
  const [invoices, setInvoices] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  
  const toast = useToast();
  const navigate = useNavigate();
  const bgColor = useColorModeValue('white', 'gray.700');
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'paid', 'failed', 'refunded'];
  const limit = 10;
  
  useEffect(() => {
    fetchInvoices();
  }, [tabIndex, page]);
  
  const fetchInvoices = async () => {
    setLoading(true);
    try {
      const status = statusFilters[tabIndex];
      const response = await invoiceService.getInvoices(page, limit, status);
      
      setInvoices(response.invoices || []);
      setTotalCount(response.total_count || 0);
    } catch (error) {
      console.error('Failed to fetch invoices:', error);
      setError('Failed to load invoices. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = () => {
    // Currently this is just a placeholder for future implementation
    fetchInvoices();
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const handleMarkAsPaid = async (invoiceId) => {
    try {
      await invoiceService.updateInvoiceStatus(
        invoiceId, 
        'paid',
        null, // midtrans_payment_id
        new Date().toISOString() // paid_at
      );
      
      toast({
        title: 'Invoice marked as paid',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      fetchInvoices();
    } catch (error) {
      toast({
        title: 'Failed to update invoice',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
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
  
  // Format date for display
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    try {
      const date = new Date(timestamp);
      return date.toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric'
      });
    } catch (e) {
      return 'Invalid date';
    }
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
  
  // Calculate total pages
  const totalPages = Math.ceil(totalCount / limit);
  
  // Pagination component
  const Pagination = () => (
    <HStack spacing={2} justifyContent="center" mt={6}>
      <Button 
        onClick={() => handlePageChange(1)} 
        disabled={page === 1}
        size="sm"
      >
        First
      </Button>
      <Button 
        onClick={() => handlePageChange(page - 1)} 
        disabled={page === 1}
        size="sm"
      >
        Previous
      </Button>
      
      <Text mx={2}>
        Page {page} of {totalPages || 1}
      </Text>
      
      <Button 
        onClick={() => handlePageChange(page + 1)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Next
      </Button>
      <Button 
        onClick={() => handlePageChange(totalPages)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Last
      </Button>
    </HStack>
  );

  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">
            Invoices Management
          </Heading>
          <HStack>
            <Button
              colorScheme="brand"
              variant="outline"
              size="sm"
              leftIcon={<FiDownload />}
            >
              Export Report
            </Button>
          </HStack>
        </Flex>
        
        {/* Search and filters */}
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          justify="space-between" 
          align={{ base: 'stretch', md: 'center' }}
          mb={4}
          gap={4}
        >
          <InputGroup maxW={{ base: '100%', md: '300px' }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search by invoice number"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') handleSearch();
              }}
            />
          </InputGroup>
          
          <HStack>
            <Select placeholder="Payment Method" size="md">
              <option value="manual_upload">Manual Upload</option>
              <option value="midtrans">Midtrans</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Tabs for status filtering */}
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => {
            setTabIndex(index);
            setPage(1); // Reset to first page on tab change
          }}
          mb={4}
        >
          <TabList overflowX="auto" overflowY="hidden" py={1}>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Paid</Tab>
            <Tab>Failed</Tab>
            <Tab>Refunded</Tab>
          </TabList>
        </Tabs>

        {/* Main content */}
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
          <Box textAlign="center" py={10}>
            <Text fontSize="lg">No invoices found matching your criteria.</Text>
          </Box>
        ) : (
          <>
            <Box overflowX="auto" bg={bgColor} borderRadius="md" boxShadow="sm">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>Invoice #</Th>
                    <Th>Booking ID</Th>
                    <Th>Payment Method</Th>
                    <Th>Amount</Th>
                    <Th>Issued Date</Th>
                    <Th>Due Date</Th>
                    <Th>Status</Th>
                    <Th width="100px">Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {invoices.map(invoice => (
                    <Tr key={invoice.invoiceId}>
                      <Td fontWeight="medium">{invoice.invoiceNo}</Td>
                      <Td>
                        <ChakraLink
                          as={Link}
                          to={`/admin/bookings/${invoice.bookingId}`}
                          color="brand.500"
                        >
                          #{invoice.bookingId}
                        </ChakraLink>
                      </Td>
                      <Td>{invoice.paymentMethod === 'midtrans' ? 'Midtrans' : 'Manual Upload'}</Td>
                      <Td fontWeight="medium">{formatCurrency(invoice.amount)}</Td>
                      <Td>{formatDate(invoice.issuedAt)}</Td>
                      <Td>{formatDate(invoice.dueDate)}</Td>
                      <Td>
                        <Badge colorScheme={getStatusColor(invoice.status)}>
                          {invoice.status.toUpperCase()}
                        </Badge>
                      </Td>
                      <Td>
                        <Menu>
                          <MenuButton
                            as={IconButton}
                            icon={<FiMoreVertical />}
                            variant="ghost"
                            size="sm"
                          />
                          <MenuList>
                            <MenuItem 
                              icon={<FiEye />}
                              onClick={() => navigate(`/admin/invoices/${invoice.invoiceId}`)}
                            >
                              View Details
                            </MenuItem>
                            
                            {invoice.status === 'pending' && (
                              <MenuItem 
                                icon={<FiCheckCircle color="green" />}
                                onClick={() => handleMarkAsPaid(invoice.invoiceId)}
                              >
                                Mark as Paid
                              </MenuItem>
                            )}
                            
                            {invoice.status === 'paid' && (
                              <MenuItem 
                                icon={<FiDownload />}
                                onClick={() => window.open(invoice.receiptUrl, '_blank')}
                              >
                                Download Receipt
                              </MenuItem>
                            )}
                            
                            {invoice.status === 'pending' && (
                              <MenuItem 
                                icon={<FiXCircle color="red" />}
                                onClick={() => {
                                  invoiceService.updateInvoiceStatus(invoice.invoiceId, 'failed');
                                  fetchInvoices();
                                }}
                              >
                                Mark as Failed
                              </MenuItem>
                            )}
                          </MenuList>
                        </Menu>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
            
            <Pagination />
          </>
        )}
      </Box>
    </DashboardLayout>
  );
};

export default InvoicesList;
