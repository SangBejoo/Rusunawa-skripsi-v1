import React, { useEffect, useState } from 'react';
import {
  Box,
  Heading,
  Select,
  Flex,
  Spinner,
  Text,
  useColorModeValue
} from '@chakra-ui/react';
import { Bar } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend
} from 'chart.js';
import analyticsService from '../../services/analyticsService';

// Register ChartJS components
ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend
);

const OccupancyChart = ({ startDate, endDate }) => {
  const [chartData, setChartData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [groupBy, setGroupBy] = useState('monthly');
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchOccupancyData = async () => {
      try {
        setLoading(true);
        
        // Set default start/end dates if not provided
        const effectiveStartDate = startDate || new Date(new Date().setMonth(new Date().getMonth() - 5));
        const effectiveEndDate = endDate || new Date();
        
        const response = await analyticsService.getOccupancyAnalytics(
          effectiveStartDate,
          effectiveEndDate,
          groupBy
        );
        
        if (!response?.occupancy_data || !Array.isArray(response.occupancy_data)) {
          throw new Error('Invalid response format');
        }
        
        setChartData(response);
        setError(null);
      } catch (err) {
        console.error('Error fetching occupancy data:', err);
        setError('Failed to load occupancy data');
        
        // In development mode, use placeholder data
        if (process.env.NODE_ENV === 'development') {
          const mockData = {
            occupancy_data: [
              { period: 'Jan', occupancy_rate: 65, total_rooms: 30, occupied_rooms: 20 },
              { period: 'Feb', occupancy_rate: 70, total_rooms: 30, occupied_rooms: 21 },
              { period: 'Mar', occupancy_rate: 75, total_rooms: 30, occupied_rooms: 23 },
              { period: 'Apr', occupancy_rate: 80, total_rooms: 30, occupied_rooms: 24 },
              { period: 'May', occupancy_rate: 85, total_rooms: 30, occupied_rooms: 26 },
              { period: 'Jun', occupancy_rate: 90, total_rooms: 30, occupied_rooms: 27 }
            ],
            average_occupancy_rate: 77.5
          };
          setChartData(mockData);
        }
      } finally {
        setLoading(false);
      }
    };
    
    fetchOccupancyData();
  }, [startDate, endDate, groupBy]);
  
  const handleGroupByChange = (e) => {
    setGroupBy(e.target.value);
  };
  
  if (loading) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm" height="400px">
        <Flex justify="center" align="center" height="100%">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </Box>
    );
  }
  
  if (error && !chartData) {
    return (
      <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
        <Heading size="md" mb={4}>Occupancy Rate</Heading>
        <Box p={4} bg="red.50" color="red.500" borderRadius="md">
          <Text>{error}</Text>
        </Box>
      </Box>
    );
  }
  
  // Prepare chart data
  const chartOptions = {
    responsive: true,
    maintainAspectRatio: false,
    scales: {
      y: {
        beginAtZero: true,
        max: 100,
        ticks: {
          callback: (value) => `${value}%`
        }
      }
    },
    plugins: {
      legend: {
        position: 'top',
      },
      tooltip: {
        callbacks: {
          label: (context) => {
            const label = context.dataset.label || '';
            const value = context.raw;
            return `${label}: ${value}%`;
          }
        }
      }
    }
  };
  
  const data = {
    labels: chartData.occupancy_data.map(item => item.period),
    datasets: [
      {
        label: 'Occupancy Rate',
        data: chartData.occupancy_data.map(item => item.occupancy_rate),
        backgroundColor: 'rgba(54, 162, 235, 0.6)',
        borderWidth: 0,
        borderRadius: 4
      }
    ]
  };
  
  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Flex justify="space-between" align="center" mb={4}>
        <Heading size="md">Occupancy Rate</Heading>
        <Select
          value={groupBy}
          onChange={handleGroupByChange}
          size="sm"
          width="140px"
        >
          <option value="daily">Daily</option>
          <option value="weekly">Weekly</option>
          <option value="monthly">Monthly</option>
          <option value="classification">By Room Type</option>
        </Select>
      </Flex>
      
      <Box height="350px">
        <Bar options={chartOptions} data={data} />
      </Box>
      
      <Flex justify="center" mt={4}>
        <Box textAlign="center">
          <Text fontSize="sm" color="gray.500">Average Occupancy Rate</Text>
          <Text fontWeight="bold">{chartData.average_occupancy_rate.toFixed(1)}%</Text>
        </Box>
      </Flex>
    </Box>
  );
};

export default OccupancyChart;
