import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Text,
  Button,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Input,
  Select,
  InputGroup,
  InputLeftElement,
  HStack,
  VStack,
  IconButton,
  useDisclosure,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  useToast,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Grid,
  GridItem,
  Card,
  CardBody,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Avatar,
  Progress,
  SimpleGrid
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiEye,
  FiCheck,
  FiX,
  FiDollarSign,
  FiMoreVertical,
  FiCalendar,
  FiUser,
  FiDownload,
  FiAlertCircle,
  FiCheckCircle,
  FiFileText,
  FiCreditCard,
  FiTrendingUp,
  FiTrendingDown,
  FiClock,
  FiSend
} from 'react-icons/fi';
import paymentService from '../../services/paymentService';
import PaymentDetailModal from '../../components/modals/PaymentDetailModal';

const PaymentManagement = () => {
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [selectedPayment, setSelectedPayment] = useState(null);
  const [stats, setStats] = useState({
    total_revenue: 0,
    pending_amount: 0,
    monthly_revenue: 0,
    overdue_amount: 0,
    total_payments: 0,
    pending_payments: 0,
    completed_payments: 0,
    failed_payments: 0
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const toast = useToast();

  useEffect(() => {
    fetchPayments();
    fetchPaymentStats();
  }, []);

  const fetchPayments = async () => {
    try {
      setLoading(true);
      const response = await paymentService.getAllPayments();
      setPayments(response.data || []);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch payments',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const fetchPaymentStats = async () => {
    try {
      const response = await paymentService.getPaymentStats();
      setStats(response.data || {
        total_revenue: 0,
        pending_amount: 0,
        monthly_revenue: 0,
        overdue_amount: 0,
        total_payments: 0,
        pending_payments: 0,
        completed_payments: 0,
        failed_payments: 0
      });
    } catch (error) {
      console.error('Failed to fetch payment stats:', error);
    }
  };

  const handleViewPayment = (payment) => {
    setSelectedPayment(payment);
    onDetailOpen();
  };

  const handleVerifyPayment = async (paymentId) => {
    try {
      await paymentService.verifyPayment(paymentId);
      toast({
        title: 'Success',
        description: 'Payment verified successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchPayments();
      fetchPaymentStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to verify payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectPayment = async (paymentId, reason) => {
    try {
      await paymentService.rejectPayment(paymentId, { reason });
      toast({
        title: 'Success',
        description: 'Payment rejected successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchPayments();
      fetchPaymentStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to reject payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleSendReminder = async (paymentId) => {
    try {
      await paymentService.sendPaymentReminder(paymentId);
      toast({
        title: 'Success',
        description: 'Payment reminder sent successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to send reminder',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const filteredPayments = payments.filter(payment => {
    const matchesSearch = payment.tenant_name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         payment.invoice_number?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         payment.room_number?.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = !statusFilter || payment.status === statusFilter;
    const matchesType = !typeFilter || payment.payment_type === typeFilter;
    const matchesDate = !dateFilter || 
                       (dateFilter === 'today' && isToday(payment.due_date)) ||
                       (dateFilter === 'week' && isThisWeek(payment.due_date)) ||
                       (dateFilter === 'month' && isThisMonth(payment.due_date)) ||
                       (dateFilter === 'overdue' && isOverdue(payment.due_date, payment.status));
    
    return matchesSearch && matchesStatus && matchesType && matchesDate;
  });

  const isToday = (date) => {
    const today = new Date();
    const paymentDate = new Date(date);
    return paymentDate.toDateString() === today.toDateString();
  };

  const isThisWeek = (date) => {
    const now = new Date();
    const weekAgo = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
    const paymentDate = new Date(date);
    return paymentDate >= weekAgo && paymentDate <= now;
  };

  const isThisMonth = (date) => {
    const now = new Date();
    const paymentDate = new Date(date);
    return paymentDate.getMonth() === now.getMonth() && 
           paymentDate.getFullYear() === now.getFullYear();
  };

  const isOverdue = (dueDate, status) => {
    if (status === 'completed' || status === 'verified') return false;
    const today = new Date();
    const due = new Date(dueDate);
    return due < today;
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'orange';
      case 'completed': return 'blue';
      case 'verified': return 'green';
      case 'failed': return 'red';
      case 'overdue': return 'red';
      case 'partial': return 'yellow';
      default: return 'gray';
    }
  };

  const getPaymentTypeColor = (type) => {
    switch (type) {
      case 'rent': return 'blue';
      case 'deposit': return 'purple';
      case 'utility': return 'orange';
      case 'maintenance': return 'red';
      case 'late_fee': return 'red';
      default: return 'gray';
    }
  };

  const onPaymentUpdated = () => {
    fetchPayments();
    fetchPaymentStats();
  };

  if (loading) {
    return (
      <Center h="400px">
        <Spinner size="xl" color="blue.500" />
      </Center>
    );
  }

  return (
    <Box p={6}>
      <Flex justify="space-between" align="center" mb={6}>
        <VStack align="start" spacing={1}>
          <Text fontSize="2xl" fontWeight="bold">Payment Management</Text>
          <Text color="gray.600">Monitor payments, invoices, and financial transactions</Text>
        </VStack>
        <Button 
          leftIcon={<FiDownload />} 
          colorScheme="blue" 
          variant="outline"
        >
          Export Report
        </Button>
      </Flex>

      {/* Revenue Stats Cards */}
      <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={6} mb={6}>
        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Total Revenue</StatLabel>
              <StatNumber color="green.500">
                ${stats.total_revenue?.toLocaleString()}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiTrendingUp />
                  <Text>All time revenue</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Monthly Revenue</StatLabel>
              <StatNumber color="blue.500">
                ${stats.monthly_revenue?.toLocaleString()}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiCalendar />
                  <Text>This month</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Pending Amount</StatLabel>
              <StatNumber color="orange.500">
                ${stats.pending_amount?.toLocaleString()}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiClock />
                  <Text>Awaiting payment</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <Stat>
              <StatLabel>Overdue Amount</StatLabel>
              <StatNumber color="red.500">
                ${stats.overdue_amount?.toLocaleString()}
              </StatNumber>
              <StatHelpText>
                <HStack>
                  <FiAlertCircle />
                  <Text>Needs attention</Text>
                </HStack>
              </StatHelpText>
            </Stat>
          </CardBody>
        </Card>
      </Grid>

      {/* Payment Stats Cards */}
      <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4} mb={6}>
        <Card>
          <CardBody textAlign="center">
            <VStack spacing={2}>
              <Text fontSize="2xl" fontWeight="bold">{stats.total_payments}</Text>
              <Text fontSize="sm" color="gray.600">Total Payments</Text>
            </VStack>
          </CardBody>
        </Card>

        <Card>
          <CardBody textAlign="center">
            <VStack spacing={2}>
              <Text fontSize="2xl" fontWeight="bold" color="orange.500">
                {stats.pending_payments}
              </Text>
              <Text fontSize="sm" color="gray.600">Pending</Text>
            </VStack>
          </CardBody>
        </Card>

        <Card>
          <CardBody textAlign="center">
            <VStack spacing={2}>
              <Text fontSize="2xl" fontWeight="bold" color="green.500">
                {stats.completed_payments}
              </Text>
              <Text fontSize="sm" color="gray.600">Completed</Text>
            </VStack>
          </CardBody>
        </Card>

        <Card>
          <CardBody textAlign="center">
            <VStack spacing={2}>
              <Text fontSize="2xl" fontWeight="bold" color="red.500">
                {stats.failed_payments}
              </Text>
              <Text fontSize="sm" color="gray.600">Failed</Text>
            </VStack>
          </CardBody>
        </Card>
      </SimpleGrid>

      {/* Filters */}
      <Card mb={6}>
        <CardBody>
          <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
            <GridItem>
              <InputGroup>
                <InputLeftElement pointerEvents="none">
                  <FiSearch color="gray.300" />
                </InputLeftElement>
                <Input
                  placeholder="Search by tenant, invoice, or room..."
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                />
              </InputGroup>
            </GridItem>

            <GridItem>
              <Select
                placeholder="Filter by status"
                value={statusFilter}
                onChange={(e) => setStatusFilter(e.target.value)}
              >
                <option value="pending">Pending</option>
                <option value="completed">Completed</option>
                <option value="verified">Verified</option>
                <option value="failed">Failed</option>
                <option value="overdue">Overdue</option>
                <option value="partial">Partial</option>
              </Select>
            </GridItem>

            <GridItem>
              <Select
                placeholder="Filter by type"
                value={typeFilter}
                onChange={(e) => setTypeFilter(e.target.value)}
              >
                <option value="rent">Rent Payment</option>
                <option value="deposit">Security Deposit</option>
                <option value="utility">Utility Bills</option>
                <option value="maintenance">Maintenance Fee</option>
                <option value="late_fee">Late Fee</option>
              </Select>
            </GridItem>

            <GridItem>
              <Select
                placeholder="Filter by date"
                value={dateFilter}
                onChange={(e) => setDateFilter(e.target.value)}
              >
                <option value="today">Due Today</option>
                <option value="week">Due This Week</option>
                <option value="month">Due This Month</option>
                <option value="overdue">Overdue</option>
              </Select>
            </GridItem>
          </Grid>
        </CardBody>
      </Card>

      {/* Payment Table */}
      <Card>
        <CardBody p={0}>
          {filteredPayments.length === 0 ? (
            <Center p={8}>
              <VStack>
                <FiDollarSign size={48} color="gray.300" />
                <Text fontSize="lg" color="gray.500">No payments found</Text>
                <Text color="gray.400">Try adjusting your search filters</Text>
              </VStack>
            </Center>
          ) : (
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead bg="gray.50">
                  <Tr>
                    <Th>Invoice #</Th>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Type</Th>
                    <Th>Amount</Th>
                    <Th>Due Date</Th>
                    <Th>Status</Th>
                    <Th>Payment Date</Th>
                    <Th>Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {filteredPayments.map((payment) => (
                    <Tr key={payment.id} _hover={{ bg: 'gray.50' }}>
                      <Td fontWeight="medium">{payment.invoice_number}</Td>
                      <Td>
                        <HStack>
                          <Avatar 
                            size="sm" 
                            name={payment.tenant_name}
                            src={payment.tenant_photo}
                          />
                          <VStack align="start" spacing={0}>
                            <Text fontSize="sm" fontWeight="medium">
                              {payment.tenant_name}
                            </Text>
                            <Text fontSize="xs" color="gray.500">
                              {payment.tenant_email}
                            </Text>
                          </VStack>
                        </HStack>
                      </Td>
                      <Td>{payment.room_number}</Td>
                      <Td>
                        <Badge colorScheme={getPaymentTypeColor(payment.payment_type)}>
                          {payment.payment_type}
                        </Badge>
                      </Td>
                      <Td>
                        <Text fontWeight="bold">
                          ${payment.amount?.toLocaleString()}
                        </Text>
                      </Td>
                      <Td>
                        <Text color={isOverdue(payment.due_date, payment.status) ? 'red.500' : 'inherit'}>
                          {new Date(payment.due_date).toLocaleDateString()}
                        </Text>
                      </Td>
                      <Td>
                        <Badge colorScheme={getStatusColor(payment.status)}>
                          {payment.status}
                        </Badge>
                      </Td>
                      <Td>
                        {payment.payment_date ? (
                          new Date(payment.payment_date).toLocaleDateString()
                        ) : (
                          <Text color="gray.500">-</Text>
                        )}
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
                              onClick={() => handleViewPayment(payment)}
                            >
                              View Details
                            </MenuItem>
                            {payment.status === 'completed' && (
                              <MenuItem 
                                icon={<FiCheck />}
                                color="green.500"
                                onClick={() => handleVerifyPayment(payment.id)}
                              >
                                Verify Payment
                              </MenuItem>
                            )}
                            {payment.status === 'pending' && (
                              <>
                                <MenuItem 
                                  icon={<FiSend />}
                                  onClick={() => handleSendReminder(payment.id)}
                                >
                                  Send Reminder
                                </MenuItem>
                                <MenuItem 
                                  icon={<FiX />}
                                  color="red.500"
                                  onClick={() => handleRejectPayment(payment.id, 'Manual rejection')}
                                >
                                  Mark as Failed
                                </MenuItem>
                              </>
                            )}
                            <MenuItem 
                              icon={<FiDownload />}
                              onClick={() => {/* TODO: Download invoice */}}
                            >
                              Download Invoice
                            </MenuItem>
                          </MenuList>
                        </Menu>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
          )}
        </CardBody>
      </Card>

      {/* Modal */}
      <PaymentDetailModal
        isOpen={isDetailOpen}
        onClose={onDetailClose}
        payment={selectedPayment}
        onPaymentUpdated={onPaymentUpdated}
      />
    </Box>
  );
};

export default PaymentManagement;
