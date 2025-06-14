import React from 'react';
import { ResponsiveContainer, BarChart, Bar, XAxis, YAxis, Tooltip, CartesianGrid } from 'recharts';
import { Box, Text, Badge } from '@chakra-ui/react';

const BookingTrendsChart = ({ data, loading }) => {
  if (loading) return <Text>Loading booking trends chart...</Text>;
  if (!data || !data.length) return <Badge colorScheme="yellow">No booking trends data available.</Badge>;
  const allZero = data.every(d => d.totalBookings === 0);

  return (
    <Box w="100%" h="300px">
      {allZero && <Badge colorScheme="orange">All values are zero. Check your booking data.</Badge>}
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis />
          <Tooltip />
          <Bar dataKey="totalBookings" fill="#805ad5" name="Bookings" />
        </BarChart>
      </ResponsiveContainer>
    </Box>
  );
};

export default BookingTrendsChart;
