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
  Text,
  Icon,
  Stack,
  Divider,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
  Button,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  useToast, // Add this import
} from '@chakra-ui/react';
import { FiUsers, FiCalendar, FiDollarSign, FiHome, FiChevronDown, FiDownload } from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import { RevenueChart } from '../../components/dashboard/RevenueChart';
import { OccupancyChart } from '../../components/dashboard/OccupancyChart';
import { PendingApprovalsTable } from '../../components/dashboard/PendingApprovalsTable';
import DashboardFilters from '../../components/dashboard/DashboardFilters';
import analyticsService from '../../services/analyticsService';

const Dashboard = () => {
  const [dateRange, setDateRange] = useState('30days');
  const [stats, setStats] = useState({
    totalBookings: 0,
    activeBookings: 0,
    occupancyRate: 0,
    totalRevenue: 0,
    revenueGrowth: 0,
    pendingApprovals: 0,
    tenantCount: 0,
    availableRooms: 0,
  });
  const [revenueData, setRevenueData] = useState([]);
  const [occupancyData, setOccupancyData] = useState([]);
  const [pendingApprovals, setPendingApprovals] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const toast = useToast(); // Add this line to define toast

  // Fetch dashboard data whenever date range changes
  useEffect(() => {
    fetchDashboardData();
  }, [dateRange]);

  const fetchDashboardData = async () => {
    setLoading(true);
    try {
      // Fetch general dashboard stats
      const dashboardStats = await analyticsService.getDashboardStats(dateRange);
      setStats({
        totalBookings: dashboardStats.bookings?.total || 0,
        activeBookings: dashboardStats.bookings?.active || 0,
        occupancyRate: dashboardStats.rooms?.occupancyRate || 0,
        totalRevenue: dashboardStats.revenue?.total || 0,
        revenueGrowth: dashboardStats.revenue?.growth || 0,
        pendingApprovals: dashboardStats.pendingApprovals?.total || 0,
        tenantCount: dashboardStats.tenants?.total || 0,
        availableRooms: dashboardStats.rooms?.available || 0,
      });

      // Fetch revenue data for chart
      const revenue = await analyticsService.getRevenueData(dateRange);
      setRevenueData(revenue.data || []);

      // Fetch occupancy data for chart
      const occupancy = await analyticsService.getOccupancyData(dateRange);
      setOccupancyData(occupancy.data || []);

      // Fetch pending approvals
      const approvals = await analyticsService.getPendingApprovals();
      setPendingApprovals(approvals.data || []);

      setError(null);
    } catch (err) {
      console.error("Failed to fetch dashboard stats:", err);
      setError("Failed to load dashboard data. Please try again later.");
    } finally {
      setLoading(false);
    }
  };

  const handleDateRangeChange = (newRange) => {
    setDateRange(newRange);
  };

  const handleExport = (format) => {
    analyticsService.exportDashboardData(dateRange, format)
      .then((response) => {
        // Create a download link
        const url = window.URL.createObjectURL(new Blob([response]));
        const link = document.createElement('a');
        link.href = url;
        link.setAttribute('download', `dashboard-report-${dateRange}.${format}`);
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
      })
      .catch((err) => {
        console.error("Failed to export dashboard data:", err);
        toast({
          title: "Export Failed",
          description: "Could not export dashboard data. Please try again.",
          status: "error",
          duration: 3000,
          isClosable: true,
        });
      });
  };

  if (loading && !revenueData.length) {
    return (
      <AdminLayout>
        <Flex justify="center" align="center" height="50vh">
          <Spinner size="xl" thickness="4px" color="blue.500" />
        </Flex>
      </AdminLayout>
    );
  }

  if (error && !revenueData.length) {
    return (
      <AdminLayout>
        <Alert status="error" mb={5}>
          <AlertIcon />
          {error}
        </Alert>
        <Button onClick={fetchDashboardData} colorScheme="blue">
          Retry
        </Button>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Flex justify="space-between" align="center" mb={6}>
        <Heading size="lg">Dashboard</Heading>
        
        <Menu>
          <MenuButton as={Button} rightIcon={<FiChevronDown />} size="sm">
            <Flex align="center">
              <Icon as={FiDownload} mr={2} />
              Export
            </Flex>
          </MenuButton>
          <MenuList>
            <MenuItem onClick={() => handleExport('pdf')}>
              Export as PDF
            </MenuItem>
            <MenuItem onClick={() => handleExport('excel')}>
              Export as Excel
            </MenuItem>
          </MenuList>
        </Menu>
      </Flex>
      
      {/* Filters */}
      <DashboardFilters 
        dateRange={dateRange} 
        onDateRangeChange={handleDateRangeChange} 
        onRefresh={fetchDashboardData}
      />
      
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
              <StatArrow type={stats.revenueGrowth >= 0 ? "increase" : "decrease"} />
              {Math.abs(stats.revenueGrowth)}%
            </>
          }
        />
      </SimpleGrid>
      
      {/* Charts Section */}
      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={8} mb={8}>
        <Box bg="white" p={5} shadow="sm" borderRadius="lg">
          <Heading size="md" mb={4}>Revenue Overview</Heading>
          <RevenueChart data={revenueData} />
        </Box>
        <Box bg="white" p={5} shadow="sm" borderRadius="lg">
          <Heading size="md" mb={4}>Occupancy Rate</Heading>
          <OccupancyChart occupancyRate={stats.occupancyRate} data={occupancyData} />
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
        <PendingApprovalsTable items={pendingApprovals} />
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
