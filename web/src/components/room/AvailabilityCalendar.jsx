import React from 'react';
import {
  Box,
  SimpleGrid,
  Text,
  Badge,
  Button,
  Flex,
  useColorModeValue,
  Tooltip
} from '@chakra-ui/react';
import { FiChevronLeft, FiChevronRight } from 'react-icons/fi';

const AvailabilityCalendar = ({ availability, onUpdate }) => {
  const [currentMonth, setCurrentMonth] = React.useState(new Date());
  const availableBg = useColorModeValue('green.50', 'green.900');
  const unavailableBg = useColorModeValue('red.50', 'red.900');
  
  // Function to get all days in a month
  const getDaysInMonth = (year, month) => {
    const date = new Date(year, month, 1);
    const days = [];
    while (date.getMonth() === month) {
      days.push(new Date(date));
      date.setDate(date.getDate() + 1);
    }
    return days;
  };
  
  // Get days for the current month view
  const daysInMonth = getDaysInMonth(
    currentMonth.getFullYear(),
    currentMonth.getMonth()
  );
  
  // Format month name
  const monthName = currentMonth.toLocaleString('default', { month: 'long' });
  
  // Get the day of the week for the first day of the month (0 = Sunday, 1 = Monday, etc.)
  const firstDayOfMonth = new Date(currentMonth.getFullYear(), currentMonth.getMonth(), 1).getDay();
  
  // Check if a date is available
  const isDateAvailable = (date) => {
    const availabilityItem = availability.find(item => {
      const itemDate = new Date(item.date);
      return itemDate.setHours(0,0,0,0) === date.setHours(0,0,0,0);
    });
    
    return availabilityItem ? availabilityItem.is_available : true;
  };
  
  // Navigate to previous/next month
  const handlePrevMonth = () => {
    setCurrentMonth(new Date(currentMonth.getFullYear(), currentMonth.getMonth() - 1, 1));
  };
  
  const handleNextMonth = () => {
    setCurrentMonth(new Date(currentMonth.getFullYear(), currentMonth.getMonth() + 1, 1));
  };
  
  // Create placeholder elements for days before the first day of the month
  const placeholders = Array.from({ length: firstDayOfMonth }, (_, i) => (
    <Box key={`placeholder-${i}`} />
  ));

  return (
    <Box>
      {/* Calendar header with month navigation */}
      <Flex justify="space-between" align="center" mb={4}>
        <Button onClick={handlePrevMonth} leftIcon={<FiChevronLeft />} variant="ghost">
          Prev
        </Button>
        <Text fontSize="xl" fontWeight="bold">
          {monthName} {currentMonth.getFullYear()}
        </Text>
        <Button onClick={handleNextMonth} rightIcon={<FiChevronRight />} variant="ghost">
          Next
        </Button>
      </Flex>
      
      {/* Day names header */}
      <SimpleGrid columns={7} textAlign="center" mb={2}>
        {['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'].map((day) => (
          <Text key={day} fontWeight="bold" fontSize="sm">
            {day}
          </Text>
        ))}
      </SimpleGrid>
      
      {/* Calendar days */}
      <SimpleGrid columns={7} spacing={2}>
        {placeholders}
        {daysInMonth.map((date) => {
          const available = isDateAvailable(date);
          const isToday = new Date().setHours(0,0,0,0) === date.setHours(0,0,0,0);
          const isPast = date < new Date().setHours(0,0,0,0);
          
          return (
            <Tooltip
              key={date.toISOString()}
              label={isPast ? "Can't modify past dates" : available ? "Mark as unavailable" : "Mark as available"}
              hasArrow
            >
              <Box
                bg={available ? availableBg : unavailableBg}
                color={available ? 'green.700' : 'red.700'}
                border="1px solid"
                borderColor={isToday ? 'brand.500' : 'transparent'}
                boxShadow={isToday ? 'md' : 'none'}
                borderRadius="md"
                p={2}
                textAlign="center"
                cursor={isPast ? 'not-allowed' : 'pointer'}
                opacity={isPast ? 0.6 : 1}
                onClick={() => {
                  if (!isPast && onUpdate) {
                    onUpdate(date, !available);
                  }
                }}
              >
                <Text fontWeight={isToday ? 'bold' : 'normal'}>
                  {date.getDate()}
                </Text>
                <Badge size="xs" variant="subtle" colorScheme={available ? 'green' : 'red'}>
                  {available ? 'Available' : 'Booked'}
                </Badge>
              </Box>
            </Tooltip>
          );
        })}
      </SimpleGrid>
      
      <Flex mt={4} justify="space-between">
        <Badge colorScheme="green" p={2}>Available</Badge>
        <Badge colorScheme="red" p={2}>Unavailable/Booked</Badge>
      </Flex>
    </Box>
  );
};

export default AvailabilityCalendar;
