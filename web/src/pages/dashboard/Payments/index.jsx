import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  HStack,
  InputGroup,
  Input,
  InputLeftElement,
  Select,
  Tabs,
  TabList,
  Tab,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  Spinner,
  Alert,
  AlertIcon,
  useToast,
  useColorModeValue
} from '@chakra-ui/react';
import { Link, useNavigate } from 'react-router-dom';
import { FiSearch, FiFilter, FiMoreVertical, FiEye, FiCheckCircle, FiXCircle, FiDownload } from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import paymentService from '../../../services/adminPaymentService';
import { formatCurrency } from '../../../utils/formatters';

const PaymentsList = () => {
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  const navigate = useNavigate();
  const toast = useToast();
  
  // Move the useColorModeValue call to the top level
  const hoverBgColor = useColorModeValue('gray.50', 'gray.900');
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'waiting_approval', 'success', 'failed'];
  const limit = 10;
  
  useEffect(() => {
    fetchPayments();
  }, [tabIndex, page]);
  
  const fetchPayments = async () => {
    setLoading(true);
    setError(null);
    try {
      const status = statusFilters[tabIndex];
      const params = { 
        page, 
        limit,
        status,
        search: searchQuery
      };
      
      const response = await paymentService.getPayments(params);
      
      if (response && Array.isArray(response.payments)) {
        setPayments(response.payments);
        setTotalCount(response.total_count || response.payments.length);
      } else {
        console.error("Invalid response structure:", response);
        setPayments([]);
        setTotalCount(0);
      }
    } catch (error) {
      console.error("Error fetching payments:", error);
      setError("Failed to load payments. Please try again later.");
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = () => {
    setPage(1); // Reset to first page when searching
    fetchPayments();
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const getStatusColor = (status) => {
    switch(status) {
      case 'success': return 'green';
      case 'pending': return 'yellow';
      case 'waiting_approval': return 'blue';
      case 'failed': return 'red';
      case 'expired': return 'gray';
      case 'refunded': return 'purple';
      default: return 'gray';
    }
  };

  const handleApprovePayment = async (paymentId) => {
    try {
      await paymentService.approveManualPayment(paymentId);
      toast({
        title: "Payment approved",
        description: "The manual payment has been approved successfully.",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      fetchPayments();
    } catch (error) {
      toast({
        title: "Approval failed",
        description: error.message || "Failed to approve payment.",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    }
  };

  const handleRejectPayment = async (paymentId) => {
    try {
      // In a real app, you would open a modal to get the reason
      const reason = prompt("Enter reason for rejection:");
      if (!reason) return;

      await paymentService.rejectManualPayment(paymentId, reason);
      toast({
        title: "Payment rejected",
        description: "The manual payment has been rejected.",
        status: "info",
        duration: 5000,
        isClosable: true,
      });
      fetchPayments();
    } catch (error) {
      toast({
        title: "Rejection failed",
        description: error.message || "Failed to reject payment.",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    }
  };
  
  // Calculate total pages
  const totalPages = Math.ceil(totalCount / limit);
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">Payment Management</Heading>
          <HStack>
            <Button
              as={Link}
              to="/admin/payments/reports"
              colorScheme="brand"
              variant="outline"
              size="sm"
              leftIcon={<FiDownload />}
            >
              Export Report
            </Button>
          </HStack>
        </Flex>
        
        {/* Search and Filter Bar */}
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          justifyContent="space-between" 
          alignItems={{ base: 'flex-start', md: 'center' }}
          mb={4}
          gap={4}
        >
          <InputGroup maxW={{ base: '100%', md: '300px' }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search by tenant or invoice #"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') handleSearch();
              }}
            />
          </InputGroup>
          
          <HStack spacing={2}>
            <Select 
              placeholder="Payment method" 
              maxW="180px"
              onChange={(e) => {
                // Add filter logic
              }}
            >
              <option value="">All Methods</option>
              <option value="manual_upload">Manual Bank Transfer</option>
              <option value="midtrans_bca">BCA Virtual Account</option>
              <option value="midtrans_bni">BNI Virtual Account</option>
              <option value="midtrans_mandiri">Mandiri Virtual Account</option>
              <option value="midtrans_gopay">GoPay</option>
              <option value="midtrans_qris">QRIS</option>
            </Select>
            
            <Button 
              leftIcon={<FiFilter />} 
              variant="outline"
              onClick={handleSearch}
            >
              Filter
            </Button>
          </HStack>
        </Flex>
        
        {/* Status Tabs */}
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
            <Tab>Waiting Approval</Tab>
            <Tab>Completed</Tab>
            <Tab>Failed</Tab>
          </TabList>
        </Tabs>

        {/* Payments Table */}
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
          <Box textAlign="center" py={10}>
            <Text fontSize="lg">No payments found with selected filters.</Text>
          </Box>
        ) : (
          <Box overflowX="auto">
            <Table variant="simple">
              <Thead>
                <Tr>
                  <Th>ID</Th>
                  <Th>Invoice</Th>
                  <Th>Tenant</Th>
                  <Th>Amount</Th>
                  <Th>Method</Th>
                  <Th>Date</Th>
                  <Th>Status</Th>
                  <Th>Actions</Th>
                </Tr>
              </Thead>
              <Tbody>
                {payments.map((payment) => (
                  <Tr key={payment.payment_id} _hover={{ bg: hoverBgColor }}>
                    <Td>#{payment.payment_id}</Td>
                    <Td>
                      <Link to={`/admin/invoices/${payment.invoice_id}`}>
                        <Text color="brand.500" fontWeight="medium">
                          {payment.invoice?.invoice_no || `INV-${payment.invoice_id}`}
                        </Text>
                      </Link>
                    </Td>
                    <Td>{payment.tenant?.name || "Unknown"}</Td>
                    <Td isNumeric fontWeight="bold">{formatCurrency(payment.amount)}</Td>
                    <Td>
                      {payment.payment_method?.replace('midtrans_', '').replace('_', ' ').toUpperCase() || 'Bank Transfer'}
                    </Td>
                    <Td fontSize="sm">
                      {payment.created_at ? new Date(payment.created_at).toLocaleDateString() : 'N/A'}
                    </Td>
                    <Td>
                      <Badge colorScheme={getStatusColor(payment.status)}>
                        {payment.status?.replace('_', ' ').toUpperCase() || 'N/A'}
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
                            onClick={() => navigate(`/admin/payments/${payment.payment_id}`)}
                          >
                            View Details
                          </MenuItem>
                          
                          {payment.status === 'waiting_approval' && (
                            <>
                              <MenuItem 
                                icon={<FiCheckCircle />}
                                onClick={() => handleApprovePayment(payment.payment_id)}
                                color="green.500"
                              >
                                Approve Payment
                              </MenuItem>
                              <MenuItem 
                                icon={<FiXCircle />}
                                onClick={() => handleRejectPayment(payment.payment_id)}
                                color="red.500"
                              >
                                Reject Payment
                              </MenuItem>
                            </>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))}
              </Tbody>
            </Table>
            
            {/* Pagination */}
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
          </Box>
        )}
      </Box>
    </DashboardLayout>
  );
};

export default PaymentsList;
