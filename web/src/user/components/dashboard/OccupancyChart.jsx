import React from 'react';
import { Box, Text, Flex, Center } from '@chakra-ui/react';
import {
  PieChart,
  Pie,
  Cell,
  ResponsiveContainer,
  Tooltip,
  Legend,
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid
} from 'recharts';

export const OccupancyChart = ({ occupancyRate = 0, data = [] }) => {
  // Data for pie chart
  const pieData = [
    { name: 'Occupied', value: occupancyRate },
    { name: 'Available', value: 100 - occupancyRate },
  ];
  
  const COLORS = ['#4299E1', '#EDF2F7'];
  
  const renderOccupancyTrend = () => {
    if (!data || data.length === 0) {
      return (
        <Center h="150px">
          <Text color="gray.500">No trend data available</Text>
        </Center>
      );
    }

    return (
      <ResponsiveContainer width="100%" height={150}>
        <LineChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis domain={[0, 100]} />
          <Tooltip formatter={(value) => [`${value}%`, 'Occupancy Rate']} />
          <Line 
            type="monotone" 
            dataKey="occupancyRate" 
            stroke="#4299E1" 
            strokeWidth={2} 
            dot={{ r: 4 }} 
          />
        </LineChart>
      </ResponsiveContainer>
    );
  };

  return (
    <Flex height="300px" direction="column" justify="center">
      <Flex justify="center" mb={4}>
        <Text fontSize="4xl" fontWeight="bold" color="#4299E1">
          {occupancyRate}%
        </Text>
      </Flex>
      
      <Box height="140px">
        <ResponsiveContainer width="100%" height="100%">
          <PieChart>
            <Pie
              data={pieData}
              cx="50%"
              cy="50%"
              innerRadius={40}
              outerRadius={60}
              fill="#8884d8"
              paddingAngle={5}
              dataKey="value"
            >
              {pieData.map((entry, index) => (
                <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
              ))}
            </Pie>
            <Tooltip formatter={(value) => [`${value}%`, 'Percentage']} />
            <Legend />
          </PieChart>
        </ResponsiveContainer>
      </Box>

      <Box mt={2}>
        <Text fontSize="sm" fontWeight="bold" mb={2}>Occupancy Trend (6 months)</Text>
        {renderOccupancyTrend()}
      </Box>
    </Flex>
  );
};
