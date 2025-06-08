import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
  SimpleGrid,
  Select,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow,
  Text,
  VStack,
  HStack,
  useColorModeValue
} from '@chakra-ui/react';
import AdminLayout from '../../components/layout/AdminLayout';
import { BarChart, Bar, LineChart, Line, PieChart, Pie, Cell, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';

// Sample data for charts
const revenueData = [
  { month: 'Jan', amount: 12000000, growth: 5 },
  { month: 'Feb', amount: 15000000, growth: 25 },
  { month: 'Mar', amount: 18000000, growth: 20 },
  { month: 'Apr', amount: 16000000, growth: -11 },
  { month: 'May', amount: 17000000, growth: 6.25 },
  { month: 'Jun', amount: 19000000, growth: 11.8 },
];

const occupancyData = [
  { month: 'Jan', occupancyRate: 65 },
  { month: 'Feb', occupancyRate: 68 },
  { month: 'Mar', occupancyRate: 75 },
  { month: 'Apr', occupancyRate: 82 },
  { month: 'May', occupancyRate: 85 },
  { month: 'Jun', occupancyRate: 82 },
];

const bookingData = [
  { month: 'Jan', newBookings: 24, completedBookings: 18, cancelledBookings: 3 },
  { month: 'Feb', newBookings: 32, completedBookings: 24, cancelledBookings: 4 },
  { month: 'Mar', newBookings: 38, completedBookings: 30, cancelledBookings: 5 },
  { month: 'Apr', newBookings: 34, completedBookings: 28, cancelledBookings: 2 },
  { month: 'May', newBookings: 42, completedBookings: 34, cancelledBookings: 6 },
  { month: 'Jun', newBookings: 36, completedBookings: 30, cancelledBookings: 4 },
];

const roomTypeData = [
  { name: 'Female Rooms', value: 48, color: '#8884d8' },
  { name: 'Male Rooms', value: 42, color: '#82ca9d' },
  { name: 'VIP Rooms', value: 8, color: '#ffc658' },
  { name: 'Meeting Rooms', value: 2, color: '#ff8042' },
];

const tenantTypeData = [
  { name: 'Students', value: 85, color: '#0088FE' },
  { name: 'Non-Students', value: 15, color: '#00C49F' },
];

const Analytics = () => {
  const [timeRange, setTimeRange] = useState('6months');
  const [loading, setLoading] = useState(false);
  
  // Fetch analytics data (simulated)
  useEffect(() => {
    const fetchAnalytics = async () => {
      setLoading(true);
      try {
        // This would be API calls in a real application
        setTimeout(() => {
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error('Error fetching analytics:', error);
        setLoading(false);
      }
    };
    
    fetchAnalytics();
  }, [timeRange]);
  
  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <Heading size="lg">Analytics Dashboard</Heading>
          <Select 
            value={timeRange}
            onChange={(e) => setTimeRange(e.target.value)}
            width="200px"
            bg="white"
          >
            <option value="30days">Last 30 Days</option>
            <option value="3months">Last 3 Months</option>
            <option value="6months">Last 6 Months</option>
            <option value="1year">Last Year</option>
          </Select>
        </Flex>
        
        {/* Revenue Stats */}
        <SimpleGrid columns={{ base: 1, md: 3 }} spacing={6} mb={8}>
          <Stat
            px={4}
            py={5}
            bg={useColorModeValue('white', 'gray.700')}
            rounded={'lg'}
            shadow={'sm'}
          >
            <StatLabel fontWeight={'medium'} isTruncated>
              Total Revenue (6 months)
            </StatLabel>
            <StatNumber fontSize={'2xl'} fontWeight={'medium'}>
              Rp 97,000,000
            </StatNumber>
            <StatHelpText>
              <StatArrow type='increase' />
              15.3%
            </StatHelpText>
          </Stat>
          
          <Stat
            px={4}
            py={5}
            bg={useColorModeValue('white', 'gray.700')}
            rounded={'lg'}
            shadow={'sm'}
          >
            <StatLabel fontWeight={'medium'} isTruncated>
              Average Occupancy Rate
            </StatLabel>
            <StatNumber fontSize={'2xl'} fontWeight={'medium'}>
              76.2%
            </StatNumber>
            <StatHelpText>
              <StatArrow type='increase' />
              8.1%
            </StatHelpText>
          </Stat>
          
          <Stat
            px={4}
            py={5}
            bg={useColorModeValue('white', 'gray.700')}
            rounded={'lg'}
            shadow={'sm'}
          >
            <StatLabel fontWeight={'medium'} isTruncated>
              Total Bookings
            </StatLabel>
            <StatNumber fontSize={'2xl'} fontWeight={'medium'}>
              206
            </StatNumber>
            <StatHelpText>
              <StatArrow type='increase' />
              12.5%
            </StatHelpText>
          </Stat>
        </SimpleGrid>
        
        {/* Revenue Chart */}
        <Box 
          bg="white" 
          p={5} 
          shadow="sm" 
          borderRadius="lg" 
          mb={8}
        >
          <Heading size="md" mb={4}>Revenue Trends</Heading>
          <Box height="400px">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={revenueData}
                margin={{
                  top: 5,
                  right: 30,
                  left: 20,
                  bottom: 5,
                }}
              >
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="month" />
                <YAxis />
                <Tooltip 
                  formatter={(value) => 
                    ['Rp ' + value.toLocaleString(), 'Revenue']
                  }
                />
                <Legend />
                <Line
                  type="monotone"
                  dataKey="amount"
                  stroke="#8884d8"
                  activeDot={{ r: 8 }}
                  name="Revenue"
                />
              </LineChart>
            </ResponsiveContainer>
          </Box>
        </Box>
        
        {/* Occupancy Chart */}
        <Box 
          bg="white" 
          p={5} 
          shadow="sm" 
          borderRadius="lg" 
          mb={8}
        >
          <Heading size="md" mb={4}>Occupancy Rate Trends</Heading>
          <Box height="400px">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={occupancyData}
                margin={{
                  top: 5,
                  right: 30,
                  left: 20,
                  bottom: 5,
                }}
              >
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="month" />
                <YAxis />
                <Tooltip 
                  formatter={(value) => [value + '%', 'Occupancy Rate']}
                />
                <Legend />
                <Line
                  type="monotone"
                  dataKey="occupancyRate"
                  stroke="#82ca9d"
                  activeDot={{ r: 8 }}
                  name="Occupancy Rate"
                />
              </LineChart>
            </ResponsiveContainer>
          </Box>
        </Box>
        
        {/* Booking Trends */}
        <Box 
          bg="white" 
          p={5} 
          shadow="sm" 
          borderRadius="lg" 
          mb={8}
        >
          <Heading size="md" mb={4}>Booking Trends</Heading>
          <Box height="400px">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart
                data={bookingData}
                margin={{
                  top: 5,
                  right: 30,
                  left: 20,
                  bottom: 5,
                }}
              >
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="month" />
                <YAxis />
                <Tooltip />
                <Legend />
                <Bar dataKey="newBookings" fill="#8884d8" name="New Bookings" />
                <Bar dataKey="completedBookings" fill="#82ca9d" name="Completed" />
                <Bar dataKey="cancelledBookings" fill="#ff8042" name="Cancelled" />
              </BarChart>
            </ResponsiveContainer>
          </Box>
        </Box>
        
        {/* Distribution Charts */}
        <SimpleGrid columns={{ base: 1, md: 2 }} spacing={8} mb={8}>
          <Box 
            bg="white" 
            p={5} 
            shadow="sm" 
            borderRadius="lg" 
          >
            <Heading size="md" mb={4}>Room Type Distribution</Heading>
            <Box height="300px">
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={roomTypeData}
                    cx="50%"
                    cy="50%"
                    labelLine={false}
                    label={({name, percent}) => `${name} ${(percent * 100).toFixed(0)}%`}
                    outerRadius={80}
                    fill="#8884d8"
                    dataKey="value"
                  >
                    {roomTypeData.map((entry, index) => (
                      <Cell key={`cell-${index}`} fill={entry.color} />
                    ))}
                  </Pie>
                  <Tooltip 
                    formatter={(value, name) => [value, name]}
                  />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </Box>
          </Box>
          
          <Box 
            bg="white" 
            p={5} 
            shadow="sm" 
            borderRadius="lg" 
          >
            <Heading size="md" mb={4}>Tenant Type Distribution</Heading>
            <Box height="300px">
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={tenantTypeData}
                    cx="50%"
                    cy="50%"
                    labelLine={false}
                    label={({name, percent}) => `${name} ${(percent * 100).toFixed(0)}%`}
                    outerRadius={80}
                    fill="#8884d8"
                    dataKey="value"
                  >
                    {tenantTypeData.map((entry, index) => (
                      <Cell key={`cell-${index}`} fill={entry.color} />
                    ))}
                  </Pie>
                  <Tooltip 
                    formatter={(value, name) => [value, name]}
                  />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </Box>
          </Box>
        </SimpleGrid>
      </Box>
    </AdminLayout>
  );
};

export default Analytics;
