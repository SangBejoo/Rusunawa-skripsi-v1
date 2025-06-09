import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Badge,
  Button,
  HStack,
  VStack,
  Divider,
  Grid,
  GridItem,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Spinner,
  useToast,
  Card,
  CardHeader,
  CardBody,
  Stack,
  Link,
  Icon,
  useColorModeValue,
  useDisclosure,
  Flex,
  Image,
  SimpleGrid,
  List,
  ListItem,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Stepper,
  Step,
  StepIndicator,
  StepStatus,
  StepIcon,
  StepNumber,
  StepTitle,
  StepDescription,
  StepSeparator
} from '@chakra-ui/react';
import { 
  FaCalendar, 
  FaMoneyBill, 
  FaUser, 
  FaBed, 
  FaMapMarkerAlt,
  FaArrowLeft,
  FaExclamationTriangle,
  FaCheckCircle,
  FaTimesCircle,
  FaUserClock,
  FaCalendarAlt,
  FaUserAlt,
  FaFileInvoice,
  FaCreditCard,
  FaSignOutAlt,
  FaPrint,
  FaPhone,
  FaEnvelope
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import BookingTimeline from '../../components/booking/BookingTimeline';
import bookingService from '../../services/bookingService';
import { formatCurrency } from '../../components/helpers/typeConverters';
import { validateId } from '../../utils/apiUtils';

const BookingDetail = () => {
  const { bookingId } = useParams(); // Get booking ID from URL
  const navigate = useNavigate();
  const toast = useToast();
  
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [cancelling, setCancelling] = useState(false);
  
  // Colors
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const cancelModal = useDisclosure();
  
  // Format date time
  const formatDateTime = (dateString) => {
    if (!dateString) return 'N/A';
    const date = new Date(dateString);
    return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
  };
  
  // Format date range
  const formatDateRange = (startDate, endDate) => {
    if (!startDate || !endDate) return 'N/A';
    const start = new Date(startDate);
    const end = new Date(endDate);
    return `${start.toLocaleDateString()} - ${end.toLocaleDateString()}`;
  };
  
  // Get status color based on booking status
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'cancelled': return 'red';
      case 'completed': return 'blue';
      default: return 'gray';
    }
  };
  
  // Format booking status for display
  const formatBookingStatus = (status) => {
    if (!status) return 'Unknown';
    const formatted = status.charAt(0).toUpperCase() + status.slice(1).toLowerCase();
    return formatted;
  };
  
  // Get current booking status (for the stepper)
  const getBookingStatus = (status) => {
    switch (status?.toLowerCase()) {
      case 'pending': return 0;
      case 'approved': return 1;
      case 'completed': return 3;
      case 'cancelled': 
      case 'rejected': return 4;
      default: return 0;
    }
  };
  
  // Check if booking can be cancelled
  const canCancel = (booking) => {
    if (!booking) return false;
    return ['pending', 'approved'].includes(booking.status?.toLowerCase());
  };
  
  // Fetch booking data
  useEffect(() => {
    const fetchBookingData = async () => {
      // Safely validate and convert the bookingId
      const validBookingId = validateId(bookingId) || 0;
      if (!validBookingId) {
        setError("Invalid booking ID");
        setLoading(false);
        return;
      }
      
      try {
        setLoading(true);
        setError(null);
        
        const response = await bookingService.getBooking(validBookingId);
        console.log("Booking data:", response);
        
        if (response && response.booking) {
          setBooking(response.booking);
        } else {
          setError("Booking not found");
        }
      } catch (err) {
        console.error("Error fetching booking details:", err);
        setError("Failed to load booking details. Please try again.");
      } finally {
        setLoading(false);
      }
    };
    
    fetchBookingData();
  }, [bookingId]);
  
  // Cancel booking
  const handleCancelBooking = async () => {
    setCancelling(true);
    try {
      await bookingService.cancelBooking(booking.bookingId);
      toast({
        title: "Booking Cancelled",
        description: "Your booking has been cancelled successfully.",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      // Refresh booking data
      const response = await bookingService.getBooking(booking.bookingId);
      setBooking(response.booking);
      
      cancelModal.onClose();
    } catch (error) {
      console.error("Error cancelling booking:", error);
      toast({
        title: "Error",
        description: "Failed to cancel booking. Please try again.",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setCancelling(false);
    }
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex direction="column" align="center" justify="center" minH="50vh">
            <Spinner size="xl" thickness="4px" color="blue.500" mb={4} />
            <Text>Loading booking details...</Text>
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error || !booking) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Button 
            leftIcon={<Icon as={FaArrowLeft} />}
            mb={6}
            onClick={() => navigate('/tenant/bookings')}
            variant="outline"
          >
            Back to Bookings
          </Button>
          
          <Alert status="error" borderRadius="lg">
            <AlertIcon />
            {error || "Booking not found"}
          </Alert>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button 
          leftIcon={<Icon as={FaArrowLeft} />}
          mb={6}
          onClick={() => navigate('/tenant/bookings')}
          variant="outline"
        >
          Back to Bookings
        </Button>
        
        {/* Booking Header */}
        <Box mb={6}>
          <Heading size="lg" mb={2}>
            Booking #{booking.bookingId}
          </Heading>
          
          <HStack spacing={4} mb={4}>
            <Badge colorScheme={getStatusColor(booking.status)} fontSize="md" px={2} py={1} borderRadius="md">
              {formatBookingStatus(booking.status)}
            </Badge>
          </HStack>
          
          {/* Status-specific alerts */}
          {booking.status === 'pending' && (
            <Alert status="warning" mb={4} borderRadius="md">
              <AlertIcon as={FaExclamationTriangle} />
              <AlertTitle>Pending Approval</AlertTitle>
              <AlertDescription>Your booking is pending approval from the administrator.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'approved' && (
            <Alert status="success" mb={4} borderRadius="md">
              <AlertIcon as={FaCheckCircle} />
              <AlertTitle>Booking Approved</AlertTitle>
              <AlertDescription>Your booking has been approved. Please proceed with payment.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'rejected' && (
            <Alert status="error" mb={4} borderRadius="md">
              <AlertIcon as={FaTimesCircle} />
              <AlertTitle>Booking Rejected</AlertTitle>
              <AlertDescription>Your booking request was rejected. Please contact support for more information.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'cancelled' && (
            <Alert status="error" mb={4} borderRadius="md">
              <AlertIcon as={FaTimesCircle} />
              <AlertTitle>Booking Cancelled</AlertTitle>
              <AlertDescription>This booking has been cancelled.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'active' && (
            <Alert status="info" mb={4} borderRadius="md">
              <AlertIcon as={FaUserClock} />
              <AlertTitle>Active Stay</AlertTitle>
              <AlertDescription>You are currently staying in this room.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'completed' && (
            <Alert status="success" mb={4} borderRadius="md">
              <AlertIcon as={FaCheckCircle} />
              <AlertTitle>Stay Completed</AlertTitle>
              <AlertDescription>Your stay has been completed. Thank you for choosing our accommodation.</AlertDescription>
            </Alert>
          )}
          
          {booking.status === 'no_show' && (
            <Alert status="warning" mb={4} borderRadius="md">
              <AlertIcon as={FaExclamationTriangle} />
              <AlertTitle>No Show</AlertTitle>
              <AlertDescription>You did not check in for this booking.</AlertDescription>
            </Alert>
          )}
        </Box>
        
        {/* Booking Timeline */}
        <Box 
          bg={bgColor} 
          borderWidth="1px" 
          borderRadius="lg" 
          p={6} 
          mb={6}
          boxShadow="sm"
        >
          <Heading size="md" mb={5}>Booking Progress</Heading>
          
          <Stepper index={getBookingStatus(booking.status)} colorScheme="blue" mb={4}>
            <Step>
              <StepIndicator>
                <StepStatus 
                  complete={<StepIcon />} 
                  incomplete={<StepNumber />} 
                  active={<StepNumber />} 
                />
              </StepIndicator>
              
              <Box flexShrink="0">
                <StepTitle>Request</StepTitle>
                <StepDescription>Booking submitted</StepDescription>
              </Box>
              <StepSeparator />
            </Step>
            
            <Step>
              <StepIndicator>
                <StepStatus 
                  complete={<StepIcon />} 
                  incomplete={<StepNumber />} 
                  active={<StepNumber />} 
                />
              </StepIndicator>
              
              <Box flexShrink="0">
                <StepTitle>Approved</StepTitle>
                <StepDescription>Booking confirmed</StepDescription>
              </Box>
              <StepSeparator />
            </Step>
            
            <Step>
              <StepIndicator>
                <StepStatus 
                  complete={<StepIcon />} 
                  incomplete={<StepNumber />} 
                  active={<StepNumber />} 
                />
              </StepIndicator>
              
              <Box flexShrink="0">
                <StepTitle>Check-in</StepTitle>
                <StepDescription>Room occupied</StepDescription>
              </Box>
              <StepSeparator />
            </Step>
            
            <Step>
              <StepIndicator>
                <StepStatus 
                  complete={<StepIcon />} 
                  incomplete={<StepNumber />} 
                  active={<StepNumber />} 
                />
              </StepIndicator>
              
              <Box flexShrink="0">
                <StepTitle>Completed</StepTitle>
                <StepDescription>Stay finished</StepDescription>
              </Box>
            </Step>
          </Stepper>
        </Box>
        
        {/* Room Details */}
        <Box 
          bg={bgColor} 
          borderWidth="1px" 
          borderRadius="lg" 
          p={6} 
          mb={6}
          boxShadow="sm"
        >
          <Heading size="md" mb={4}>Room Details</Heading>
          
          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
            {/* Room Information */}
            <Flex direction="column" spacing={4}>
              <Heading size="sm" mb={2}>
                {booking.room?.name || `Room #${booking.roomId}`}
              </Heading>
              
              <Text mb={3}>{booking.room?.description || 'No description provided.'}</Text>
              
              <Flex align="center" mb={3}>
                <Icon as={FaCalendarAlt} mr={2} color="blue.500" />
                <Box>
                  <Text fontWeight="medium">Stay Period</Text>
                  <Text>{formatDateRange(booking.checkInDate, booking.checkOutDate)}</Text>
                </Box>
              </Flex>
              
              <Flex align="center" mb={3}>
                <Icon as={FaBed} mr={2} color="blue.500" />
                <Box>
                  <Text fontWeight="medium">Capacity</Text>
                  <Text>{booking.room?.capacity || 1} {booking.room?.capacity !== 1 ? 'persons' : 'person'}</Text>
                </Box>
              </Flex>
              
              <Flex align="center" mb={3}>
                <Icon as={FaUserAlt} mr={2} color="blue.500" />
                <Box>
                  <Text fontWeight="medium">Classification</Text>
                  <Text>{booking.room?.classification?.name || 'Standard Room'}</Text>
                </Box>
              </Flex>
            </Flex>
            
            {/* Room Image */}
            <Box>
              <Image
                src={booking.room?.imageUrl || `https://source.unsplash.com/random/800x600/?hotel,room`}
                alt={booking.room?.name || 'Room image'}
                borderRadius="md"
                objectFit="cover"
                width="100%"
                height="200px"
              />
            </Box>
          </SimpleGrid>
        </Box>
        
        {/* Payment Details */}
        <Box 
          bg={bgColor} 
          borderWidth="1px" 
          borderRadius="lg" 
          p={6} 
          mb={6}
          boxShadow="sm"
        >
          <Heading size="md" mb={4}>Payment Details</Heading>
          
          <List spacing={3}>
            <ListItem>
              <Text fontWeight="bold">Booking Amount</Text>
              <Text fontSize="xl" color="green.600">
                {formatCurrency(booking.totalAmount)}
              </Text>
            </ListItem>
            
            <ListItem>
              <Text fontWeight="bold">Payment Status</Text>
              <Badge colorScheme={booking.isPaid ? 'green' : 'yellow'} fontSize="sm" px={2} py={0.5}>
                {booking.isPaid ? 'Paid' : 'Pending Payment'}
              </Badge>
            </ListItem>
            
            {booking.paidAt && booking.isPaid && (
              <ListItem>
                <Text fontWeight="bold">Paid on</Text>
                <Text>{formatDateTime(booking.paidAt)}</Text>
              </ListItem>
            )}
          </List>
          
          {/* Payment Actions */}
          <HStack spacing={4} mt={4}>
            {(!booking.isPaid && booking.status === 'approved') && (
              <Button 
                leftIcon={<Icon as={FaFileInvoice} />}
                colorScheme="blue"
                onClick={() => navigate(`/tenant/bookings/${booking.bookingId}/payment`)}
              >
                Pay Now
              </Button>
            )}
            
            {(booking.isPaid) && (
              <Button
                leftIcon={<Icon as={FaCreditCard} />}
                variant="outline"
                colorScheme="green"
                onClick={() => navigate(`/tenant/invoices/${booking.invoiceId}`)}
              >
                View Invoice
              </Button>
            )}
          </HStack>
        </Box>
        
        {/* Action Buttons */}
        <Box 
          bg={bgColor}
          borderWidth="1px" 
          borderRadius="lg" 
          p={6} 
          mb={6}
          boxShadow="sm"
        >
          <Heading size="md" mb={4}>Actions</Heading>
          
          <HStack spacing={4} wrap="wrap">
            {/* Check-in action */}
            {booking.status === 'approved' && booking.isPaid && (
              <Button
                leftIcon={<Icon as={FaUserClock} />}
                colorScheme="green"
                onClick={() => navigate(`/tenant/bookings/${booking.bookingId}/check-in`)}
              >
                Check In
              </Button>
            )}
            
            {/* Check-out action */}
            {booking.status === 'active' && (
              <Button
                leftIcon={<Icon as={FaSignOutAlt} />}
                colorScheme="blue"
                onClick={() => navigate(`/tenant/bookings/${booking.bookingId}/check-out`)}
              >
                Check Out
              </Button>
            )}
            
            {/* View invoice */}
            {booking.invoiceId && (
              <Button
                leftIcon={<Icon as={FaFileInvoice} />}
                variant="outline"
                onClick={() => navigate(`/tenant/invoices/${booking.invoiceId}`)}
              >
                View Invoice
              </Button>
            )}
            
            <Button 
              leftIcon={<Icon as={FaPrint} />}
              variant="outline"
              onClick={() => window.print()}
            >
              Print Details
            </Button>
            
            {/* Cancel booking */}
            {canCancel(booking) && (
              <Button
                leftIcon={<Icon as={FaTimesCircle} />}
                colorScheme="red"
                variant="outline"
                onClick={cancelModal.onOpen}
              >
                Cancel Booking
              </Button>
            )}
          </HStack>
        </Box>
        
        {/* Contact Information */}
        <Box 
          bg={bgColor}
          borderWidth="1px" 
          borderRadius="lg" 
          p={6}
          boxShadow="sm"
        >
          <Heading size="md" mb={4}>Need Help?</Heading>
          
          <Text mb={4}>If you have any questions about your booking, please contact us:</Text>
          
          <Flex align="center" mb={2}>
            <Icon as={FaPhone} mr={3} color="blue.500" />
            <Text>+62 21 5555-5555</Text>
          </Flex>
          
          <Flex align="center">
            <Icon as={FaEnvelope} mr={3} color="blue.500" />
            <Text>support@rusunawa.co.id</Text>
          </Flex>
        </Box>
        
        {/* Cancellation Confirmation Modal */}
        <Modal isOpen={cancelModal.isOpen} onClose={cancelModal.onClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Cancel Booking</ModalHeader>
            <ModalCloseButton />
            <ModalBody pb={6}>
              <Alert status="warning" borderRadius="md">
                <AlertIcon />
                <Box>
                  <AlertTitle>Are you sure?</AlertTitle>
                  <AlertDescription>
                    This action cannot be undone. Your booking for 
                    {booking.room?.name || `Room #${booking.roomId}`} 
                    during {formatDateRange(booking.checkInDate, booking.checkOutDate)} 
                    will be cancelled.
                  </AlertDescription>
                </Box>
              </Alert>
            </ModalBody>
            <ModalFooter>
              <Button onClick={cancelModal.onClose} mr={3} isDisabled={cancelling}>No, Keep My Booking</Button>
              <Button 
                colorScheme="red" 
                onClick={handleCancelBooking}
                isLoading={cancelling}
                loadingText="Cancelling..."
              >
                Yes, Cancel Booking
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>
      </Container>
    </TenantLayout>
  );
};

export default BookingDetail;
