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
  SimpleGrid,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Checkbox,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea,
  Image,
  useColorModeValue,
  Divider,
  NumberInput,
  NumberInputField,
  Tooltip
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
  FiSend,
  FiRefreshCw,
  FiImage,
  FiUsers,
  FiTarget,
  FiActivity
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import paymentService from '../../services/paymentService';
import PaymentDetailModal from '../../components/modals/PaymentDetailModal';
import PaymentVerificationModal from '../../components/modals/PaymentVerificationModal';
import BulkVerificationModal from '../../components/modals/BulkVerificationModal';

const PaymentManagement = () => {
  const [payments, setPayments] = useState([]);
  const [pendingPayments, setPendingPayments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [selectedPayment, setSelectedPayment] = useState(null);
  const [selectedPayments, setSelectedPayments] = useState([]);
  const [activeTab, setActiveTab] = useState(0);
  const [stats, setStats] = useState({
    total_revenue: 0,
    pending_amount: 0,
    monthly_revenue: 0,
    overdue_amount: 0,
    total_payments: 0,
    pending_payments: 0,
    completed_payments: 0,
    failed_payments: 0,
    pending_count: 0,
    verified_count: 0,
    rejected_count: 0
  });  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const { 
    isOpen: isVerificationOpen, 
    onOpen: onVerificationOpen, 
    onClose: onVerificationClose 
  } = useDisclosure();

  const { 
    isOpen: isBulkVerificationOpen, 
    onOpen: onBulkVerificationOpen, 
    onClose: onBulkVerificationClose 
  } = useDisclosure();

  const toast = useToast();
  const cardBg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  useEffect(() => {
    fetchPayments();
    fetchPendingPayments();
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

  const fetchPendingPayments = async () => {
    try {
      const response = await paymentService.getPendingManualPayments();
      setPendingPayments(response.payments || []);
    } catch (error) {
      console.error('Failed to fetch pending payments:', error);
      setPendingPayments([]);
    }
  };

  const fetchPaymentStats = async () => {
    try {
      const [generalStats, adminStats] = await Promise.all([
        paymentService.getPaymentStats(),
        paymentService.getManualPaymentStats()
      ]);
      
      setStats({
        ...(generalStats.data || {}),
        ...(adminStats || {}),
        total_revenue: generalStats.data?.total_revenue || 0,
        pending_amount: generalStats.data?.pending_amount || 0,
        monthly_revenue: generalStats.data?.monthly_revenue || 0,
        overdue_amount: generalStats.data?.overdue_amount || 0,
        total_payments: generalStats.data?.total_payments || 0,
        pending_payments: generalStats.data?.pending_payments || 0,
        completed_payments: generalStats.data?.completed_payments || 0,
        failed_payments: generalStats.data?.failed_payments || 0,
        pending_count: adminStats?.pending_count || 0,
        verified_count: adminStats?.verified_count || 0,
        rejected_count: adminStats?.rejected_count || 0
      });
    } catch (error) {
      console.error('Failed to fetch payment stats:', error);
    }
  };
  const handleViewPayment = (payment) => {
    setSelectedPayment(payment);
    onDetailOpen();
  };  const handleVerifyPayment = (payment) => {
    setSelectedPayment(payment);
    onVerificationOpen();
  };

  const handleQuickVerifyPayment = async (paymentId, approved) => {
    try {
      const verificationData = {
        approved,
        verifier_id: 1, // Replace with actual admin ID
        verification_notes: approved ? 'Quick approval' : 'Quick rejection'
      };

      await paymentService.verifyManualPayment(paymentId, verificationData);
      
      toast({
        title: 'Success',
        description: `Payment ${approved ? 'approved' : 'rejected'} successfully`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      await refreshData();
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

  const handleBulkVerification = () => {
    if (selectedPayments.length === 0) {
      toast({
        title: 'Warning',
        description: 'Please select payments to verify',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    onBulkVerificationOpen();
  };

  const handlePaymentSelection = (paymentId, isSelected) => {
    if (isSelected) {
      setSelectedPayments([...selectedPayments, paymentId]);
    } else {
      setSelectedPayments(selectedPayments.filter(id => id !== paymentId));
    }
  };

  const handleSelectAllPayments = (isSelected) => {
    if (isSelected) {
      const pendingPaymentIds = pendingPayments.map(p => p.id);
      setSelectedPayments(pendingPaymentIds);
    } else {
      setSelectedPayments([]);
    }
  };

  const refreshData = async () => {
    await Promise.all([
      fetchPayments(),
      fetchPendingPayments(),
      fetchPaymentStats()
    ]);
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

  const handleDownloadProof = async (paymentId) => {
    try {
      const response = await paymentService.getPaymentProofDetails(paymentId, true);
      if (response.proof_data) {
        // Create blob and download
        const blob = new Blob([response.proof_data], { type: 'image/jpeg' });
        const url = window.URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = `payment-proof-${paymentId}.jpg`;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        window.URL.revokeObjectURL(url);
      }
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to download payment proof',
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
    refreshData();
  };

  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR'
    }).format(amount || 0);
  };

  const formatDate = (date) => {
    return new Date(date).toLocaleDateString('id-ID', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  return (
    <AdminLayout>
      <Box p={6}>
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Payment Management</Text>
            <Text color="gray.600">Monitor payments, verify manual transactions, and manage invoices</Text>
          </VStack>
          <HStack spacing={3}>
            <Button 
              leftIcon={<FiRefreshCw />} 
              onClick={refreshData}
              variant="outline"
            >
              Refresh
            </Button>
            <Button 
              leftIcon={<FiDownload />} 
              colorScheme="blue" 
              variant="outline"
            >
              Export Report
            </Button>
          </HStack>
        </Flex>

        {/* Enhanced Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={6} mb={6}>
          <Card bg={cardBg} borderColor={borderColor}>
            <CardBody>
              <Stat>
                <StatLabel color="gray.600">Total Revenue</StatLabel>
                <StatNumber color="green.500" fontSize="2xl">
                  {formatCurrency(stats.total_revenue)}
                </StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiTrendingUp color="green" />
                    <Text>Monthly: {formatCurrency(stats.monthly_revenue)}</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card bg={cardBg} borderColor={borderColor}>
            <CardBody>
              <Stat>
                <StatLabel color="gray.600">Pending Verification</StatLabel>
                <StatNumber color="orange.500" fontSize="2xl">
                  {stats.pending_count}
                </StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiClock color="orange" />
                    <Text>Amount: {formatCurrency(stats.pending_amount)}</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card bg={cardBg} borderColor={borderColor}>
            <CardBody>
              <Stat>
                <StatLabel color="gray.600">Verified Payments</StatLabel>
                <StatNumber color="green.500" fontSize="2xl">
                  {stats.verified_count}
                </StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiCheckCircle color="green" />
                    <Text>This month</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card bg={cardBg} borderColor={borderColor}>
            <CardBody>
              <Stat>
                <StatLabel color="gray.600">Rejected/Failed</StatLabel>
                <StatNumber color="red.500" fontSize="2xl">
                  {stats.rejected_count}
                </StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiX color="red" />
                    <Text>Requires attention</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>
        </Grid>

        {/* Main Content with Tabs */}
        <Card bg={cardBg} borderColor={borderColor}>
          <CardBody>
            <Tabs index={activeTab} onChange={setActiveTab} variant="enclosed">
              <TabList>
                <Tab>
                  <HStack>
                    <FiClock />
                    <Text>Pending Verification</Text>
                    {stats.pending_count > 0 && (
                      <Badge colorScheme="orange" borderRadius="full">
                        {stats.pending_count}
                      </Badge>
                    )}
                  </HStack>
                </Tab>
                <Tab>
                  <HStack>
                    <FiFileText />
                    <Text>All Payments</Text>
                  </HStack>
                </Tab>
                <Tab>
                  <HStack>
                    <FiActivity />
                    <Text>Analytics</Text>
                  </HStack>
                </Tab>
              </TabList>

              <TabPanels>
                {/* Pending Verification Tab */}
                <TabPanel>
                  <VStack align="stretch" spacing={4}>
                    <Flex justify="space-between" align="center">
                      <Text fontSize="lg" fontWeight="semibold">
                        Manual Payments Requiring Verification
                      </Text>
                      <HStack>
                        {selectedPayments.length > 0 && (
                          <Button
                            size="sm"
                            colorScheme="blue"
                            onClick={handleBulkVerification}
                            leftIcon={<FiUsers />}
                          >
                            Bulk Verify ({selectedPayments.length})
                          </Button>
                        )}
                      </HStack>
                    </Flex>

                    {pendingPayments.length === 0 ? (
                      <Center py={10}>
                        <VStack>
                          <FiCheckCircle size={48} color="gray" />
                          <Text color="gray.500" fontSize="lg">
                            No pending payments for verification
                          </Text>
                          <Text color="gray.400" fontSize="sm">
                            All manual payments have been processed
                          </Text>
                        </VStack>
                      </Center>
                    ) : (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>
                              <Checkbox
                                isChecked={selectedPayments.length === pendingPayments.length}
                                isIndeterminate={selectedPayments.length > 0 && selectedPayments.length < pendingPayments.length}
                                onChange={(e) => handleSelectAllPayments(e.target.checked)}
                              />
                            </Th>
                            <Th>Tenant</Th>
                            <Th>Amount</Th>
                            <Th>Payment Date</Th>
                            <Th>Type</Th>
                            <Th>Proof</Th>
                            <Th>Actions</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {pendingPayments.map((payment) => (
                            <Tr key={payment.id}>
                              <Td>
                                <Checkbox
                                  isChecked={selectedPayments.includes(payment.id)}
                                  onChange={(e) => handlePaymentSelection(payment.id, e.target.checked)}
                                />
                              </Td>
                              <Td>
                                <VStack align="start" spacing={1}>
                                  <Text fontWeight="medium">{payment.tenant_name}</Text>
                                  <Text fontSize="sm" color="gray.500">
                                    Room {payment.room_number}
                                  </Text>
                                </VStack>
                              </Td>
                              <Td>
                                <VStack align="start" spacing={1}>
                                  <Text fontWeight="semibold" color="green.600">
                                    {formatCurrency(payment.amount)}
                                  </Text>
                                  <Text fontSize="sm" color="gray.500">
                                    {payment.payment_method}
                                  </Text>
                                </VStack>
                              </Td>
                              <Td>
                                <Text fontSize="sm">
                                  {formatDate(payment.payment_date)}
                                </Text>
                              </Td>
                              <Td>
                                <Badge colorScheme={getPaymentTypeColor(payment.payment_type)}>
                                  {payment.payment_type}
                                </Badge>
                              </Td>
                              <Td>
                                {payment.proof?.file_url ? (
                                  <HStack>
                                    <IconButton
                                      size="sm"
                                      icon={<FiEye />}
                                      onClick={() => handleViewPayment(payment)}
                                      aria-label="View proof"
                                    />
                                    <IconButton
                                      size="sm"
                                      icon={<FiDownload />}
                                      onClick={() => handleDownloadProof(payment.id)}
                                      aria-label="Download proof"
                                    />
                                  </HStack>
                                ) : (
                                  <Text fontSize="sm" color="gray.400">No proof</Text>
                                )}
                              </Td>
                              <Td>
                                <HStack>
                                  <Tooltip label="Approve Payment">
                                    <IconButton
                                      size="sm"
                                      colorScheme="green"
                                      icon={<FiCheck />}
                                      onClick={() => handleQuickVerifyPayment(payment.id, true)}
                                      aria-label="Approve"
                                    />
                                  </Tooltip>
                                  <Tooltip label="Reject Payment">
                                    <IconButton
                                      size="sm"
                                      colorScheme="red"
                                      icon={<FiX />}
                                      onClick={() => handleQuickVerifyPayment(payment.id, false)}
                                      aria-label="Reject"
                                    />
                                  </Tooltip>
                                  <Menu>
                                    <MenuButton
                                      as={IconButton}
                                      size="sm"
                                      icon={<FiMoreVertical />}
                                      variant="ghost"
                                      aria-label="More actions"
                                    />
                                    <MenuList>
                                      <MenuItem
                                        icon={<FiEye />}
                                        onClick={() => handleViewPayment(payment)}
                                      >
                                        View Details
                                      </MenuItem>
                                      <MenuItem
                                        icon={<FiFileText />}
                                        onClick={() => handleVerifyPayment(payment)}
                                      >
                                        Detailed Verification
                                      </MenuItem>
                                      <MenuItem
                                        icon={<FiImage />}
                                        onClick={() => handleDownloadProof(payment.id)}
                                      >
                                        Download Proof
                                      </MenuItem>
                                    </MenuList>
                                  </Menu>
                                </HStack>
                              </Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    )}
                  </VStack>
                </TabPanel>

                {/* All Payments Tab */}
                <TabPanel>
                  <VStack align="stretch" spacing={4}>
                    {/* Filter Controls */}
                    <Flex wrap="wrap" gap={4} align="center">
                      <InputGroup maxW="300px">
                        <InputLeftElement>
                          <FiSearch color="gray" />
                        </InputLeftElement>
                        <Input
                          placeholder="Search tenant, invoice, room..."
                          value={searchTerm}
                          onChange={(e) => setSearchTerm(e.target.value)}
                        />
                      </InputGroup>
                      
                      <Select 
                        placeholder="All Status" 
                        maxW="150px"
                        value={statusFilter}
                        onChange={(e) => setStatusFilter(e.target.value)}
                      >
                        <option value="pending">Pending</option>
                        <option value="completed">Completed</option>
                        <option value="verified">Verified</option>
                        <option value="failed">Failed</option>
                        <option value="overdue">Overdue</option>
                      </Select>
                      
                      <Select 
                        placeholder="All Types" 
                        maxW="150px"
                        value={typeFilter}
                        onChange={(e) => setTypeFilter(e.target.value)}
                      >
                        <option value="rent">Rent</option>
                        <option value="deposit">Deposit</option>
                        <option value="utility">Utility</option>
                        <option value="maintenance">Maintenance</option>
                        <option value="late_fee">Late Fee</option>
                      </Select>
                      
                      <Select 
                        placeholder="All Dates" 
                        maxW="150px"
                        value={dateFilter}
                        onChange={(e) => setDateFilter(e.target.value)}
                      >
                        <option value="today">Today</option>
                        <option value="week">This Week</option>
                        <option value="month">This Month</option>
                        <option value="overdue">Overdue</option>
                      </Select>
                    </Flex>

                    {/* Payments Table */}
                    <Table variant="simple">
                      <Thead>
                        <Tr>
                          <Th>Tenant</Th>
                          <Th>Amount</Th>
                          <Th>Status</Th>
                          <Th>Type</Th>
                          <Th>Due Date</Th>
                          <Th>Actions</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                        {filteredPayments.map((payment) => (
                          <Tr key={payment.id}>
                            <Td>
                              <HStack>
                                <Avatar size="sm" name={payment.tenant_name} />
                                <VStack align="start" spacing={0}>
                                  <Text fontWeight="medium">{payment.tenant_name}</Text>
                                  <Text fontSize="sm" color="gray.500">
                                    {payment.room_number} • {payment.invoice_number}
                                  </Text>
                                </VStack>
                              </HStack>
                            </Td>
                            <Td>
                              <VStack align="start" spacing={0}>
                                <Text fontWeight="semibold">
                                  {formatCurrency(payment.amount)}
                                </Text>
                                <Text fontSize="sm" color="gray.500">
                                  {payment.payment_method}
                                </Text>
                              </VStack>
                            </Td>
                            <Td>
                              <Badge colorScheme={getStatusColor(payment.status)}>
                                {payment.status}
                              </Badge>
                            </Td>
                            <Td>
                              <Badge colorScheme={getPaymentTypeColor(payment.payment_type)}>
                                {payment.payment_type}
                              </Badge>
                            </Td>
                            <Td>
                              <Text fontSize="sm" color={isOverdue(payment.due_date, payment.status) ? 'red.500' : 'gray.600'}>
                                {formatDate(payment.due_date)}
                              </Text>
                            </Td>
                            <Td>
                              <Menu>
                                <MenuButton
                                  as={IconButton}
                                  size="sm"
                                  icon={<FiMoreVertical />}
                                  variant="ghost"
                                  aria-label="More actions"
                                />
                                <MenuList>
                                  <MenuItem
                                    icon={<FiEye />}
                                    onClick={() => handleViewPayment(payment)}
                                  >
                                    View Details
                                  </MenuItem>
                                  {payment.status === 'pending' && (
                                    <>
                                      <MenuItem
                                        icon={<FiCheck />}
                                        onClick={() => handleVerifyPayment(payment)}
                                      >
                                        Verify Payment
                                      </MenuItem>
                                      <MenuItem
                                        icon={<FiSend />}
                                        onClick={() => handleSendReminder(payment.id)}
                                      >
                                        Send Reminder
                                      </MenuItem>
                                    </>
                                  )}
                                  <MenuItem
                                    icon={<FiDownload />}
                                    onClick={() => handleDownloadProof(payment.id)}
                                  >
                                    Download Proof
                                  </MenuItem>
                                </MenuList>
                              </Menu>
                            </Td>
                          </Tr>
                        ))}
                      </Tbody>
                    </Table>
                  </VStack>
                </TabPanel>

                {/* Analytics Tab */}
                <TabPanel>
                  <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
                    <Card>
                      <CardBody>
                        <Stat>
                          <StatLabel>Payment Success Rate</StatLabel>
                          <StatNumber>
                            {Math.round((stats.verified_count / (stats.verified_count + stats.rejected_count) * 100) || 0)}%
                          </StatNumber>
                          <Progress 
                            value={Math.round((stats.verified_count / (stats.verified_count + stats.rejected_count) * 100) || 0)} 
                            colorScheme="green" 
                            size="sm"
                            mt={2}
                          />
                        </Stat>
                      </CardBody>
                    </Card>

                    <Card>
                      <CardBody>
                        <Stat>
                          <StatLabel>Average Processing Time</StatLabel>
                          <StatNumber>2.5 hrs</StatNumber>
                          <StatHelpText>For manual verifications</StatHelpText>
                        </Stat>
                      </CardBody>
                    </Card>

                    <Card>
                      <CardBody>
                        <Stat>
                          <StatLabel>Monthly Collection Rate</StatLabel>
                          <StatNumber>94.2%</StatNumber>
                          <StatHelpText>
                            <FiTrendingUp color="green" />
                            +3.2% from last month
                          </StatHelpText>
                        </Stat>
                      </CardBody>
                    </Card>
                  </SimpleGrid>
                </TabPanel>
              </TabPanels>
            </Tabs>
          </CardBody>
        </Card>

        {/* Modals */}
        <PaymentDetailModal
          isOpen={isDetailOpen}
          onClose={onDetailClose}
          payment={selectedPayment}
          onPaymentUpdated={onPaymentUpdated}
        />

        <PaymentVerificationModal
          isOpen={isVerificationOpen}
          onClose={onVerificationClose}
          payment={selectedPayment}
          onPaymentUpdated={onPaymentUpdated}
        />

        <BulkVerificationModal
          isOpen={isBulkVerificationOpen}
          onClose={onBulkVerificationClose}
          paymentIds={selectedPayments}
          onPaymentUpdated={() => {
            onPaymentUpdated();
            setSelectedPayments([]);
          }}
        />
      </Box>
    </AdminLayout>
  );
};

export default PaymentManagement;
