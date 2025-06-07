import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  Heading,
  Select,
  Flex,
  useColorModeValue
} from '@chakra-ui/react';
import DashboardLayout from '../../components/layout/DashboardLayout';
import DashboardSummary from '../../components/dashboard/DashboardSummary';
import RevenueChart from '../../components/dashboard/RevenueChart';
import OccupancyChart from '../../components/dashboard/OccupancyChart';
import RecentBookings from '../../components/dashboard/RecentBookings';
import PopularRooms from '../../components/dashboard/PopularRooms';

const Dashboard = () => {
  const [timeRange, setTimeRange] = useState('this_month');
  
  // Get start/end dates based on the selected time range
  const getDateRange = () => {
    const now = new Date();
    let startDate = new Date();
    
    switch (timeRange) {
      case 'today':
        startDate = new Date(now.setHours(0, 0, 0, 0));
        break;
      case 'this_week':
        // Start of the week (Sunday)
        const day = now.getDay();
        startDate = new Date(now.setDate(now.getDate() - day));
        startDate.setHours(0, 0, 0, 0);
        break;
      case 'this_month':
        startDate = new Date(now.getFullYear(), now.getMonth(), 1);
        break;
      case 'last_30_days':
        startDate = new Date(now);
        startDate.setDate(startDate.getDate() - 30);
        break;
      case 'this_year':
        startDate = new Date(now.getFullYear(), 0, 1);
        break;
      case 'last_6_months':
        startDate = new Date(now);
        startDate.setMonth(startDate.getMonth() - 6);
        break;
      default:
        startDate = new Date(now.getFullYear(), now.getMonth(), 1);
    }
    
    return { startDate, endDate: new Date() };
  };
  
  const { startDate, endDate } = getDateRange();
  
  const handleTimeRangeChange = (e) => {
    setTimeRange(e.target.value);
  };
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justify="space-between" align="center" mb={6}>
          <Heading as="h1" size="lg">Dashboard</Heading>
          <Select
            value={timeRange}
            onChange={handleTimeRangeChange}
            width={{ base: "100%", md: "200px" }}
            size="sm"
          >
            <option value="today">Today</option>
            <option value="this_week">This Week</option>
            <option value="this_month">This Month</option>
            <option value="last_30_days">Last 30 Days</option>
            <option value="last_6_months">Last 6 Months</option>
            <option value="this_year">This Year</option>
          </Select>
        </Flex>
        
        {/* Summary Statistics */}
        <DashboardSummary timeRange={timeRange} />
        
        {/* Charts */}
        <Grid templateColumns={{ base: "1fr", lg: "1fr 1fr" }} gap={6} mb={6}>
          <RevenueChart startDate={startDate} endDate={endDate} />
          <OccupancyChart startDate={startDate} endDate={endDate} />
        </Grid>
        
        {/* Tables */}
        <Grid templateColumns={{ base: "1fr", lg: "1fr 1fr" }} gap={6}>
          <RecentBookings />
          <PopularRooms />
        </Grid>
      </Box>
    </DashboardLayout>
  );
};

export default Dashboard;
