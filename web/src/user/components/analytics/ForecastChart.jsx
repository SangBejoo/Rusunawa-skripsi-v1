import React from 'react';
import { ResponsiveContainer, AreaChart, Area, XAxis, YAxis, Tooltip, CartesianGrid } from 'recharts';
import { Box, Text, Badge } from '@chakra-ui/react';

const ForecastChart = ({ data, loading, error }) => {
  if (loading) return <Text>Loading forecast chart...</Text>;
  if (error) return <Badge colorScheme="red">{error}</Badge>;
  if (!data || !data.length) return <Badge colorScheme="yellow">No forecast data available.</Badge>;

  return (
    <Box w="100%" h="300px">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="period" />
          <YAxis />
          <Tooltip />
          <Area type="monotone" dataKey="forecastedRevenue" stroke="#3182ce" fill="#90cdf4" name="Forecasted Revenue" />
        </AreaChart>
      </ResponsiveContainer>
    </Box>
  );
};

export default ForecastChart;
