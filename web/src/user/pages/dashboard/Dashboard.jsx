import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Heading,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow,
  StatGroup,
  Text,
  Icon,
  Stack,
  Divider,
  useColorModeValue,
} from '@chakra-ui/react';
import { FiUsers, FiCalendar, FiDollarSign, FiHome } from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import { RevenueChart } from '../../components/dashboard/RevenueChart';
import { OccupancyChart } from '../../components/dashboard/OccupancyChart';
import { PendingApprovalsTable } from '../../components/dashboard/PendingApprovalsTable';

const Dashboard = () => {
  const [stats, setStats] = useState({
    totalBookings: 0,
    activeBookings: 0,
    occupancyRate: 0,
    totalRevenue: 0,
    pendingApprovals: 0,
    tenantCount: 0,
    availableRooms: 0,
  });

  useEffect(() => {
    // Fetch dashboard statistics
    // This would be replaced with actual API calls
    const fetchStats = async () => {
      try {
        // Mock data for demonstration
        setStats({
          totalBookings: 156,
          activeBookings: 42,
          occupancyRate: 78,
          totalRevenue: 25600,
          revenueGrowth: 12.5,
          pendingApprovals: 7,
          tenantCount: 95,
          availableRooms: 23,
        });
      } catch (error) {
        console.error("Failed to fetch dashboard stats:", error);
      }
    };

    fetchStats();
  }, []);

  return (
    <AdminLayout>
      <Heading mb={5} size="lg">Dashboard</Heading>
      
      {/* Stats Cards */}
      <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={5} mb={8}>
        <StatCard 
          title="Total Tenants" 
          value={stats.tenantCount} 
          icon={FiUsers} 
          accentColor="blue.500" 
        />
        <StatCard 
          title="Active Bookings" 
          value={stats.activeBookings} 
          icon={FiCalendar} 
          accentColor="green.500"
        />
        <StatCard 
          title="Available Rooms" 
          value={stats.availableRooms} 
          icon={FiHome} 
          accentColor="purple.500" 
        />
        <StatCard 
          title="Total Revenue" 
          value={`Rp ${stats.totalRevenue.toLocaleString()}`} 
          icon={FiDollarSign} 
          accentColor="orange.500"
          helperText={
            <>
              <StatArrow type="increase" />
              {stats.revenueGrowth}%
            </>
          }
        />
      </SimpleGrid>
      
      {/* Charts Section */}
      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={8} mb={8}>
        <Box bg="white" p={5} shadow="sm" borderRadius="lg">
          <Heading size="md" mb={4}>Revenue Overview</Heading>
          <RevenueChart />
        </Box>
        <Box bg="white" p={5} shadow="sm" borderRadius="lg">
          <Heading size="md" mb={4}>Occupancy Rate</Heading>
          <OccupancyChart occupancyRate={stats.occupancyRate} />
        </Box>
      </SimpleGrid>
      
      {/* Pending Approvals */}
      <Box bg="white" p={5} shadow="sm" borderRadius="lg" mb={8}>
        <Flex justify="space-between" align="center" mb={4}>
          <Heading size="md">Pending Approvals</Heading>
          <Box 
            bg="red.100" 
            color="red.800" 
            px={3} 
            py={1} 
            borderRadius="full"
            fontSize="sm"
            fontWeight="bold"
          >
            {stats.pendingApprovals} awaiting action
          </Box>
        </Flex>
        <PendingApprovalsTable />
      </Box>
    </AdminLayout>
  );
};

// Stat Card Component
const StatCard = ({ title, value, icon, accentColor, helperText }) => {
  return (
    <Stat
      px={4}
      py={5}
      bg="white"
      shadow="sm"
      borderRadius="lg"
      borderLeft="4px solid"
      borderColor={accentColor}
    >
      <Flex justifyContent="space-between">
        <Box>
          <StatLabel fontWeight="medium" isTruncated>{title}</StatLabel>
          <StatNumber fontSize="2xl" fontWeight="bold">{value}</StatNumber>
          {helperText && <StatHelpText mb={0}>{helperText}</StatHelpText>}
        </Box>
        <Box my="auto" alignContent="center">
          <Icon as={icon} boxSize={8} color={accentColor} />
        </Box>
      </Flex>
    </Stat>
  );
};

export default Dashboard;
