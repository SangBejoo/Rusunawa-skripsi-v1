import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  SimpleGrid,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Select,
  HStack,
  Button,
  Text,
  Flex,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Card,
  CardBody,
  Spinner,
  Alert,
  AlertIcon,
  useColorModeValue,
  Badge,
  Input,
  FormControl,
  FormLabel,
  Stack,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalCloseButton,
  ModalBody,
  ModalFooter,
} from '@chakra-ui/react';
import {
  FiArrowUp,
  FiArrowDown,
  FiCalendar,
  FiBarChart2,
  FiPieChart,
  FiTrendingUp
} from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import analyticsService from '../../../services/analyticsService';
import RevenueTrendChart from '../../../components/analytics/RevenueTrendChart';
import OccupancyChart from '../../../components/analytics/OccupancyChart';
import BookingTrendsChart from '../../../components/analytics/BookingTrendsChart';
import DemographicsChart from '../../../components/analytics/DemographicsChart';

const AnalyticsDashboard = () => {
  const bgColor = useColorModeValue('white', 'gray.700');
  
  // Date range state - using simple date inputs instead of DateRangePicker
  const [dateRange, setDateRange] = useState({
    startDate: new Date(new Date().setMonth(new Date().getMonth() - 6)),
    endDate: new Date(),
  });
  
  const [isDateModalOpen, setIsDateModalOpen] = useState(false);
  const [tempDateRange, setTempDateRange] = useState({
    startDate: new Date(new Date().setMonth(new Date().getMonth() - 6)),
    endDate: new Date(),
  });
  
  // Tab state
  const [tabIndex, setTabIndex] = useState(0);
  
  // Dashboard data state
  const [dashboardSummary, setDashboardSummary] = useState(null);
  const [loadingDashboard, setLoadingDashboard] = useState(true);
  const [dashboardError, setDashboardError] = useState(null);
  
  // Analytics data states
  const [revenueData, setRevenueData] = useState([]);
  const [occupancyData, setOccupancyData] = useState([]);
  const [bookingTrendsData, setBookingTrendsData] = useState([]);
  const [demographicsData, setDemographicsData] = useState([]);
  const [tenantTotal, setTenantTotal] = useState(0);
  
  // Loading states
  const [loadingRevenue, setLoadingRevenue] = useState(false);
  const [loadingOccupancy, setLoadingOccupancy] = useState(false);
  const [loadingBookings, setLoadingBookings] = useState(false);
  const [loadingDemographics, setLoadingDemographics] = useState(false);
  
  // Error states
  const [revenueError, setRevenueError] = useState(null);
  const [occupancyError, setOccupancyError] = useState(null);
  const [bookingsError, setBookingsError] = useState(null);
  const [demographicsError, setDemographicsError] = useState(null);
  
  // Grouping state
  const [groupBy, setGroupBy] = useState('monthly');
  
  // Time range for dashboard summary
  const [timeRange, setTimeRange] = useState('this_month');
  
  // Fetch dashboard summary
  useEffect(() => {
    const fetchDashboardSummary = async () => {
      setLoadingDashboard(true);
      try {
        const response = await analyticsService.getDashboardSummary(timeRange);
        setDashboardSummary(response);
        setDashboardError(null);
      } catch (error) {
        console.error('Error fetching dashboard summary:', error);
        setDashboardError('Failed to load dashboard summary.');
      } finally {
        setLoadingDashboard(false);
      }
    };
    
    fetchDashboardSummary();
  }, [timeRange]);
  
  // Fetch data based on active tab and date range
  useEffect(() => {
    if (tabIndex === 0) {
      fetchRevenueData();
    } else if (tabIndex === 1) {
      fetchOccupancyData();
    } else if (tabIndex === 2) {
      fetchBookingTrendsData();
    } else if (tabIndex === 3) {
      fetchDemographicsData();
    }
  }, [tabIndex, dateRange, groupBy]);
  
  const fetchRevenueData = async () => {
    setLoadingRevenue(true);
    try {
      const response = await analyticsService.getRevenueAnalytics(
        dateRange.startDate,
        dateRange.endDate,
        groupBy,
        true // include unpaid
      );
      setRevenueData(response.revenueData || []);
      setRevenueError(null);
    } catch (error) {
      console.error('Error fetching revenue data:', error);
      setRevenueError('Failed to load revenue data.');
    } finally {
      setLoadingRevenue(false);
    }
  };
  
  const fetchOccupancyData = async () => {
    setLoadingOccupancy(true);
    try {
      const response = await analyticsService.getOccupancyAnalytics(
        dateRange.startDate,
        dateRange.endDate,
        groupBy
      );
      setOccupancyData(response.occupancyData || []);
      setOccupancyError(null);
    } catch (error) {
      console.error('Error fetching occupancy data:', error);
      setOccupancyError('Failed to load occupancy data.');
    } finally {
      setLoadingOccupancy(false);
    }
  };
  
  const fetchBookingTrendsData = async () => {
    setLoadingBookings(true);
    try {
      const response = await analyticsService.getBookingTrends(
        dateRange.startDate,
        dateRange.endDate,
        groupBy
      );
      setBookingTrendsData(response.bookingData || []);
      setBookingsError(null);
    } catch (error) {
      console.error('Error fetching booking trends data:', error);
      setBookingsError('Failed to load booking trends data.');
    } finally {
      setLoadingBookings(false);
    }
  };
  
  const fetchDemographicsData = async () => {
    setLoadingDemographics(true);
    try {
      const response = await analyticsService.getTenantDemographics(
        dateRange.startDate,
        dateRange.endDate
      );
      setDemographicsData(response.demographics || []);
      setTenantTotal(response.totalTenants || 0);
      setDemographicsError(null);
    } catch (error) {
      console.error('Error fetching demographics data:', error);
      setDemographicsError('Failed to load demographics data.');
    } finally {
      setLoadingDemographics(false);
    }
  };

  // Handle date modal changes
  const handleOpenDateModal = () => {
    setTempDateRange({...dateRange});
    setIsDateModalOpen(true);
  };

  const handleApplyDateRange = () => {
    setDateRange({...tempDateRange});
    setIsDateModalOpen(false);
  };

  // Format date to string
  const formatDateToStr = (date) => {
    return date instanceof Date ? date.toISOString().split('T')[0] : '';
  };

  // Format date from string
  const parseDateFromStr = (dateStr) => {
    return dateStr ? new Date(dateStr) : new Date();
  };

  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };
  
  // Get arrow icon based on change value
  const getChangeArrow = (value) => {
    if (value > 0) return <FiArrowUp color="green" />;
    if (value < 0) return <FiArrowDown color="red" />;
    return null;
  };
  
  // Get color based on change value
  const getChangeColor = (value) => {
    if (value > 0) return 'green.500';
    if (value < 0) return 'red.500';
    return 'gray.500';
  };

  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">Analytics Dashboard</Heading>
          
          <HStack spacing={4}>
            <Select 
              value={timeRange} 
              onChange={(e) => setTimeRange(e.target.value)} 
              w="200px"
            >
              <option value="today">Today</option>
              <option value="this_week">This Week</option>
              <option value="this_month">This Month</option>
              <option value="this_year">This Year</option>
            </Select>
            
            <Button 
              leftIcon={<FiCalendar />}
              onClick={handleOpenDateModal}
              colorScheme="brand"
            >
              Date Range
            </Button>
          </HStack>
        </Flex>

        {/* Summary Cards */}
        {dashboardError ? (
          <Alert status="error" mb={4}>
            <AlertIcon />
            {dashboardError}
          </Alert>
        ) : (
          <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
            {/* Revenue Card */}
            <Card bg={bgColor}>
              <CardBody>
                {loadingDashboard ? (
                  <Flex justify="center" align="center" h="100px">
                    <Spinner />
                  </Flex>
                ) : (
                  <Stat>
                    <StatLabel>Total Revenue</StatLabel>
                    <StatNumber>{formatCurrency(dashboardSummary?.totalRevenue || 0)}</StatNumber>
                    <StatHelpText>
                      <Flex alignItems="center">
                        {getChangeArrow(dashboardSummary?.revenueChange)}
                        <Text ml={1} color={getChangeColor(dashboardSummary?.revenueChange)}>
                          {Math.abs(dashboardSummary?.revenueChange || 0).toFixed(1)}%
                        </Text>
                      </Flex>
                    </StatHelpText>
                  </Stat>
                )}
              </CardBody>
            </Card>
            
            {/* Bookings Card */}
            <Card bg={bgColor}>
              <CardBody>
                {loadingDashboard ? (
                  <Flex justify="center" align="center" h="100px">
                    <Spinner />
                  </Flex>
                ) : (
                  <Stat>
                    <StatLabel>Total Bookings</StatLabel>
                    <StatNumber>{dashboardSummary?.totalBookings || 0}</StatNumber>
                    <StatHelpText>
                      <Flex alignItems="center">
                        {getChangeArrow(dashboardSummary?.bookingsChange)}
                        <Text ml={1} color={getChangeColor(dashboardSummary?.bookingsChange)}>
                          {Math.abs(dashboardSummary?.bookingsChange || 0).toFixed(1)}%
                        </Text>
                      </Flex>
                    </StatHelpText>
                  </Stat>
                )}
              </CardBody>
            </Card>
            
            {/* Active Tenants Card */}
            <Card bg={bgColor}>
              <CardBody>
                {loadingDashboard ? (
                  <Flex justify="center" align="center" h="100px">
                    <Spinner />
                  </Flex>
                ) : (
                  <Stat>
                    <StatLabel>Active Tenants</StatLabel>
                    <StatNumber>{dashboardSummary?.activeTenants || 0}</StatNumber>
                    <StatHelpText>
                      <Flex alignItems="center">
                        <Badge colorScheme="green" ml={1}>Active</Badge>
                      </Flex>
                    </StatHelpText>
                  </Stat>
                )}
              </CardBody>
            </Card>
            
            {/* Occupancy Card */}
            <Card bg={bgColor}>
              <CardBody>
                {loadingDashboard ? (
                  <Flex justify="center" align="center" h="100px">
                    <Spinner />
                  </Flex>
                ) : (
                  <Stat>
                    <StatLabel>Occupancy Rate</StatLabel>
                    <StatNumber>{(dashboardSummary?.occupancyRate || 0).toFixed(1)}%</StatNumber>
                    <StatHelpText>
                      <Flex alignItems="center">
                        {getChangeArrow(dashboardSummary?.occupancyChange)}
                        <Text ml={1} color={getChangeColor(dashboardSummary?.occupancyChange)}>
                          {Math.abs(dashboardSummary?.occupancyChange || 0).toFixed(1)}%
                        </Text>
                      </Flex>
                    </StatHelpText>
                  </Stat>
                )}
              </CardBody>
            </Card>
          </SimpleGrid>
        )}

        {/* Analytics Tabs */}
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={setTabIndex}
          variant="enclosed"
          mb={4}
        >
          <TabList>
            <Tab><FiBarChart2 style={{ marginRight: '8px' }} /> Revenue</Tab>
            <Tab><FiBarChart2 style={{ marginRight: '8px' }} /> Occupancy</Tab>
            <Tab><FiTrendingUp style={{ marginRight: '8px' }} /> Booking Trends</Tab>
            <Tab><FiPieChart style={{ marginRight: '8px' }} /> Demographics</Tab>
          </TabList>
          
          <Box p={4} mb={4} bg={bgColor} borderWidth="1px" borderRadius="md">
            <Flex justifyContent="space-between" alignItems="center">
              <Text>
                Data for: {dateRange.startDate.toLocaleDateString()} - {dateRange.endDate.toLocaleDateString()}
              </Text>
              
              <Select 
                value={groupBy} 
                onChange={(e) => setGroupBy(e.target.value)} 
                w="200px"
              >
                <option value="daily">Daily</option>
                <option value="weekly">Weekly</option>
                <option value="monthly">Monthly</option>
                {tabIndex === 0 && (
                  <>
                    <option value="classification">By Room Classification</option>
                    <option value="tenant_type">By Tenant Type</option>
                  </>
                )}
                {tabIndex === 1 && (
                  <option value="classification">By Room Classification</option>
                )}
                {tabIndex === 2 && (
                  <option value="tenant_type">By Tenant Type</option>
                )}
              </Select>
            </Flex>
          </Box>
          
          <TabPanels>
            {/* Revenue Panel */}
            <TabPanel p={0}>
              <RevenueTrendChart
                data={revenueData}
                loading={loadingRevenue}
                error={revenueError}
                title={`Revenue Analysis ${groupBy === 'classification' ? 'by Room Classification' : 
                       groupBy === 'tenant_type' ? 'by Tenant Type' : ''}`}
              />
            </TabPanel>
            
            {/* Occupancy Panel */}
            <TabPanel p={0}>
              <OccupancyChart
                data={occupancyData}
                loading={loadingOccupancy}
                error={occupancyError}
                averageRate={occupancyData.length > 0 
                  ? occupancyData.reduce((sum, item) => sum + item.occupancyRate, 0) / occupancyData.length
                  : 0
                }
                title={`Room Occupancy Analysis ${groupBy === 'classification' ? 'by Room Classification' : ''}`}
              />
            </TabPanel>
            
            {/* Booking Trends Panel */}
            <TabPanel p={0}>
              <BookingTrendsChart
                data={bookingTrendsData}
                loading={loadingBookings}
                error={bookingsError}
                title={`Booking Trends Analysis ${groupBy === 'tenant_type' ? 'by Tenant Type' : ''}`}
              />
            </TabPanel>
            
            {/* Demographics Panel */}
            <TabPanel p={0}>
              <Text mb={4}>Total Tenants: {tenantTotal}</Text>
              <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
                <DemographicsChart
                  data={demographicsData}
                  loading={loadingDemographics}
                  error={demographicsError}
                  title="Tenant Demographics by Gender"
                  category="gender"
                />
                <DemographicsChart
                  data={demographicsData}
                  loading={loadingDemographics}
                  error={demographicsError}
                  title="Tenant Demographics by Type"
                  category="tenant_type"
                />
              </SimpleGrid>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>

      {/* Date Range Modal */}
      <Modal isOpen={isDateModalOpen} onClose={() => setIsDateModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Select Date Range</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Stack spacing={4}>
              <FormControl>
                <FormLabel>Start Date</FormLabel>
                <Input 
                  type="date" 
                  value={formatDateToStr(tempDateRange.startDate)}
                  onChange={(e) => setTempDateRange({
                    ...tempDateRange,
                    startDate: parseDateFromStr(e.target.value)
                  })}
                />
              </FormControl>
              <FormControl>
                <FormLabel>End Date</FormLabel>
                <Input 
                  type="date" 
                  value={formatDateToStr(tempDateRange.endDate)}
                  onChange={(e) => setTempDateRange({
                    ...tempDateRange,
                    endDate: parseDateFromStr(e.target.value)
                  })}
                />
              </FormControl>
            </Stack>
          </ModalBody>
          <ModalFooter>
            <Button variant="outline" mr={3} onClick={() => setIsDateModalOpen(false)}>
              Cancel
            </Button>
            <Button colorScheme="brand" onClick={handleApplyDateRange}>
              Apply
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </DashboardLayout>
  );
};

export default AnalyticsDashboard;
