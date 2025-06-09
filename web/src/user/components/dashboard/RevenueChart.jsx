import React from 'react';
import { Box, Text, Center, Spinner } from '@chakra-ui/react';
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

export const RevenueChart = ({ data = [] }) => {
  // Format currency for tooltip
  const formatCurrency = (value) => {
    return `Rp ${value.toLocaleString()}`;
  };
  
  if (!data || data.length === 0) {
    return (
      <Center h="300px">
        <Text color="gray.500">No revenue data available</Text>
      </Center>
    );
  }

  return (
    <Box height="300px">
      <ResponsiveContainer width="100%" height="100%">
        <LineChart
          data={data}
          margin={{ top: 5, right: 30, left: 20, bottom: 5 }}
        >
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis yAxisId="left" />
          <YAxis yAxisId="right" orientation="right" />
          <Tooltip 
            formatter={(value, name) => {
              if (name === 'revenue') {
                return [formatCurrency(value), 'Revenue'];
              }
              return [value, 'Bookings'];
            }}
          />
          <Legend />
          <Line
            yAxisId="left"
            type="monotone"
            dataKey="revenue"
            stroke="#4299E1"
            activeDot={{ r: 8 }}
            name="Revenue"
          />
          <Line
            yAxisId="right"
            type="monotone"
            dataKey="bookingsCount"
            stroke="#48BB78"
            name="Bookings"
          />
        </LineChart>
      </ResponsiveContainer>
    </Box>
  );
};
