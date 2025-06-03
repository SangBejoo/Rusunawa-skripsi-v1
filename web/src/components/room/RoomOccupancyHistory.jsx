import React from 'react';
import {
  Box,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Avatar,
  Text,
  Flex,
  HStack,
  Button,
  Link,
  useColorModeValue
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { formatDate } from '../../utils/formatters';

const RoomOccupancyHistory = ({ bookings = [] }) => {
  const sortedBookings = [...bookings].sort((a, b) => {
    // Sort by status first (completed, approved, pending, rejected)
    const statusOrder = {
      'completed': 4,
      'approved': 3,
      'pending': 2,
      'rejected': 1,
      'cancelled': 0
    };
    
    if (statusOrder[a.status] !== statusOrder[b.status]) {
      return statusOrder[b.status] - statusOrder[a.status];
    }
    
    // Then sort by start date (most recent first)
    return new Date(b.start_date) - new Date(a.start_date);
  });
  
  const getBadgeColor = (status) => {
    switch (status) {
      case 'approved': return 'green';
      case 'pending': return 'yellow';
      case 'completed': return 'blue';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      default: return 'gray';
    }
  };

  return (
    <Box overflowX="auto">
      <Table variant="simple" size="sm">
        <Thead>
          <Tr>
            <Th>Tenant</Th>
            <Th>Check-in</Th>
            <Th>Check-out</Th>
            <Th>Duration</Th>
            <Th>Status</Th>
            <Th>Actions</Th>
          </Tr>
        </Thead>
        <Tbody>
          {sortedBookings.length === 0 ? (
            <Tr>
              <Td colSpan={6} textAlign="center" py={4}>
                <Text color="gray.500">No booking history found for this room.</Text>
              </Td>
            </Tr>
          ) : (
            sortedBookings.map((booking) => {
              const startDate = new Date(booking.start_date);
              const endDate = new Date(booking.end_date);
              const durationDays = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
              
              return (
                <Tr key={booking.booking_id}>
                  <Td>
                    <HStack>
                      <Avatar size="sm" name={booking.tenant?.name || 'Unknown'} />
                      <Flex direction="column">
                        <Text fontWeight="medium">{booking.tenant?.name || 'Unknown'}</Text>
                        <Text fontSize="xs" color="gray.500">{booking.tenant?.email || 'No email'}</Text>
                      </Flex>
                    </HStack>
                  </Td>
                  <Td>{formatDate(booking.start_date)}</Td>
                  <Td>{formatDate(booking.end_date)}</Td>
                  <Td>{durationDays} {durationDays === 1 ? 'day' : 'days'}</Td>
                  <Td>
                    <Badge colorScheme={getBadgeColor(booking.status)}>
                      {booking.status}
                    </Badge>
                  </Td>
                  <Td>
                    <Button
                      as={RouterLink}
                      to={`/admin/bookings/${booking.booking_id}`}
                      size="xs"
                      colorScheme="brand"
                      variant="outline"
                    >
                      Details
                    </Button>
                  </Td>
                </Tr>
              );
            })
          )}
        </Tbody>
      </Table>
    </Box>
  );
};

export default RoomOccupancyHistory;
