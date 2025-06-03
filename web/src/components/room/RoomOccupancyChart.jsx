import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  Flex,
  Text,
  SimpleGrid,
  Stack,
  Badge,
  useColorModeValue
} from '@chakra-ui/react';

// This is a simplistic chart - in a real app you'd use Chart.js, Recharts, or similar
const RoomOccupancyChart = ({ availability }) => {
  const [monthlyData, setMonthlyData] = useState([]);
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');

  useEffect(() => {
    if (availability && availability.length > 0) {
      processAvailabilityData();
    }
  }, [availability]);

  const processAvailabilityData = () => {
    const months = {};
    
    // Group by month
    availability.forEach(day => {
      const date = new Date(day.date);
      const monthKey = `${date.getFullYear()}-${date.getMonth() + 1}`;
      
      if (!months[monthKey]) {
        months[monthKey] = {
          month: date.toLocaleString('default', { month: 'long' }),
          year: date.getFullYear(),
          availableDays: 0,
          bookedDays: 0
        };
      }
      
      if (day.is_available) {
        months[monthKey].availableDays++;
      } else {
        months[monthKey].bookedDays++;
      }
    });
    
    // Convert to array and calculate percentages
    const data = Object.values(months).map(month => {
      const totalDays = month.availableDays + month.bookedDays;
      const occupancyRate = totalDays > 0 ? (month.bookedDays / totalDays) * 100 : 0;
      
      return {
        ...month,
        occupancyRate: Math.round(occupancyRate),
      };
    });
    
    setMonthlyData(data);
  };

  return (
    <Box>
      <Heading size="md" mb={4}>Occupancy by Month</Heading>
      
      <Stack spacing={4}>
        {monthlyData.map((month, index) => (
          <Box 
            key={`${month.year}-${month.month}`} 
            p={4} 
            borderRadius="md" 
            border="1px solid"
            borderColor={borderColor}
            bg={bgColor}
          >
            <Flex justify="space-between" mb={2}>
              <Text fontWeight="bold">{month.month} {month.year}</Text>
              <Badge 
                colorScheme={month.occupancyRate > 80 ? 'red' : month.occupancyRate > 50 ? 'yellow' : 'green'} 
                px={2} py={1}
              >
                {month.occupancyRate}% Occupied
              </Badge>
            </Flex>
            
            <Box w="100%" h="8px" bg="gray.100" borderRadius="full" overflow="hidden">
              <Box 
                h="100%" 
                w={`${month.occupancyRate}%`} 
                bg={month.occupancyRate > 80 ? 'red.400' : month.occupancyRate > 50 ? 'yellow.400' : 'green.400'} 
              />
            </Box>
            
            <SimpleGrid columns={2} spacing={4} mt={2}>
              <Flex justify="space-between">
                <Text fontSize="sm">Available:</Text>
                <Text fontSize="sm" fontWeight="medium">{month.availableDays} days</Text>
              </Flex>
              <Flex justify="space-between">
                <Text fontSize="sm">Booked:</Text>
                <Text fontSize="sm" fontWeight="medium">{month.bookedDays} days</Text>
              </Flex>
            </SimpleGrid>
          </Box>
        ))}
        
        {monthlyData.length === 0 && (
          <Box p={4} textAlign="center" bg={bgColor} borderRadius="md">
            <Text>No occupancy data available</Text>
          </Box>
        )}
      </Stack>
    </Box>
  );
};

export default RoomOccupancyChart;
