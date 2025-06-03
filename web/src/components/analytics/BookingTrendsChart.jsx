import React from 'react';
import {
  Box,
  Text,
  Spinner,
  Flex,
  useColorModeValue,
} from '@chakra-ui/react';
import {
  ComposedChart,
  Line,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer
} from 'recharts';

const BookingTrendsChart = ({ data, loading, error, title }) => {
  const bgColor = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.800', 'white');
  const tooltipBgColor = useColorModeValue('white', 'gray.700');
  const gridColor = useColorModeValue('gray.200', 'gray.600');

  // Custom tooltip component
  const CustomTooltip = ({ active, payload, label }) => {
    if (active && payload && payload.length) {
      return (
        <Box 
          bg={tooltipBgColor} 
          p={3} 
          borderRadius="md" 
          boxShadow="md" 
          border="1px" 
          borderColor={gridColor}
        >
          <Text fontWeight="bold">{label}</Text>
          {payload.map((entry, index) => (
            <Text key={index} color={entry.color}>
              {entry.name}: {entry.name === 'Average Stay Duration' 
                ? `${entry.value.toFixed(1)} days`
                : entry.value}
            </Text>
          ))}
        </Box>
      );
    }
    return null;
  };

  if (loading) {
    return (
      <Flex justify="center" align="center" minH="300px">
        <Spinner size="xl" color="brand.500" />
      </Flex>
    );
  }

  if (error) {
    return (
      <Flex justify="center" align="center" minH="300px">
        <Text color="red.500">{error}</Text>
      </Flex>
    );
  }

  if (!data || data.length === 0) {
    return (
      <Flex justify="center" align="center" minH="300px">
        <Text>No booking trend data available</Text>
      </Flex>
    );
  }

  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Text fontSize="lg" fontWeight="medium" mb={4} color={textColor}>
        {title || 'Booking Trends'}
      </Text>
      <Box height="400px">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart
            data={data}
            margin={{ top: 5, right: 30, left: 20, bottom: 5 }}
          >
            <CartesianGrid strokeDasharray="3 3" stroke={gridColor} />
            <XAxis dataKey="period" />
            <YAxis 
              yAxisId="left"
              orientation="left"
              label={{ value: 'Bookings Count', angle: -90, position: 'insideLeft' }}
            />
            <YAxis 
              yAxisId="right"
              orientation="right"
              label={{ value: 'Stay Duration (days)', angle: -90, position: 'insideRight' }}
            />
            <Tooltip content={<CustomTooltip />} />
            <Legend />
            <Bar 
              yAxisId="left"
              dataKey="newBookings" 
              name="New Bookings" 
              fill="#0080cc" // brand.500
              radius={[4, 4, 0, 0]}
            />
            <Bar 
              yAxisId="left"
              dataKey="completedBookings" 
              name="Completed Bookings" 
              fill="#38A169"  // green.500
              radius={[4, 4, 0, 0]}
            />
            <Bar 
              yAxisId="left"
              dataKey="cancelledBookings" 
              name="Cancelled Bookings" 
              fill="#E53E3E"  // red.500
              radius={[4, 4, 0, 0]} 
            />
            <Line
              yAxisId="right"
              type="monotone"
              dataKey="averageStayDuration"
              name="Average Stay Duration"
              stroke="#805AD5"  // purple.500
              strokeWidth={2}
            />
          </ComposedChart>
        </ResponsiveContainer>
      </Box>
    </Box>
  );
};

export default BookingTrendsChart;
