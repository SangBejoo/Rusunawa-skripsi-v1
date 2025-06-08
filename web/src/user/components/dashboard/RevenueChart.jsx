import React from 'react';
import { Box } from '@chakra-ui/react';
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

// Sample data - This would come from API in a real application
const data = [
  { name: 'Jan', revenue: 400000, bookings: 24 },
  { name: 'Feb', revenue: 300000, bookings: 18 },
  { name: 'Mar', revenue: 550000, bookings: 33 },
  { name: 'Apr', revenue: 480000, bookings: 29 },
  { name: 'May', revenue: 620000, bookings: 41 },
  { name: 'Jun', revenue: 590000, bookings: 35 },
];

export const RevenueChart = () => {
  return (
    <Box height="300px">
      <ResponsiveContainer width="100%" height="100%">
        <LineChart
          data={data}
          margin={{ top: 5, right: 30, left: 20, bottom: 5 }}
        >
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" />
          <YAxis yAxisId="left" />
          <YAxis yAxisId="right" orientation="right" />
          <Tooltip 
            formatter={(value, name) => {
              if (name === 'revenue') {
                return [`Rp ${value.toLocaleString()}`, 'Revenue'];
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
            dataKey="bookings"
            stroke="#48BB78"
            name="Bookings"
          />
        </LineChart>
      </ResponsiveContainer>
    </Box>
  );
};
