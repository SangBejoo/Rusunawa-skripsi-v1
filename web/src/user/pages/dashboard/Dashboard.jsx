import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  GridItem,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Text,
  VStack,
  HStack,
  Badge,
  Progress,
  Skeleton,
  Alert,
  AlertIcon,
  useColorModeValue,
  Icon,
  Flex
} from '@chakra-ui/react';
import {
  FiUsers,
  FiCalendar,
  FiDollarSign,
  FiAlertTriangle,
  FiTrendingUp,
  FiTrendingDown
} from 'react-icons/fi';
import { MdApartment as FiBuilding } from 'react-icons/md';
import AdminLayout from '../../components/layout/AdminLayout';
import analyticsService from '../../services/analyticsService';

const StatCard = ({ title, value, change, icon, colorScheme = 'blue', isLoading }) => {
  const cardBg = useColorModeValue('white', 'gray.700');
  const iconBg = useColorModeValue(`${colorScheme}.50`, `${colorScheme}.900`);
  const iconColor = useColorModeValue(`${colorScheme}.500`, `${colorScheme}.200`);

  if (isLoading) {
    return (
      <Card bg={cardBg}>
        <CardBody>
          <Skeleton height="100px" />
        </CardBody>
      </Card>
    );
  }

  return (
    <Card bg={cardBg}>
      <CardBody>
        <Flex justify="space-between" align="flex-start">
          <Stat>
            <StatLabel fontSize="sm" color="gray.600">
              {title}
            </StatLabel>
            <StatNumber fontSize="2xl" fontWeight="bold">
              {value}
            </StatNumber>
            {change && (
              <StatHelpText>
                <StatArrow type={change >= 0 ? 'increase' : 'decrease'} />
                {Math.abs(change)}%
              </StatHelpText>
            )}
          </Stat>
          <Box p={3} bg={iconBg} borderRadius="lg">
            <Icon as={icon} w={6} h={6} color={iconColor} />
          </Box>
        </Flex>
      </CardBody>
    </Card>
  );
};

const QuickMetric = ({ label, value, progress, color = 'blue' }) => (
  <VStack spacing={2} align="stretch">
    <HStack justify="space-between">
      <Text fontSize="sm" color="gray.600">
        {label}
      </Text>
      <Text fontSize="sm" fontWeight="semibold">
        {value}
      </Text>
    </HStack>
    <Progress value={progress} colorScheme={color} size="sm" borderRadius="full" />
  </VStack>
);

const Dashboard = () => {
  const [dashboardData, setDashboardData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        setLoading(true);
        const data = await analyticsService.getDashboardSummary();
        setDashboardData(data);
        setError(null);
      } catch (err) {
        setError(err.message);
        console.error('Error fetching dashboard data:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

  const cardBg = useColorModeValue('white', 'gray.700');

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
        <Box>
          <Heading size="lg" mb={2}>
            Dashboard
          </Heading>
          <Text color="gray.600">
            Welcome back! Here's what's happening with your Rusunawa system today.
          </Text>
        </Box>

        {/* Key Metrics */}
        <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)', lg: 'repeat(4, 1fr)' }} gap={6}>
          <StatCard
            title="Total Tenants"
            value={dashboardData?.total_tenants || '0'}
            change={dashboardData?.tenant_growth}
            icon={FiUsers}
            colorScheme="blue"
            isLoading={loading}
          />
          <StatCard
            title="Available Rooms"
            value={dashboardData?.available_rooms || '0'}
            change={dashboardData?.room_availability_change}
            icon={FiBuilding}
            colorScheme="green"
            isLoading={loading}
          />
          <StatCard
            title="Active Bookings"
            value={dashboardData?.active_bookings || '0'}
            change={dashboardData?.booking_growth}
            icon={FiCalendar}
            colorScheme="orange"
            isLoading={loading}
          />
          <StatCard
            title="Monthly Revenue"
            value={`Rp ${dashboardData?.monthly_revenue?.toLocaleString() || '0'}`}
            change={dashboardData?.revenue_growth}
            icon={FiDollarSign}
            colorScheme="purple"
            isLoading={loading}
          />
        </Grid>

        {/* Secondary Metrics and Charts */}
        <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={6}>
          {/* Occupancy Chart */}
          <Card bg={cardBg}>
            <CardHeader>
              <Heading size="md">Room Occupancy Overview</Heading>
            </CardHeader>
            <CardBody>
              {loading ? (
                <Skeleton height="200px" />
              ) : (
                <VStack spacing={4} align="stretch">
                  <QuickMetric
                    label="Male Rooms"
                    value={`${dashboardData?.occupancy?.male_occupied || 0}/${dashboardData?.occupancy?.male_total || 0}`}
                    progress={((dashboardData?.occupancy?.male_occupied || 0) / (dashboardData?.occupancy?.male_total || 1)) * 100}
                    color="blue"
                  />
                  <QuickMetric
                    label="Female Rooms"
                    value={`${dashboardData?.occupancy?.female_occupied || 0}/${dashboardData?.occupancy?.female_total || 0}`}
                    progress={((dashboardData?.occupancy?.female_occupied || 0) / (dashboardData?.occupancy?.female_total || 1)) * 100}
                    color="pink"
                  />
                  <QuickMetric
                    label="VIP Rooms"
                    value={`${dashboardData?.occupancy?.vip_occupied || 0}/${dashboardData?.occupancy?.vip_total || 0}`}
                    progress={((dashboardData?.occupancy?.vip_occupied || 0) / (dashboardData?.occupancy?.vip_total || 1)) * 100}
                    color="purple"
                  />
                  <QuickMetric
                    label="Meeting Rooms"
                    value={`${dashboardData?.occupancy?.meeting_occupied || 0}/${dashboardData?.occupancy?.meeting_total || 0}`}
                    progress={((dashboardData?.occupancy?.meeting_occupied || 0) / (dashboardData?.occupancy?.meeting_total || 1)) * 100}
                    color="orange"
                  />
                </VStack>
              )}
            </CardBody>
          </Card>

          {/* Quick Actions & Alerts */}
          <VStack spacing={6} align="stretch">
            {/* Pending Actions */}
            <Card bg={cardBg}>
              <CardHeader>
                <Heading size="md">Pending Actions</Heading>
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
                    <HStack justify="space-between">
                      <Text fontSize="sm">Booking Approvals</Text>
                      <Badge colorScheme="orange">
                        {dashboardData?.pending?.bookings || 0}
                      </Badge>
                    </HStack>
                    <HStack justify="space-between">
                      <Text fontSize="sm">Payment Verification</Text>
                      <Badge colorScheme="red">
                        {dashboardData?.pending?.payments || 0}
                      </Badge>
                    </HStack>
                    <HStack justify="space-between">
                      <Text fontSize="sm">Document Review</Text>
                      <Badge colorScheme="blue">
                        {dashboardData?.pending?.documents || 0}
                      </Badge>
                    </HStack>
                    <HStack justify="space-between">
                      <Text fontSize="sm">Open Issues</Text>
                      <Badge colorScheme="yellow">
                        {dashboardData?.pending?.issues || 0}
                      </Badge>
                    </HStack>
                  </VStack>
                )}
              </CardBody>
            </Card>

            {/* Recent Activity */}
            <Card bg={cardBg}>
              <CardHeader>
                <Heading size="md">Recent Activity</Heading>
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
                    {dashboardData?.recent_activity?.slice(0, 5).map((activity, index) => (
                      <HStack key={index} justify="space-between">
                        <VStack spacing={0} align="flex-start">
                          <Text fontSize="sm" fontWeight="medium">
                            {activity.title}
                          </Text>
                          <Text fontSize="xs" color="gray.500">
                            {activity.time}
                          </Text>
                        </VStack>
                        <Badge size="sm" colorScheme={activity.type === 'success' ? 'green' : 'orange'}>
                          {activity.type}
                        </Badge>
                      </HStack>
                    )) || (
                      <Text fontSize="sm" color="gray.500" textAlign="center">
                        No recent activity
                      </Text>
                    )}
                  </VStack>
                )}
              </CardBody>
            </Card>
          </VStack>
        </Grid>

        {/* System Status */}
        <Card bg={cardBg}>
          <CardHeader>
            <Heading size="md">System Status</Heading>
          </CardHeader>
          <CardBody>
            {loading ? (
              <HStack spacing={6}>
                <Skeleton height="60px" flex={1} />
                <Skeleton height="60px" flex={1} />
                <Skeleton height="60px" flex={1} />
                <Skeleton height="60px" flex={1} />
              </HStack>
            ) : (
              <Grid templateColumns={{ base: '1fr', md: 'repeat(4, 1fr)' }} gap={6}>
                <VStack>
                  <Icon as={FiUsers} w={8} h={8} color="blue.500" />
                  <VStack spacing={0}>
                    <Text fontSize="sm" fontWeight="semibold">
                      User System
                    </Text>
                    <Badge colorScheme="green" size="sm">
                      Online
                    </Badge>
                  </VStack>
                </VStack>
                <VStack>
                  <Icon as={FiDollarSign} w={8} h={8} color="green.500" />
                  <VStack spacing={0}>
                    <Text fontSize="sm" fontWeight="semibold">
                      Payment Gateway
                    </Text>
                    <Badge colorScheme="green" size="sm">
                      Online
                    </Badge>
                  </VStack>
                </VStack>
                <VStack>
                  <Icon as={FiBuilding} w={8} h={8} color="purple.500" />
                  <VStack spacing={0}>
                    <Text fontSize="sm" fontWeight="semibold">
                      Room Management
                    </Text>
                    <Badge colorScheme="green" size="sm">
                      Online
                    </Badge>
                  </VStack>
                </VStack>
                <VStack>
                  <Icon as={FiAlertTriangle} w={8} h={8} color="orange.500" />
                  <VStack spacing={0}>
                    <Text fontSize="sm" fontWeight="semibold">
                      Issue Tracking
                    </Text>
                    <Badge colorScheme="green" size="sm">
                      Online
                    </Badge>
                  </VStack>
                </VStack>
              </Grid>
            )}
          </CardBody>
        </Card>
      </VStack>
    </AdminLayout>
  );
};

export default Dashboard;
