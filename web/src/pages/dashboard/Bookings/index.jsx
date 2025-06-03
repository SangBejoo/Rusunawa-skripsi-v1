import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Flex,
  HStack,
  Text,
  Spinner,
  Alert,
  AlertIcon,
  InputGroup,
  InputLeftElement,
  Input,
  Select,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  useColorModeValue,
  useToast,
  Stack
} from '@chakra-ui/react';
import { FiCalendar, FiChevronDown, FiEye, FiFilter, FiSearch, FiPlus } from 'react-icons/fi'; // Added FiPlus
import { Link, useNavigate } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import bookingService from '../../../services/bookingService';
import { formatDate, formatCurrency, getStatusColor } from '../../../utils/formatters';
import { isValidBookingId, getBookingDetailUrl } from '../../../utils/bookingUtils'; // Import helpers

const BookingsList = () => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [filter, setFilter] = useState('all');
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  
  const navigate = useNavigate();
  const toast = useToast();
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    fetchBookings();
  }, [filter, page]);
  
  const fetchBookings = async () => {
    setLoading(true);
    setError(null); // Reset error state
    try {
      const filters = {}; // Correctly prepare filters object
      if (filter !== 'all') {
        filters.status = filter;
      }
      // Add other filters like searchQuery if implemented
      // if (searchQuery) filters.search = searchQuery; // Example

      // Pass the filters object as the third argument
      const response = await bookingService.getBookings(page, 10, filters);
      
      console.log('Admin Bookings/index.jsx: Bookings API response:', response);
      
      if (response && Array.isArray(response.bookings)) {
        response.bookings.forEach((b, index) => {
          console.log(`Admin Bookings/index.jsx: Booking item [${index}]:`, JSON.stringify(b, null, 2));
          if (b.bookingId === undefined) {
            console.warn(`Admin Bookings/index.jsx: Booking item [${index}] has undefined bookingId. Full object:`, b);
          }
        });
        setBookings(response.bookings);
        setTotalCount(response.total_count || response.bookings.length); // Use total_count or length
      } else {
        console.error("Admin Bookings/index.jsx: Invalid response from getBookings", response);
        setBookings([]);
        setTotalCount(0);
        setError("Failed to load bookings: Unexpected response format.");
      }
    } catch (error) {
      console.error('Admin Bookings/index.jsx: Failed to fetch bookings:', error);
      setError(error.message || 'Failed to load bookings. Please try again later.');
      setBookings([]); // Clear bookings on error
      setTotalCount(0); // Reset total count on error
    } finally {
      setLoading(false);
    }
  };
  
  const handleSearch = () => {
    setPage(1); 
    fetchBookings();
  };

  const handlePageChange = (newPage) => {
    if (newPage >= 1 && newPage <= Math.ceil(totalCount / 10)) { // 10 is the limit per page
      setPage(newPage);
      // fetchBookings will be called by the useEffect due to page change
    }
  };
  
  // Calculate total pages
  const totalPages = Math.ceil(totalCount / 10);
  
  // Pagination component
  const Pagination = () => (
    <HStack spacing={2} justifyContent="center" mt={6}>
      <Button 
        onClick={() => handlePageChange(1)} 
        disabled={page === 1 || totalCount === 0}
        size="sm"
      >
        First
      </Button>
      <Button 
        onClick={() => handlePageChange(page - 1)} 
        disabled={page === 1 || totalCount === 0}
        size="sm"
      >
        Previous
      </Button>
      
      <Text mx={2}>
        Page {page} of {Math.ceil(totalCount / 10) || 1}
      </Text>
      
      <Button 
        onClick={() => handlePageChange(page + 1)} 
        disabled={page >= Math.ceil(totalCount / 10) || totalCount === 0}
        size="sm"
      >
        Next
      </Button>
      <Button 
        onClick={() => handlePageChange(Math.ceil(totalCount / 10))} 
        disabled={page >= Math.ceil(totalCount / 10) || totalCount === 0}
        size="sm"
      >
        Last
      </Button>
    </HStack>
  );
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}> {/* Added Flex for heading and button */}
          <Heading as="h1" size="lg">
            Booking Management
          </Heading>
          {/* Optional: Add Create Booking Button if needed in this view */}
          {/* <Button as={Link} to="/admin/bookings/create" colorScheme="brand" leftIcon={<FiPlus />}>
            Create Booking
          </Button> */}
        </Flex>
        
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          justify="space-between" 
          align={{ base: 'stretch', md: 'center' }}
          mb={4}
          gap={4}
        >
          <InputGroup maxW={{ base: '100%', md: '300px' }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search bookings..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') handleSearch();
              }}
            />
          </InputGroup>
          
          <HStack>
            <Select 
              placeholder="Filter by status" 
              value={filter} 
              onChange={(e) => setFilter(e.target.value)}
              icon={<FiFilter />}
              w="200px"
            >
              <option value="all">All Bookings</option>
              <option value="pending">Pending</option>
              <option value="approved">Approved</option>
              <option value="completed">Completed</option>
              <option value="rejected">Rejected</option>
              <option value="cancelled">Cancelled</option>
            </Select>
          </HStack>
        </Flex>
        
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : bookings.length === 0 ? (
          <Box textAlign="center" py={10}>
            <Text fontSize="lg">No bookings found matching your criteria.</Text>
          </Box>
        ) : (
          <>
            <Box overflowX="auto" bg={bgColor} borderRadius="md" boxShadow="sm">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>ID</Th>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Check-in</Th>
                    <Th>Check-out</Th>
                    <Th>Status</Th>
                    <Th width="100px">Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {bookings.map(booking => (
                    <Tr key={booking.bookingId || booking.id}>{/* Use bookingId */}
                      <Td fontWeight="medium">#{booking.bookingId || booking.id}</Td>{/* Remove whitespace between cells */}
                      <Td>
                        {booking.tenant?.user?.fullName || booking.tenant?.name || 'Unknown'}
                        {booking.tenant?.user?.email && (
                          <Text fontSize="xs" color="gray.500">{booking.tenant.user.email}</Text>
                        )}
                      </Td>{/* Remove whitespace between cells */}
                      <Td>
                        {booking.room?.name || 'N/A'}
                      </Td>{/* Remove whitespace between cells */}
                      <Td>{formatDate(booking.startDate || booking.start_date)}</Td>{/* Remove whitespace between cells */}
                      <Td>{formatDate(booking.endDate || booking.end_date)}</Td>{/* Remove whitespace between cells */}
                      <Td>
                        <Badge colorScheme={getStatusColor(booking.status)}>
                          {booking.status}
                        </Badge>
                      </Td>{/* Remove whitespace between cells */}
                      <Td>
                        <Menu>
                          <MenuButton 
                            as={Button}
                            size="sm"
                            rightIcon={<FiChevronDown />}
                          >
                            Actions
                          </MenuButton>
                          <MenuList>
                            <MenuItem 
                              icon={<FiEye />}
                              onClick={() => {
                                console.log("Admin Bookings/index.jsx: View Details clicked for booking:", booking);
                                if (isValidBookingId(booking.bookingId || booking.id)) {
                                  navigate(getBookingDetailUrl(booking.bookingId || booking.id, true));
                                } else {
                                  toast({
                                    title: 'Invalid Booking ID',
                                    description: 'Cannot view details for this booking as its ID is invalid.',
                                    status: 'error',
                                    duration: 3000,
                                    isClosable: true,
                                  });
                                  console.error("Admin Bookings/index.jsx: Invalid ID for navigation", booking.bookingId || booking.id);
                                }
                              }}
                            >
                              View Details
                            </MenuItem>
                            {booking.status === 'pending' && (
                              <MenuItem 
                                icon={<FiCalendar />}
                                onClick={() => { // Similar safe navigation for "Process Booking"
                                  if (isValidBookingId(booking.bookingId || booking.id)) {
                                    navigate(getBookingDetailUrl(booking.bookingId || booking.id, true)); // Or to a specific processing route
                                  } else {
                                     toast({
                                      title: 'Invalid Booking ID',
                                      description: 'Cannot process this booking as its ID is invalid.',
                                      status: 'error',
                                      duration: 3000,
                                      isClosable: true,
                                    });
                                  }
                                }}
                              >
                                Process Booking
                              </MenuItem>
                            )}
                          </MenuList>
                        </Menu>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
            
            <Pagination />
          </>
        )}
      </Box>
    </DashboardLayout>
  );
};

export default BookingsList;
