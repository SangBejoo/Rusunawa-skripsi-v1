import React from 'react';
import {
  Box,
  Text,
  Spinner,
  Flex,
  useColorModeValue,
} from '@chakra-ui/react';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer
} from 'recharts';

const RevenueTrendChart = ({ data, loading, error, title }) => {
  const bgColor = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.800', 'white');
  const tooltipBgColor = useColorModeValue('white', 'gray.700');
  const gridColor = useColorModeValue('gray.200', 'gray.600');

  // Format currency function
  const formatCurrency = (value) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
      maximumFractionDigits: 0,
    }).format(value);
  };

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
              {entry.name}: {formatCurrency(entry.value)}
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
        <Text>No revenue data available</Text>
      </Flex>
    );
  }

  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Text fontSize="lg" fontWeight="medium" mb={4} color={textColor}>
        {title || 'Revenue Trend'}
      </Text>
      <Box height="400px">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart
            data={data}
            margin={{ top: 5, right: 30, left: 20, bottom: 5 }}
          >
            <CartesianGrid strokeDasharray="3 3" stroke={gridColor} />
            <XAxis dataKey="period" />
            <YAxis 
              tickFormatter={(value) => formatCurrency(value)} 
            />
            <Tooltip content={<CustomTooltip />} />
            <Legend />
            <Line
              type="monotone"
              dataKey="totalRevenue"
              name="Total Revenue"
              stroke="#0080cc" // brand.500
              activeDot={{ r: 8 }}
              strokeWidth={2}
            />
            <Line
              type="monotone"
              dataKey="paidRevenue"
              name="Paid Revenue"
              stroke="#38A169" // green.500
              strokeWidth={2}
            />
            {data[0]?.pendingRevenue !== undefined && (
              <Line
                type="monotone"
                dataKey="pendingRevenue"
                name="Pending Revenue"
                stroke="#ECC94B" // yellow.500
                strokeWidth={2}
              />
            )}
          </LineChart>
        </ResponsiveContainer>
      </Box>
    </Box>
  );
};

export default RevenueTrendChart;
