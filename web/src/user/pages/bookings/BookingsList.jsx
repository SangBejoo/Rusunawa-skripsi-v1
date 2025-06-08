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
  useDisclosure,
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

// Sample data for bookings
const sampleBookings = [
  {
    id: 1,
    tenant: { id: 101, name: 'John Doe' },
    room: { id: 201, name: 'Room 101' },
    checkIn: '2023-07-10',
    checkOut: '2023-08-10',
    totalAmount: 350000,
    status: 'pending',
    createdAt: '2023-07-05T10:30:00Z'
  },
  {
    id: 2,
    tenant: { id: 102, name: 'Jane Smith' },
    room: { id: 202, name: 'Room 203' },
    checkIn: '2023-07-12',
    checkOut: '2023-08-12',
    totalAmount: 350000,
    status: 'approved',
    createdAt: '2023-07-06T14:45:00Z'
  },
  {
    id: 3,
    tenant: { id: 103, name: 'Michael Brown' },
    room: { id: 203, name: 'VIP Suite' },
    checkIn: '2023-07-15',
    checkOut: '2023-07-20',
    totalAmount: 750000,
    status: 'completed',
    createdAt: '2023-07-08T09:20:00Z'
  },
  {
    id: 4,
    tenant: { id: 104, name: 'Robert Johnson' },
    room: { id: 204, name: 'Room 305' },
    checkIn: '2023-07-20',
    checkOut: '2023-08-20',
    totalAmount: 300000,
    status: 'cancelled',
    createdAt: '2023-07-10T11:15:00Z'
  },
  {
    id: 5,
    tenant: { id: 105, name: 'Sarah Williams' },
    room: { id: 205, name: 'Meeting Room A' },
    checkIn: '2023-07-25',
    checkOut: '2023-07-25',
    totalAmount: 500000,
    status: 'pending',
    createdAt: '2023-07-12T16:30:00Z'
  }
];

const BookingsList = () => {
  const [bookings, setBookings] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [loading, setLoading] = useState(true);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Fetch bookings (simulated)
  useEffect(() => {
    const fetchBookings = async () => {
      setLoading(true);
      try {
        // This would be an API call in a real application
        setTimeout(() => {
          setBookings(sampleBookings);
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error('Error fetching bookings:', error);
        toast({
          title: 'Error',
          description: 'Failed to load bookings',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };
    
    fetchBookings();
  }, [toast]);
  
  // Filter bookings based on search and filters
  const filteredBookings = bookings.filter(booking => {
    // Search text filter (tenant name, room name)
    const matchesSearch = 
      booking.tenant.name.toLowerCase().includes(searchText.toLowerCase()) ||
      booking.room.name.toLowerCase().includes(searchText.toLowerCase());
    
    // Status filter
    const matchesStatus = statusFilter ? booking.status === statusFilter : true;
    
    return matchesSearch && matchesStatus;
  });
  
  const handleViewBooking = (id) => {
    navigate(`/admin/bookings/${id}`);
  };
  
  const handleApproveBooking = (id) => {
    // This would call an API to approve the booking
    const updatedBookings = bookings.map(booking => 
      booking.id === id ? { ...booking, status: 'approved' } : booking
    );
    setBookings(updatedBookings);
    
    toast({
      title: 'Booking approved',
      description: `Booking #${id} has been approved.`,
      status: 'success',
      duration: 3000,
      isClosable: true,
    });
  };
  
  const handleRejectBooking = (id) => {
    // This would call an API to reject the booking
    const updatedBookings = bookings.map(booking => 
      booking.id === id ? { ...booking, status: 'cancelled' } : booking
    );
    setBookings(updatedBookings);
    
    toast({
      title: 'Booking rejected',
      description: `Booking #${id} has been rejected.`,
      status: 'error',
      duration: 3000,
      isClosable: true,
    });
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
            // leftIcon={<FiFilter />}
          >
            <option value="pending">Pending</option>
            <option value="approved">Approved</option>
            <option value="completed">Completed</option>
            <option value="cancelled">Cancelled</option>
          </Select>
        </Flex>
        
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
                    Loading bookings...
                  </Td>
                </Tr>
              ) : filteredBookings.length > 0 ? (
                filteredBookings.map(booking => (
                  <Tr key={booking.id}>
                    <Td>#{booking.id}</Td>
                    <Td>{booking.tenant.name}</Td>
                    <Td>{booking.room.name}</Td>
                    <Td>
                      <Text>{format(new Date(booking.checkIn), 'MMM d, yyyy')}</Text>
                      <Text fontSize="sm" color="gray.500">
                        to {format(new Date(booking.checkOut), 'MMM d, yyyy')}
                      </Text>
                    </Td>
                    <Td>Rp {booking.totalAmount.toLocaleString()}</Td>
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
                    <Td>{format(new Date(booking.createdAt), 'MMM d, yyyy')}</Td>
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
                    No bookings found matching the filters.
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
      </Box>
    </AdminLayout>
  );
};

export default BookingsList;
