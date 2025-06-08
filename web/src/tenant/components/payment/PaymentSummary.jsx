import React from 'react';
import {
  Box,
  VStack,
  HStack,
  Text,
  Badge,
  Divider,
  useColorModeValue,
  Icon,
} from '@chakra-ui/react';
import { FaCalendarAlt, FaHome, FaUser, FaMoneyBillWave } from 'react-icons/fa';
import { formatCurrency } from '../helpers/typeConverters';
import { formatDateRange } from '../helpers/dateFormatter';

/**
 * Displays a summary of booking payment information
 * 
 * @param {Object} props Component props
 * @param {Object} props.booking Booking object with payment details
 * @returns {JSX.Element} The payment summary component
 */
const PaymentSummary = ({ booking }) => {
  const bg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  
  // Handle null or undefined booking
  if (!booking) {
    return (
      <Box 
        p={4} 
        borderWidth="1px" 
        borderRadius="md" 
        bg={bg}
        borderColor={borderColor}
      >
        <Text color="gray.500">No booking information available</Text>
      </Box>
    );
  }

  // Get room name and other details, handling potential undefined values
  const roomName = booking.room?.name || 'Room';
  const startDate = booking.checkIn || booking.checkInDate || new Date();
  const endDate = booking.checkOut || booking.checkOutDate || new Date();
  const dateRange = formatDateRange(startDate, endDate);
  const totalAmount = booking.totalAmount || 0;
  
  return (
    <Box 
      p={5} 
      borderWidth="1px" 
      borderRadius="md" 
      bg={bg} 
      borderColor={borderColor}
      boxShadow="sm"
    >
      <VStack align="start" spacing={4}>
        <HStack justifyContent="space-between" width="100%">
          <Text fontSize="lg" fontWeight="bold">Payment Summary</Text>
          <Badge 
            colorScheme={booking.status === 'pending' ? 'yellow' : 'green'}
            fontSize="sm"
            px={2}
            py={1}
            borderRadius="md"
          >
            {booking.status || 'pending'}
          </Badge>
        </HStack>
        
        <Divider />
        
        <HStack spacing={3}>
          <Icon as={FaHome} color="blue.500" />
          <Text fontWeight="medium">{roomName}</Text>
        </HStack>
        
        <HStack spacing={3}>
          <Icon as={FaCalendarAlt} color="green.500" />
          <Text>{dateRange}</Text>
        </HStack>
        
        {booking.tenant && (
          <HStack spacing={3}>
            <Icon as={FaUser} color="purple.500" />
            <Text>{booking.tenant.name || 'Guest'}</Text>
          </HStack>
        )}
        
        <Divider />
        
        <HStack justifyContent="space-between" width="100%">
          <HStack spacing={3}>
            <Icon as={FaMoneyBillWave} color="red.500" />
            <Text fontWeight="medium">Total Amount</Text>
          </HStack>
          <Text fontWeight="bold" fontSize="lg">
            {formatCurrency(totalAmount)}
          </Text>
        </HStack>
      </VStack>
    </Box>
  );
};

export default PaymentSummary;
