import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Heading,
  Text,
  useColorModeValue,
  Card,
  CardHeader,
  CardBody,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Spinner,
  Button
} from '@chakra-ui/react';
import { FiUsers, FiHome, FiCreditCard, FiCalendar, FiAlertCircle } from 'react-icons/fi';
import { useAuth } from '../utils/authContext';
import api from '../utils/api';

// Dashboard Statistics Card
const StatCard = ({ title, stat, icon, helpText, accentColor }) => {
  const IconComponent = icon;
  const cardBg = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.600', 'gray.400');
  const iconBg = `${accentColor}.100`;
  const iconColor = `${accentColor}.500`;
  
  return (
    <Stat
      px={{ base: 2, md: 4 }}
      py={'5'}
      shadow={'xl'}
      border={'1px solid'}
      borderColor={useColorModeValue('gray.200', 'gray.700')}
      rounded={'lg'}
      bg={cardBg}
    >
      <Flex justifyContent={'space-between'}>
        <Box pl={{ base: 2, md: 4 }}>
          <StatLabel fontWeight={'medium'} isTruncated>
            {title}
          </StatLabel>
          <StatNumber fontSize={'2xl'} fontWeight={'medium'}>
            {stat}
          </StatNumber>
          <StatHelpText fontSize="sm" color={textColor}>
            {helpText}
          </StatHelpText>
        </Box>
        <Box
          my={'auto'}
          alignContent={'center'}
          h={12}
          w={12}
          borderRadius="full"
          bg={iconBg}
          display="flex"
          alignItems="center"
          justifyContent="center"
        >
          <IconComponent size={'1.5em'} color={iconColor} />
        </Box>
      </Flex>
    </Stat>
  );
};

// Get status badge color
const getStatusColor = (status) => {
  switch(status.toLowerCase()) {
    case 'pending': return 'yellow';
    case 'approved': return 'green';
    case 'rejected': return 'red';
    case 'completed': return 'blue';
    case 'cancelled': return 'gray';
    default: return 'gray';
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

// Dashboard Component
const Dashboard = () => {
  const { user } = useAuth();
  const [stats, setStats] = useState(null);
  const [recentBookings, setRecentBookings] = useState([]);
  const [pendingApprovals, setPendingApprovals] = useState([]);
  const [loading, setLoading] = useState(true);
  
  const cardBg = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchDashboardData = async () => {
      setLoading(true);
      try {
        // In a real app, you would make API calls to fetch real data
        // const response = await api.get('/v1/admin/dashboard');
        // setStats(response.data.stats);
        // setRecentBookings(response.data.recentBookings);
        // setPendingApprovals(response.data.pendingApprovals);
        
        // Mock data for demonstration
        setTimeout(() => {
          setStats({
            totalTenants: 48,
            totalRooms: 100,
            occupancyRate: 65,
            monthlyRevenue: 24500000,
            pendingApprovals: 8
          });
          
          setRecentBookings([
            { id: 'B001', tenant: 'Ahmad Dhani', room: '101', startDate: '2023-10-01', endDate: '2023-10-31', status: 'approved' },
            { id: 'B002', tenant: 'Indra Lesmana', room: '204', startDate: '2023-10-05', endDate: '2023-11-05', status: 'pending' },
            { id: 'B003', tenant: 'Maia Estianty', room: '305', startDate: '2023-10-10', endDate: '2023-11-10', status: 'completed' },
            { id: 'B004', tenant: 'Anang Hermansyah', room: '102', startDate: '2023-10-15', endDate: '2023-11-15', status: 'approved' },
            { id: 'B005', tenant: 'Syahrini', room: '203', startDate: '2023-10-20', endDate: '2023-11-20', status: 'pending' }
          ]);
          
          setPendingApprovals([
            { id: 'PA001', type: 'booking', tenant: 'Raisa', requestDate: '2023-09-29', item: 'Room 303' },
            { id: 'PA002', type: 'document', tenant: 'Isyana', requestDate: '2023-09-30', item: 'KTP Verification' },
            { id: 'PA003', type: 'payment', tenant: 'Afgan', requestDate: '2023-10-01', item: 'Invoice #INV-2023-112' },
          ]);
          
          setLoading(false);
        }, 1000);
        
      } catch (error) {
        console.error("Error fetching dashboard data:", error);
        setLoading(false);
      }
    };
    
    fetchDashboardData();
  }, []);

  if (loading) {
    return (
      <Flex justify="center" align="center" minH="500px">
        <Spinner size="xl" color="brand.500" />
      </Flex>
    );
  }

  return (
    <Box p={4}>
      <Box mb={6}>
        <Heading size="lg">Welcome, {user?.name || 'Admin'}!</Heading>
        <Text color="gray.600" mt={1}>Here's what's happening at Rusunawa today.</Text>
      </Box>
      
      {/* Stats */}
      <SimpleGrid columns={{ base: 1, md: 2, lg: 5 }} spacing={{ base: 5, lg: 8 }} mb={8}>
        <StatCard
          title={'Total Tenants'}
          stat={stats.totalTenants}
          helpText={'Active tenants'}
          icon={FiUsers}
          accentColor={'blue'}
        />
        <StatCard
          title={'Total Rooms'}
          stat={stats.totalRooms}
          helpText={'Available facilities'}
          icon={FiHome}
          accentColor={'green'}
        />
        <StatCard
          title={'Occupancy Rate'}
          stat={`${stats.occupancyRate}%`}
          helpText={'Current occupancy'}
          icon={FiHome}
          accentColor={'purple'}
        />
        <StatCard
          title={'Monthly Revenue'}
          stat={formatCurrency(stats.monthlyRevenue)}
          helpText={'For current month'}
          icon={FiCreditCard}
          accentColor={'teal'}
        />
        <StatCard
          title={'Pending Approvals'}
          stat={stats.pendingApprovals}
          helpText={'Need your attention'}
          icon={FiAlertCircle}
          accentColor={'red'}
        />
      </SimpleGrid>
      
      {/* Recent Bookings */}
      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={{ base: 5, lg: 8 }} mb={6}>
        <Card bg={cardBg} shadow="md">
          <CardHeader pb={0}>
            <Heading size="md">Recent Bookings</Heading>
          </CardHeader>
          <CardBody>
            <Box overflowX="auto">
              <Table variant="simple" size={{ base: 'sm', md: 'md' }}>
                <Thead>
                  <Tr>
                    <Th>ID</Th>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Period</Th>
                    <Th>Status</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {recentBookings.map((booking) => (
                    <Tr key={booking.id}>
                      <Td>{booking.id}</Td>
                      <Td>{booking.tenant}</Td>
                      <Td>{booking.room}</Td>
                      <Td>
                        <Text fontSize="xs">
                          {booking.startDate} to <br />
                          {booking.endDate}
                        </Text>
                      </Td>
                      <Td>
                        <Badge colorScheme={getStatusColor(booking.status)}>
                          {booking.status}
                        </Badge>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
            <Button size="sm" colorScheme="brand" variant="outline" mt={4} w="full">
              View All Bookings
            </Button>
          </CardBody>
        </Card>
        
        {/* Pending Approvals */}
        <Card bg={cardBg} shadow="md">
          <CardHeader pb={0}>
            <Heading size="md">Pending Approvals</Heading>
          </CardHeader>
          <CardBody>
            <Box overflowX="auto">
              <Table variant="simple" size={{ base: 'sm', md: 'md' }}>
                <Thead>
                  <Tr>
                    <Th>ID</Th>
                    <Th>Type</Th>
                    <Th>Tenant</Th>
                    <Th>Requested</Th>
                    <Th>Item</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {pendingApprovals.map((approval) => (
                    <Tr key={approval.id}>
                      <Td>{approval.id}</Td>
                      <Td>
                        <Badge colorScheme={
                          approval.type === 'booking' ? 'blue' : 
                          approval.type === 'document' ? 'green' : 'purple'
                        }>
                          {approval.type}
                        </Badge>
                      </Td>
                      <Td>{approval.tenant}</Td>
                      <Td>{approval.requestDate}</Td>
                      <Td>{approval.item}</Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
            <Button size="sm" colorScheme="brand" variant="outline" mt={4} w="full">
              Process Approvals
            </Button>
          </CardBody>
        </Card>
      </SimpleGrid>
      
      {/* Additional dashboard content could go here */}
    </Box>
  );
};

export default Dashboard;
