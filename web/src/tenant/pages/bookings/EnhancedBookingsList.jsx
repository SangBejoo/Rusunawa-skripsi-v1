import React, { useState, useEffect } from 'react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Button,
  Stack,
  HStack,
  VStack,
  Badge,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  SimpleGrid,
  Spinner,
  Alert,
  AlertIcon,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  Icon,
  Flex,
  useColorModeValue,
  useBreakpointValue,
  InputGroup,
  InputLeftElement,
  Input,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  Tag,
  TagLabel,
  TagCloseButton,
  Progress,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  StatArrow,
  useToast,
  Tooltip,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalCloseButton,
  useDisclosure
} from '@chakra-ui/react';
import {
  FaCalendar,
  FaCheckCircle,
  FaTimesCircle,
  FaSpinner,
  FaHotel,
  FaCalendarAlt,
  FaSearch,
  FaChevronDown,
  FaFilter,
  FaMoneyBillWave,
  FaCreditCard,
  FaExclamationTriangle,
  FaEye,
  FaReceipt,
  FaDownload,
  FaChartLine,
  FaSync
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import enhancedBookingService from '../../services/enhancedBookingService';
import { useEnhancedPayments, usePaymentAnalytics, usePaymentNotifications } from '../../hooks/useEnhancedPayments';
import { formatDate } from '../../components/helpers/dateFormatter';
import { formatCurrency } from '../../components/helpers/typeConverters';
import PaymentStatusIndicator from '../payment/PaymentStatusIndicator';
import BookingActionButtons from './BookingActionButtons';

const EnhancedBookingsList = () => {
  const navigate = useNavigate();
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  
  // Enhanced payment hooks
  const {
    getBookingPayments,
    isLoading: paymentLoading,
    error: paymentError
  } = useEnhancedPayments();
  
  const {
    analytics,
    refreshAnalytics,
    isLoading: analyticsLoading
  } = usePaymentAnalytics();
  
  const { notifications, markAsRead } = usePaymentNotifications();
  
  // State management
  const [bookings, setBookings] = useState([]);
  const [activeTab, setActiveTab] = useState('all');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedBooking, setSelectedBooking] = useState(null);
  const [filters, setFilters] = useState({
    status: '',
    startDate: '',
    endDate: '',
    searchQuery: '',
    paymentStatus: ''
  });
  const [activeFilters, setActiveFilters] = useState([]);
  const [showAnalytics, setShowAnalytics] = useState(false);
  
  // Responsive settings
  const isMobile = useBreakpointValue({ base: true, md: false });
  
  // Colors
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const analyticsCardBg = useColorModeValue('gray.50', 'gray.800');
  
  useEffect(() => {
    fetchBookingsWithAnalytics();
    refreshAnalytics();
  }, [activeTab, activeFilters]);
  
  // Auto-refresh every 30 seconds
  useEffect(() => {
    const interval = setInterval(() => {
      if (!loading) {
        fetchBookingsWithAnalytics(true); // Silent refresh
      }
    }, 30000);
    
    return () => clearInterval(interval);
  }, [loading]);
  
  // Fetch bookings with payment analytics
  const fetchBookingsWithAnalytics = async (silent = false) => {
    try {
      if (!silent) setLoading(true);
      
      // Build query parameters
      const params = {};
      
      // Filter by status based on active tab
      if (activeTab !== 'all') {
        params.status = activeTab;
      }
      
      // Add other filters
      if (filters.startDate) params.start_date = filters.startDate;
      if (filters.endDate) params.end_date = filters.endDate;
      if (filters.searchQuery) params.search = filters.searchQuery;
      if (filters.paymentStatus) params.payment_status = filters.paymentStatus;
      
      const response = await enhancedBookingService.getBookingsWithAnalytics(params);
      
      if (!response || !response.bookings) {
        throw new Error('Failed to fetch bookings');
      }
      
      setBookings(response.bookings);
      setError(null);
    } catch (error) {
      console.error('Error fetching bookings:', error);
      if (!silent) {
        setError(error.message || 'Failed to load bookings');
        toast({
          title: 'Error',
          description: 'Failed to load bookings',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      }
    } finally {
      if (!silent) setLoading(false);
    }
  };
  
  // Handle booking action
  const handleBookingAction = async (bookingId, action) => {
    try {
      switch (action) {
        case 'pay':
          navigate(`/tenant/bookings/${bookingId}/payment`);
          break;
          
        case 'cancel':
          const confirmed = window.confirm('Are you sure you want to cancel this booking?');
          if (confirmed) {
            await enhancedBookingService.cancelBookingWithPayment(bookingId, 'User cancellation');
            toast({
              title: 'Booking Cancelled',
              description: 'Your booking has been cancelled successfully.',
              status: 'success',
              duration: 3000,
              isClosable: true,
            });
            fetchBookingsWithAnalytics();
          }
          break;
          
        case 'checkin':
          navigate(`/tenant/bookings/${bookingId}/check-in`);
          break;
          
        case 'checkout':
          navigate(`/tenant/bookings/${bookingId}/check-out`);
          break;
          
        case 'view':
          navigate(`/tenant/bookings/${bookingId}`);
          break;
          
        case 'download_receipt':
          try {
            const payments = await getBookingPayments(bookingId);
            const successfulPayment = payments.find(p => p.status === 'success');
            if (successfulPayment) {
              // Download receipt logic here
              toast({
                title: 'Receipt Downloaded',
                description: 'Payment receipt has been downloaded.',
                status: 'success',
                duration: 2000,
                isClosable: true,
              });
            }
          } catch (error) {
            toast({
              title: 'Download Failed',
              description: 'Failed to download receipt.',
              status: 'error',
              duration: 3000,
              isClosable: true,
            });
          }
          break;
          
        default:
          console.warn(`Unknown action: ${action}`);
      }
    } catch (error) {
      console.error(`Error handling booking action ${action}:`, error);
      toast({
        title: 'Action Failed',
        description: error.message || 'Failed to perform action.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  // Handle search
  const handleSearch = (e) => {
    e.preventDefault();
    const searchQuery = e.target.elements.search.value;
    
    setFilters(prev => ({ ...prev, searchQuery }));
    
    if (searchQuery) {
      setActiveFilters(prev => [
        ...prev.filter(f => f.key !== 'search'),
        { key: 'search', value: searchQuery, label: `Search: ${searchQuery}` }
      ]);
    } else {
      setActiveFilters(prev => prev.filter(f => f.key !== 'search'));
    }
  };
  
  // Handle filter changes
  const handleFilterChange = (filterType, value, label) => {
    setFilters(prev => ({ ...prev, [filterType]: value }));
    
    if (value) {
      setActiveFilters(prev => [
        ...prev.filter(f => f.key !== filterType),
        { key: filterType, value, label }
      ]);
    } else {
      setActiveFilters(prev => prev.filter(f => f.key !== filterType));
    }
  };
  
  // Handle removing filter
  const handleRemoveFilter = (filterKey) => {
    setFilters(prev => ({ ...prev, [filterKey]: '' }));
    setActiveFilters(prev => prev.filter(f => f.key !== filterKey));
  };
  
  // Clear all filters
  const handleClearFilters = () => {
    setFilters({
      status: '',
      startDate: '',
      endDate: '',
      searchQuery: '',
      paymentStatus: ''
    });
    setActiveFilters([]);
  };
  
  // Get status colors
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'cancelled': return 'red';
      case 'checked_in': return 'blue';
      case 'completed': return 'purple';
      default: return 'gray';
    }
  };
  
  // Get payment status colors
  const getPaymentStatusColor = (status) => {
    switch (status) {
      case 'paid': return 'green';
      case 'payment_pending': return 'yellow';
      case 'payment_required': return 'orange';
      case 'payment_failed': return 'red';
      default: return 'gray';
    }
  };
  
  // Format status text
  const formatStatus = (status) => {
    if (!status) return 'Unknown';
    return status.split('_').map(word => 
      word.charAt(0).toUpperCase() + word.slice(1)
    ).join(' ');
  };
  
  // Render booking card
  const renderBookingCard = (booking) => (
    <Card 
      key={booking.bookingId} 
      variant="outline" 
      borderColor={borderColor}
      _hover={{ 
        shadow: 'lg', 
        transform: 'translateY(-2px)',
        transition: 'all 0.2s ease-in-out'
      }}
      position="relative"
    >
      <CardHeader bg={cardBg} pb={3}>
        <HStack justifyContent="space-between" align="flex-start">
          <VStack align="flex-start" spacing={1}>
            <Text fontSize="lg" fontWeight="bold">#{booking.bookingId}</Text>
            <Text fontSize="sm" color="gray.500">{booking.room?.name || `Room #${booking.roomId}`}</Text>
          </VStack>
          
          <VStack align="flex-end" spacing={2}>
            <Badge colorScheme={getStatusColor(booking.status)} borderRadius="full">
              {formatStatus(booking.status)}
            </Badge>
            <PaymentStatusIndicator status={booking.paymentStatus} size="sm" />
          </VStack>
        </HStack>
      </CardHeader>
      
      <CardBody>
        <VStack spacing={3} align="stretch">
          <HStack justify="space-between">
            <HStack>
              <Icon as={FaCalendar} color="brand.500" />
              <Text fontSize="sm">
                {formatDate(booking.checkInDate)} - {formatDate(booking.checkOutDate)}
              </Text>
            </HStack>
            <Text fontSize="sm" color="gray.500">
              {Math.ceil((new Date(booking.checkOutDate) - new Date(booking.checkInDate)) / (1000 * 60 * 60 * 24))} days
            </Text>
          </HStack>
          
          <HStack justify="space-between">
            <HStack>
              <Icon as={FaMoneyBillWave} color="green.500" />
              <Text fontSize="sm">Total Amount</Text>
            </HStack>
            <Text fontWeight="bold" color="brand.500">
              {formatCurrency(booking.totalAmount || 0)}
            </Text>
          </HStack>
          
          {booking.paymentAmount > 0 && (
            <HStack justify="space-between">
              <HStack>
                <Icon as={FaCheckCircle} color="green.500" />
                <Text fontSize="sm">Paid Amount</Text>
              </HStack>
              <Text fontWeight="medium" color="green.600">
                {formatCurrency(booking.paymentAmount)}
              </Text>
            </HStack>
          )}
          
          {/* Progress bar for payment */}
          {booking.totalAmount > 0 && (
            <Box>
              <Flex justify="space-between" mb={1}>
                <Text fontSize="xs" color="gray.500">Payment Progress</Text>
                <Text fontSize="xs" color="gray.500">
                  {Math.round((booking.paymentAmount / booking.totalAmount) * 100)}%
                </Text>
              </Flex>
              <Progress 
                value={(booking.paymentAmount / booking.totalAmount) * 100} 
                colorScheme="green" 
                size="sm" 
                borderRadius="full"
              />
            </Box>
          )}
        </VStack>
      </CardBody>      <CardFooter pt={0}>
        <BookingActionButtons
          booking={booking}
          onView={(booking) => handleBookingAction(booking.bookingId, 'view')}
          onEdit={(booking) => handleBookingAction(booking.bookingId, 'edit')}
          onCancel={(booking) => handleBookingAction(booking.bookingId, 'cancel')}
          onPayment={(booking) => handleBookingAction(booking.bookingId, 'pay')}
          onInvoice={(booking) => handleBookingAction(booking.bookingId, 'invoice')}
        />
      </CardFooter>
    </Card>
  );
  
  // Render analytics summary
  const renderAnalyticsSummary = () => {
    if (!analytics || analyticsLoading) {
      return (
        <Card bg={analyticsCardBg} mb={6}>
          <CardBody>
            <Flex align="center" justify="center" py={8}>
              <Spinner size="lg" color="brand.500" />
            </Flex>
          </CardBody>
        </Card>
      );
    }
    
    return (
      <Card bg={analyticsCardBg} mb={6}>
        <CardHeader>
          <HStack justify="space-between">
            <Text fontWeight="bold">Booking Analytics</Text>
            <Button 
              size="sm" 
              variant="ghost" 
              leftIcon={<FaSync />}
              onClick={refreshAnalytics}
              isLoading={analyticsLoading}
            >
              Refresh
            </Button>
          </HStack>
        </CardHeader>
        <CardBody>
          <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4}>
            <Stat>
              <StatLabel>Total Bookings</StatLabel>
              <StatNumber>{analytics.totalBookings || 0}</StatNumber>
              <StatHelpText>
                <StatArrow type="increase" />
                +{analytics.bookingGrowth || 0}% this month
              </StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Total Spent</StatLabel>
              <StatNumber fontSize="lg">
                {formatCurrency(analytics.totalSpent || 0)}
              </StatNumber>
              <StatHelpText>
                <StatArrow type="increase" />
                +{analytics.spendingGrowth || 0}% this month
              </StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Payment Success Rate</StatLabel>
              <StatNumber>{analytics.paymentSuccessRate || 0}%</StatNumber>
              <StatHelpText>
                Last 30 days
              </StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Pending Payments</StatLabel>
              <StatNumber color="orange.500">
                {formatCurrency(analytics.pendingPayments || 0)}
              </StatNumber>
              <StatHelpText>
                Needs attention
              </StatHelpText>
            </Stat>
          </SimpleGrid>
        </CardBody>
      </Card>
    );
  };
  
  // Render bookings list
  const renderBookings = (bookingsToRender) => {
    if (!bookingsToRender || bookingsToRender.length === 0) {
      return (
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          No bookings found matching your criteria.
        </Alert>
      );
    }

    return (
      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
        {bookingsToRender.map(renderBookingCard)}
      </SimpleGrid>
    );
  };
  
  // Filter bookings by status
  const filterBookingsByStatus = (status) => {
    if (status === 'all') return bookings;
    return bookings.filter(b => b.status === status);
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        {/* Header */}
        <VStack spacing={6} align="stretch">
          <HStack justify="space-between" align="flex-start">
            <Box>
              <Heading as="h1" size="xl" mb={2} display="flex" alignItems="center">
                <Icon as={FaHotel} mr={3} color="brand.500" />
                My Bookings
              </Heading>
              <Text color="gray.500">
                Manage your bookings with integrated payment tracking
              </Text>
            </Box>
            
            <VStack spacing={2}>
              <Button
                leftIcon={<FaChartLine />}
                variant={showAnalytics ? "solid" : "outline"}
                colorScheme="brand"
                size="sm"
                onClick={() => setShowAnalytics(!showAnalytics)}
              >
                {showAnalytics ? 'Hide' : 'Show'} Analytics
              </Button>
              
              {notifications.length > 0 && (
                <Button
                  leftIcon={<FaReceipt />}
                  variant="outline"
                  size="sm"
                  onClick={onOpen}
                  position="relative"
                >
                  Notifications
                  <Badge
                    position="absolute"
                    top="-5px"
                    right="-5px"
                    colorScheme="red"
                    borderRadius="full"
                    fontSize="xs"
                  >
                    {notifications.filter(n => !n.read).length}
                  </Badge>
                </Button>
              )}
            </VStack>
          </HStack>
          
          {/* Analytics Summary */}
          {showAnalytics && renderAnalyticsSummary()}
          
          {/* Filters and Search */}
          <Card bg={cardBg} borderWidth="1px" borderColor={borderColor} borderRadius="md">
            <CardBody>
              <VStack spacing={4} align="stretch">
                <HStack spacing={4} wrap="wrap">
                  <form onSubmit={handleSearch} style={{ flex: 1, minWidth: '200px' }}>
                    <InputGroup>
                      <InputLeftElement pointerEvents="none">
                        <FaSearch color="gray.300" />
                      </InputLeftElement>
                      <Input 
                        name="search"
                        placeholder="Search bookings..." 
                        defaultValue={filters.searchQuery}
                      />
                    </InputGroup>
                  </form>
                  
                  <Menu>
                    <MenuButton as={Button} rightIcon={<FaChevronDown />} variant="outline">
                      <HStack>
                        <FaFilter />
                        <Text>Filters</Text>
                      </HStack>
                    </MenuButton>
                    <MenuList>
                      <MenuItem 
                        onClick={() => handleFilterChange('paymentStatus', 'payment_required', 'Payment Required')}
                      >
                        Payment Required
                      </MenuItem>
                      <MenuItem 
                        onClick={() => handleFilterChange('paymentStatus', 'paid', 'Paid')}
                      >
                        Fully Paid
                      </MenuItem>
                      <MenuItem 
                        onClick={() => handleFilterChange('paymentStatus', 'payment_pending', 'Payment Pending')}
                      >
                        Payment Pending
                      </MenuItem>
                      <MenuDivider />
                      <MenuItem onClick={handleClearFilters}>
                        Clear All Filters
                      </MenuItem>
                    </MenuList>
                  </Menu>
                </HStack>
                
                {/* Active Filters */}
                {activeFilters.length > 0 && (
                  <Flex wrap="wrap" gap={2}>
                    {activeFilters.map((filter) => (
                      <Tag
                        key={filter.key}
                        size="md"
                        borderRadius="full"
                        variant="subtle"
                        colorScheme="blue"
                      >
                        <TagLabel>{filter.label}</TagLabel>
                        <TagCloseButton onClick={() => handleRemoveFilter(filter.key)} />
                      </Tag>
                    ))}
                  </Flex>
                )}
              </VStack>
            </CardBody>
          </Card>
          
          {/* Error Display */}
          {error && (
            <Alert status="error" borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
          )}
          
          {/* Booking Status Tabs */}
          <Tabs 
            variant="soft-rounded" 
            colorScheme="brand"
            onChange={(index) => {
              const statuses = ['all', 'pending', 'approved', 'checked_in', 'completed', 'cancelled'];
              setActiveTab(statuses[index]);
            }}
          >
            <TabList overflowX="auto" py={2}>
              <Tab>All</Tab>
              <Tab>Pending</Tab>
              <Tab>Approved</Tab>
              <Tab>Checked In</Tab>
              <Tab>Completed</Tab>
              <Tab>Cancelled</Tab>
            </TabList>
            
            <TabPanels>
              {/* All Bookings */}
              <TabPanel px={0}>
                {loading ? (
                  <Flex justify="center" py={10}>
                    <Spinner size="xl" color="brand.500" thickness="4px" />
                  </Flex>
                ) : (
                  renderBookings(filterBookingsByStatus('all'))
                )}
              </TabPanel>
              
              {/* Status-specific tabs */}
              {['pending', 'approved', 'checked_in', 'completed', 'cancelled'].map(status => (
                <TabPanel key={status} px={0}>
                  {loading ? (
                    <Flex justify="center" py={10}>
                      <Spinner size="xl" color="brand.500" thickness="4px" />
                    </Flex>
                  ) : (
                    renderBookings(filterBookingsByStatus(status))
                  )}
                </TabPanel>
              ))}
            </TabPanels>
          </Tabs>
        </VStack>
        
        {/* Notifications Modal */}
        <Modal isOpen={isOpen} onClose={onClose} size="md">
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Recent Notifications</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              <VStack spacing={3} align="stretch">
                {notifications.length === 0 ? (
                  <Text color="gray.500" textAlign="center" py={8}>
                    No notifications yet
                  </Text>
                ) : (
                  notifications.map((notification, index) => (
                    <Card 
                      key={index} 
                      variant={notification.read ? "outline" : "filled"}
                      bg={notification.read ? "transparent" : "blue.50"}
                    >
                      <CardBody py={3}>
                        <VStack align="stretch" spacing={2}>
                          <HStack justify="space-between">
                            <Text fontWeight="medium" fontSize="sm">
                              {notification.title}
                            </Text>
                            <Badge 
                              colorScheme={notification.type === 'success' ? 'green' : 
                                         notification.type === 'error' ? 'red' : 'blue'}
                              fontSize="xs"
                            >
                              {notification.type}
                            </Badge>
                          </HStack>
                          <Text fontSize="sm" color="gray.600">
                            {notification.message}
                          </Text>
                          <Text fontSize="xs" color="gray.500">
                            {new Date(notification.timestamp).toLocaleString()}
                          </Text>
                        </VStack>
                      </CardBody>
                    </Card>
                  ))
                )}
              </VStack>
            </ModalBody>
          </ModalContent>
        </Modal>
      </Container>
    </TenantLayout>
  );
};

export default EnhancedBookingsList;
