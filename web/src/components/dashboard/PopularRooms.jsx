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
  Flex,
  Spinner,
  Text,
  Progress,
  Link,
  useColorModeValue
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import analyticsService from '../../services/analyticsService';
import { formatCurrency } from '../../utils/formatters';

const PopularRooms = () => {
  const [rooms, setRooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchPopularRooms = async () => {
      try {
        setLoading(true);
        
        // Set default start/end dates (last 3 months)
        const endDate = new Date();
        const startDate = new Date();
        startDate.setMonth(startDate.getMonth() - 3);
        
        const response = await analyticsService.getPopularRooms(startDate, endDate, 5);
        
        if (!response?.popular_rooms || !Array.isArray(response.popular_rooms)) {
          throw new Error('Invalid response format');
        }
        
        setRooms(response.popular_rooms);
        setError(null);
      } catch (err) {
        console.error('Error fetching popular rooms:', err);
        setError('Failed to load popular rooms data');
        
        // In development mode, use placeholder data
        if (process.env.NODE_ENV === 'development') {
          const mockData = [
            { room_id: 1, room_name: 'Room 101', classification: 'perempuan', booking_count: 12, occupancy_rate: 85.5, revenue: 4200000 },
            { room_id: 2, room_name: 'Room 203', classification: 'laki_laki', booking_count: 10, occupancy_rate: 78.2, revenue: 3800000 },
            { room_id: 3, room_name: 'Room 105', classification: 'perempuan', booking_count: 9, occupancy_rate: 75.0, revenue: 3500000 },
            { room_id: 4, room_name: 'VIP Suite 1', classification: 'VIP', booking_count: 8, occupancy_rate: 70.3, revenue: 4800000 },
            { room_id: 5, room_name: 'Room 210', classification: 'laki_laki', booking_count: 7, occupancy_rate: 65.8, revenue: 2800000 }
          ];
          setRooms(mockData);
        }
      } finally {
        setLoading(false);
      }
    };
    
    fetchPopularRooms();
  }, []);
  
  if (loading) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm" height="400px">
        <Flex justify="center" align="center" height="100%">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </Box>
    );
  }
  
  if (error && rooms.length === 0) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
        <Heading size="md" mb={4}>Popular Rooms</Heading>
        <Box p={4} bg="red.50" color="red.500" borderRadius="md">
          <Text>{error}</Text>
        </Box>
      </Box>
    );
  }
  
  // Function to map room classification to display text
  const getRoomTypeLabel = (classification) => {
    switch (classification?.toLowerCase()) {
      case 'perempuan': return 'Female Student';
      case 'laki_laki': return 'Male Student';
      case 'vip': return 'VIP';
      case 'ruang_rapat': return 'Meeting Room';
      default: return classification;
    }
  };
  
  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Flex justify="space-between" align="center" mb={4}>
        <Heading size="md">Popular Rooms</Heading>
        <Link as={RouterLink} to="/admin/rooms" color="brand.500" fontWeight="medium">
          View All
        </Link>
      </Flex>
      
      {rooms.length === 0 ? (
        <Box textAlign="center" py={8}>
          <Text color="gray.500">No room data available</Text>
        </Box>
      ) : (
        <Box overflowX="auto">
          <Table variant="simple" size="sm">
            <Thead>
              <Tr>
                <Th>Room</Th>
                <Th>Type</Th>
                <Th>Occupancy</Th>
                <Th>Bookings</Th>
                <Th>Revenue</Th>
              </Tr>
            </Thead>
            <Tbody>
              {rooms.map((room) => (
                <Tr key={room.room_id}>
                  <Td>
                    <Link as={RouterLink} to={`/admin/rooms/${room.room_id}`} fontWeight="medium">
                      {room.room_name}
                    </Link>
                  </Td>
                  <Td>{getRoomTypeLabel(room.classification)}</Td>
                  <Td>
                    <Box>
                      <Text fontSize="sm" mb={1}>{room.occupancy_rate.toFixed(1)}%</Text>
                      <Progress 
                        value={room.occupancy_rate} 
                        size="sm" 
                        colorScheme={room.occupancy_rate > 80 ? "green" : room.occupancy_rate > 50 ? "blue" : "orange"} 
                        borderRadius="full"
                      />
                    </Box>
                  </Td>
                  <Td isNumeric>{room.booking_count}</Td>
                  <Td isNumeric>{formatCurrency(room.revenue, false)}</Td>
                </Tr>
              ))}
            </Tbody>
          </Table>
        </Box>
      )}
    </Box>
  );
};

export default PopularRooms;
