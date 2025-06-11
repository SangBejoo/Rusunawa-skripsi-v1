import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  GridItem,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Text,
  VStack,
  HStack,
  Select,
  Button,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Skeleton,
  Alert,
  AlertIcon,
  useColorModeValue,
  Icon,
  Badge,
  Progress,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow
} from '@chakra-ui/react';
import {
  FiTrendingUp,
  FiUsers,
  FiDollarSign,
  FiCalendar,
  FiDownload
} from 'react-icons/fi';
import { MdApartment as FiBuilding } from 'react-icons/md';
import AdminLayout from '../../components/layout/AdminLayout';
import analyticsService from '../../services/analyticsService';

const MetricCard = ({ title, value, subtitle, icon, trend, colorScheme = 'blue' }) => {
  const cardBg = useColorModeValue('white', 'gray.700');
  
  return (
    <Card bg={cardBg}>
      <CardBody>
        <HStack justify="space-between" align="flex-start">
          <VStack align="flex-start" spacing={1}>
            <Text fontSize="sm" color="gray.600">
              {title}
            </Text>
            <Text fontSize="2xl" fontWeight="bold">
              {value}
            </Text>
            {subtitle && (
              <Text fontSize="xs" color="gray.500">
                {subtitle}
              </Text>
            )}
            {trend && (
              <HStack spacing={1}>
                <Icon 
                  as={trend > 0 ? FiTrendingUp : FiTrendingUp} 
                  color={trend > 0 ? 'green.500' : 'red.500'} 
                  transform={trend < 0 ? 'rotate(180deg)' : 'none'}
                />
                <Text fontSize="sm" color={trend > 0 ? 'green.500' : 'red.500'}>
                  {Math.abs(trend)}%
                </Text>
              </HStack>
            )}
          </VStack>
          <Icon as={icon} w={8} h={8} color={`${colorScheme}.500`} />
        </HStack>
      </CardBody>
    </Card>
  );
};

const Analytics = () => {
  const [period, setPeriod] = useState('30d');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [analytics, setAnalytics] = useState({
    occupancy: null,
    revenue: null,
    bookings: null,
    demographics: null,
    popularRooms: null,
    forecast: null
  });

  const cardBg = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    const fetchAnalytics = async () => {
      try {
        setLoading(true);
        setError(null);

        const [
          occupancyData,
          revenueData,
          bookingData,
          demographicsData,
          popularRoomsData,
          forecastData
        ] = await Promise.all([
          analyticsService.getOccupancyAnalytics(period),
          analyticsService.getRevenueAnalytics(period),
          analyticsService.getBookingTrends(period),
          analyticsService.getTenantDemographics(),
          analyticsService.getPopularRooms(10),
          analyticsService.getRevenueForecast(6)
        ]);

        setAnalytics({
          occupancy: occupancyData,
          revenue: revenueData,
          bookings: bookingData,
          demographics: demographicsData,
          popularRooms: popularRoomsData,
          forecast: forecastData
        });
      } catch (err) {
        setError(err.message);
        console.error('Error fetching analytics:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchAnalytics();
  }, [period]);

  const handleExport = async (type) => {
    try {
      // Implementation for exporting analytics data
      console.log(`Exporting ${type} analytics...`);
    } catch (err) {
      console.error('Error exporting data:', err);
    }
  };

  if (error) {
    return (
      <AdminLayout>
        <Alert status="error" borderRadius="lg">
          <AlertIcon />
          {error}
        </Alert>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <VStack spacing={6} align="stretch">
        {/* Page Header */}
        <HStack justify="space-between" align="flex-start">
          <VStack align="flex-start" spacing={1}>
            <Heading size="lg">Analytics Dashboard</Heading>
            <Text color="gray.600">
              Comprehensive insights into your Rusunawa operations
            </Text>
          </VStack>
          <HStack spacing={3}>
            <Select value={period} onChange={(e) => setPeriod(e.target.value)} maxW="150px">
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="90d">Last 3 months</option>
              <option value="365d">Last year</option>
            </Select>
            <Button leftIcon={<FiDownload />} onClick={() => handleExport('all')}>
              Export
            </Button>
          </HStack>
        </HStack>

        {/* Key Metrics Overview */}
        <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)', lg: 'repeat(4, 1fr)' }} gap={6}>
          <MetricCard
            title="Occupancy Rate"
            value={loading ? '...' : `${analytics.occupancy?.overall_rate || 0}%`}
            subtitle="Overall building occupancy"
            icon={FiBuilding}
            trend={analytics.occupancy?.trend}
            colorScheme="blue"
          />
          <MetricCard
            title="Total Revenue"
            value={loading ? '...' : `Rp ${analytics.revenue?.total?.toLocaleString() || '0'}`}
            subtitle={`For ${period === '7d' ? 'last week' : period === '30d' ? 'last month' : 'selected period'}`}
            icon={FiDollarSign}
            trend={analytics.revenue?.growth}
            colorScheme="green"
          />
          <MetricCard
            title="New Bookings"
            value={loading ? '...' : analytics.bookings?.total || '0'}
            subtitle="Bookings in selected period"
            icon={FiCalendar}
            trend={analytics.bookings?.growth}
            colorScheme="orange"
          />
          <MetricCard
            title="Active Tenants"
            value={loading ? '...' : analytics.demographics?.total_active || '0'}
            subtitle="Currently residing"
            icon={FiUsers}
            trend={analytics.demographics?.growth}
            colorScheme="purple"
          />
        </Grid>

        {/* Detailed Analytics Tabs */}
        <Tabs variant="enclosed" colorScheme="brand">
          <TabList>
            <Tab>Occupancy Analysis</Tab>
            <Tab>Revenue Insights</Tab>
            <Tab>Booking Trends</Tab>
            <Tab>Tenant Demographics</Tab>
          </TabList>

          <TabPanels>
            {/* Occupancy Analysis */}
            <TabPanel px={0}>
              <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={6}>
                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Room Occupancy by Type</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <VStack spacing={4}>
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                      </VStack>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {analytics.occupancy?.by_type?.map((type, index) => (
                          <Box key={index}>
                            <HStack justify="space-between" mb={2}>
                              <Text fontSize="sm" fontWeight="medium">
                                {type.name}
                              </Text>
                              <Text fontSize="sm">
                                {type.occupied}/{type.total} ({type.rate}%)
                              </Text>
                            </HStack>
                            <Progress 
                              value={type.rate} 
                              colorScheme={
                                type.rate >= 90 ? 'red' : 
                                type.rate >= 70 ? 'orange' : 'green'
                              } 
                              size="md" 
                              borderRadius="full" 
                            />
                          </Box>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No occupancy data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>

                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Occupancy Trends</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <Skeleton height="200px" />
                    ) : (
                      <VStack spacing={3} align="stretch">
                        {analytics.occupancy?.trends?.map((trend, index) => (
                          <HStack key={index} justify="space-between">
                            <Text fontSize="sm">{trend.date}</Text>
                            <Badge 
                              colorScheme={trend.rate >= 80 ? 'green' : trend.rate >= 50 ? 'orange' : 'red'}
                            >
                              {trend.rate}%
                            </Badge>
                          </HStack>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No trend data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>
              </Grid>
            </TabPanel>

            {/* Revenue Insights */}
            <TabPanel px={0}>
              <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={6}>
                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Revenue Breakdown</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <Skeleton height="200px" />
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {analytics.revenue?.breakdown?.map((item, index) => (
                          <HStack key={index} justify="space-between">
                            <VStack align="flex-start" spacing={0}>
                              <Text fontSize="sm" fontWeight="medium">
                                {item.category}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {item.description}
                              </Text>
                            </VStack>
                            <Text fontSize="sm" fontWeight="bold">
                              Rp {item.amount?.toLocaleString()}
                            </Text>
                          </HStack>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No revenue breakdown available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>

                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Revenue Forecast</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <Skeleton height="200px" />
                    ) : (
                      <VStack spacing={3} align="stretch">
                        {analytics.forecast?.monthly?.slice(0, 6).map((month, index) => (
                          <HStack key={index} justify="space-between">
                            <Text fontSize="sm">{month.month}</Text>
                            <VStack align="flex-end" spacing={0}>
                              <Text fontSize="sm" fontWeight="medium">
                                Rp {month.projected?.toLocaleString()}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {month.confidence}% confidence
                              </Text>
                            </VStack>
                          </HStack>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No forecast data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>
              </Grid>
            </TabPanel>

            {/* Booking Trends */}
            <TabPanel px={0}>
              <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={6}>
                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Booking Patterns</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <Skeleton height="200px" />
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {analytics.bookings?.patterns?.map((pattern, index) => (
                          <Box key={index}>
                            <HStack justify="space-between" mb={2}>
                              <Text fontSize="sm">{pattern.period}</Text>
                              <Text fontSize="sm" fontWeight="bold">
                                {pattern.count} bookings
                              </Text>
                            </HStack>
                            <Progress 
                              value={(pattern.count / (analytics.bookings?.max_count || 1)) * 100} 
                              colorScheme="blue" 
                              size="sm" 
                            />
                          </Box>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No booking pattern data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>

                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Popular Rooms</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <VStack spacing={3}>
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                      </VStack>
                    ) : (
                      <VStack spacing={3} align="stretch">
                        {analytics.popularRooms?.slice(0, 8).map((room, index) => (
                          <HStack key={index} justify="space-between">
                            <VStack align="flex-start" spacing={0}>
                              <Text fontSize="sm" fontWeight="medium">
                                Room {room.number}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {room.type}
                              </Text>
                            </VStack>
                            <Badge colorScheme="green">
                              {room.booking_count} bookings
                            </Badge>
                          </HStack>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No popular rooms data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>
              </Grid>
            </TabPanel>

            {/* Tenant Demographics */}
            <TabPanel px={0}>
              <Grid templateColumns={{ base: '1fr', lg: '1fr 1fr' }} gap={6}>
                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Tenant Distribution</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <VStack spacing={4}>
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                        <Skeleton height="40px" />
                      </VStack>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {analytics.demographics?.distribution?.map((demo, index) => (
                          <Box key={index}>
                            <HStack justify="space-between" mb={2}>
                              <Text fontSize="sm">{demo.category}</Text>
                              <Text fontSize="sm" fontWeight="bold">
                                {demo.count} ({demo.percentage}%)
                              </Text>
                            </HStack>
                            <Progress 
                              value={demo.percentage} 
                              colorScheme={index % 2 === 0 ? 'blue' : 'purple'} 
                              size="sm" 
                            />
                          </Box>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No demographic data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>

                <Card bg={cardBg}>
                  <CardHeader>
                    <Heading size="md">Geographic Distribution</Heading>
                  </CardHeader>
                  <CardBody>
                    {loading ? (
                      <VStack spacing={3}>
                        <Skeleton height="30px" />
                        <Skeleton height="30px" />
                        <Skeleton height="30px" />
                      </VStack>
                    ) : (
                      <VStack spacing={3} align="stretch">
                        {analytics.demographics?.locations?.map((location, index) => (
                          <HStack key={index} justify="space-between">
                            <Text fontSize="sm">{location.area}</Text>
                            <Badge variant="outline">
                              {location.count} tenants
                            </Badge>
                          </HStack>
                        )) || (
                          <Text color="gray.500" textAlign="center">
                            No location data available
                          </Text>
                        )}
                      </VStack>
                    )}
                  </CardBody>
                </Card>
              </Grid>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </VStack>
    </AdminLayout>
  );
};

export default Analytics;
