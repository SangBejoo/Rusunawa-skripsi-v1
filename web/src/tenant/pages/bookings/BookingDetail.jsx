import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  SimpleGrid,
  VStack,
  HStack,
  Badge,
  Divider,
  Alert,
  AlertIcon,
  Spinner,
  useColorModeValue,
  useToast,
  Card,
  CardHeader,
  CardBody,
  Image,
  Icon,
  useDisclosure,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay
} from '@chakra-ui/react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FaCalendar, FaHotel, FaFileInvoice, FaUser, FaCheck, FaTimes, FaClock } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import bookingService from '../../services/bookingService';
import { useTenantAuth } from '../../context/tenantAuthContext';
import { formatDate } from '../../../utils/formatters';
import { isValidBookingId } from '../../../utils/bookingUtils';
import { getStringValue, getClassificationString, getRentalTypeString } from '../../../utils/stringUtils';

const BookingDetail = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [cancellingBooking, setCancellingBooking] = useState(false);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  
  const { tenant } = useTenantAuth();
  
  const cardBgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    // First validate the ID before making API call
    if (!isValidBookingId(bookingId)) {
      console.error('Invalid booking ID:', bookingId);
      toast({
        title: 'Invalid booking ID',
        description: 'The booking ID is invalid or missing.',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
      navigate('/tenant/bookings');
      return;
    }
    
    fetchBookingDetails();
  }, [bookingId, navigate, toast]);

  // Add a robust date parsing function to handle different date formats
  const parseDate = (dateValue) => {
    if (!dateValue) return null;
    
    console.log('Parsing date value:', dateValue, 'Type:', typeof dateValue);
    
    // If it's already a Date object
    if (dateValue instanceof Date && !isNaN(dateValue.getTime())) {
      return dateValue;
    }
    
    // If it's a Firestore timestamp with seconds
    if (typeof dateValue === 'object' && dateValue !== null && dateValue.seconds) {
      return new Date(dateValue.seconds * 1000 + (dateValue.nanoseconds || 0) / 1000000);
    }
    
    // If it's a string (ISO or other format)
    if (typeof dateValue === 'string') {
      const date = new Date(dateValue);
      if (!isNaN(date.getTime())) {
        return date;
      }
    }
    
    // If it's a number (timestamp)
    if (typeof dateValue === 'number') {
      const date = new Date(dateValue);
      if (!isNaN(date.getTime())) {
        return date;
      }
    }
    
    console.warn('Failed to parse date:', dateValue);
    return null;
  };
  
  // Enhanced formatDate function that uses the parseDate helper
  const formatBookingDate = (dateValue) => {
    const date = parseDate(dateValue);
    if (!date) return 'Not set';
    
    return date.toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric'
    });
  };

  // Fetch booking details with better logging
  const fetchBookingDetails = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log('Fetching booking with ID:', bookingId);
      const response = await bookingService.getBooking(bookingId);
      
      if (!response || !response.booking) {
        throw new Error('Invalid response - booking data missing');
      }
      
      console.log('Booking data received:', response.booking);
      
      // Debug the date fields specifically
      if (response.booking) {
        console.log('Date fields:', {
          start_date: response.booking.start_date,
          check_in: response.booking.check_in,
          startDate: response.booking.startDate,
          checkIn: response.booking.checkIn,
          end_date: response.booking.end_date,
          check_out: response.booking.check_out,
          endDate: response.booking.endDate,
          checkOut: response.booking.checkOut,
          created_at: response.booking.created_at
        });
      }
      
      setBooking(response.booking);
    } catch (error) {
      console.error('Failed to fetch booking details:', error);
      setError(error.message || 'Failed to load booking details. Please try again later.');
      
      // Show toast for better user experience
      toast({
        title: 'Error loading booking',
        description: error.message || 'Failed to load booking details',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    } finally {
      setLoading(false);
    }
  };
  
  const handleCancelBooking = async () => {
    // Show confirmation dialog
    onOpen();
  };
  
  const confirmCancellation = async () => {
    setCancellingBooking(true);
    try {
      await bookingService.cancelBooking(bookingId);
      toast({
        title: 'Booking cancelled',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      // Refresh booking data
      fetchBookingDetails();
      onClose();
    } catch (error) {
      console.error('Failed to cancel booking:', error);
      toast({
        title: 'Failed to cancel booking',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setCancellingBooking(false);
    }
  };
  // Get room image based on classification
  const getRoomImage = (classification) => {
    const classType = getStringValue(classification);
    switch(classType?.toLowerCase()) {
      case 'perempuan': return 'https://images.unsplash.com/photo-1555854877-bab0e564b8d5?ixlib=rb-4.0.3';
      case 'laki_laki': return 'https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?ixlib=rb-4.0.3';
      case 'vip': return 'https://images.unsplash.com/photo-1631049307264-da0ec9d70304?ixlib=rb-4.0.3';
      case 'ruang_rapat': return 'https://images.unsplash.com/photo-1517502884422-41eaead166d4?ixlib=rb-4.0.3';
      default: return 'https://images.unsplash.com/photo-1522771739844-6a9f6d5f14af?ixlib=rb-4.0.3';
    }
  };

  // Calculate booking duration with our improved date parsing
  const calculateDuration = () => {
    if (!booking) return 'N/A';
    
    // Try multiple field names that might contain dates
    const startDateValue = booking.start_date || booking.check_in || booking.startDate || booking.checkIn;
    const endDateValue = booking.end_date || booking.check_out || booking.endDate || booking.checkOut;
    
    const startDate = parseDate(startDateValue);
    const endDate = parseDate(endDateValue);
    
    if (!startDate || !endDate) {
      console.warn('Invalid dates for duration calculation:', { startDateValue, endDateValue });
      return 'N/A';
    }
    
    const days = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
    return days > 0 ? `${days} days` : '1 day'; // Ensure minimum of 1 day
  };
  
  // Calculate booking amount with improved date parsing
  const calculateAmount = () => {
    if (!booking || !booking.room) return 0;
    
    // Try multiple field names for dates
    const startDateValue = booking.start_date || booking.check_in || booking.startDate || booking.checkIn;
    const endDateValue = booking.end_date || booking.check_out || booking.endDate || booking.checkOut;
    
    const startDate = parseDate(startDateValue);
    const endDate = parseDate(endDateValue);
    
    if (!startDate || !endDate) {
      console.warn('Invalid dates for amount calculation:', { startDateValue, endDateValue });
      return 0;
    }
      const days = Math.max(1, Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24)));
    
    const rentalType = getStringValue(booking.room.rental_type);
    if (rentalType === 'harian') {
      return booking.room.rate * days;
    } else if (rentalType === 'bulanan') {
      const months = Math.ceil(days / 30);
      return booking.room.rate * months;
    }
    
    return booking.room.rate;
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'completed': return 'blue';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      default: return 'gray';
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex justify="center" align="center" minH="400px">
            <Spinner size="xl" color="brand.500" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error || !booking) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Booking not found. Please check the booking ID.'}
          </Alert>
          <Button 
            as="a" 
            href="/tenant/bookings" 
            mt={4} 
            colorScheme="brand"
          >
            Back to My Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  // Derived states
  const isPending = booking.status === 'pending';
  const isApproved = booking.status === 'approved';
  const isRejected = booking.status === 'rejected';
  const isCancelled = booking.status === 'cancelled';
  const isCompleted = booking.status === 'completed';
  const hasInvoice = booking.invoice != null;

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button
          size="sm"
          variant="outline"
          onClick={() => navigate('/tenant/bookings')}
          mb={4}
        >
          ← Back to My Bookings
        </Button>
        
        <Flex 
          direction={{ base: 'column', md: 'row' }}
          justify="space-between"
          align={{ base: 'flex-start', md: 'center' }}
          mb={6}
        >
          <Box>
            <Heading as="h1" size="xl">
              Booking #{booking.booking_id}
            </Heading>
            <Text color="gray.500">
              {formatBookingDate(booking.created_at || booking.createdAt)}
            </Text>
          </Box>
          
          <Badge 
            colorScheme={getStatusColor(booking.status)}
            fontSize="md"
            py={1}
            px={3}
            borderRadius="md"
            mt={{ base: 2, md: 0 }}
          >
            {booking.status.toUpperCase()}
          </Badge>
        </Flex>
        
        {/* Status-based alerts */}
        {isPending && (
          <Alert status="info" mb={6} borderRadius="md">
            <AlertIcon />
            Your booking is awaiting approval. You will be notified when it's approved.
          </Alert>
        )}
        
        {isRejected && (
          <Alert status="error" mb={6} borderRadius="md">
            <AlertIcon />
            Your booking has been rejected. 
            {booking.approvals?.length > 0 && booking.approvals[0].comments && (
              <span> Reason: {booking.approvals[0].comments}</span>
            )}
          </Alert>
        )}
        
        {isApproved && !hasInvoice && (
          <Alert status="warning" mb={6} borderRadius="md">
            <AlertIcon />
            Your booking has been approved. An invoice will be generated shortly.
          </Alert>
        )}
        
        {isApproved && hasInvoice && booking.invoice.status === 'pending' && (
          <Alert status="warning" mb={6} borderRadius="md">
            <AlertIcon />
            Payment is required to confirm your booking. Please check your invoice.
          </Alert>
        )}
        
        <SimpleGrid columns={{ base: 1, lg: 3 }} spacing={6}>
          {/* Main content - left and middle columns */}
          <Box gridColumn={{ lg: "span 2" }}>
            {/* Room details card */}
            <Card bg={cardBgColor} mb={6}>
              <CardBody>
                <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={6}>
                  <Box>                    <Image
                      src={booking.room?.image_url || getRoomImage(booking.room?.classification)}
                      alt={getStringValue(booking.room?.name)}
                      borderRadius="md"
                      objectFit="cover"
                      height="200px"
                      width="100%"
                    />
                  </Box>
                  <Box>                    <Heading as="h2" size="md" mb={2}>
                      {getStringValue(booking.room?.name)}
                    </Heading><Badge colorScheme={
                      getStringValue(booking.room?.classification) === 'VIP' ? 'purple' : 
                      getStringValue(booking.room?.classification) === 'ruang_rapat' ? 'orange' :
                      getStringValue(booking.room?.classification) === 'perempuan' ? 'pink' : 'blue'
                    }>
                      {getStringValue(booking.room?.classification)}
                    </Badge>
                    
                    <VStack align="start" spacing={2} mt={4}>
                      <HStack>
                        <Icon as={FaCalendar} />
                        <Text>
                          {formatBookingDate(booking.start_date || booking.check_in || booking.startDate || booking.checkIn)} - {formatBookingDate(booking.end_date || booking.check_out || booking.endDate || booking.checkOut)}
                        </Text>
                      </HStack>
                      <Text>                        {booking.room?.capacity} person(s) · {getStringValue(booking.room?.rental_type)} rate
                      </Text>
                      <Text fontWeight="bold">
                        Rp {booking.room?.rate?.toLocaleString('id-ID')} / {getStringValue(booking.room?.rental_type) === 'harian' ? 'day' : 'month'}
                      </Text>
                    </VStack>
                  </Box>
                </SimpleGrid>
              </CardBody>
            </Card>
            
            {/* Booking timeline */}
            <Card bg={cardBgColor} mb={6}>
              <CardHeader>
                <Heading size="md">Booking Timeline</Heading>
              </CardHeader>
              <CardBody>
                <VStack spacing={4} align="stretch">
                  <HStack>
                    <Icon as={FaCalendar} color="green.500" boxSize={5} />
                    <Box>
                      <Text fontWeight="bold">Booking Created</Text>
                      <Text fontSize="sm" color="gray.500">{formatBookingDate(booking.created_at || booking.createdAt)}</Text>
                    </Box>
                  </HStack>
                  
                  {booking.approvals && booking.approvals.map((approval, index) => (
                    <HStack key={index}>
                      <Icon 
                        as={approval.approved ? FaCheck : FaTimes} 
                        color={approval.approved ? "green.500" : "red.500"} 
                        boxSize={5} 
                      />
                      <Box>
                        <Text fontWeight="bold">
                          Booking {approval.approved ? 'Approved' : 'Rejected'}
                        </Text>
                        <Text fontSize="sm" color="gray.500">{formatBookingDate(approval.acted_at || approval.actedAt)}</Text>
                        {approval.comments && <Text fontSize="sm" mt={1}>{approval.comments}</Text>}
                      </Box>
                    </HStack>
                  ))}
                  
                  {isCancelled && (
                    <HStack>
                      <Icon as={FaTimes} color="red.500" boxSize={5} />
                      <Box>
                        <Text fontWeight="bold">Booking Cancelled</Text>
                        <Text fontSize="sm" color="gray.500">{formatBookingDate(booking.updated_at || booking.updatedAt)}</Text>
                      </Box>
                    </HStack>
                  )}
                  
                  {isCompleted && (
                    <HStack>
                      <Icon as={FaCheck} color="green.500" boxSize={5} />
                      <Box>
                        <Text fontWeight="bold">Stay Completed</Text>
                        <Text fontSize="sm" color="gray.500">{formatBookingDate(booking.updated_at || booking.updatedAt)}</Text>
                      </Box>
                    </HStack>
                  )}
                  
                  {hasInvoice && (
                    <HStack>
                      <Icon as={FaFileInvoice} color="blue.500" boxSize={5} />
                      <Box>
                        <Text fontWeight="bold">
                          Invoice {booking.invoice.status.charAt(0).toUpperCase() + booking.invoice.status.slice(1)}
                        </Text>
                        <Text fontSize="sm" color="gray.500">
                          {formatBookingDate(booking.invoice.issued_at || booking.invoice.issuedAt)}
                        </Text>
                        <Text fontSize="sm">
                          Rp {booking.invoice.amount?.toLocaleString('id-ID')}
                        </Text>
                      </Box>
                    </HStack>
                  )}
                </VStack>
              </CardBody>
            </Card>
          </Box>
          
          {/* Sidebar */}
          <Box>
            {/* Booking summary card */}
            <Card bg={cardBgColor} mb={6}>
              <CardHeader pb={2}>
                <Heading size="md">Booking Summary</Heading>
              </CardHeader>
              <CardBody>
                <VStack spacing={3} align="stretch">
                  <Box>
                    <Text fontSize="sm" color="gray.500">Status</Text>
                    <Badge colorScheme={getStatusColor(booking.status)}>
                      {booking.status.toUpperCase()}
                    </Badge>
                  </Box>
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Booking ID</Text>
                    <Text fontWeight="medium">#{booking.booking_id}</Text>
                  </Box>
                    <Box>
                    <Text fontSize="sm" color="gray.500">Room</Text>
                    <Text fontWeight="medium">{getStringValue(booking.room?.name) || 'N/A'}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Booking Period</Text>
                    <Text fontWeight="medium">
                      {formatBookingDate(booking.start_date || booking.check_in || booking.startDate || booking.checkIn)} to {formatBookingDate(booking.end_date || booking.check_out || booking.endDate || booking.checkOut)}
                    </Text>
                  </Box>
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Duration</Text>
                    <Text fontWeight="medium">
                      {calculateDuration()}
                    </Text>
                  </Box>
                  
                  <Divider />
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Amount</Text>
                    <Text fontWeight="bold" fontSize="xl">
                      {hasInvoice 
                        ? `Rp ${booking.invoice.amount?.toLocaleString('id-ID')}` 
                        : booking.room
                          ? `Rp ${calculateAmount().toLocaleString('id-ID')}`
                          : 'Not calculated'
                      }
                    </Text>
                  </Box>
                  
                  {hasInvoice && (
                    <Box>
                      <Text fontSize="sm" color="gray.500">Payment Status</Text>
                      <Badge colorScheme={
                        booking.invoice.status === 'paid' ? 'green' : 
                        booking.invoice.status === 'pending' ? 'yellow' : 
                        'red'
                      }>
                        {booking.invoice.status.toUpperCase()}
                      </Badge>
                    </Box>
                  )}
                </VStack>
              </CardBody>
            </Card>
            
            {/* Action buttons */}
            <Card bg={cardBgColor}>
              <CardBody>
                <VStack spacing={3} width="100%">
                  {isPending && (
                    <Button 
                      colorScheme="red" 
                      width="full" 
                      variant="outline"
                      onClick={handleCancelBooking}
                      isLoading={cancellingBooking}
                      loadingText="Cancelling..."
                    >
                      Cancel Booking
                    </Button>
                  )}
                  
                  {hasInvoice && (
                    <Button 
                      as={Link} 
                      to={`/tenant/invoices/${booking.invoice.invoice_id}`} 
                      colorScheme="brand" 
                      width="full"
                    >
                      {booking.invoice.status === 'pending' ? 'Make Payment' : 'View Invoice'}
                    </Button>
                  )}
                  
                  {isApproved && !hasInvoice && (
                    <Button 
                      isDisabled
                      width="full"
                      variant="outline"
                    >
                      Awaiting Invoice
                    </Button>
                  )}
                  
                  <Button 
                    as={Link} 
                    to={`/tenant/rooms/${booking.room?.room_id}`} 
                    colorScheme="gray" 
                    width="full" 
                    variant="outline"
                  >
                    View Room Details
                  </Button>
                  
                  {isCompleted && (
                    <Button 
                      as={Link} 
                      to={`/tenant/issues/create?booking_id=${booking.booking_id}`} 
                      width="full" 
                      variant="outline"
                    >
                      Report an Issue
                    </Button>
                  )}
                </VStack>
              </CardBody>
            </Card>
          </Box>
        </SimpleGrid>
      </Container>
      
      {/* Confirmation Dialog for Cancellation */}
      <AlertDialog
        isOpen={isOpen}
        leastDestructiveRef={cancelRef}
        onClose={onClose}
      >
        <AlertDialogOverlay>
          <AlertDialogContent>
            <AlertDialogHeader fontSize="lg" fontWeight="bold">
              Cancel Booking
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to cancel this booking? This action cannot be undone.
            </AlertDialogBody>

            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                No, Keep Booking
              </Button>
              <Button 
                colorScheme="red" 
                onClick={confirmCancellation} 
                ml={3}
                isLoading={cancellingBooking}
              >
                Yes, Cancel Booking
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </TenantLayout>
  );
};

export default BookingDetail;
