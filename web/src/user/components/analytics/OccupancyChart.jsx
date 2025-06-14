import React from 'react';
import { ResponsiveContainer, BarChart, Bar, XAxis, YAxis, Tooltip, CartesianGrid } from 'recharts';
import { Box, Text, Badge } from '@chakra-ui/react';

const OccupancyChart = ({ data, loading }) => {
  if (loading) return <Text>Loading occupancy chart...</Text>;
  if (!data || !data.length) return <Badge colorScheme="yellow">No occupancy data available.</Badge>;
  const allZero = data.every(d => d.occupancyRate === 0);

  return (
    <Box w="100%" h="300px">
      {allZero && <Badge colorScheme="orange">All values are zero. Check your room/booking data.</Badge>}
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis />
          <Tooltip />
          <Bar dataKey="occupancyRate" fill="#38a169" name="Occupancy Rate" />
        </BarChart>
      </ResponsiveContainer>
    </Box>
  );
};

export default OccupancyChart;
