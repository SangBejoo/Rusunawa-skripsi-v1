import React, { useEffect, useState } from 'react';
import {
  Box,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow,
  Flex,
  Icon,
  Text,
  Spinner,
  useColorModeValue,
  Card,
  CardBody
} from '@chakra-ui/react';
import { FiUsers, FiCalendar, FiDollarSign, FiHome } from 'react-icons/fi';
import analyticsService from '../../services/analyticsService';

const DashboardSummary = ({ timeRange = 'this_month' }) => {
  const [summaryData, setSummaryData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const cardBg = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchDashboardSummary = async () => {
      try {
        setLoading(true);
        const response = await analyticsService.getDashboardSummary(timeRange);
        setSummaryData(response);
        setError(null);
      } catch (err) {
        console.error('Error fetching dashboard summary:', err);
        setError('Failed to load dashboard summary data');
        
        // In development mode, use placeholder data
        if (process.env.NODE_ENV === 'development') {
          setSummaryData({
            total_revenue: 15000000,
            total_bookings: 24,
            active_tenants: 42,
            occupancy_rate: 78.5,
            pending_approvals: 5,
            revenue_change: 12.3,
            occupancy_change: 5.7,
            bookings_change: -2.1
          });
        }
      } finally {
        setLoading(false);
      }
    };
    
    fetchDashboardSummary();
  }, [timeRange]);
  
  if (loading) {
    return (
      <Flex justify="center" align="center" height="200px">
        <Spinner size="xl" color="brand.500" />
      </Flex>
    );
  }
  
  if (error && !summaryData) {
    return (
      <Box p={4} bg="red.50" color="red.500" borderRadius="md">
        <Text>{error}</Text>
      </Box>
    );
  }
  
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0
    }).format(amount);
  };
  
  // Safely get stats or default values
  const { 
    total_revenue = 0, 
    total_bookings = 0, 
    active_tenants = 0, 
    occupancy_rate = 0,
    revenue_change = 0,
    bookings_change = 0,
    occupancy_change = 0
  } = summaryData || {};
  
  return (
    <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
      {/* Revenue Card */}
      <Card bg={cardBg}>
        <CardBody>
          <Stat>
            <StatLabel>Total Revenue</StatLabel>
            <StatNumber>{formatCurrency(total_revenue)}</StatNumber>
            <StatHelpText>
              <Flex alignItems="center">
                <StatArrow type={revenue_change >= 0 ? 'increase' : 'decrease'} />
                <Text>{Math.abs(revenue_change || 0).toFixed(1)}%</Text>
              </Flex>
            </StatHelpText>
            <Icon as={FiDollarSign} boxSize={6} color="brand.500" mt={2} />
          </Stat>
        </CardBody>
      </Card>
      
      {/* Bookings Card */}
      <Card bg={cardBg}>
        <CardBody>
          <Stat>
            <StatLabel>Total Bookings</StatLabel>
            <StatNumber>{total_bookings}</StatNumber>
            <StatHelpText>
              <Flex alignItems="center">
                <StatArrow type={bookings_change >= 0 ? 'increase' : 'decrease'} />
                <Text>{Math.abs(bookings_change || 0).toFixed(1)}%</Text>
              </Flex>
            </StatHelpText>
            <Icon as={FiCalendar} boxSize={6} color="brand.500" mt={2} />
          </Stat>
        </CardBody>
      </Card>
      
      {/* Active Tenants Card */}
      <Card bg={cardBg}>
        <CardBody>
          <Stat>
            <StatLabel>Active Tenants</StatLabel>
            <StatNumber>{active_tenants}</StatNumber>
            <StatHelpText>Total registered users</StatHelpText>
            <Icon as={FiUsers} boxSize={6} color="brand.500" mt={2} />
          </Stat>
        </CardBody>
      </Card>
      
      {/* Occupancy Card */}
      <Card bg={cardBg}>
        <CardBody>
          <Stat>
            <StatLabel>Occupancy Rate</StatLabel>
            <StatNumber>{occupancy_rate.toFixed(1)}%</StatNumber>
            <StatHelpText>
              <Flex alignItems="center">
                <StatArrow type={occupancy_change >= 0 ? 'increase' : 'decrease'} />
                <Text>{Math.abs(occupancy_change || 0).toFixed(1)}%</Text>
              </Flex>
            </StatHelpText>
            <Icon as={FiHome} boxSize={6} color="brand.500" mt={2} />
          </Stat>
        </CardBody>
      </Card>
    </SimpleGrid>
  );
};

export default DashboardSummary;
