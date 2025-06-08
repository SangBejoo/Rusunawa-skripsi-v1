import React from 'react';
import { Box, Text, Flex } from '@chakra-ui/react';
import {
  PieChart,
  Pie,
  Cell,
  ResponsiveContainer,
  Tooltip,
  Legend
} from 'recharts';

export const OccupancyChart = ({ occupancyRate = 0 }) => {
  const data = [
    { name: 'Occupied', value: occupancyRate },
    { name: 'Available', value: 100 - occupancyRate },
  ];
  
  const COLORS = ['#4299E1', '#EDF2F7'];
  
  return (
    <Flex height="300px" direction="column" justify="center">
      <Flex justify="center" mb={4}>
        <Text fontSize="4xl" fontWeight="bold" color="#4299E1">
          {occupancyRate}%
        </Text>
      </Flex>
      
      <ResponsiveContainer width="100%" height={220}>
        <PieChart>
          <Pie
            data={data}
            cx="50%"
            cy="50%"
            innerRadius={60}
            outerRadius={80}
            fill="#8884d8"
            paddingAngle={5}
            dataKey="value"
            label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
          >
            {data.map((entry, index) => (
              <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
            ))}
          </Pie>
          <Tooltip formatter={(value) => [`${value}%`, 'Percentage']} />
          <Legend />
        </PieChart>
      </ResponsiveContainer>
    </Flex>
  );
};
