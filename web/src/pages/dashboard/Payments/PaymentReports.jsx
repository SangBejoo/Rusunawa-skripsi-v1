import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  Grid,
  GridItem,
  VStack,
  HStack,
  Card,
  CardHeader,
  CardBody,
  FormControl,
  FormLabel,
  Input,
  Select,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Alert,
  AlertIcon,
  Spinner,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Icon,
  Badge,
  useColorModeValue
} from '@chakra-ui/react';
import { Link, useNavigate } from 'react-router-dom';
import { 
  FiArrowLeft,
  FiDownload,
  FiBarChart2,
  FiTrendingUp,
  FiCheckCircle,
  FiXCircle,
  FiAlertCircle,
  FiCalendar,
  FiFilter
} from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import adminPaymentService from '../../../services/adminPaymentService';
import { formatCurrency } from '../../../utils/formatters';

const PaymentReports = () => {
  const navigate = useNavigate();
  
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const [stats, setStats] = useState({
    totalPayments: 0,
    totalAmount: 0,
    successfulPayments: 0,
    pendingPayments: 0,
    failedPayments: 0
  });
  
  const [filters, setFilters] = useState({
    startDate: '',
    endDate: '',
    status: '',
    paymentMethod: ''
  });
  
  const [recentPayments, setRecentPayments] = useState([]);
  const [isExporting, setIsExporting] = useState(false);
  
  // Define color scheme
  const cardBg = useColorModeValue('white', 'gray.700');
  const statCardBg = useColorModeValue('gray.50', 'gray.800');
  
  useEffect(() => {
    fetchPaymentStats();
    fetchRecentPayments();
  }, []);
  
  const fetchPaymentStats = async () => {
    setIsLoading(true);
    try {
      const response = await adminPaymentService.getPaymentStats();
      setStats({
        totalPayments: response.total_count || 0,
        totalAmount: response.total_amount || 0,
        successfulPayments: response.success_count || 0,
        pendingPayments: response.pending_count || 0,
        failedPayments: response.failed_count || 0
      });
    } catch (error) {
      console.error('Error fetching payment stats:', error);
      setError('Failed to load payment statistics');
    } finally {
      setIsLoading(false);
    }
  };
  
  const fetchRecentPayments = async () => {
    try {
      const response = await adminPaymentService.getPayments({ limit: 5 });
      if (response && Array.isArray(response.payments)) {
        setRecentPayments(response.payments);
      }
    } catch (error) {
      console.error('Error fetching recent payments:', error);
    }
  };
  
  const handleFilterChange = (e) => {
    const { name, value } = e.target;
    setFilters({
      ...filters,
      [name]: value
    });
  };
  
  const handleFilterSubmit = async (e) => {
    e.preventDefault();
    setIsLoading(true);
    try {
      // In a real application, this would update the stats based on filters
      const response = await adminPaymentService.getPaymentStats(filters);
      setStats({
        totalPayments: response.total_count || 0,
        totalAmount: response.total_amount || 0,
        successfulPayments: response.success_count || 0,
        pendingPayments: response.pending_count || 0,
        failedPayments: response.failed_count || 0
      });
    } catch (error) {
      console.error('Error applying filters:', error);
      setError('Failed to apply filters');
    } finally {
      setIsLoading(false);
    }
  };
  
  const handleExportReport = async () => {
    setIsExporting(true);
    try {
      await adminPaymentService.exportPaymentsToCSV(filters);
    } catch (error) {
      console.error('Error exporting payments:', error);
    } finally {
      setIsExporting(false);
    }
  };
  
  const getStatusColor = (status) => {
    switch(status) {
      case 'success': return 'green';
      case 'pending': return 'yellow';
      case 'waiting_approval': return 'blue';
      case 'failed': return 'red';
      case 'expired': return 'gray';
      default: return 'gray';
    }
  };
  
  return (
    <DashboardLayout>
      <Box p={5}>
        {/* Header */}
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Box>
            <Button
              leftIcon={<FiArrowLeft />}
              variant="outline"
              mb={2}
              onClick={() => navigate('/admin/payments')}
            >
              Back to Payments
            </Button>
            <Heading size="lg">Payment Reports</Heading>
            <Text color="gray.500">View payment statistics and generate reports</Text>
          </Box>
          <Button
            leftIcon={<FiDownload />}
            colorScheme="brand"
            onClick={handleExportReport}
            isLoading={isExporting}
            loadingText="Exporting..."
          >
            Export Report
          </Button>
        </Flex>
        
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        <Grid templateColumns={{ base: "1fr", md: "1fr 2fr" }} gap={6}>
          {/* Left Column - Filters */}
          <GridItem>
            <Card bg={cardBg} mb={6}>
              <CardHeader>
                <Heading size="md">Filter Report</Heading>
              </CardHeader>
              <CardBody>
                <form onSubmit={handleFilterSubmit}>
                  <VStack spacing={4} align="stretch">
                    <FormControl>
                      <FormLabel>Start Date</FormLabel>
                      <Input
                        type="date"
                        name="startDate"
                        value={filters.startDate}
                        onChange={handleFilterChange}
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>End Date</FormLabel>
                      <Input
                        type="date"
                        name="endDate"
                        value={filters.endDate}
                        onChange={handleFilterChange}
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>Payment Status</FormLabel>
                      <Select
                        name="status"
                        value={filters.status}
                        onChange={handleFilterChange}
                        placeholder="All Statuses"
                      >
                        <option value="success">Completed</option>
                        <option value="pending">Pending</option>
                        <option value="waiting_approval">Waiting Approval</option>
                        <option value="failed">Failed</option>
                      </Select>
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>Payment Method</FormLabel>
                      <Select
                        name="paymentMethod"
                        value={filters.paymentMethod}
                        onChange={handleFilterChange}
                        placeholder="All Methods"
                      >
                        <option value="bank_transfer">Bank Transfer</option>
                        <option value="midtrans_bca">BCA Virtual Account</option>
                        <option value="midtrans_bni">BNI Virtual Account</option>
                        <option value="midtrans_gopay">GoPay</option>
                        <option value="midtrans_qris">QRIS</option>
                      </Select>
                    </FormControl>
                    
                    <Button 
                      type="submit" 
                      colorScheme="brand" 
                      leftIcon={<FiFilter />}
                      isLoading={isLoading}
                    >
                      Apply Filters
                    </Button>
                  </VStack>
                </form>
              </CardBody>
            </Card>
          </GridItem>
          
          {/* Right Column - Stats */}
          <GridItem>
            {isLoading ? (
              <Flex justify="center" align="center" h="200px">
                <Spinner size="xl" color="brand.500" />
              </Flex>
            ) : (
              <>
                <Grid templateColumns={{ base: "1fr", sm: "repeat(2, 1fr)", xl: "repeat(3, 1fr)" }} gap={4} mb={6}>
                  <GridItem colSpan={{ base: 1, sm: 2, xl: 1 }}>
                    <Card bg={statCardBg}>
                      <CardBody>
                        <Stat>
                          <StatLabel>Total Revenue</StatLabel>
                          <StatNumber>{formatCurrency(stats.totalAmount)}</StatNumber>
                          <StatHelpText>From {stats.totalPayments} payments</StatHelpText>
                          <Icon as={FiBarChart2} color="brand.500" boxSize={6} mt={2} />
                        </Stat>
                      </CardBody>
                    </Card>
                  </GridItem>
                  
                  <GridItem>
                    <Card bg={statCardBg}>
                      <CardBody>
                        <Stat>
                          <StatLabel>Successful Payments</StatLabel>
                          <StatNumber>{stats.successfulPayments}</StatNumber>
                          <StatHelpText color="green.500">
                            <Icon as={FiCheckCircle} mr={1} />
                            Completed
                          </StatHelpText>
                        </Stat>
                      </CardBody>
                    </Card>
                  </GridItem>
                  
                  <GridItem>
                    <Card bg={statCardBg}>
                      <CardBody>
                        <Stat>
                          <StatLabel>Pending Payments</StatLabel>
                          <StatNumber>{stats.pendingPayments}</StatNumber>
                          <StatHelpText color="yellow.500">
                            <Icon as={FiCalendar} mr={1} />
                            Awaiting
                          </StatHelpText>
                        </Stat>
                      </CardBody>
                    </Card>
                  </GridItem>
                  
                  <GridItem>
                    <Card bg={statCardBg}>
                      <CardBody>
                        <Stat>
                          <StatLabel>Failed Payments</StatLabel>
                          <StatNumber>{stats.failedPayments}</StatNumber>
                          <StatHelpText color="red.500">
                            <Icon as={FiXCircle} mr={1} />
                            Failed
                          </StatHelpText>
                        </Stat>
                      </CardBody>
                    </Card>
                  </GridItem>
                </Grid>
                
                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Recent Payments</Heading>
                  </CardHeader>
                  <CardBody>
                    {recentPayments.length > 0 ? (
                      <Box overflowX="auto">
                        <Table variant="simple" size="sm">
                          <Thead>
                            <Tr>
                              <Th>ID</Th>
                              <Th>Amount</Th>
                              <Th>Method</Th>
                              <Th>Date</Th>
                              <Th>Status</Th>
                            </Tr>
                          </Thead>
                          <Tbody>
                            {recentPayments.map((payment) => (
                              <Tr key={payment.payment_id}>
                                <Td>
                                  <Link to={`/admin/payments/${payment.payment_id}`} color="brand.500">
                                    #{payment.payment_id}
                                  </Link>
                                </Td>
                                <Td>{formatCurrency(payment.amount)}</Td>
                                <Td>
                                  {payment.payment_method?.replace('midtrans_', '').replace('_', ' ').toUpperCase() || 'Bank Transfer'}
                                </Td>
                                <Td>{new Date(payment.created_at).toLocaleDateString()}</Td>
                                <Td>
                                  <Badge colorScheme={getStatusColor(payment.status)}>
                                    {payment.status?.replace('_', ' ').toUpperCase()}
                                  </Badge>
                                </Td>
                              </Tr>
                            ))}
                          </Tbody>
                        </Table>
                      </Box>
                    ) : (
                      <Text>No recent payments found</Text>
                    )}
                    
                    <Button
                      as={Link}
                      to="/admin/payments"
                      variant="link"
                      colorScheme="brand"
                      mt={4}
                      size="sm"
                    >
                      View All Payments →
                    </Button>
                  </CardBody>
                </Card>
              </>
            )}
          </GridItem>
        </Grid>
      </Box>
    </DashboardLayout>
  );
};

export default PaymentReports;
