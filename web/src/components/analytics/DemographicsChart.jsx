import React from 'react';
import {
  Box,
  Text,
  Spinner,
  Flex,
  useColorModeValue,
  SimpleGrid,
} from '@chakra-ui/react';
import {
  PieChart,
  Pie,
  Cell,
  Tooltip,
  Legend,
  ResponsiveContainer
} from 'recharts';

const COLORS = ['#0088FE', '#00C49F', '#FFBB28', '#FF8042', '#A05195', '#D45087', '#F95D6A', '#FF7C43', '#FFA600'];

const DemographicsChart = ({ data, loading, error, title, category }) => {
  const bgColor = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.800', 'white');
  const tooltipBgColor = useColorModeValue('white', 'gray.700');
  const gridColor = useColorModeValue('gray.200', 'gray.600');

  // Filter data by category if provided
  const filteredData = category 
    ? data?.filter(item => item.category === category) 
    : data;

  // Custom tooltip component
  const CustomTooltip = ({ active, payload }) => {
    if (active && payload && payload.length) {
      const { label, value, payload: fullPayload } = payload[0];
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
          <Text>{value} tenants</Text>
          <Text>{fullPayload.percentage.toFixed(1)}%</Text>
        </Box>
      );
    }
    return null;
  };

  // Custom render label with percentage
  const renderCustomizedLabel = ({ cx, cy, midAngle, innerRadius, outerRadius, percent }) => {
    const RADIAN = Math.PI / 180;
    const radius = innerRadius + (outerRadius - innerRadius) * 0.5;
    const x = cx + radius * Math.cos(-midAngle * RADIAN);
    const y = cy + radius * Math.sin(-midAngle * RADIAN);
    
    if (percent < 0.05) return null; // Don't show label for small slices
    
    return (
      <text 
        x={x} 
        y={y} 
        fill="white" 
        textAnchor="middle" 
        dominantBaseline="central"
        fontSize="12px"
        fontWeight="bold"
      >
        {`${(percent * 100).toFixed(0)}%`}
      </text>
    );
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

  if (!filteredData || filteredData.length === 0) {
    return (
      <Flex justify="center" align="center" minH="300px">
        <Text>No demographic data available</Text>
      </Flex>
    );
  }
  
  // Transform data for the chart
  const chartData = filteredData.map(item => ({
    name: item.label,
    value: item.count,
    percentage: item.percentage
  }));

  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Text fontSize="lg" fontWeight="medium" mb={4} color={textColor}>
        {title || 'Tenant Demographics'}
      </Text>
      <Box height="400px">
        <ResponsiveContainer width="100%" height="100%">
          <PieChart>
            <Pie
              data={chartData}
              cx="50%"
              cy="50%"
              labelLine={false}
              label={renderCustomizedLabel}
              outerRadius={150}
              innerRadius={60}
              fill="#8884d8"
              dataKey="value"
            >
              {chartData.map((entry, index) => (
                <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
              ))}
            </Pie>
            <Tooltip content={<CustomTooltip />} />
            <Legend />
          </PieChart>
        </ResponsiveContainer>
      </Box>
    </Box>
  );
};

export default DemographicsChart;
