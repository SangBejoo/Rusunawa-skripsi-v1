import React from 'react';
import {
  Box,
  Text,
  Spinner,
  Flex,
  useColorModeValue,
} from '@chakra-ui/react';
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  ReferenceLine,
} from 'recharts';

const OccupancyChart = ({ data, loading, error, title, averageRate }) => {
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
              {entry.name}: {entry.value.toFixed(1)}%
            </Text>
          ))}
          {payload[0]?.payload?.totalRooms && (
            <Text mt={1} fontSize="sm">
              {payload[0].payload.occupiedRooms} of {payload[0].payload.totalRooms} rooms
            </Text>
          )}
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
        <Text>No occupancy data available</Text>
      </Flex>
    );
  }

  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Text fontSize="lg" fontWeight="medium" mb={4} color={textColor}>
        {title || 'Room Occupancy Rate'}
      </Text>
      <Box height="400px">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={data}
            margin={{ top: 5, right: 30, left: 20, bottom: 5 }}
          >
            <CartesianGrid strokeDasharray="3 3" stroke={gridColor} />
            <XAxis dataKey="period" />
            <YAxis 
              domain={[0, 100]}
              tickFormatter={(value) => `${value}%`}
            />
            <Tooltip content={<CustomTooltip />} />
            <Legend />
            <Bar
              dataKey="occupancyRate"
              name="Occupancy Rate"
              fill="#0080cc" // brand.500
              radius={[4, 4, 0, 0]}
            />
            {averageRate && (
              <ReferenceLine
                y={averageRate}
                stroke="#E53E3E" // red.500
                strokeDasharray="3 3"
                label={{
                  value: `Avg: ${averageRate.toFixed(1)}%`,
                  position: 'insideBottomRight',
                  fill: '#E53E3E',
                  fontSize: 12,
                }}
              />
            )}
          </BarChart>
        </ResponsiveContainer>
      </Box>
    </Box>
  );
};

export default OccupancyChart;
