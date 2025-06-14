import React from 'react';
import { ResponsiveContainer, LineChart, Line, XAxis, YAxis, Tooltip, CartesianGrid } from 'recharts';
import { Box, Text, Badge } from '@chakra-ui/react';

const RevenueChart = ({ data, loading }) => {
  if (loading) return <Text>Loading revenue chart...</Text>;
  if (!data || !data.length) return <Badge colorScheme="yellow">No revenue data available.</Badge>;
  const allZero = data.every(d => d.totalRevenue === 0);

  return (
    <Box w="100%" h="300px">
      {allZero && <Badge colorScheme="orange">All values are zero. Check your payment records.</Badge>}
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis />
          <Tooltip />
          <Line type="monotone" dataKey="totalRevenue" stroke="#3182ce" name="Revenue" />
        </LineChart>
      </ResponsiveContainer>
    </Box>
  );
};

export default RevenueChart;
