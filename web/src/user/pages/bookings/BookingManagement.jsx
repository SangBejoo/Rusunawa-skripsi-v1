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
  Progress,
  RangeSlider,
  RangeSliderTrack,
  RangeSliderFilledTrack,
  RangeSliderThumb,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  Tooltip,
  Tag,
  TagLabel,
  TagLeftIcon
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
  FiUsers,
  FiMapPin,
  FiTrendingUp,
  FiTrendingDown,
  FiTarget,
  FiNavigation
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import bookingService from '../../services/bookingService';
import BookingDetailModal from '../../components/modals/BookingDetailModal';

const BookingManagement = () => {
  // ===================================================================
  // STATE MANAGEMENT
  // ===================================================================
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [distanceFilter, setDistanceFilter] = useState('all'); // New distance filter
  const [distanceRange, setDistanceRange] = useState([0, 50]); // Distance range in km
  const [sortBy, setSortBy] = useState('createdAt'); // New sorting state
  const [sortOrder, setSortOrder] = useState('desc'); // New sort order
  const [selectedBooking, setSelectedBooking] = useState(null);
  const [stats, setStats] = useState({
    total: 0,
    pending: 0,
    approved: 0,
    rejected: 0,
    active: 0,
    averageDistance: 0, // New distance stat
    closeProximity: 0, // Tenants within 5km
    mediumProximity: 0, // Tenants 5-15km
    farProximity: 0 // Tenants >15km
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const toast = useToast();

  // ===================================================================
  // LIFECYCLE & DATA FETCHING
  // ===================================================================
  useEffect(() => {
    // Only fetch bookings initially, we'll fetch stats after bookings are loaded
    fetchBookings();
  }, []);

  const fetchBookings = async () => {
    try {
      setLoading(true);
      const response = await bookingService.getBookings();
      const fetchedBookings = response.bookings || [];
      setBookings(fetchedBookings);
      
      // Now that we have bookings data, calculate stats
      fetchBookingStats(fetchedBookings);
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

  const fetchBookingStats = async (bookingsData = []) => {
    try {
      // Get general booking stats from API
      const response = await bookingService.getBookingStats();
      const baseStats = response.data || {
        total: 0,
        pending: 0,
        approved: 0,
        rejected: 0,
        active: 0
      };

      // Use the bookings data passed in (or fall back to state if not provided)
      const bookingsToUse = bookingsData.length > 0 ? bookingsData : bookings;
      
      // Calculate distance-based stats from bookings
      const distanceStats = bookingsToUse.reduce((acc, booking) => {
        // Make sure distance is a number to avoid NaN issues
        const distance = booking.tenant?.distanceToCampus ? parseFloat(booking.tenant.distanceToCampus) : 0;
        
        acc.totalDistance += distance;
        
        if (distance <= 5) acc.closeProximity++;
        else if (distance <= 15) acc.mediumProximity++;
        else acc.farProximity++;
        
        return acc;
      }, { totalDistance: 0, closeProximity: 0, mediumProximity: 0, farProximity: 0 });

      // Log the distance stats for debugging
      console.log('Distance stats calculated:', distanceStats);
      console.log('Total bookings with distance data:', bookingsToUse.length);

      setStats({
        ...baseStats,
        averageDistance: bookingsToUse.length > 0 ? (distanceStats.totalDistance / bookingsToUse.length) : 0,
        closeProximity: distanceStats.closeProximity,
        mediumProximity: distanceStats.mediumProximity,
        farProximity: distanceStats.farProximity
      });
    } catch (error) {
      console.error('Failed to fetch booking stats:', error);
      setStats({
        total: 0,
        pending: 0,
        approved: 0,
        rejected: 0,
        active: 0,
        averageDistance: 0,
        closeProximity: 0,
        mediumProximity: 0,
        farProximity: 0
      });
    }
  };

  // ===================================================================
  // EVENT HANDLERS
  // ===================================================================
  const handleViewBooking = (booking) => {
    setSelectedBooking(booking);
    onDetailOpen();
  };

  const handleApproveBooking = async (bookingId) => {
    try {
      // Get current user ID from auth context or localStorage
      const currentUser = JSON.parse(localStorage.getItem('user') || '{}');
      const approverId = currentUser.userId || currentUser.user_id || 1; // fallback to 1 if not found
      
      await bookingService.approveBooking(bookingId, approverId, 'Booking approved by admin');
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
        description: error.message || 'Failed to approve booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectBooking = async (bookingId, reason = 'Admin decision') => {
    try {
      // Get current user ID from auth context or localStorage
      const currentUser = JSON.parse(localStorage.getItem('user') || '{}');
      const approverId = currentUser.userId || currentUser.user_id || 1; // fallback to 1 if not found
      
      await bookingService.rejectBooking(bookingId, approverId, reason);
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
        description: error.message || 'Failed to reject booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const onBookingUpdated = () => {
    fetchBookings();
    fetchBookingStats();
  };

  // ===================================================================
  // UTILITY FUNCTIONS
  // ===================================================================
  const getDistanceColor = (distance) => {
    if (distance > 15) return 'green';     // Far distances are now high priority (green)
    if (distance > 5) return 'yellow';     // Medium distances are medium priority
    return 'red';                          // Close distances are lowest priority (red)
  };

  const getDistancePriority = (distance) => {
    if (distance > 15) return 'high';      // Far distances are high priority
    if (distance > 5) return 'medium';     // Medium distances are medium priority
    return 'low';                          // Close distances are low priority
  };

  const getDistanceLabel = (distance) => {
    if (distance > 15) return 'Far (High Priority)';
    if (distance > 5) return 'Medium (Medium Priority)';
    return 'Close (Low Priority)';
  };

  const filteredBookings = bookings
    .filter(booking => {
      const matchesSearch = booking.tenant?.user?.fullName?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                           booking.room?.name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                           booking.bookingId?.toString().includes(searchTerm.toLowerCase());
      const matchesStatus = !statusFilter || booking.status === statusFilter;
      const matchesDate = !dateFilter || 
                         (dateFilter === 'today' && isToday(booking.createdAt)) ||
                         (dateFilter === 'week' && isThisWeek(booking.createdAt)) ||
                         (dateFilter === 'month' && isThisMonth(booking.createdAt));
      
      // Distance filtering
      const distance = booking.tenant?.distanceToCampus || 0;
      const matchesDistanceFilter = distanceFilter === 'all' ||
                                   (distanceFilter === 'close' && distance <= 5) ||
                                   (distanceFilter === 'medium' && distance > 5 && distance <= 15) ||
                                   (distanceFilter === 'far' && distance > 15);
      
      const matchesDistanceRange = distance >= distanceRange[0] && distance <= distanceRange[1];
      
      return matchesSearch && matchesStatus && matchesDate && matchesDistanceFilter && matchesDistanceRange;
    })
    .sort((a, b) => {
      let aValue, bValue;
      
      switch (sortBy) {
        case 'distance':
          aValue = a.tenant?.distanceToCampus || 0;
          bValue = b.tenant?.distanceToCampus || 0;
          break;
        case 'tenantName':
          aValue = a.tenant?.user?.fullName || '';
          bValue = b.tenant?.user?.fullName || '';
          break;
        case 'amount':
          aValue = a.totalAmount || 0;
          bValue = b.totalAmount || 0;
          break;
        case 'createdAt':
        default:
          aValue = new Date(a.createdAt);
          bValue = new Date(b.createdAt);
          break;
      }
      
      if (sortOrder === 'asc') {
        return aValue > bValue ? 1 : -1;
      } else {
        return aValue < bValue ? 1 : -1;
      }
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
    const statusColors = {
      pending: 'orange',
      approved: 'green',
      rejected: 'red',
      active: 'blue',
      completed: 'gray',
      cancelled: 'red'
    };
    return statusColors[status] || 'gray';
  };

  const getStatusIcon = (status) => {
    const statusIcons = {
      pending: <FiClock />,
      approved: <FiCheckCircle />,
      rejected: <FiX />,
      active: <FiUser />,
      completed: <FiCheck />,
      cancelled: <FiAlertCircle />
    };
    return statusIcons[status] || <FiFileText />;
  };

  const getProgressValue = (status) => {
    const progressValues = {
      pending: 25,
      approved: 50,
      active: 75,
      completed: 100
    };
    return progressValues[status] || 0;
  };

  // ===================================================================
  // RENDER CONDITIONS
  // ===================================================================
  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  // ===================================================================
  // MAIN RENDER
  // ===================================================================
  return (
    <AdminLayout>
      <Box p={6}>
        {/* Header Section */}
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Booking Management</Text>
            <Text color="gray.600">Manage room bookings with distance-based qualification</Text>
          </VStack>
        </Flex>

        {/* Enhanced Statistics Cards with Distance */}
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
                <StatLabel>Average Distance</StatLabel>
                <StatNumber color="blue.500">{stats.averageDistance.toFixed(1)} km</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiMapPin />
                    <Text>To campus</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Close Proximity</StatLabel>
                <StatNumber color="red.500">{stats.closeProximity}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiTarget />
                    <Text>≤ 5km from campus (Low priority)</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Medium Range</StatLabel>
                <StatNumber color="yellow.500">{stats.mediumProximity}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiNavigation />
                    <Text>5-15km range (Medium priority)</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Far Distance</StatLabel>
                <StatNumber color="green.500">{stats.farProximity}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiTrendingUp />
                    <Text>> 15km from campus (High priority)</Text>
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
        </Grid>

        {/* Enhanced Filters Section with Distance Controls */}
        <Card mb={6}>
          <CardBody>
            <VStack spacing={4} align="stretch">
              <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={4}>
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
                    placeholder="Filter by distance"
                    value={distanceFilter}
                    onChange={(e) => setDistanceFilter(e.target.value)}
                  >
                    <option value="all">All Distances</option>
                    <option value="close">Close (≤ 5km)</option>
                    <option value="medium">Medium (5-15km)</option>
                    <option value="far">Far (> 15km)</option>
                  </Select>
                </GridItem>

                <GridItem>
                  <Select
                    placeholder="Sort by"
                    value={sortBy}
                    onChange={(e) => setSortBy(e.target.value)}
                  >
                    <option value="createdAt">Application Date</option>
                    <option value="distance">Distance to Campus</option>
                    <option value="tenantName">Tenant Name</option>
                    <option value="amount">Total Amount</option>
                  </Select>
                </GridItem>

                <GridItem>
                  <Select
                    value={sortOrder}
                    onChange={(e) => setSortOrder(e.target.value)}
                  >
                    <option value="asc">Ascending</option>
                    <option value="desc">Descending</option>
                  </Select>
                </GridItem>
              </Grid>

              {/* Distance Range Slider */}
              <Box>
                <Text fontSize="sm" fontWeight="medium" mb={2}>
                  Distance Range: {distanceRange[0]}km - {distanceRange[1]}km
                </Text>
                <RangeSlider
                  aria-label={['min', 'max']}
                  value={distanceRange}
                  onChange={setDistanceRange}
                  min={0}
                  max={50}
                  step={1}
                >
                  <RangeSliderTrack>
                    <RangeSliderFilledTrack />
                  </RangeSliderTrack>
                  <RangeSliderThumb index={0} />
                  <RangeSliderThumb index={1} />
                </RangeSlider>
                <HStack justify="space-between" mt={1}>
                  <Text fontSize="xs" color="gray.500">0km</Text>
                  <Text fontSize="xs" color="gray.500">50km</Text>
                </HStack>
              </Box>
            </VStack>
          </CardBody>
        </Card>

        {/* Enhanced Booking Table with Distance Information */}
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
                      <Th>Distance to Campus</Th>
                      <Th>Room</Th>
                      <Th>Application Date</Th>
                      <Th>Move-in Date</Th>
                      <Th>Status</Th>
                      <Th>Priority</Th>
                      <Th>Total Amount</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredBookings.map((booking) => {
                      const distance = booking.tenant?.distanceToCampus || 0;
                      const priority = getDistancePriority(distance);
                      
                      return (
                        <Tr key={booking.bookingId} _hover={{ bg: 'gray.50' }}>
                          <Td fontWeight="medium">BOOK-{booking.bookingId}</Td>
                          <Td>
                            <HStack>
                              <Avatar 
                                size="sm" 
                                name={booking.tenant?.user?.fullName}
                                src={booking.tenant?.photo}
                              />
                              <VStack align="start" spacing={0}>
                                <Text fontSize="sm" fontWeight="medium">
                                  {booking.tenant?.user?.fullName}
                                </Text>
                                <Text fontSize="xs" color="gray.500">
                                  {booking.tenant?.user?.email}
                                </Text>
                                <Text fontSize="xs" color="gray.500">
                                  NIM: {booking.tenant?.nim}
                                </Text>
                              </VStack>
                            </HStack>
                          </Td>
                          <Td>
                            <VStack align="start" spacing={1}>
                              <HStack>
                                <FiMapPin />
                                <Text fontWeight="medium">{distance.toFixed(1)} km</Text>
                              </HStack>
                              <Badge 
                                colorScheme={getDistanceColor(distance)}
                                size="sm"
                              >
                                {getDistanceLabel(distance)}
                              </Badge>
                            </VStack>
                          </Td>
                          <Td>
                            <HStack>
                              <FiHome />
                              <Text>{booking.room?.name}</Text>
                            </HStack>
                          </Td>
                          <Td>
                            <HStack>
                              <FiCalendar />
                              <Text>{new Date(booking.createdAt).toLocaleDateString()}</Text>
                            </HStack>
                          </Td>
                          <Td>
                            <HStack>
                              {booking.checkInDate ? (
                                <>
                                  <FiCalendar />
                                  <Text>{new Date(booking.checkInDate).toLocaleDateString()}</Text>
                                </>
                              ) : (
                                <Text color="gray.500">TBD</Text>
                              )}
                            </HStack>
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
                            <Tooltip label={`Distance: ${distance.toFixed(1)}km - ${getDistanceLabel(distance)} Priority`}>
                              <Tag 
                                colorScheme={priority === 'high' ? 'green' : priority === 'medium' ? 'yellow' : 'red'}
                                size="sm"
                              >
                                <TagLeftIcon 
                                  as={priority === 'high' ? FiTrendingUp : priority === 'medium' ? FiTarget : FiTrendingDown} 
                                />
                                <TagLabel>{priority.toUpperCase()}</TagLabel>
                              </Tag>
                            </Tooltip>
                          </Td>
                          <Td>
                            <HStack>
                              <FiDollarSign />
                              <Text>Rp {booking.totalAmount?.toLocaleString()}</Text>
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
                                      onClick={() => handleApproveBooking(booking.bookingId)}
                                    >
                                      Approve Booking
                                    </MenuItem>
                                    <MenuItem 
                                      icon={<FiX />}
                                      color="red.500"
                                      onClick={() => handleRejectBooking(booking.bookingId, 'Admin decision')}
                                    >
                                      Reject Booking
                                    </MenuItem>
                                  </>
                                )}
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      );
                    })}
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
