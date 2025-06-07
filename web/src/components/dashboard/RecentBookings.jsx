import React, { useEffect, useState } from 'react';
import {
  Box,
  Heading,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Flex,
  Spinner,
  Text,
  Button,
  useColorModeValue,
  Link
} from '@chakra-ui/react';
import { FiArrowRight } from 'react-icons/fi';
import { Link as RouterLink } from 'react-router-dom';
import bookingService from '../../services/bookingService';
import { formatDate, formatCurrency } from '../../utils/formatters';

const RecentBookings = () => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchRecentBookings = async () => {
      try {
        setLoading(true);
        const response = await bookingService.getBookings(1, 5); // First page, 5 items
        
        if (!response?.bookings || !Array.isArray(response.bookings)) {
          throw new Error('Invalid response format');
        }
        
        setBookings(response.bookings);
        setError(null);
      } catch (err) {
        console.error('Error fetching recent bookings:', err);
        setError('Failed to load recent bookings');
      } finally {
        setLoading(false);
      }
    };
    
    fetchRecentBookings();
  }, []);
  
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'approved': return 'green';
      case 'pending': return 'yellow';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      case 'completed': return 'blue';
      default: return 'gray';
    }
  };
  
  if (loading) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm" height="400px">
        <Flex justify="center" align="center" height="100%">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </Box>
    );
  }
  
  if (error) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
        <Heading size="md" mb={4}>Recent Bookings</Heading>
        <Box p={4} bg="red.50" color="red.500" borderRadius="md">
          <Text>{error}</Text>
        </Box>
      </Box>
    );
  }
  
  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Flex justify="space-between" align="center" mb={4}>
        <Heading size="md">Recent Bookings</Heading>
        <Link as={RouterLink} to="/admin/bookings" color="brand.500" fontWeight="medium">
          View All
        </Link>
      </Flex>
      
      {bookings.length === 0 ? (
        <Box textAlign="center" py={8}>
          <Text color="gray.500">No recent bookings found</Text>
        </Box>
      ) : (
        <Box overflowX="auto">
          <Table variant="simple" size="sm">
            <Thead>
              <Tr>
                <Th>ID</Th>
                <Th>Tenant</Th>
                <Th>Room</Th>
                <Th>Date</Th>
                <Th>Amount</Th>
                <Th>Status</Th>
              </Tr>
            </Thead>
            <Tbody>
              {bookings.map((booking) => (
                <Tr key={booking.booking_id || booking.bookingId}>
                  <Td>#{booking.booking_id || booking.bookingId}</Td>
                  <Td>{booking.tenant?.name || (booking.tenant?.user?.fullName) || 'Unknown'}</Td>
                  <Td>{booking.room?.name || 'Unknown'}</Td>
                  <Td>{formatDate(booking.check_in_date || booking.startDate)}</Td>
                  <Td>{formatCurrency(booking.total_amount)}</Td>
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
      )}
      
      <Box mt={4} textAlign="center">
        <Button
          as={RouterLink}
          to="/admin/bookings"
          rightIcon={<FiArrowRight />}
          variant="outline"
          size="sm"
        >
          See All Bookings
        </Button>
      </Box>
    </Box>
  );
};

export default RecentBookings;
