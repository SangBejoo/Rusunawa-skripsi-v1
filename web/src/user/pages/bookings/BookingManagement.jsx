import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Text,
  Button,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Input,
  Select,
  InputGroup,
  InputLeftElement,
  HStack,
  VStack,
  IconButton,
  useDisclosure,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  useToast,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Grid,
  GridItem,
  Card,
  CardBody,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Avatar,
  Progress
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiEye,
  FiCheck,
  FiX,
  FiClock,
  FiMoreVertical,
  FiCalendar,
  FiUser,
  FiHome,
  FiDollarSign,
  FiAlertCircle,
  FiCheckCircle,
  FiFileText,
  FiUsers
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import bookingService from '../../services/bookingService';
import BookingDetailModal from '../../components/modals/BookingDetailModal';

const BookingManagement = () => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [selectedBooking, setSelectedBooking] = useState(null);
  const [stats, setStats] = useState({
    total: 0,
    pending: 0,
    approved: 0,
    rejected: 0,
    active: 0
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const toast = useToast();

  useEffect(() => {
    fetchBookings();
    fetchBookingStats();
  }, []);

  const fetchBookings = async () => {
    try {
      setLoading(true);
      const response = await bookingService.getAllBookings();
      setBookings(response.data || []);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch bookings',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const fetchBookingStats = async () => {
    try {
      const response = await bookingService.getBookingStats();
      setStats(response.data || {
        total: 0,
        pending: 0,
        approved: 0,
        rejected: 0,
        active: 0
      });
    } catch (error) {
      console.error('Failed to fetch booking stats:', error);
    }
  };

  const handleViewBooking = (booking) => {
    setSelectedBooking(booking);
    onDetailOpen();
  };

  const handleApproveBooking = async (bookingId) => {
    try {
      await bookingService.approveBooking(bookingId);
      toast({
        title: 'Success',
        description: 'Booking approved successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchBookings();
      fetchBookingStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to approve booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectBooking = async (bookingId, reason) => {
    try {
      await bookingService.rejectBooking(bookingId, { reason });
      toast({
        title: 'Success',
        description: 'Booking rejected successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchBookings();
      fetchBookingStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to reject booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const filteredBookings = bookings.filter(booking => {
    const matchesSearch = booking.tenant_name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         booking.room_number?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         booking.booking_id?.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = !statusFilter || booking.status === statusFilter;
    const matchesDate = !dateFilter || 
                       (dateFilter === 'today' && isToday(booking.created_at)) ||
                       (dateFilter === 'week' && isThisWeek(booking.created_at)) ||
                       (dateFilter === 'month' && isThisMonth(booking.created_at));
    
    return matchesSearch && matchesStatus && matchesDate;
  });

  const isToday = (date) => {
    const today = new Date();
    const bookingDate = new Date(date);
    return bookingDate.toDateString() === today.toDateString();
  };

  const isThisWeek = (date) => {
    const now = new Date();
    const weekAgo = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
    const bookingDate = new Date(date);
    return bookingDate >= weekAgo && bookingDate <= now;
  };

  const isThisMonth = (date) => {
    const now = new Date();
    const bookingDate = new Date(date);
    return bookingDate.getMonth() === now.getMonth() && 
           bookingDate.getFullYear() === now.getFullYear();
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'orange';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'active': return 'blue';
      case 'completed': return 'gray';
      case 'cancelled': return 'red';
      default: return 'gray';
    }
  };

  const getStatusIcon = (status) => {
    switch (status) {
      case 'pending': return <FiClock />;
      case 'approved': return <FiCheckCircle />;
      case 'rejected': return <FiX />;
      case 'active': return <FiUser />;
      case 'completed': return <FiCheck />;
      case 'cancelled': return <FiAlertCircle />;
      default: return <FiFileText />;
    }
  };

  const getProgressValue = (status) => {
    switch (status) {
      case 'pending': return 25;
      case 'approved': return 50;
      case 'active': return 75;
      case 'completed': return 100;
      default: return 0;
    }
  };

  const onBookingUpdated = () => {
    fetchBookings();
    fetchBookingStats();
  };

  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box p={6}>
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Booking Management</Text>
            <Text color="gray.600">Manage room bookings and applications</Text>
          </VStack>
        </Flex>

        {/* Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={6} mb={6}>
          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Total Bookings</StatLabel>
                <StatNumber>{stats.total}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiFileText />
                    <Text>All time bookings</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Pending Review</StatLabel>
                <StatNumber color="orange.500">{stats.pending}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiClock />
                    <Text>Awaiting approval</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Approved</StatLabel>
                <StatNumber color="green.500">{stats.approved}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiCheckCircle />
                    <Text>Ready to move in</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Active Tenants</StatLabel>
                <StatNumber color="blue.500">{stats.active}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiUsers />
                    <Text>Currently renting</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Rejected</StatLabel>
                <StatNumber color="red.500">{stats.rejected}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiX />
                    <Text>Application denied</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>
        </Grid>

        {/* Filters */}
        <Card mb={6}>
          <CardBody>
            <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
              <GridItem>
                <InputGroup>
                  <InputLeftElement pointerEvents="none">
                    <FiSearch color="gray.300" />
                  </InputLeftElement>
                  <Input
                    placeholder="Search by tenant, room, or booking ID..."
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                  />
                </InputGroup>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by status"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <option value="pending">Pending</option>
                  <option value="approved">Approved</option>
                  <option value="rejected">Rejected</option>
                  <option value="active">Active</option>
                  <option value="completed">Completed</option>
                  <option value="cancelled">Cancelled</option>
                </Select>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by date"
                  value={dateFilter}
                  onChange={(e) => setDateFilter(e.target.value)}
                >
                  <option value="today">Today</option>
                  <option value="week">This Week</option>
                  <option value="month">This Month</option>
                </Select>
              </GridItem>
            </Grid>
          </CardBody>
        </Card>

        {/* Booking Table */}
        <Card>
          <CardBody p={0}>
            {filteredBookings.length === 0 ? (
              <Center p={8}>
                <VStack>
                  <FiFileText size={48} color="gray.300" />
                  <Text fontSize="lg" color="gray.500">No bookings found</Text>
                  <Text color="gray.400">Try adjusting your search filters</Text>
                </VStack>
              </Center>
            ) : (
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead bg="gray.50">
                    <Tr>
                      <Th>Booking ID</Th>
                      <Th>Tenant</Th>
                      <Th>Room</Th>
                      <Th>Application Date</Th>
                      <Th>Move-in Date</Th>
                      <Th>Status</Th>
                      <Th>Progress</Th>
                      <Th>Monthly Rate</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredBookings.map((booking) => (
                      <Tr key={booking.id} _hover={{ bg: 'gray.50' }}>
                        <Td fontWeight="medium">{booking.booking_id}</Td>
                        <Td>
                          <HStack>
                            <Avatar 
                              size="sm" 
                              name={booking.tenant_name}
                              src={booking.tenant_photo}
                            />
                            <VStack align="start" spacing={0}>
                              <Text fontSize="sm" fontWeight="medium">
                                {booking.tenant_name}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {booking.tenant_email}
                              </Text>
                            </VStack>
                          </HStack>
                        </Td>
                        <Td>
                          <HStack>
                            <FiHome />
                            <Text>{booking.room_number}</Text>
                          </HStack>
                        </Td>
                        <Td>
                          <HStack>
                            <FiCalendar />
                            <Text>{new Date(booking.created_at).toLocaleDateString()}</Text>
                          </HStack>
                        </Td>
                        <Td>
                          {booking.move_in_date ? (
                            <HStack>
                              <FiCalendar />
                              <Text>{new Date(booking.move_in_date).toLocaleDateString()}</Text>
                            </HStack>
                          ) : (
                            <Text color="gray.500">TBD</Text>
                          )}
                        </Td>
                        <Td>
                          <Badge 
                            colorScheme={getStatusColor(booking.status)}
                            leftIcon={getStatusIcon(booking.status)}
                          >
                            {booking.status}
                          </Badge>
                        </Td>
                        <Td>
                          <VStack align="start" spacing={1}>
                            <Progress
                              value={getProgressValue(booking.status)}
                              colorScheme={getStatusColor(booking.status)}
                              size="sm"
                              w="80px"
                            />
                            <Text fontSize="xs" color="gray.500">
                              {getProgressValue(booking.status)}%
                            </Text>
                          </VStack>
                        </Td>
                        <Td>
                          <HStack>
                            <FiDollarSign />
                            <Text>${booking.monthly_rate?.toLocaleString()}</Text>
                          </HStack>
                        </Td>
                        <Td>
                          <Menu>
                            <MenuButton
                              as={IconButton}
                              icon={<FiMoreVertical />}
                              variant="ghost"
                              size="sm"
                            />
                            <MenuList>
                              <MenuItem 
                                icon={<FiEye />}
                                onClick={() => handleViewBooking(booking)}
                              >
                                View Details
                              </MenuItem>
                              {booking.status === 'pending' && (
                                <>
                                  <MenuItem 
                                    icon={<FiCheck />}
                                    color="green.500"
                                    onClick={() => handleApproveBooking(booking.id)}
                                  >
                                    Approve Booking
                                  </MenuItem>
                                  <MenuItem 
                                    icon={<FiX />}
                                    color="red.500"
                                    onClick={() => handleRejectBooking(booking.id, 'Admin decision')}
                                  >
                                    Reject Booking
                                  </MenuItem>
                                </>
                              )}
                            </MenuList>
                          </Menu>
                        </Td>
                      </Tr>
                    ))}
                  </Tbody>
                </Table>
              </Box>
            )}
          </CardBody>
        </Card>

        {/* Modal */}
        <BookingDetailModal
          isOpen={isDetailOpen}
          onClose={onDetailClose}
          booking={selectedBooking}
          onBookingUpdated={onBookingUpdated}
        />
      </Box>
    </AdminLayout>
  );
};

export default BookingManagement;
