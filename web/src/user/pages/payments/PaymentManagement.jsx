import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Card,
  CardBody,
  CardHeader,
  Flex,
  Grid,
  Heading,
  Text,
  VStack,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Avatar,
  IconButton,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  InputGroup,
  InputLeftElement,
  Input,
  Select,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Skeleton,
  Alert,
  AlertIcon,
  useDisclosure,
  useToast,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Image,
  FormControl,
  FormLabel,
  Textarea,
  Divider,
  Tooltip,
  Icon,
  Tag,
  TagLeftIcon,
  TagLabel,
  Center,
  Spinner
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiTrash2,
  FiPlus,
  FiDownload,
  FiUser,
  FiCalendar,
  FiDollarSign,
  FiCreditCard,
  FiCheckCircle,
  FiXCircle,
  FiClock,
  FiFileText,
  FiAlertCircle,
  FiThumbsUp,
  FiThumbsDown,
  FiPrinter,
  FiBarChart2,
  FiLock,
  FiUnlock
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import paymentService from '../../services/paymentService';

const PaymentManagement = () => {
  // ===================================================================
  // STATE MANAGEMENT
  // ===================================================================
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedPayment, setSelectedPayment] = useState(null);
  const [stats, setStats] = useState({
    total_amount: 0,
    verified_amount: 0,
    pending_amount: 0,
    rejected_amount: 0,
    total_count: 0,
    verified_count: 0,
    pending_count: 0,
    rejected_count: 0
  });
  const [filters, setFilters] = useState({
    search: '',
    status: '',
    paymentMethod: '',
    dateRange: '',
    sortBy: 'createdAt',
    sortOrder: 'desc'
  });
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    total: 0
  });
  const [verificationReason, setVerificationReason] = useState('');
  const [rejectionReason, setRejectionReason] = useState('');
  const [processingAction, setProcessingAction] = useState(false);

  // Modal controls
  const detailsModal = useDisclosure();
  const verifyModal = useDisclosure();
  const rejectModal = useDisclosure();
  
  const toast = useToast();

  // ===================================================================
  // DATA FETCHING
  // ===================================================================
  useEffect(() => {
    fetchPayments();
  }, [filters, pagination.page]);

  // Separate useEffect for stats calculation after payments are loaded
  useEffect(() => {
    if (payments.length > 0) {
      const calculatedStats = payments.reduce((acc, payment) => {
        const amount = payment.amount || 0;
        
        acc.total_count++;
        acc.total_amount += amount;
        
        switch (payment.status?.toLowerCase()) {
          case 'verified':
            acc.verified_count++;
            acc.verified_amount += amount;
            break;
          case 'pending':
            acc.pending_count++;
            acc.pending_amount += amount;
            break;
          case 'rejected':
            acc.rejected_count++;
            acc.rejected_amount += amount;
            break;
          default:
            break;
        }
        
        return acc;
      }, {
        total_amount: 0,
        verified_amount: 0,
        pending_amount: 0,
        rejected_amount: 0,
        total_count: 0,
        verified_count: 0,
        pending_count: 0,
        rejected_count: 0
      });
      
      setStats(calculatedStats);
    } else {
      // Reset stats when no payments
      setStats({
        total_amount: 0,
        verified_amount: 0,
        pending_amount: 0,
        rejected_amount: 0,
        total_count: 0,
        verified_count: 0,
        pending_count: 0,
        rejected_count: 0
      });
    }
  }, [payments]);

  const fetchPayments = async () => {
    try {
      setLoading(true);
      
      // Simplify the parameters to avoid SQL parameter mismatch
      const params = {};
      
      // Only add parameters if they have values
      if (filters.search) params.search = filters.search;
      if (filters.status) params.status = filters.status;
      if (filters.paymentMethod) params.payment_method = filters.paymentMethod;
      if (filters.dateRange) params.date_range = filters.dateRange;
      if (pagination.page > 1) params.page = pagination.page;
      if (pagination.limit !== 10) params.limit = pagination.limit;
      if (filters.sortBy !== 'createdAt') params.sort_by = filters.sortBy;
      if (filters.sortOrder !== 'desc') params.sort_order = filters.sortOrder;
      
      console.log('Sending payment request with params:', params);
      
      const response = await paymentService.getPayments(params);
      console.log('Payments API response:', response);
      
      // Check for API error response
      if (response.status && response.status.status === 'error') {
        throw new Error(response.status.message || 'Failed to fetch payments');
      }
      
      // Extract payments array properly
      const paymentsList = response?.payments || [];
      setPayments(paymentsList);
      
      setPagination(prev => ({
        ...prev,
        total: response.totalCount || 0
      }));
      
      setError(null);
    } catch (err) {
      setError(err.message);
      console.error('Error fetching payments:', err);
      // Set empty payments array on error
      setPayments([]);
    } finally {
      setLoading(false);
    }
  };

  const fetchPaymentDetails = async (paymentId) => {
    try {
      const response = await paymentService.getPaymentById(paymentId);
      setSelectedPayment(response.payment);
      detailsModal.onOpen();
    } catch (err) {
      console.error('Error fetching payment details:', err);
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  // ===================================================================
  // EVENT HANDLERS
  // ===================================================================
  const handleViewDetails = (payment) => {
    setSelectedPayment(payment);
    detailsModal.onOpen();
  };

  const handleVerifyPayment = async () => {
    setProcessingAction(true);
    try {
      await paymentService.verifyPayment(selectedPayment.paymentId, {
        notes: verificationReason
      });
      
      toast({
        title: 'Payment Verified',
        description: 'Payment has been successfully verified.',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      // Refresh data - remove fetchPaymentStats call
      fetchPayments();
      
      // Close modal and reset
      verifyModal.onClose();
      setVerificationReason('');
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingAction(false);
    }
  };

  const handleRejectPayment = async () => {
    if (!rejectionReason.trim()) {
      toast({
        title: 'Validation Error',
        description: 'Please provide a reason for rejection.',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setProcessingAction(true);
    try {
      await paymentService.rejectPayment(selectedPayment.paymentId, {
        reason: rejectionReason
      });
      
      toast({
        title: 'Payment Rejected',
        description: 'Payment has been rejected.',
        status: 'info',
        duration: 3000,
        isClosable: true,
      });
      
      // Refresh data - remove fetchPaymentStats call
      fetchPayments();
      
      // Close modal and reset
      rejectModal.onClose();
      setRejectionReason('');
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingAction(false);
    }
  };

  const handleExportData = async () => {
    try {
      const blob = await paymentService.generatePaymentReport(filters);
      
      // Create a download link and trigger download
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.style.display = 'none';
      a.href = url;
      a.download = 'payments-report.xlsx';
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
    } catch (err) {
      toast({
        title: 'Error',
        description: 'Failed to generate payment report',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  // ===================================================================
  // UTILITY FUNCTIONS
  // ===================================================================
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'verified': return 'green';
      case 'pending': return 'yellow';
      case 'rejected': return 'red';
      case 'cancelled': return 'orange';
      case 'expired': return 'gray';
      default: return 'gray';
    }
  };

  const getStatusIcon = (status) => {
    switch (status?.toLowerCase()) {
      case 'verified': return FiCheckCircle;
      case 'pending': return FiClock;
      case 'rejected': return FiXCircle;
      case 'cancelled': return FiAlertCircle;
      case 'expired': return FiLock;
      default: return FiFileText;
    }
  };

  const getMethodIcon = (method) => {
    switch (method?.toLowerCase()) {
      case 'midtrans': return FiCreditCard;
      case 'manual': return FiDollarSign;
      default: return FiCreditCard;
    }
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount || 0);
  };

  // ===================================================================
  // RENDER METHODS
  // ===================================================================
  const renderPaymentStats = () => {
    return (
      <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)', lg: 'repeat(4, 1fr)' }} gap={6} mb={6}>
        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Total Transactions</StatLabel>
              <StatNumber color="blue.500">
                {stats.total_count}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiBarChart2 />
                  <Text>{formatCurrency(stats.total_amount)}</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Verified Payments</StatLabel>
              <StatNumber color="green.500">
                {stats.verified_count}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiCheckCircle />
                  <Text>{formatCurrency(stats.verified_amount)}</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Pending Payments</StatLabel>
              <StatNumber color="yellow.500">
                {stats.pending_count}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiClock />
                  <Text>{formatCurrency(stats.pending_amount)}</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Rejected Payments</StatLabel>
              <StatNumber color="red.500">
                {stats.rejected_count}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiXCircle />
                  <Text>{formatCurrency(stats.rejected_amount)}</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>
      </Grid>
    );
  };

  // ===================================================================
  // MAIN RENDER
  // ===================================================================
  if (loading) {
    return (
      <AdminLayout>
        <Box p={6}>
          <Flex justify="space-between" align="center" mb={6}>
            <Heading size="lg">Payment Management</Heading>
          </Flex>
          <Center h="400px">
            <VStack spacing={4}>
              <Spinner size="xl" color="blue.500" />
              <Text>Loading payment data...</Text>
            </VStack>
          </Center>
        </Box>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box p={6}>
        {/* Header */}
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="flex-start" spacing={1}>
            <Heading size="lg">Payment Management</Heading>
            <Text color="gray.600">Track and manage all payments and transactions</Text>
          </VStack>
          <HStack spacing={3}>
            <Button leftIcon={<FiDownload />} variant="outline" onClick={handleExportData}>
              Export
            </Button>
            <Button leftIcon={<FiPlus />} colorScheme="brand">
              Record Manual Payment
            </Button>
          </HStack>
        </Flex>

        {/* Statistics */}
        {renderPaymentStats()}

        {/* Filters */}
        <Card mb={6}>
          <CardBody>
            <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)', lg: 'repeat(4, 1fr)' }} gap={4}>
              <InputGroup>
                <InputLeftElement pointerEvents="none">
                  <FiSearch color="gray.400" />
                </InputLeftElement>
                <Input
                  placeholder="Search by transaction ID, tenant..."
                  value={filters.search}
                  onChange={(e) => setFilters(prev => ({ ...prev, search: e.target.value }))}
                />
              </InputGroup>

              <Select
                placeholder="Payment Status"
                value={filters.status}
                onChange={(e) => setFilters(prev => ({ ...prev, status: e.target.value }))}
              >
                <option value="verified">Verified</option>
                <option value="pending">Pending</option>
                <option value="rejected">Rejected</option>
                <option value="cancelled">Cancelled</option>
                <option value="expired">Expired</option>
              </Select>

              <Select
                placeholder="Payment Method"
                value={filters.paymentMethod}
                onChange={(e) => setFilters(prev => ({ ...prev, paymentMethod: e.target.value }))}
              >
                <option value="midtrans">Midtrans</option>
                <option value="manual">Manual Transfer</option>
              </Select>

              <Select
                placeholder="Date Range"
                value={filters.dateRange}
                onChange={(e) => setFilters(prev => ({ ...prev, dateRange: e.target.value }))}
              >
                <option value="today">Today</option>
                <option value="yesterday">Yesterday</option>
                <option value="7days">Last 7 Days</option>
                <option value="30days">Last 30 Days</option>
                <option value="90days">Last 90 Days</option>
              </Select>
            </Grid>
          </CardBody>
        </Card>

        {/* Payments Table */}
        <Card>
          <CardBody p={0}>
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead bg="gray.50">
                  <Tr>
                    <Th>Payment ID</Th>
                    <Th>Tenant</Th>
                    <Th>Amount</Th>
                    <Th>Method</Th>
                    <Th>Date</Th>
                    <Th>Status</Th>
                    <Th>Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {error ? (
                    <Tr>
                      <Td colSpan={7}>
                        <Alert status="error">
                          <AlertIcon />
                          {error}
                        </Alert>
                      </Td>
                    </Tr>
                  ) : payments.length === 0 ? (
                    <Tr>
                      <Td colSpan={7} textAlign="center" py={8}>
                        <VStack spacing={3}>
                          <Icon as={FiDollarSign} boxSize={10} color="gray.400" />
                          <Text color="gray.500">No payments found</Text>
                          <Text fontSize="sm" color="gray.400">Try adjusting your filters</Text>
                        </VStack>
                      </Td>
                    </Tr>
                  ) : (
                    payments.map((payment) => (
                      <Tr key={payment.paymentId}>
                        <Td>
                          <HStack>
                            <Icon as={getMethodIcon(payment.paymentMethod)} color="blue.500" />
                            <Text fontWeight="medium">#{payment.paymentId}</Text>
                          </HStack>
                          <Text fontSize="xs" color="gray.500">
                            {payment.transactionId || `INV-${payment.invoiceId}`}
                          </Text>
                        </Td>
                        <Td>
                          <HStack spacing={3}>
                            <Avatar size="sm" name={`Tenant ${payment.tenantId}`} />
                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">Tenant #{payment.tenantId}</Text>
                              <Text fontSize="xs" color="gray.500">
                                Booking #{payment.bookingId}
                              </Text>
                            </VStack>
                          </HStack>
                        </Td>
                        <Td fontWeight="medium">
                          {formatCurrency(payment.amount)}
                        </Td>
                        <Td>
                          <Badge colorScheme={payment.paymentMethod === 'midtrans' ? 'blue' : 'purple'}>
                            {payment.paymentMethod}
                          </Badge>
                          <Text fontSize="xs" color="gray.500" mt={1}>
                            {payment.paymentChannel || 'N/A'}
                          </Text>
                        </Td>
                        <Td>
                          <Text>{formatDate(payment.createdAt)}</Text>
                          {payment.paidAt && (
                            <Text fontSize="xs" color="green.500">
                              Paid: {formatDate(payment.paidAt)}
                            </Text>
                          )}
                        </Td>
                        <Td>
                          <Badge colorScheme={getStatusColor(payment.status)}>
                            <HStack spacing={1}>
                              <Icon as={getStatusIcon(payment.status)} />
                              <Text>{payment.status}</Text>
                            </HStack>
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
                                onClick={() => handleViewDetails(payment)}
                              >
                                View Details
                              </MenuItem>
                              
                              {payment.status === 'pending' && (
                                <>
                                  <MenuItem
                                    icon={<FiCheckCircle />}
                                    color="green.500"
                                    onClick={() => {
                                      setSelectedPayment(payment);
                                      verifyModal.onOpen();
                                    }}
                                  >
                                    Verify Payment
                                  </MenuItem>
                                  <MenuItem
                                    icon={<FiXCircle />}
                                    color="red.500"
                                    onClick={() => {
                                      setSelectedPayment(payment);
                                      rejectModal.onOpen();
                                    }}
                                  >
                                    Reject Payment
                                  </MenuItem>
                                </>
                              )}
                              
                              <MenuItem
                                icon={<FiFileText />}
                                onClick={() => {
                                  // View/download receipt
                                }}
                              >
                                View Receipt
                              </MenuItem>
                            </MenuList>
                          </Menu>
                        </Td>
                      </Tr>
                    ))
                  )}
                </Tbody>
              </Table>
            </Box>

            {/* Pagination */}
            {!loading && payments.length > 0 && (
              <Flex justify="space-between" align="center" p={4} borderTop="1px" borderColor="gray.200">
                <Text fontSize="sm" color="gray.600">
                  Showing {((pagination.page - 1) * pagination.limit) + 1} to{' '}
                  {Math.min(pagination.page * pagination.limit, pagination.total)} of{' '}
                  {pagination.total} payments
                </Text>
                <HStack spacing={2}>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page === 1}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page - 1 }))}
                  >
                    Previous
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page * pagination.limit >= pagination.total}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page + 1 }))}
                  >
                    Next
                  </Button>
                </HStack>
              </Flex>
            )}
          </CardBody>
        </Card>

        {/* Payment Details Modal */}
        <Modal isOpen={detailsModal.isOpen} onClose={detailsModal.onClose} size="xl">
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>
              <HStack>
                <Icon as={FiDollarSign} />
                <Text>Payment Details</Text>
              </HStack>
            </ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              {selectedPayment && (
                <VStack spacing={4} align="stretch">
                  <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)' }} gap={4}>
                    <VStack align="flex-start" spacing={2}>
                      <Text fontSize="sm" color="gray.600">Payment ID</Text>
                      <Text fontWeight="medium">#{selectedPayment.paymentId}</Text>
                    </VStack>
                    <VStack align="flex-start" spacing={2}>
                      <Text fontSize="sm" color="gray.600">Amount</Text>
                      <Text fontSize="lg" fontWeight="bold" color="green.500">
                        {formatCurrency(selectedPayment.amount)}
                      </Text>
                    </VStack>
                    <VStack align="flex-start" spacing={2}>
                      <Text fontSize="sm" color="gray.600">Status</Text>
                      <Badge colorScheme={getStatusColor(selectedPayment.status)}>
                        {selectedPayment.status}
                      </Badge>
                    </VStack>
                    <VStack align="flex-start" spacing={2}>
                      <Text fontSize="sm" color="gray.600">Method</Text>
                      <Text>{selectedPayment.paymentMethod}</Text>
                    </VStack>
                  </Grid>
                  
                  {selectedPayment.notes && (
                    <Box>
                      <Text fontSize="sm" color="gray.600" mb={2}>Notes</Text>
                      <Text>{selectedPayment.notes}</Text>
                    </Box>
                  )}
                </VStack>
              )}
            </ModalBody>
            <ModalFooter>
              <Button onClick={detailsModal.onClose}>Close</Button>
            </ModalFooter>
          </ModalContent>
        </Modal>

        {/* Verify Payment Modal */}
        <Modal isOpen={verifyModal.isOpen} onClose={verifyModal.onClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Verify Payment</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              <VStack spacing={4} align="stretch">
                <Alert status="info" borderRadius="md">
                  <AlertIcon />
                  <Box>
                    <Text fontWeight="bold">Confirm Payment Verification</Text>
                    <Text fontSize="sm">
                      You are about to verify payment #{selectedPayment?.paymentId} for {formatCurrency(selectedPayment?.amount)}.
                    </Text>
                  </Box>
                </Alert>
                
                <FormControl>
                  <FormLabel>Verification Notes (Optional)</FormLabel>
                  <Textarea
                    placeholder="Add any notes about this verification"
                    value={verificationReason}
                    onChange={(e) => setVerificationReason(e.target.value)}
                  />
                </FormControl>
              </VStack>
            </ModalBody>
            <ModalFooter>
              <Button variant="outline" mr={3} onClick={verifyModal.onClose} isDisabled={processingAction}>
                Cancel
              </Button>
              <Button
                colorScheme="green"
                onClick={handleVerifyPayment}
                isLoading={processingAction}
                loadingText="Verifying..."
              >
                Verify Payment
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>

        {/* Reject Payment Modal */}
        <Modal isOpen={rejectModal.isOpen} onClose={rejectModal.onClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Reject Payment</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              <VStack spacing={4} align="stretch">
                <Alert status="warning" borderRadius="md">
                  <AlertIcon />
                  <Box>
                    <Text fontWeight="bold">Confirm Payment Rejection</Text>
                    <Text fontSize="sm">
                      You are about to reject payment #{selectedPayment?.paymentId} for {formatCurrency(selectedPayment?.amount)}.
                    </Text>
                  </Box>
                </Alert>
                
                                <FormControl isRequired>
                                  <FormLabel>Rejection Reason</FormLabel>
                                  <Textarea
                                    placeholder="Provide a reason for rejecting this payment"
                                    value={rejectionReason}
                                    onChange={(e) => setRejectionReason(e.target.value)}
                                    rows={4}
                                  />
                                </FormControl>
                              </VStack>
                            </ModalBody>
                            <ModalFooter>
                              <Button variant="outline" mr={3} onClick={rejectModal.onClose} isDisabled={processingAction}>
                                Cancel
                              </Button>
                              <Button
                                colorScheme="red"
                                onClick={handleRejectPayment}
                                isLoading={processingAction}
                                loadingText="Rejecting..."
                              >
                                Reject Payment
                              </Button>
                            </ModalFooter>
                          </ModalContent>
                        </Modal>
                      </Box>
                    </AdminLayout>
                  );
                };
                
                export default PaymentManagement;
