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
import { Pagination } from '../../components/common/Pagination';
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
import issueService from '../../services/issueService';
import BookingDetailModal from '../../components/modals/BookingDetailModal';
import { handleApiCall } from '../../utils/errorHandler';
import { useAuth } from '../../context/authContext';
import { canUserApproveBookings, getPermissionDeniedMessage, isRegularAdmin } from '../../utils/roleUtils';

const BookingManagement = () => {
  // ===================================================================
  // AUTHENTICATION & ROLE-BASED ACCESS
  // ===================================================================
  const { user } = useAuth();
  const canApprove = canUserApproveBookings(user);
  const isAdmin = isRegularAdmin(user);
  // ===================================================================
  // STATE MANAGEMENT
  // ===================================================================
  const [bookings, setBookings] = useState([]);
  const [issues, setIssues] = useState([]); // Add issues state
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [distanceFilter, setDistanceFilter] = useState('all'); // New distance filter
  const [distanceRange, setDistanceRange] = useState([0, 500]); // Distance range in km (increased to 500km)
  const [sortBy, setSortBy] = useState('priority'); // Default to priority sorting
  const [sortOrder, setSortOrder] = useState('desc'); // New sort order
  const [selectedBooking, setSelectedBooking] = useState(null);  
  
  // Pagination state
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    total: 0,
    totalPages: 0
  });

  const [stats, setStats] = useState({
    total: 0,
    pending: 0,
    approved: 0,
    rejected: 0,
    active: 0,
    averageDistance: 0, // New distance stat
    closeProximity: 0, // Tenants within 5km
    mediumProximity: 0, // Tenants 5-15km
    farProximity: 0, // Tenants >15km
    afirmasiCount: 0, // Afirmasi students count
    highPriorityCount: 0, // High priority bookings count
    averagePriorityScore: 0 // Average priority score
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const toast = useToast();

  // ===================================================================
  // PRIORITY CALCULATION LOGIC
  // ===================================================================
  const calculatePriorityScore = (booking) => {
    if (!booking.tenant) return 0;
    
    let score = 0;
    const tenant = booking.tenant;
    const distance = tenant.distanceToCampus || 0;
      // Base score from distance (0-100 points)
    // Farther distance = higher priority
    // Max distance assumed to be 500km for scoring (increased from 50km)
    const distanceScore = Math.min((distance / 500) * 100, 100);
    score += distanceScore;
    
    // Afirmasi bonus (50 points)
    if (tenant.isAfirmasi) {
      score += 50;
    }
    
    // Student type bonus (10 points for mahasiswa)
    if (tenant.tenantType?.name === 'mahasiswa') {
      score += 10;
    }
    
    // Pending status bonus (20 points for pending bookings - they need review)
    if (booking.status === 'pending') {
      score += 20;
    }
    
    return Math.round(score);
  };

  const getPriorityLevel = (score) => {
    if (score >= 120) return { level: 'Very High', color: 'red' };
    if (score >= 80) return { level: 'High', color: 'orange' };
    if (score >= 40) return { level: 'Medium', color: 'yellow' };
    return { level: 'Low', color: 'green' };
  };

  const getPriorityLabel = (booking) => {
    const score = calculatePriorityScore(booking);
    const { level, color } = getPriorityLevel(score);
    return { score, level, color };
  };

  // ===================================================================
  // LIFECYCLE & DATA FETCHING
  // ===================================================================
  useEffect(() => {
    fetchBookings();
  }, [pagination.page, pagination.limit, searchTerm, statusFilter, dateFilter, distanceFilter, sortBy, sortOrder]);

  const fetchBookings = async () => {
    try {
      setLoading(true);
      
      // Build API parameters including pagination and filters
      const params = {
        page: pagination.page,
        limit: pagination.limit,
        search: searchTerm,
        status: statusFilter,
        date: dateFilter,
        distance: distanceFilter,
        sort_by: sortBy,
        sort_order: sortOrder
      };
      
      // Remove empty params
      Object.keys(params).forEach(key => {
        if (!params[key]) delete params[key];
      });
      
      const response = await bookingService.getBookings(params);
      const fetchedBookings = response.bookings || [];
      const totalCount = response.totalCount || response.total || fetchedBookings.length;
      
      setBookings(fetchedBookings);
      
      // Update pagination info
      setPagination(prev => ({
        ...prev,
        total: totalCount,
        totalPages: Math.ceil(totalCount / prev.limit)
      }));
      
      // Fetch stats separately for all bookings (not just current page)
      await fetchBookingStats();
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
      // Get all bookings to calculate proper stats
      const allBookingsResponse = await bookingService.getBookings({ limit: 500 });
      const allBookings = allBookingsResponse.bookings || [];
      const totalCount = allBookingsResponse.totalCount || allBookingsResponse.total || allBookings.length;
      
      console.log(`Fetched ${allBookings.length} bookings for stats out of ${totalCount} total`);
      
      // Calculate status counts from all bookings
      let baseStats = {
        total: totalCount,
        pending: 0,
        approved: 0,
        rejected: 0,
        active: 0
      };
      
      allBookings.forEach(booking => {
        switch (booking.status) {
          case 'pending': baseStats.pending++; break;
          case 'approved': baseStats.approved++; break;
          case 'rejected': baseStats.rejected++; break;
          case 'active': baseStats.active++; break;
        }
      });      // Use all bookings for enhanced stats calculation
      const enhancedStats = allBookings.reduce((acc, booking) => {
        // Make sure distance is a number to avoid NaN issues
        const distance = booking.tenant?.distanceToCampus ? parseFloat(booking.tenant.distanceToCampus) : 0;
        
        acc.totalDistance += distance;
        
        if (distance <= 5) acc.closeProximity++;
        else if (distance <= 15) acc.mediumProximity++;
        else acc.farProximity++;
        
        // Priority calculations
        const priorityScore = calculatePriorityScore(booking);
        acc.totalPriorityScore += priorityScore;
        
        if (priorityScore >= 80) acc.highPriorityCount++;
        if (booking.tenant?.isAfirmasi) acc.afirmasiCount++;
        
        return acc;
      }, { 
        totalDistance: 0, 
        closeProximity: 0, 
        mediumProximity: 0, 
        farProximity: 0,
        totalPriorityScore: 0,
        highPriorityCount: 0,
        afirmasiCount: 0
      });

      // Log the enhanced stats for debugging
      console.log('Enhanced stats calculated:', enhancedStats);
      console.log('Stats calculated from all bookings:', allBookings.length);

      setStats({
        ...baseStats,
        total: allBookings.length, // Use actual total count
        averageDistance: allBookings.length > 0 ? (enhancedStats.totalDistance / allBookings.length) : 0,
        closeProximity: enhancedStats.closeProximity,
        mediumProximity: enhancedStats.mediumProximity,
        farProximity: enhancedStats.farProximity,
        afirmasiCount: enhancedStats.afirmasiCount,
        highPriorityCount: enhancedStats.highPriorityCount,
        averagePriorityScore: allBookings.length > 0 ? (enhancedStats.totalPriorityScore / allBookings.length) : 0
      });
    } catch (error) {
      console.error('Failed to fetch booking stats:', error);
      // Fallback stats
      setStats({
        total: bookings.length,
        pending: 0,
        approved: 0,
        rejected: 0,
        active: 0,
        averageDistance: 0,
        closeProximity: 0,
        mediumProximity: 0,
        farProximity: 0,
        afirmasiCount: 0,
        highPriorityCount: 0,
        averagePriorityScore: 0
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

  // Pagination handlers
  const handlePageChange = (newPage) => {
    setPagination(prev => ({
      ...prev,
      page: newPage
    }));
  };

  const handleLimitChange = (newLimit) => {
    setPagination(prev => ({
      ...prev,
      page: 1, // Reset to first page when changing limit
      limit: parseInt(newLimit)
    }));
  };

  // Filter handlers with pagination reset
  const handleSearchChange = (e) => {
    setSearchTerm(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleStatusFilterChange = (e) => {
    setStatusFilter(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleDateFilterChange = (e) => {
    setDateFilter(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleDistanceFilterChange = (e) => {
    setDistanceFilter(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleSortChange = (newSortBy) => {
    if (sortBy === newSortBy) {
      setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc');
    } else {
      setSortBy(newSortBy);
      setSortOrder('desc');
    }
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleApproveBooking = async (bookingId) => {
    // Check if user has permission to approve
    if (!canApprove) {
      toast({
        title: 'Access Denied',
        description: getPermissionDeniedMessage('approve bookings'),
        status: 'warning',
        duration: 6000,
        isClosable: true,
        position: 'top',
      });
      return;
    }

    try {
      // Get current user ID from auth context or localStorage
      const currentUser = JSON.parse(localStorage.getItem('user') || '{}');
      const approverId = currentUser.userId || currentUser.user_id || 1; // fallback to 1 if not found
      
      console.log('🔍 Debug: Attempting to approve booking with user:', currentUser);
      console.log('🔍 Debug: Approver ID:', approverId);
      
      const response = await bookingService.approveBooking(bookingId, approverId, 'Booking approved by admin');
      
      console.log('🔍 Debug: Backend response:', response);
      console.log('🔍 Debug: Response status:', response?.status);
      console.log('🔍 Debug: Response message:', response?.message);
      
      // Check if the backend returned an error status
      if (response && response.status === 'error') {
        const errorMessage = response.message || 'Unknown error occurred';
        
        console.log('🔍 Debug: Error detected, message:', errorMessage);
        
        // Check if it's a permission-denied error
        if (errorMessage.toLowerCase().includes('permission denied') || 
            errorMessage.toLowerCase().includes('insufficient privileges') ||
            errorMessage.toLowerCase().includes('only wakil_direktorat can approve')) {
          
          console.log('🔍 Debug: Permission denied error detected');
          toast({
            title: 'Access Denied',
            description: 'Only Wakil Direktorat can approve bookings. Please contact an authorized user.',
            status: 'warning',
            duration: 6000,
            isClosable: true,
            position: 'top',
          });
        } else {
          // Other types of errors
          console.log('🔍 Debug: Other error type detected');
          toast({
            title: 'Approval Failed',
            description: errorMessage,
            status: 'error',
            duration: 5000,
            isClosable: true,
          });
        }
        return;
      }
      
      // Check if backend silently rejected instead of approving (permission issue)
      if (response && response.approval && response.approval.approved === false) {
        console.log('🔍 Debug: Backend silently rejected booking instead of approving - permission issue detected');
        
        // Check if the message mentions wakil_direktorat (indicating permission issue)
        const statusMessage = response.status?.message || '';
        if (statusMessage.toLowerCase().includes('wakil_direktorat')) {
          toast({
            title: 'Access Denied',
            description: 'Only Wakil Direktorat can approve bookings. Your request was automatically rejected.',
            status: 'warning',
            duration: 6000,
            isClosable: true,
            position: 'top',
          });
          fetchBookings();
          fetchBookingStats();
          return;
        }
        
        // Other rejection reasons
        toast({
          title: 'Booking Rejected',
          description: statusMessage || 'Booking was rejected instead of approved.',
          status: 'info',
          duration: 5000,
          isClosable: true,
        });
        fetchBookings();
        fetchBookingStats();
        return;
      }
      
      // Check if we got a successful approval
      if (response && response.approval && response.approval.approved === true) {
        console.log('🔍 Debug: Legitimate approval success');
        toast({
          title: 'Success',
          description: 'Booking approved successfully',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        fetchBookings();
        fetchBookingStats();
        return;
      }
      
      // Fallback - something unexpected happened
      console.log('🔍 Debug: Unexpected response structure');
      toast({
        title: 'Unexpected Response',
        description: 'Received unexpected response from server. Please refresh and try again.',
        status: 'warning',
        duration: 5000,
        isClosable: true,
      });
      
    } catch (error) {
      // Network or other critical errors
      console.log('🔍 Debug: Exception caught:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to approve booking - please try again',
        status: 'error',
        duration: 4000,
        isClosable: true,
      });
    }
  };
  const handleRejectBooking = async (bookingId, reason = 'Admin decision') => {
    try {
      // Get current user ID from auth context or localStorage
      const currentUser = JSON.parse(localStorage.getItem('user') || '{}');
      const approverId = currentUser.userId || currentUser.user_id || 1; // fallback to 1 if not found
      
      const response = await bookingService.rejectBooking(bookingId, approverId, reason);
      
      // Check if the backend returned an error status
      if (response && response.status === 'error') {
        toast({
          title: 'Access Denied',
          description: response.message || 'You do not have permission to reject bookings',
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
        return;
      }
      
      // Success case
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

  // Alternative simpler approval function using the utility
  const handleApproveBookingSimple = async (bookingId) => {
    // Get current user ID from auth context or localStorage
    const currentUser = JSON.parse(localStorage.getItem('user') || '{}');
    const approverId = currentUser.userId || currentUser.user_id || 1;
    
    const success = await handleApiCall(
      () => bookingService.approveBooking(bookingId, approverId, 'Booking approved by admin'),
      toast,
      {
        action: 'approve bookings',
        successTitle: 'Success',
        successMessage: 'Booking approved successfully'
      }
    );
    
    if (success) {
      fetchBookings();
      fetchBookingStats();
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
    if (distance > 100) return 'Very Far (Highest Priority)';
    if (distance > 50) return 'Extremely Far (Very High Priority)';
    if (distance > 15) return 'Far (High Priority)';
    if (distance > 5) return 'Medium (Medium Priority)';
    return 'Close (Low Priority)';
  };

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
    );  }

  // ===================================================================
  // MAIN RENDER
  // ===================================================================
  return (
    <AdminLayout>
      <Box p={6}>
        {/* Admin Permission Warning */}
        {isAdmin && (
          <Alert status="info" mb={6} borderRadius="md">
            <AlertIcon />
            <Box>
              <Text fontWeight="bold">Information for Administrators</Text>
              <Text fontSize="sm">
                You can view and manage booking details, but only Wakil Direktorat and Super Admin can approve or reject bookings.
              </Text>
            </Box>
          </Alert>
        )}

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
          </Card>          <Card>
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
                <StatLabel>Afirmasi Students</StatLabel>
                <StatNumber color="purple.500">{stats.afirmasiCount}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiUsers />
                    <Text>Higher priority</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>High Priority</StatLabel>
                <StatNumber color="red.500">{stats.highPriorityCount}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiAlertCircle />
                    <Text>Score ≥ 80 points</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Avg Priority Score</StatLabel>
                <StatNumber color="teal.500">{stats.averagePriorityScore.toFixed(1)}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiTrendingUp />
                    <Text>Out of 180 points</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>        </Grid>

        {/* Priority System Explanation */}
        <Card mb={6} bg="blue.50" borderColor="blue.200">
          <CardBody>
            <VStack align="start" spacing={3}>
              <HStack>
                <FiAlertCircle color="blue" />
                <Text fontWeight="bold" color="blue.700">
                  Priority Ranking System
                </Text>
              </HStack>
              <Text fontSize="sm" color="blue.600">
                Bookings are automatically ranked based on social equity and housing need:
              </Text>
              <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4} w="100%">
                <VStack align="start" spacing={1}>
                  <Text fontWeight="semibold" fontSize="sm" color="purple.700">
                    📚 Afirmasi Students: +50 points
                  </Text>
                  <Text fontSize="xs" color="gray.600">
                    Priority for underprivileged students
                  </Text>
                </VStack>
                <VStack align="start" spacing={1}>
                  <Text fontWeight="semibold" fontSize="sm" color="green.700">
                    🏠 Distance from Campus: 0-100 points
                  </Text>
                  <Text fontSize="xs" color="gray.600">
                    Farther students get higher priority
                  </Text>
                </VStack>
                <VStack align="start" spacing={1}>
                  <Text fontWeight="semibold" fontSize="sm" color="blue.700">
                    🎓 Student Status: +10 points
                  </Text>
                  <Text fontSize="xs" color="gray.600">
                    Students get preference over non-students
                  </Text>
                </VStack>
                <VStack align="start" spacing={1}>
                  <Text fontWeight="semibold" fontSize="sm" color="orange.700">
                    ⏰ Pending Review: +20 points
                  </Text>
                  <Text fontSize="xs" color="gray.600">
                    Applications awaiting approval
                  </Text>
                </VStack>
              </Grid>
            </VStack>
          </CardBody>
        </Card>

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
                      onChange={handleSearchChange}
                    />
                  </InputGroup>
                </GridItem>

                <GridItem>
                  <Select
                    placeholder="Filter by status"
                    value={statusFilter}
                    onChange={handleStatusFilterChange}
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
                    onChange={handleDistanceFilterChange}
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
                    onChange={(e) => handleSortChange(e.target.value)}
                  >
                    <option value="priority">Priority Score (Recommended)</option>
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
                
                <GridItem>
                  <HStack spacing={2}>
                    <Text fontSize="sm" color="gray.600">Items per page:</Text>
                    <Select
                      width="100px"
                      value={pagination.limit}
                      onChange={(e) => handleLimitChange(e.target.value)}
                    >
                      <option value="5">5</option>
                      <option value="10">10</option>
                      <option value="15">15</option>
                      <option value="20">20</option>
                      <option value="25">25</option>
                    </Select>
                  </HStack>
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
                  max={500}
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
            {bookings.length === 0 ? (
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
                  </Thead>                  <Tbody>
                    {bookings.map((booking) => {
                      const distance = booking.tenant?.distanceToCampus || 0;
                      const priorityData = getPriorityLabel(booking);
                      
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
                                <HStack spacing={1}>
                                  <Text fontSize="xs" color="gray.500">
                                    NIM: {booking.tenant?.nim}
                                  </Text>
                                  {booking.tenant?.isAfirmasi && (
                                    <Badge colorScheme="purple" size="xs">
                                      Afirmasi
                                    </Badge>
                                  )}
                                </HStack>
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
                          </Td>                          <Td>
                            <VStack align="start" spacing={1}>
                              <HStack>
                                <Text fontWeight="bold" fontSize="lg" color={`${priorityData.color}.500`}>
                                  {priorityData.score}
                                </Text>
                                <Text fontSize="xs" color="gray.500">pts</Text>
                              </HStack>
                              <Badge 
                                colorScheme={priorityData.color}
                                size="sm"
                              >
                                {priorityData.level}
                              </Badge>
                              <HStack spacing={1} fontSize="xs">
                                <Text color="gray.500">
                                  {distance.toFixed(1)}km
                                </Text>
                                {booking.tenant?.isAfirmasi && (
                                  <FiUsers color="purple" />
                                )}
                                {booking.status === 'pending' && (
                                  <FiClock color="orange" />
                                )}
                              </HStack>
                            </VStack>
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
                                size="sm"                              />
                              <MenuList>
                                <MenuItem 
                                  icon={<FiEye />}
                                  onClick={() => handleViewBooking(booking)}
                                >
                                  View Details
                                </MenuItem>
                                {booking.status === 'pending' && canApprove && (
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
                                {booking.status === 'pending' && isAdmin && (
                                  <MenuItem 
                                    icon={<FiAlertCircle />}
                                    color="orange.500"
                                    isDisabled
                                  >
                                    Only Wakil Direktorat Can Approve
                                  </MenuItem>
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
            
            {/* Pagination */}
            {!loading && bookings.length > 0 && (
              <Box mt={4} display="flex" justifyContent="space-between" alignItems="center">
                <Text fontSize="sm" color="gray.600">
                  Showing {((pagination.page - 1) * pagination.limit) + 1} to {Math.min(pagination.page * pagination.limit, pagination.total)} of {pagination.total} bookings
                </Text>
                <Pagination
                  currentPage={pagination.page}
                  totalPages={pagination.totalPages}
                  onPageChange={handlePageChange}
                />
              </Box>
            )}
          </CardBody>
        </Card>

        {/* Remove old pagination component */}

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
