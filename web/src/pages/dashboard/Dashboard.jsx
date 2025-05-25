import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  Heading,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  SimpleGrid,
  Card,
  CardHeader,
  CardBody,
  Text,
  Flex,
  Icon,
  useColorModeValue,
  Badge,
  Progress,
  Divider,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Spinner
} from '@chakra-ui/react';
import { FiUsers, FiHome, FiCalendar, FiFileText, FiAlertCircle } from 'react-icons/fi';
import DashboardLayout from '../../components/layout/DashboardLayout';
import { Link } from 'react-router-dom';
import api from '../../utils/api';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService'; // You may need to create this
import RoomOccupancyChart from '../../components/room/RoomOccupancyChart';

// Reusable stat card component
const StatCard = ({ title, value, icon, helpText, accentColor }) => {
  const bg = useColorModeValue('white', 'gray.700');

  return (
    <Card 
      overflow='hidden' 
      variant='outline' 
      bg={bg}
      boxShadow='sm'
      borderColor={useColorModeValue('gray.200', 'gray.600')}
    >
      <CardBody p={5}>
        <Flex alignItems="center" justifyContent="space-between">
          <Stat>
            <StatLabel fontSize="md" fontWeight="medium" color="gray.500">{title}</StatLabel>
            <StatNumber fontSize="3xl" fontWeight="bold" color="gray.800" mb={1}>{value}</StatNumber>
            {helpText && (
              <StatHelpText mb={0}>{helpText}</StatHelpText>
            )}
          </Stat>
          <Flex
            alignItems="center"
            justifyContent="center"
            rounded="full"
            bg={`${accentColor}.100`}
            color={`${accentColor}.500`}
            h="50px"
            w="50px"
          >
            <Icon as={icon} boxSize="6" />
          </Flex>
        </Flex>
      </CardBody>
    </Card>
  );
};

const Dashboard = () => {
  const [stats, setStats] = useState({
    users: '...',
    tenants: '...',
    rooms: '...',
    bookings: '...',
    pendingBookings: '...',
    pendingInvoices: '...',
    openIssues: '...'
  });
  
  const [roomStats, setRoomStats] = useState({
    total: 0,
    available: 0,
    occupied: 0,
    maintenance: 0,
    occupancyRate: 0,
    recentBookings: []
  });
  
  const [occupancyData, setOccupancyData] = useState([]);
  const [recentBookings, setRecentBookings] = useState([]);
  const [loadingOccupancy, setLoadingOccupancy] = useState(true);
  const [loadingBookings, setLoadingBookings] = useState(true);
  
  const bgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    fetchDashboardData();
    fetchOccupancyData();
    fetchRecentBookings();
  }, []);

  const fetchDashboardData = async () => {
    try {
      // Fetch rooms data
      const roomsResponse = await roomService.getRooms();
      const rooms = roomsResponse.rooms || [];
      
      // In a real app, these stats would come from the backend
      // Here we're simulating data
      setStats({
        users: 24,
        tenants: 118,
        rooms: rooms.length,
        bookings: 67,
        pendingBookings: 12,
        pendingInvoices: 8,
        openIssues: 5
      });
      
      // Calculate room statistics
      const available = Math.floor(rooms.length * 0.7);
      const occupied = Math.floor(rooms.length * 0.25);
      const maintenance = rooms.length - available - occupied;
      
      setRoomStats({
        total: rooms.length,
        available: available,
        occupied: occupied,
        maintenance: maintenance,
        occupancyRate: occupied / rooms.length * 100 || 0,
        // Mock recent bookings
        recentBookings: [
          { id: 1, tenant: 'John Doe', room: 'Room 101', checkIn: '2023-10-01', checkOut: '2023-10-05', status: 'approved' },
          { id: 2, tenant: 'Jane Smith', room: 'Room 102', checkIn: '2023-10-03', checkOut: '2023-10-08', status: 'pending' },
          { id: 3, tenant: 'Mike Johnson', room: 'VIP Suite', checkIn: '2023-10-05', checkOut: '2023-10-12', status: 'pending' },
        ]
      });
    } catch (error) {
      console.error("Error fetching dashboard data:", error);
    }
  };

  const fetchOccupancyData = async () => {
    setLoadingOccupancy(true);
    try {
      // Get last 3 months of occupancy data
      const today = new Date();
      const threeMonthsAgo = new Date();
      threeMonthsAgo.setMonth(today.getMonth() - 3);
      
      // Simulate monthly occupancy data (replace with real API call)
      const occupancy = [];
      
      // Generate sample data for the chart
      for (let d = new Date(threeMonthsAgo); d <= today; d.setDate(d.getDate() + 1)) {
        occupancy.push({
          date: new Date(d),
          is_available: Math.random() > 0.4 // 60% occupancy rate for demo
        });
      }
      
      setOccupancyData(occupancy);
    } catch (error) {
      console.error("Error fetching occupancy data:", error);
    } finally {
      setLoadingOccupancy(false);
    }
  };

  const fetchRecentBookings = async () => {
    setLoadingBookings(true);
    try {
      // In a real app, fetch this from your booking service
      // const response = await bookingService.getRecentBookings();
      // setRecentBookings(response.bookings);
      
      // Mock data for demonstration
      setRecentBookings([
        {
          id: 1,
          tenant_name: "Sarah Johnson",
          room_name: "VIP Suite 101",
          checkIn: "2023-10-15",
          checkOut: "2023-10-20",
          status: "completed"
        },
        {
          id: 2,
          tenant_name: "Mike Thompson",
          room_name: "Room A-203",
          checkIn: "2023-10-18",
          checkOut: "2023-11-18",
          status: "active"
        },
        {
          id: 3,
          tenant_name: "Anna Williams",
          room_name: "Meeting Room 2",
          checkIn: "2023-10-25",
          checkOut: "2023-10-26",
          status: "pending"
        },
        {
          id: 4,
          tenant_name: "James Wilson",
          room_name: "Room B-105",
          checkIn: "2023-11-01",
          checkOut: "2023-12-01",
          status: "upcoming"
        },
        {
          id: 5,
          tenant_name: "Elena Rodriguez",
          room_name: "Room A-110",
          checkIn: "2023-10-10",
          checkOut: "2023-10-15",
          status: "completed"
        }
      ]);
    } catch (error) {
      console.error("Error fetching recent bookings:", error);
    } finally {
      setLoadingBookings(false);
    }
  };

  const getStatusColor = (status) => {
    switch(status) {
      case 'completed': return 'gray';
      case 'active': return 'green';
      case 'pending': return 'yellow';
      case 'upcoming': return 'blue';
      default: return 'gray';
    }
  };

  return (
    <DashboardLayout>
      <Box p={4}>
        <Heading as="h1" size="lg" mb="6">Dashboard</Heading>
        
        {/* Main Stats */}
        <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing="4" mb="8">
          <StatCard 
            title="Total Users" 
            value={stats.users} 
            icon={FiUsers} 
            accentColor="blue" 
          />
          <StatCard 
            title="Total Tenants" 
            value={stats.tenants} 
            icon={FiUsers} 
            accentColor="green" 
          />
          <StatCard 
            title="Total Rooms" 
            value={stats.rooms} 
            icon={FiHome} 
            accentColor="purple" 
          />
          <StatCard 
            title="Total Bookings" 
            value={stats.bookings} 
            icon={FiCalendar} 
            accentColor="orange" 
          />
        </SimpleGrid>
        
        {/* Secondary stats row */}
        <SimpleGrid columns={{ base: 1, md: 3 }} spacing="4" mb="8">
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Pending Approvals</Heading>
            </CardHeader>
            <CardBody>
              <Stat>
                <StatNumber>{stats.pendingBookings}</StatNumber>
                <StatLabel>Booking requests awaiting approval</StatLabel>
              </Stat>
            </CardBody>
          </Card>
          
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Pending Payments</Heading>
            </CardHeader>
            <CardBody>
              <Stat>
                <StatNumber>{stats.pendingInvoices}</StatNumber>
                <StatLabel>Invoices awaiting payment</StatLabel>
              </Stat>
            </CardBody>
          </Card>
          
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Open Issues</Heading>
            </CardHeader>
            <CardBody>
              <Stat>
                <StatNumber>{stats.openIssues}</StatNumber>
                <StatLabel>Issues requiring attention</StatLabel>
              </Stat>
            </CardBody>
          </Card>
        </SimpleGrid>
        
        {/* Room Analytics Section */}
        <Heading size="md" mb="4">Room Occupancy Analytics</Heading>
        
        <SimpleGrid columns={{ base: 1, lg: 2 }} spacing="4" mb="8">
          {/* Room status chart */}
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Room Status</Heading>
            </CardHeader>
            <CardBody>
              <Grid templateColumns="1fr 2fr" gap={4} alignItems="center">
                <Box>
                  <Flex direction="column" gap={2}>
                    <HStack justify="space-between">
                      <Badge colorScheme="green" py={1} px={2}>Available</Badge>
                      <Text fontWeight="bold">{roomStats.available}</Text>
                    </HStack>
                    
                    <HStack justify="space-between">
                      <Badge colorScheme="orange" py={1} px={2}>Occupied</Badge>
                      <Text fontWeight="bold">{roomStats.occupied}</Text>
                    </HStack>
                    
                    <HStack justify="space-between">
                      <Badge colorScheme="red" py={1} px={2}>Maintenance</Badge>
                      <Text fontWeight="bold">{roomStats.maintenance}</Text>
                    </HStack>
                  </Flex>
                </Box>
                
                <Box>
                  {/* Simple progress bars to visualize distribution */}
                  <Flex direction="column" gap={3}>
                    <Box>
                      <Text mb={1}>Available ({Math.round(roomStats.available / roomStats.total * 100)}%)</Text>
                      <Progress 
                        value={roomStats.available / roomStats.total * 100} 
                        colorScheme="green" 
                        height="10px"
                        borderRadius="md"
                      />
                    </Box>
                    <Box>
                      <Text mb={1}>Occupied ({Math.round(roomStats.occupied / roomStats.total * 100)}%)</Text>
                      <Progress 
                        value={roomStats.occupied / roomStats.total * 100} 
                        colorScheme="orange" 
                        height="10px"
                        borderRadius="md"
                      />
                    </Box>
                    <Box>
                      <Text mb={1}>Under Maintenance ({Math.round(roomStats.maintenance / roomStats.total * 100)}%)</Text>
                      <Progress 
                        value={roomStats.maintenance / roomStats.total * 100} 
                        colorScheme="red" 
                        height="10px"
                        borderRadius="md"
                      />
                    </Box>
                  </Flex>
                </Box>
              </Grid>
              
              <Divider my={4} />
              
              <Flex align="center" justify="space-between">
                <Text>Total Occupancy Rate</Text>
                <Text fontWeight="bold">{Math.round(roomStats.occupancyRate)}%</Text>
              </Flex>
            </CardBody>
          </Card>
          
          {/* Recent bookings table */}
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Recent Bookings</Heading>
            </CardHeader>
            <CardBody overflowX="auto">
              <Table variant="simple" size="sm">
                <Thead>
                  <Tr>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Check-in</Th>
                    <Th>Status</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {roomStats.recentBookings.map(booking => (
                    <Tr key={booking.id}>
                      <Td>{booking.tenant}</Td>
                      <Td>{booking.room}</Td>
                      <Td>{booking.checkIn}</Td>
                      <Td>
                        <Badge colorScheme={
                          booking.status === 'approved' ? 'green' : 
                          booking.status === 'pending' ? 'yellow' : 'gray'
                        }>
                          {booking.status}
                        </Badge>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
              <Box mt={4} textAlign="right">
                <Link to="/admin/bookings">
                  <Text color="brand.500" fontWeight="medium">View all bookings →</Text>
                </Link>
              </Box>
            </CardBody>
          </Card>
        </SimpleGrid>

        {/* New Section: Room Occupancy Chart and Booking History */}
        <SimpleGrid columns={{ base: 1, lg: 2 }} spacing="4" mb="8">
          {/* Room Occupancy Chart */}
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Room Occupancy Trends</Heading>
            </CardHeader>
            <CardBody>
              {loadingOccupancy ? (
                <Flex justify="center" align="center" height="200px">
                  <Spinner size="xl" color="brand.500" />
                </Flex>
              ) : (
                <RoomOccupancyChart availability={occupancyData} />
              )}
            </CardBody>
          </Card>
          
          {/* Recent Booking History */}
          <Card bg={bgColor}>
            <CardHeader pb="0">
              <Heading size="md">Recent Booking History</Heading>
            </CardHeader>
            <CardBody overflowX="auto">
              {loadingBookings ? (
                <Flex justify="center" align="center" height="200px">
                  <Spinner size="xl" color="brand.500" />
                </Flex>
              ) : (
                <Table variant="simple" size="sm">
                  <Thead>
                    <Tr>
                      <Th>Tenant</Th>
                      <Th>Room</Th>
                      <Th>Dates</Th>
                      <Th>Status</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {recentBookings.map(booking => (
                      <Tr key={booking.id}>
                        <Td fontWeight="medium">{booking.tenant_name}</Td>
                        <Td>{booking.room_name}</Td>
                        <Td fontSize="sm">
                          {new Date(booking.checkIn).toLocaleDateString()} - <br />
                          {new Date(booking.checkOut).toLocaleDateString()}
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
              )}
              <Box mt={4} textAlign="right">
                <Link to="/admin/bookings">
                  <Text color="brand.500" fontWeight="medium">View all bookings →</Text>
                </Link>
              </Box>
            </CardBody>
          </Card>
        </SimpleGrid>
      </Box>
    </DashboardLayout>
  );
};

export default Dashboard;
