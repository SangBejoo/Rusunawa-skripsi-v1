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
import { Line } from 'react-chartjs-2';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
} from 'chart.js';
import analyticsService from '../../services/analyticsService';
import { formatCurrency } from '../../utils/formatters';

// Register ChartJS components
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend
);

const RevenueChart = ({ startDate, endDate }) => {
  const [chartData, setChartData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [groupBy, setGroupBy] = useState('monthly');
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchRevenueData = async () => {
      try {
        setLoading(true);
        
        // Set default start/end dates if not provided
        const effectiveStartDate = startDate || new Date(new Date().setMonth(new Date().getMonth() - 5));
        const effectiveEndDate = endDate || new Date();
        
        const response = await analyticsService.getRevenueAnalytics(
          effectiveStartDate,
          effectiveEndDate,
          groupBy,
          true // Include unpaid invoices
        );
        
        if (!response?.revenue_data || !Array.isArray(response.revenue_data)) {
          throw new Error('Invalid response format');
        }
        
        setChartData(response);
        setError(null);
      } catch (err) {
        console.error('Error fetching revenue data:', err);
        setError('Failed to load revenue data');
        
        // In development mode, use placeholder data
        if (process.env.NODE_ENV === 'development') {
          const mockData = {
            revenue_data: [
              { period: 'Jan', total_revenue: 2500000, paid_revenue: 2000000, pending_revenue: 500000 },
              { period: 'Feb', total_revenue: 3500000, paid_revenue: 3200000, pending_revenue: 300000 },
              { period: 'Mar', total_revenue: 4000000, paid_revenue: 3800000, pending_revenue: 200000 },
              { period: 'Apr', total_revenue: 3800000, paid_revenue: 3600000, pending_revenue: 200000 },
              { period: 'May', total_revenue: 4200000, paid_revenue: 3900000, pending_revenue: 300000 },
              { period: 'Jun', total_revenue: 4800000, paid_revenue: 4500000, pending_revenue: 300000 }
            ],
            total_revenue: 22800000,
            average_revenue: 3800000,
            growth_rate: 8.5
          };
          setChartData(mockData);
        }
      } finally {
        setLoading(false);
      }
    };
    
    fetchRevenueData();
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
        <Heading size="md" mb={4}>Revenue Trend</Heading>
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
        ticks: {
          callback: (value) => formatCurrency(value, false)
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
            const value = formatCurrency(context.raw);
            return `${label}: ${value}`;
          }
        }
      }
    }
  };
  
  const data = {
    labels: chartData.revenue_data.map(item => item.period),
    datasets: [
      {
        label: 'Total Revenue',
        data: chartData.revenue_data.map(item => item.total_revenue),
        borderColor: 'rgba(75, 192, 192, 1)',
        backgroundColor: 'rgba(75, 192, 192, 0.2)',
        fill: true,
        tension: 0.4
      },
      {
        label: 'Paid Revenue',
        data: chartData.revenue_data.map(item => item.paid_revenue),
        borderColor: 'rgba(54, 162, 235, 1)',
        backgroundColor: 'rgba(54, 162, 235, 0.2)',
        fill: false,
        tension: 0.4
      },
      {
        label: 'Pending Revenue',
        data: chartData.revenue_data.map(item => item.pending_revenue),
        borderColor: 'rgba(255, 159, 64, 1)',
        backgroundColor: 'rgba(255, 159, 64, 0.2)',
        fill: false,
        tension: 0.4
      }
    ]
  };
  
  return (
    <Box bg={bgColor} p={4} borderRadius="lg" boxShadow="sm">
      <Flex justify="space-between" align="center" mb={4}>
        <Heading size="md">Revenue Trend</Heading>
        <Select
          value={groupBy}
          onChange={handleGroupByChange}
          size="sm"
          width="140px"
        >
          <option value="daily">Daily</option>
          <option value="weekly">Weekly</option>
          <option value="monthly">Monthly</option>
        </Select>
      </Flex>
      
      <Box height="350px">
        <Line options={chartOptions} data={data} />
      </Box>
      
      <Flex justify="space-between" mt={4}>
        <Box>
          <Text fontSize="sm" color="gray.500">Total Revenue</Text>
          <Text fontWeight="bold">{formatCurrency(chartData.total_revenue)}</Text>
        </Box>
        <Box>
          <Text fontSize="sm" color="gray.500">Average</Text>
          <Text fontWeight="bold">{formatCurrency(chartData.average_revenue)}</Text>
        </Box>
        <Box>
          <Text fontSize="sm" color="gray.500">Growth</Text>
          <Text fontWeight="bold" color={chartData.growth_rate >= 0 ? 'green.500' : 'red.500'}>
            {chartData.growth_rate >= 0 ? '+' : ''}{chartData.growth_rate.toFixed(1)}%
          </Text>
        </Box>
      </Flex>
    </Box>
  );
};

export default RevenueChart;
