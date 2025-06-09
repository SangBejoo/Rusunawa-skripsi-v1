import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Text,
  Heading,
  Flex,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  Input,
  InputGroup,
  InputLeftElement,
  Select,
  HStack,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { 
  FiSearch, 
  FiMoreVertical, 
  FiEye, 
  FiCheck, 
  FiX,
  FiFilter 
} from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import bookingService from '../../services/bookingService';
import { Pagination } from '../../components/common/Pagination';

const BookingsList = () => {
  const [bookings, setBookings] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Fetch bookings from API
  useEffect(() => {
    const fetchBookings = async () => {
      setLoading(true);
      try {
        const params = {
          page: currentPage,
          limit: 10,
          status: statusFilter || undefined,
          search: searchText || undefined
        };
        
        const response = await bookingService.getBookings(params);
        setBookings(response.data || []);
        setTotalPages(response.metadata?.totalPages || 1);
        setError(null);
      } catch (error) {
        console.error('Error fetching bookings:', error);
        setError(error.message || 'Failed to load bookings');
        toast({
          title: 'Error',
          description: 'Failed to load bookings',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      } finally {
        setLoading(false);
      }
    };
    
    fetchBookings();
  }, [toast, currentPage, statusFilter, searchText]);
  
  const handleViewBooking = (id) => {
    navigate(`/admin/bookings/${id}`);
  };
  
  const handleApproveBooking = async (id) => {
    try {
      await bookingService.updateBookingStatus(id, 'approved');
      
      // Update local state
      setBookings(prevBookings => 
        prevBookings.map(booking => 
          booking.id === id ? { ...booking, status: 'approved' } : booking
        )
      );
      
      toast({
        title: 'Booking approved',
        description: `Booking #${id} has been approved.`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Error approving booking:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to approve booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  const handleRejectBooking = async (id) => {
    try {
      await bookingService.updateBookingStatus(id, 'cancelled');
      
      // Update local state
      setBookings(prevBookings => 
        prevBookings.map(booking => 
          booking.id === id ? { ...booking, status: 'cancelled' } : booking
        )
      );
      
      toast({
        title: 'Booking rejected',
        description: `Booking #${id} has been rejected.`,
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Error rejecting booking:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to reject booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending':
        return 'yellow';
      case 'approved':
        return 'green';
      case 'completed':
        return 'blue';
      case 'cancelled':
        return 'red';
      default:
        return 'gray';
    }
  };
  
  return (
    <AdminLayout>
      <Box>
        <Heading mb={5} size="lg">Booking Management</Heading>
        
        {/* Filters */}
        <Flex 
          direction={{ base: "column", md: "row" }} 
          mb={6} 
          gap={4} 
          justify="space-between"
        >
          <InputGroup maxW={{ md: "320px" }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input
              placeholder="Search tenant or room"
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              bg="white"
            />
          </InputGroup>
          
          <Select
            bg="white"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            placeholder="All Statuses"
            maxW={{ md: "200px" }}
          >
            <option value="pending">Pending</option>
            <option value="approved">Approved</option>
            <option value="completed">Completed</option>
            <option value="cancelled">Cancelled</option>
          </Select>
        </Flex>
        
        {error && (
          <Alert status="error" mb={5}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        {/* Bookings Table */}
        <Box 
          bg="white" 
          shadow="sm" 
          borderRadius="lg"
          overflowX="auto"
        >
          <Table variant="simple">
            <Thead bg="gray.50">
              <Tr>
                <Th>ID</Th>
                <Th>Tenant</Th>
                <Th>Room</Th>
                <Th>Check In/Out</Th>
                <Th>Amount</Th>
                <Th>Status</Th>
                <Th>Created At</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={8} textAlign="center" py={4}>
                    <Spinner size="md" color="blue.500" />
                    <Text mt={2}>Loading bookings...</Text>
                  </Td>
                </Tr>
              ) : bookings.length > 0 ? (
                bookings.map(booking => (
                  <Tr key={booking.id}>
                    <Td>#{booking.id}</Td>
                    <Td>{booking.tenant?.name}</Td>
                    <Td>{booking.room?.name}</Td>
                    <Td>
                      <Text>{format(new Date(booking.checkIn || booking.checkInDate), 'MMM d, yyyy')}</Text>
                      <Text fontSize="sm" color="gray.500">
                        to {format(new Date(booking.checkOut || booking.checkOutDate), 'MMM d, yyyy')}
                      </Text>
                    </Td>
                    <Td>Rp {booking.totalAmount?.toLocaleString()}</Td>
                    <Td>
                      <Badge 
                        colorScheme={getStatusColor(booking.status)} 
                        borderRadius="full"
                        px={2}
                        py={1}
                      >
                        {booking.status.charAt(0).toUpperCase() + booking.status.slice(1)}
                      </Badge>
                    </Td>
                    <Td>{booking.createdAt ? format(new Date(booking.createdAt), 'MMM d, yyyy') : '-'}</Td>
                    <Td>
                      <Menu>
                        <MenuButton
                          as={IconButton}
                          icon={<FiMoreVertical />}
                          variant="ghost"
                          size="sm"
                        />
                        <MenuList>
                          <MenuItem icon={<FiEye />} onClick={() => handleViewBooking(booking.id)}>
                            View Details
                          </MenuItem>
                          
                          {booking.status === 'pending' && (
                            <>
                              <MenuItem 
                                icon={<FiCheck />} 
                                color="green.500" 
                                onClick={() => handleApproveBooking(booking.id)}
                              >
                                Approve
                              </MenuItem>
                              <MenuItem 
                                icon={<FiX />} 
                                color="red.500" 
                                onClick={() => handleRejectBooking(booking.id)}
                              >
                                Reject
                              </MenuItem>
                            </>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              ) : (
                <Tr>
                  <Td colSpan={8} textAlign="center" py={4}>
                    <Text>No bookings found matching the filters.</Text>
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        {totalPages > 1 && (
          <Flex justify="center" mt={4}>
            <Pagination
              currentPage={currentPage}
              totalPages={totalPages}
              onPageChange={setCurrentPage}
            />
          </Flex>
        )}
      </Box>
    </AdminLayout>
  );
};

export default BookingsList;
