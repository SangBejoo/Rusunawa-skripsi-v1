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
  Spinner,
  Alert,
  AlertIcon
} from '@chakra-ui/react';
import { FiUsers, FiHome, FiCalendar, FiFileText, FiAlertCircle, FiTrendingUp, FiActivity, FiCheckSquare } from 'react-icons/fi';
import DashboardLayout from '../../components/layout/DashboardLayout';
import { Link } from 'react-router-dom';
import api from '../../utils/api';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';
import invoiceService from '../../services/invoiceService'; // Added invoiceService
import RoomOccupancyChart from '../../components/room/RoomOccupancyChart'; // Assuming this component exists

// Reusable stat card component
const StatCard = ({ title, value, icon, helpText, accentColor, isLoading }) => {
  const bg = useColorModeValue('white', 'gray.700');
  const cardBorderColor = useColorModeValue('gray.200', 'gray.600'); 
  const statNumberColor = useColorModeValue("gray.800", "white"); 

  return (
    <Card 
      overflow='hidden' 
      variant='outline' 
      bg={bg}
      boxShadow='sm'
      borderColor={cardBorderColor} // Use the new variable
    >
      <CardBody p={5}>
        {isLoading ? (
          <Flex justifyContent="center" alignItems="center" h="80px">
            <Spinner size="md" color={`${accentColor}.500`} />
          </Flex>
        ) : (
          <Flex alignItems="center" justifyContent="space-between">
            <Stat>
              <StatLabel fontSize="md" fontWeight="medium" color="gray.500">{title}</StatLabel>
              <StatNumber fontSize="3xl" fontWeight="bold" color={statNumberColor} mb={1}>{value}</StatNumber> {/* Use the new variable */}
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
        )}
      </CardBody>
    </Card>
  );
};

const Dashboard = () => {
  const [stats, setStats] = useState({
    users: 0,
    tenants: 0,
    rooms: 0,
    bookings: 0,
    pendingBookings: 0,
    pendingInvoices: 0,
    openIssues: 0 // Still mocked as no service exists for issues
  });
  
  const [roomStats, setRoomStats] = useState({
    total: 0,
    available: 0,
    occupied: 0,
    maintenance: 0,
    occupancyRate: 0,
  });
  
  const [occupancyData, setOccupancyData] = useState([]);
  const [recentBookings, setRecentBookings] = useState([]);
  
  const [loadingDashboardStats, setLoadingDashboardStats] = useState(true);
  const [loadingOccupancy, setLoadingOccupancy] = useState(true);
  const [loadingBookings, setLoadingBookings] = useState(true);
  const [dashboardError, setDashboardError] = useState(null);
  
  const bgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    fetchDashboardData();
    fetchOccupancyData(); // This remains mocked for trend chart
    fetchRecentBookings();
  }, []);

  const fetchDashboardData = async () => {
    setLoadingDashboardStats(true);
    setDashboardError(null);
    try {
      // System Users - Fetch all users that have 'admin' role (NOT tenants/penyewa)
      const usersResponse = await api.get('/v1/users', { params: { limit: 10000 } }); 
      const allUsers = usersResponse.data.users || [];
      
      // Filter out users who are tenants (role 'penyewa')
      // This ensures we only count administrative users, not tenant accounts
      const systemUsers = allUsers.filter(user => user.role !== 'penyewa').length;
      console.log('Dashboard - Total system users (non-tenants):', systemUsers);
      
      // Tenant Stats - Make a separate API call to get tenant data
      const tenantsResponse = await api.get('/v1/tenants', { params: { limit: 10000 } });
      const totalTenants = tenantsResponse.data.tenants?.length || 0;
      console.log('Dashboard - Total tenants:', totalTenants);
      
      // Get room data - Fetch ALL rooms with larger limit to ensure we get total_count
      const allRoomsData = await roomService.getRooms(1, 100); // Increase limit to 100 to get more rooms
      console.log('Dashboard - API response for rooms:', allRoomsData);
      
      // Make sure we're getting the correct count value, fallback to rooms array length if total_count is missing
      let totalManagedRooms = 0;
      if (allRoomsData && allRoomsData.total_count !== undefined) {
        totalManagedRooms = allRoomsData.total_count;
      } else if (allRoomsData && Array.isArray(allRoomsData.rooms)) {
        totalManagedRooms = allRoomsData.rooms.length;
      }
      console.log('Dashboard - Total managed rooms:', totalManagedRooms);

      // Room status distribution (available, occupied, maintenance)
      const roomAvailabilityStatsData = await roomService.getRoomsAvailabilityStats();
      console.log('Dashboard - Room availability stats:', roomAvailabilityStatsData);
      const { available: availableRooms = 0, occupied: occupiedRooms = 0, maintenance: maintenanceRooms = 0 } = roomAvailabilityStatsData || {};
      
      // Booking Stats - Get ALL bookings (larger limit) to ensure accurate count
      const allBookingsResponse = await bookingService.getBookings(1, 100, {}); // Increase limit
      console.log('Dashboard - API response for bookings:', allBookingsResponse);
      
      // Get total bookings count, fallback to length of bookings array if total_count is missing
      let totalBookingsCount = 0;
      if (allBookingsResponse && allBookingsResponse.total_count !== undefined) {
        totalBookingsCount = allBookingsResponse.total_count;
      } else if (allBookingsResponse && Array.isArray(allBookingsResponse.bookings)) {
        totalBookingsCount = allBookingsResponse.bookings.length;
      }
      
      // Get pending bookings count
      const pendingBookingsResponse = await bookingService.getBookings(1, 100, { status: 'pending' });
      let totalPendingBookings = 0;
      if (pendingBookingsResponse && pendingBookingsResponse.total_count !== undefined) {
        totalPendingBookings = pendingBookingsResponse.total_count;
      } else if (pendingBookingsResponse && Array.isArray(pendingBookingsResponse.bookings)) {
        totalPendingBookings = pendingBookingsResponse.bookings.length;
      }

      // Invoice Stats with better fallback handling
      const pendingInvoicesResponse = await invoiceService.getInvoices(1, 100, 'pending');
      let totalPendingInvoices = 0;
      if (pendingInvoicesResponse && pendingInvoicesResponse.total_count !== undefined) {
        totalPendingInvoices = pendingInvoicesResponse.total_count;
      } else if (pendingInvoicesResponse && Array.isArray(pendingInvoicesResponse.invoices)) {
        totalPendingInvoices = pendingInvoicesResponse.invoices.length;
      }
      
      // Open Issues - Mocked
      const totalOpenIssues = 5; 

      setStats({
        users: systemUsers,           // Only administrative system users
        tenants: totalTenants,        // Only tenant records from dedicated tenants API
        rooms: totalManagedRooms,     // All rooms from database
        bookings: totalBookingsCount, // All bookings
        pendingBookings: totalPendingBookings,
        pendingInvoices: totalPendingInvoices,
        openIssues: totalOpenIssues,
      });

      setRoomStats({
        total: totalManagedRooms, 
        available: availableRooms,
        occupied: occupiedRooms,
        maintenance: maintenanceRooms,
        occupancyRate: totalManagedRooms > 0 ? Math.round((occupiedRooms / totalManagedRooms) * 100) : 0,
      });

    } catch (error) {
      console.error("Error fetching dashboard data:", error);
      setDashboardError("Failed to load some dashboard statistics. Please try again later.");
      // Set stats to 'N/A' or 0 on error to prevent crashes
      setStats(prev => ({ ...prev, users: 'N/A', tenants: 'N/A', rooms: 'N/A', bookings: 'N/A', pendingBookings: 'N/A', pendingInvoices: 'N/A' }));
      setRoomStats({ total: 0, available: 0, occupied: 0, maintenance: 0, occupancyRate: 0 });
    } finally {
      setLoadingDashboardStats(false);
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
      const response = await bookingService.getBookings(1, 5, { sort_by: 'created_at', order: 'desc' });
      if (response && Array.isArray(response.bookings)) {
        setRecentBookings(response.bookings.map(b => ({
          id: b.bookingId || b.id, // Ensure bookingId is prioritized
          tenant_name: b.tenant?.name || "N/A",
          room_name: b.room?.name || "N/A",
          checkIn: b.startDate || b.start_date, // Handle variations
          checkOut: b.endDate || b.end_date,   // Handle variations
          status: b.status || "unknown"
        })));
      } else {
        console.warn("Recent bookings data is not in expected format:", response);
        setRecentBookings([]);
      }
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
        
        {dashboardError && (
          <Alert status="error" mb={4} borderRadius="md">
            <AlertIcon />
            {dashboardError}
          </Alert>
        )}

        {/* Main Stats */}
        <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing="4" mb="8">
          <StatCard 
            title="System Users" // Update title to clarify these are system users (all roles)
            value={stats.users} 
            icon={FiUsers} 
            accentColor="blue"
            isLoading={loadingDashboardStats}
          />
          <StatCard 
            title="Registered Tenants" // Update title to clarify these are tenants specifically
            value={stats.tenants} 
            icon={FiUsers} 
            accentColor="green"
            isLoading={loadingDashboardStats}
          />
          <StatCard 
            title="Managed Rooms" 
            value={stats.rooms} 
            icon={FiHome} 
            accentColor="purple"
            isLoading={loadingDashboardStats}
          />
          <StatCard 
            title="Total Bookings" 
            value={stats.bookings} 
            icon={FiCalendar} 
            accentColor="orange"
            isLoading={loadingDashboardStats}
          />
        </SimpleGrid>
        
        {/* Secondary stats row */}
        <SimpleGrid columns={{ base: 1, md: 3 }} spacing="4" mb="8">
          <Card bg={bgColor} boxShadow="sm">
            <CardHeader pb="0">
              <Flex align="center">
                <Icon as={FiCheckSquare} mr={2} color="yellow.500" />
                <Heading size="md">Pending Approvals</Heading>
              </Flex>
            </CardHeader>
            <CardBody>
              {loadingDashboardStats ? <Spinner /> : (
                <Stat>
                  <StatNumber>{stats.pendingBookings}</StatNumber>
                  <StatLabel>Booking requests</StatLabel>
                </Stat>
              )}
            </CardBody>
          </Card>
          
          <Card bg={bgColor} boxShadow="sm">
            <CardHeader pb="0">
              <Flex align="center">
                <Icon as={FiFileText} mr={2} color="red.500" />
                <Heading size="md">Pending Payments</Heading>
              </Flex>
            </CardHeader>
            <CardBody>
              {loadingDashboardStats ? <Spinner /> : (
                <Stat>
                  <StatNumber>{stats.pendingInvoices}</StatNumber>
                  <StatLabel>Invoices awaiting payment</StatLabel>
                </Stat>
              )}
            </CardBody>
          </Card>
          
          <Card bg={bgColor} boxShadow="sm">
            <CardHeader pb="0">
              <Flex align="center">
                <Icon as={FiAlertCircle} mr={2} color="blue.500" />
                <Heading size="md">Open Issues</Heading>
              </Flex>
            </CardHeader>
            <CardBody>
              {loadingDashboardStats ? <Spinner /> : (
                <Stat>
                  <StatNumber>{stats.openIssues}</StatNumber>
                  <StatLabel>Reported issues</StatLabel>
                </Stat>
              )}
            </CardBody>
          </Card>
        </SimpleGrid>
        
        {/* Room Analytics Section */}
        <Heading size="md" mb="4">Room Occupancy Analytics</Heading>
        
        <SimpleGrid columns={{ base: 1, lg: 2 }} spacing="4" mb="8">
          {/* Room status chart */}
          <Card bg={bgColor} boxShadow="sm">
            <CardHeader pb="0">
              <Flex align="center">
                <Icon as={FiActivity} mr={2} color="teal.500" />
                <Heading size="md">Current Room Status</Heading>
              </Flex>
            </CardHeader>
            <CardBody>
              {loadingDashboardStats ? (
                <Flex justifyContent="center" alignItems="center" h="150px"><Spinner /></Flex>
              ) : roomStats.total === 0 ? (
                <Text>No room data available to display status.</Text>
              ) : (
                <>
                  <Grid templateColumns="1fr 2fr" gap={4} alignItems="center">
                    <Box>
                      <Flex direction="column" gap={2}>
                        <HStack justify="space-between">
                          <Badge colorScheme="green" py={1} px={2} borderRadius="md">Available</Badge>
                          <Text fontWeight="bold">{roomStats.available}</Text>
                        </HStack>
                        
                        <HStack justify="space-between">
                          <Badge colorScheme="orange" py={1} px={2} borderRadius="md">Occupied</Badge>
                          <Text fontWeight="bold">{roomStats.occupied}</Text>
                        </HStack>
                        
                        <HStack justify="space-between">
                          <Badge colorScheme="red" py={1} px={2} borderRadius="md">Maintenance</Badge>
                          <Text fontWeight="bold">{roomStats.maintenance}</Text>
                        </HStack>
                      </Flex>
                    </Box>
                    
                    <Box>
                      <Flex direction="column" gap={3}>
                        <Box>
                          <Text fontSize="sm" mb={1}>Available ({roomStats.total > 0 ? Math.round(roomStats.available / roomStats.total * 100) : 0}%)</Text>
                          <Progress 
                            value={roomStats.total > 0 ? (roomStats.available / roomStats.total * 100) : 0} 
                            colorScheme="green" 
                            height="10px"
                            borderRadius="md"
                          />
                        </Box>
                        <Box>
                          <Text fontSize="sm" mb={1}>Occupied ({roomStats.total > 0 ? Math.round(roomStats.occupied / roomStats.total * 100) : 0}%)</Text>
                          <Progress 
                            value={roomStats.total > 0 ? (roomStats.occupied / roomStats.total * 100) : 0} 
                            colorScheme="orange" 
                            height="10px"
                            borderRadius="md"
                          />
                        </Box>
                        <Box>
                          <Text fontSize="sm" mb={1}>Maintenance ({roomStats.total > 0 ? Math.round(roomStats.maintenance / roomStats.total * 100) : 0}%)</Text>
                          <Progress 
                            value={roomStats.total > 0 ? (roomStats.maintenance / roomStats.total * 100) : 0} 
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
                    <Text fontWeight="medium">Overall Occupancy Rate</Text>
                    <Text fontWeight="bold" fontSize="xl" color="brand.500">{roomStats.occupancyRate}%</Text>
                  </Flex>
                </>
              )}
            </CardBody>
          </Card>
          
          {/* Room Occupancy Trends Chart (uses mocked data) */}
          <Card bg={bgColor} boxShadow="sm">
            <CardHeader pb="0">
              <Flex align="center">
                <Icon as={FiTrendingUp} mr={2} color="purple.500" />
                <Heading size="md">Room Occupancy Trends (Mocked)</Heading>
              </Flex>
            </CardHeader>
            <CardBody>
              {loadingOccupancy ? (
                <Flex justify="center" align="center" height="200px">
                  <Spinner size="xl" color="brand.500" />
                </Flex>
              ) : occupancyData.length > 0 ? (
                <RoomOccupancyChart availability={occupancyData} />
              ) : (
                <Text>No occupancy trend data to display.</Text>
              )}
            </CardBody>
          </Card>
        </SimpleGrid>

        {/* Recent Booking History Table */}
        <Card bg={bgColor} boxShadow="sm">
          <CardHeader pb="0">
            <Flex align="center">
                <Icon as={FiCalendar} mr={2} color="blue.500" />
                <Heading size="md">Recent Booking Activity</Heading>
            </Flex>
          </CardHeader>
          <CardBody overflowX="auto">
            {loadingBookings ? (
              <Flex justify="center" align="center" height="200px">
                <Spinner size="xl" color="brand.500" />
              </Flex>
            ) : recentBookings.length === 0 ? (
              <Text textAlign="center" py={5}>No recent bookings found.</Text>
            ) : (
              <Table variant="simple" size="sm">
                <Thead>
                  <Tr>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Check-in</Th>
                    <Th>Check-out</Th>
                    <Th>Status</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {recentBookings.map(booking => (
                    <Tr key={booking.id}>
                      <Td fontWeight="medium">{booking.tenant_name}</Td>
                      <Td>{booking.room_name}</Td>
                      <Td fontSize="sm">
                        {booking.checkIn ? new Date(booking.checkIn).toLocaleDateString() : 'N/A'}
                      </Td>
                      <Td fontSize="sm">
                        {booking.checkOut ? new Date(booking.checkOut).toLocaleDateString() : 'N/A'}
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
      </Box>
    </DashboardLayout>
  );
};

export default Dashboard;
