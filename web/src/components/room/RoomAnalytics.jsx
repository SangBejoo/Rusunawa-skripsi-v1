import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  Text,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Progress,
  Flex,
  Badge,
  Card,
  CardBody,
  Stack,
  StackDivider,
  useColorModeValue,
} from '@chakra-ui/react';

const RoomAnalytics = ({ room, bookings, availability }) => {
  const [stats, setStats] = useState({
    occupancyRate: 0,
    averageStay: 0,
    availableDays: 0,
    reservedDays: 0,
    nextAvailableDate: null
  });
  
  const bgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    calculateStats();
  }, [room, bookings, availability]);

  const calculateStats = () => {
    // These calculations would typically be done on the server
    // For demo purposes, we're calculating them on the client
    
    // Count available and reserved days
    const availableDays = availability?.filter(a => a.is_available)?.length || 0;
    const reservedDays = availability?.filter(a => !a.is_available)?.length || 0;
    
    // Calculate occupancy rate
    const occupancyRate = reservedDays > 0 
      ? ((reservedDays / (availableDays + reservedDays)) * 100).toFixed(1) 
      : 0;
    
    // Calculate average stay duration from bookings
    let totalStayDays = 0;
    bookings?.forEach(booking => {
      const start = new Date(booking.start_date);
      const end = new Date(booking.end_date);
      const days = Math.ceil((end - start) / (1000 * 60 * 60 * 24));
      totalStayDays += days;
    });
    
    const averageStay = bookings?.length > 0 
      ? Math.round(totalStayDays / bookings.length)
      : 0;
    
    // Find next available date
    let nextAvailableDate = null;
    availability?.some(day => {
      if (day.is_available && new Date(day.date) >= new Date()) {
        nextAvailableDate = new Date(day.date);
        return true;
      }
      return false;
    });
    
    setStats({
      occupancyRate,
      averageStay,
      availableDays,
      reservedDays,
      nextAvailableDate
    });
  };

  return (
    <Box>
      <Heading size="md" mb={6}>Room Analytics</Heading>
      
      <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
        {/* Occupancy metrics */}
        <Card bg={bgColor}>
          <CardBody>
            <Stat>
              <StatLabel>Current Occupancy Rate</StatLabel>
              <StatNumber>{stats.occupancyRate}%</StatNumber>
              <StatHelpText>Based on {stats.availableDays + stats.reservedDays} days</StatHelpText>
            </Stat>
            
            <Box mt={4}>
              <Progress 
                value={stats.occupancyRate} 
                colorScheme="brand"
                size="lg" 
                borderRadius="md"
              />
            </Box>
            
            <Stack divider={<StackDivider />} spacing={4} mt={6}>
              <Flex justify="space-between" align="center">
                <Text fontWeight="medium">Available Days</Text>
                <Badge colorScheme="green" py={1} px={2}>{stats.availableDays}</Badge>
              </Flex>
              
              <Flex justify="space-between" align="center">
                <Text fontWeight="medium">Reserved Days</Text>
                <Badge colorScheme="red" py={1} px={2}>{stats.reservedDays}</Badge>
              </Flex>
            </Stack>
          </CardBody>
        </Card>
        
        {/* Booking metrics */}
        <Card bg={bgColor}>
          <CardBody>
            <Stack divider={<StackDivider />} spacing={4}>
              <Box>
                <StatLabel>Average Stay Duration</StatLabel>
                <StatNumber>{stats.averageStay} {stats.averageStay === 1 ? 'day' : 'days'}</StatNumber>
                <StatHelpText>Based on {bookings?.length || 0} bookings</StatHelpText>
              </Box>
              
              <Box>
                <StatLabel>Next Available Date</StatLabel>
                <Text fontSize="lg" fontWeight="bold">
                  {stats.nextAvailableDate 
                    ? stats.nextAvailableDate.toLocaleDateString() 
                    : 'Not available in the selected period'}
                </Text>
              </Box>
              
              <Box>
                <StatLabel>Revenue Potential (Monthly)</StatLabel>
                <Text fontSize="lg" fontWeight="bold" color="green.500">
                  Rp {room && room.rate
                    ? (room.rate * 30).toLocaleString()
                    : 0}
                </Text>
                <StatHelpText>Based on daily rate</StatHelpText>
              </Box>
            </Stack>
          </CardBody>
        </Card>
      </SimpleGrid>
    </Box>
  );
};

export default RoomAnalytics;
