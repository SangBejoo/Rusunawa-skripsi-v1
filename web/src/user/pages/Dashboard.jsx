import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Heading,
  Text,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Icon,
  Stack,
  Card,
  CardHeader,
  CardBody,
  Badge,
  useColorModeValue,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Container
} from '@chakra-ui/react';
import { 
  MdHome, 
  MdPeople, 
  MdEventNote,
  MdPayment
} from 'react-icons/md';
import AdminLayout from '../components/layout/AdminLayout';

const Dashboard = () => {
  const [stats, setStats] = useState({
    totalRooms: 0,
    occupiedRooms: 0,
    totalTenants: 0,
    pendingBookings: 0,
    recentBookings: []
  });
  
  const [isLoading, setIsLoading] = useState(true);
  
  useEffect(() => {
    // Mock data for development purposes
    // In a real app, fetch data from API
    const mockData = {
      totalRooms: 50,
      occupiedRooms: 32,
      totalTenants: 65,
      pendingBookings: 8,
      recentBookings: [
        { id: 1, tenant: 'John Doe', room: '101', checkIn: '2023-08-01', status: 'approved' },
        { id: 2, tenant: 'Jane Smith', room: '205', checkIn: '2023-08-03', status: 'pending' },
        { id: 3, tenant: 'Mike Johnson', room: 'VIP-3', checkIn: '2023-08-05', status: 'approved' },
        { id: 4, tenant: 'Sarah Williams', room: '302', checkIn: '2023-08-07', status: 'cancelled' }
      ]
    };
    
    setTimeout(() => {
      setStats(mockData);
      setIsLoading(false);
    }, 500); // Simulate API delay
  }, []);
  
  // Card colors
  const cardBg = useColorModeValue('white', 'gray.700');
  const statCardBg = useColorModeValue('blue.50', 'blue.900');
  
  return (
    <AdminLayout>
      <Container maxW="container.xl" py={6}>
        <Heading as="h1" mb={6}>Dashboard</Heading>
        
        {/* Stats Overview */}
        <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
          <StatCard 
            title="Total Rooms" 
            value={stats.totalRooms} 
            icon={MdHome} 
            isLoading={isLoading} 
            bg={statCardBg}
            footer={`${stats.occupiedRooms} occupied`}
          />
          
          <StatCard 
            title="Active Tenants" 
            value={stats.totalTenants} 
            icon={MdPeople} 
            isLoading={isLoading} 
            bg={statCardBg}
          />
          
          <StatCard 
            title="Pending Bookings" 
            value={stats.pendingBookings} 
            icon={MdEventNote} 
            isLoading={isLoading} 
            bg={statCardBg}
          />
          
          <StatCard 
            title="Monthly Revenue" 
            value="Rp 15M" 
            icon={MdPayment} 
            isLoading={isLoading} 
            bg={statCardBg}
          />
        </SimpleGrid>
        
        {/* Recent Bookings */}
        <Card bg={cardBg} mb={8} boxShadow="md">
          <CardHeader>
            <Heading size="md">Recent Bookings</Heading>
          </CardHeader>
          <CardBody>
            <Table variant="simple">
              <Thead>
                <Tr>
                  <Th>Tenant</Th>
                  <Th>Room</Th>
                  <Th>Check-in</Th>
                  <Th>Status</Th>
                </Tr>
              </Thead>
              <Tbody>
                {!isLoading && stats.recentBookings.map(booking => (
                  <Tr key={booking.id}>
                    <Td>{booking.tenant}</Td>
                    <Td>{booking.room}</Td>
                    <Td>{booking.checkIn}</Td>
                    <Td>
                      <Badge colorScheme={
                        booking.status === 'approved' ? 'green' : 
                        booking.status === 'pending' ? 'yellow' : 'red'
                      }>
                        {booking.status}
                      </Badge>
                    </Td>
                  </Tr>
                ))}
                {isLoading && (
                  <Tr>
                    <Td colSpan={4} textAlign="center">Loading...</Td>
                  </Tr>
                )}
              </Tbody>
            </Table>
          </CardBody>
        </Card>
      </Container>
    </AdminLayout>
  );
};

// Stat card component
const StatCard = ({ title, value, icon, isLoading, bg, footer }) => {
  return (
    <Stat
      px={4}
      py={5}
      bg={bg}
      borderRadius="lg"
      boxShadow="sm"
    >
      <Flex justify="space-between">
        <Box pl={2}>
          <StatLabel fontWeight="medium" isTruncated>
            {title}
          </StatLabel>
          <StatNumber fontSize="3xl" fontWeight="bold">
            {isLoading ? '...' : value}
          </StatNumber>
          {footer && (
            <StatHelpText mb={0}>
              {footer}
            </StatHelpText>
          )}
        </Box>
        <Box
          my="auto"
          color="blue.400"
          alignContent="center"
        >
          <Icon as={icon} w={8} h={8} />
        </Box>
      </Flex>
    </Stat>
  );
};

export default Dashboard;
