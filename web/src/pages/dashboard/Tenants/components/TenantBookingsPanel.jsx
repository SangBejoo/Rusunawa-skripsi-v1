import React, { useState, useEffect } from 'react';
import {
  Box,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Button,
  HStack,
  Flex,
  Spinner,
  Alert,
  AlertIcon,
  Text,
  useToast,
  Tabs,
  TabList,
  Tab,
  useColorModeValue,
  ButtonGroup,
  IconButton,
  Tooltip,
  Select
} from '@chakra-ui/react';
import { ViewIcon, ChevronLeftIcon, ChevronRightIcon } from '@chakra-ui/icons';
import { useNavigate } from 'react-router-dom';
import tenantService from '../../../../services/tenantService';
import { formatDate, formatCurrency } from '../../../../utils/formatters';

const TenantBookingsPanel = ({ tenantId }) => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(5);
  const [totalCount, setTotalCount] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'approved', 'completed', 'cancelled'];
    useEffect(() => {
    // Check if tenantId is valid before making API call
    if (!tenantId) {
      console.error('TenantBookingsPanel: Invalid tenant ID', tenantId);
      setError('Cannot load bookings: Invalid tenant ID');
      setLoading(false);
      return;
    }
    fetchBookings();
  }, [tenantId, tabIndex, page, limit]);
  
  const fetchBookings = async () => {
    try {
      setLoading(true);
      const status = statusFilters[tabIndex];
      console.log('Fetching bookings for tenant ID:', tenantId, 'with status:', status);
      const response = await tenantService.getTenantBookings(tenantId, page, limit, status);
      setBookings(response.bookings || []);
      setTotalCount(response.total_count || response.bookings?.length || 0);
      setTotalPages(Math.ceil((response.total_count || response.bookings?.length || 0) / limit));
      setError(null);
    } catch (error) {
      console.error('Failed to fetch bookings:', error);
      setError('Failed to load tenant bookings. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const handleLimitChange = (newLimit) => {
    setLimit(Number(newLimit));
    setPage(1); // Reset to first page when changing items per page
  };
  
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'completed': return 'blue';
      case 'cancelled': return 'red';
      default: return 'gray';
    }
  };
  
  const handleViewBooking = (bookingId) => {
    navigate(`/admin/bookings/${bookingId}`);
  };
  
  if (loading) {
    return (
      <Box textAlign="center" py={6}>
        <Spinner size="xl" />
      </Box>
    );
  }
  
  if (error) {
    return (
      <Alert status="error" borderRadius="md">
        <AlertIcon />
        {error}
      </Alert>
    );
  }
  
  return (
    <Box>
      <Tabs 
        colorScheme="brand" 
        index={tabIndex} 
        onChange={(index) => setTabIndex(index)}
        mb={4}
      >
        <TabList>
          <Tab>All</Tab>
          <Tab>Pending</Tab>
          <Tab>Approved</Tab>
          <Tab>Completed</Tab>
          <Tab>Cancelled</Tab>
        </TabList>
      </Tabs>
      
      {bookings.length === 0 ? (
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          No {statusFilters[tabIndex] ? statusFilters[tabIndex] : ''} bookings found for this tenant.
        </Alert>
      ) : (
        <Box overflowX="auto">
          <Table variant="simple">
            <Thead>
              <Tr>
                <Th>Booking ID</Th>
                <Th>Room</Th>
                <Th>Period</Th>
                <Th>Amount</Th>
                <Th>Status</Th>
                <Th>Action</Th>
              </Tr>
            </Thead>
            <Tbody>
              {bookings.map(booking => (
                <Tr key={booking.id}>
                  <Td fontWeight="medium">#{booking.id}</Td>
                  <Td>{booking.room?.name || 'N/A'}</Td>
                  <Td>
                    {formatDate(booking.start_date)} - {formatDate(booking.end_date)}
                  </Td>
                  <Td>{formatCurrency(booking.total_amount)}</Td>
                  <Td>
                    <Badge colorScheme={getStatusColor(booking.status)}>
                      {booking.status.charAt(0).toUpperCase() + booking.status.slice(1)}
                    </Badge>
                  </Td>
                  <Td>
                    <Button
                      size="sm"
                      leftIcon={<ViewIcon />}
                      onClick={() => handleViewBooking(booking.id)}
                    >
                      View
                    </Button>
                  </Td>
                </Tr>
              ))}            </Tbody>
          </Table>
          
          {/* Pagination */}
          {bookings.length > 0 && (
            <Flex justifyContent="space-between" alignItems="center" mt={4} flexWrap="wrap" gap={2}>
              <HStack>
                <Text fontSize="sm">
                  Showing {Math.min(limit, bookings.length)} of {totalCount} bookings
                </Text>
                <Select 
                  size="sm" 
                  value={limit} 
                  onChange={(e) => handleLimitChange(e.target.value)}
                  w="70px"
                  ml={2}
                >
                  <option value={5}>5</option>
                  <option value={10}>10</option>
                  <option value={20}>20</option>
                </Select>
              </HStack>
              
              <ButtonGroup variant="outline" size="sm" spacing="2">
                <IconButton
                  icon={<ChevronLeftIcon />}
                  onClick={() => handlePageChange(page - 1)}
                  isDisabled={page <= 1}
                  aria-label="Previous Page"
                />
                
                {totalPages <= 5 ? (
                  // Show all pages if total pages are 5 or less
                  [...Array(totalPages)].map((_, i) => (
                    <Button
                      key={i}
                      onClick={() => handlePageChange(i + 1)}
                      colorScheme={page === i + 1 ? 'brand' : undefined}
                      variant={page === i + 1 ? 'solid' : 'outline'}
                      size="sm"
                    >
                      {i + 1}
                    </Button>
                  ))
                ) : (
                  // Show limited pages with ellipsis for large page counts
                  <>
                    <Button
                      onClick={() => handlePageChange(1)}
                      colorScheme={page === 1 ? 'brand' : undefined}
                      variant={page === 1 ? 'solid' : 'outline'}
                      size="sm"
                    >
                      1
                    </Button>
                    
                    {page > 3 && <Text>...</Text>}
                    
                    {page > 2 && (
                      <Button
                        onClick={() => handlePageChange(page - 1)}
                        size="sm"
                      >
                        {page - 1}
                      </Button>
                    )}
                    
                    {page !== 1 && page !== totalPages && (
                      <Button
                        colorScheme="brand"
                        size="sm"
                      >
                        {page}
                      </Button>
                    )}
                    
                    {page < totalPages - 1 && (
                      <Button
                        onClick={() => handlePageChange(page + 1)}
                        size="sm"
                      >
                        {page + 1}
                      </Button>
                    )}
                    
                    {page < totalPages - 2 && <Text>...</Text>}
                    
                    <Button
                      onClick={() => handlePageChange(totalPages)}
                      colorScheme={page === totalPages ? 'brand' : undefined}
                      variant={page === totalPages ? 'solid' : 'outline'}
                      size="sm"
                    >
                      {totalPages}
                    </Button>
                  </>
                )}
                
                <IconButton
                  icon={<ChevronRightIcon />}
                  onClick={() => handlePageChange(page + 1)}
                  isDisabled={page >= totalPages}
                  aria-label="Next Page"
                />
              </ButtonGroup>
            </Flex>
          )}
        </Box>
      )}
    </Box>
  );
};

export default TenantBookingsPanel;
