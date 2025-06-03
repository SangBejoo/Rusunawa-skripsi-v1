import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import {
  Box,
  Button,
  Heading,
  Text,
  Spinner,
  Alert,
  AlertIcon,
  VStack,
  HStack,
  Stack,
  Tag,
  Badge,
  Avatar,
  Divider,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  SimpleGrid,
  Grid,
  GridItem,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Flex,
  Icon,
  Image,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Tooltip,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea,
  useToast,
  useColorModeValue
} from '@chakra-ui/react';
import { 
  FiArrowLeft, 
  FiEdit, 
  FiPrinter, 
  FiCalendar, 
  FiClock, 
  FiUser, 
  FiHome, 
  FiFileText, 
  FiDollarSign,
  FiMail,
  FiPhone,
  FiInfo,
  FiCheck,
  FiX,
  FiMoreVertical,
  FiCheckCircle,
  FiXCircle,
  FiAlertCircle
} from 'react-icons/fi';
import bookingService from '../../../services/bookingService';
import { isValidBookingId } from '../../../utils/bookingUtils';
import { useAuth } from '../../../utils/authContext'; // Add this import at the top with other imports
import { getStringValue, getClassificationString, getRentalTypeString, getInvoiceId, isValidInvoiceId, getTenantTypeString, getTenantName, getTenantEmail } from '../../../utils/stringUtils';

const BookingDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { user } = useAuth(); // Get the authenticated user
  
  useEffect(() => {
    // Add debug logging to check the user object when component mounts
    console.log("Admin BookingDetail: Current authenticated user:", user);
  }, [user]);
  
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [processingAction, setProcessingAction] = useState(false);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const [actionType, setActionType] = useState('');
  const [actionComment, setActionComment] = useState('');
  
  // Color modes
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const iconBgColor = useColorModeValue('brand.50', 'gray.600');
  const iconColor = useColorModeValue('brand.500', 'brand.200');
  const timelineBg = useColorModeValue('gray.100', 'gray.700');
  const timelineActiveBg = useColorModeValue('brand.50', 'gray.600');
  
  useEffect(() => {
    console.log("Admin BookingDetail: Received ID from useParams:", id, "(type:", typeof id + ")");

    // Explicitly log the result of isValidBookingId
    const isIdValid = isValidBookingId(id);
    console.log(`Admin BookingDetail: isValidBookingId('${id}') returned:`, isIdValid);

    if (!isIdValid) {
      console.error("Admin BookingDetail: The booking ID from URL is invalid or missing. ID:", id);
      toast({
        title: 'Invalid Booking ID',
        description: `The booking ID "${id}" from the URL is invalid or missing. Please check the link or go back to the bookings list.`,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
      navigate('/admin/bookings'); // Redirect if ID is invalid
      return;
    }

    fetchBookingDetails();
  }, [id, navigate, toast, user]);

  const fetchBookingDetails = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log("Admin BookingDetail: Attempting to fetch booking with validated ID:", id);
      const response = await bookingService.getBooking(id);
      
      if (response && response.booking) {
        // CRITICAL: Inspect this log in your browser's developer console
        // This will show you the *actual* field names and structure for dates.
        console.log("Admin BookingDetail: Received booking object (PLEASE INSPECT THIS CAREFULLY!):", JSON.stringify(response.booking, null, 2));
        setBooking(response.booking);
      } else {
        throw new Error('Booking data not found in API response.');
      }
    } catch (err) {
      console.error("Admin BookingDetail: Error fetching booking details:", err);
      setError(err.message || 'Could not retrieve booking details.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleActionClick = (type) => {
    setActionType(type);
    setActionComment('');
    onOpen();
  };
  
  const handleActionSubmit = async () => {
    setProcessingAction(true);
    try {
      // Debug logging to understand what user object contains
      console.log("Admin BookingDetail - handleActionSubmit: User object:", user);
      
      // Get admin ID from the authenticated user
      const adminId = user?.id || user?.user_id || user?.userId;
      console.log("Admin BookingDetail - handleActionSubmit: Extracted adminId:", adminId);
      
      // Check if we have a valid admin ID
      if (!adminId) {
        toast({
          title: "Authentication error",
          description: "Could not determine your user ID. Please try logging in again.",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
        onClose();
        return;
      }
      
      // Use a hardcoded numeric ID temporarily if in development environment
      // This is a temporary solution until the auth system is properly integrated
      const effectiveAdminId = process.env.NODE_ENV === 'development' && !adminId ? 1 : adminId;
      
      console.log("Admin BookingDetail - handleActionSubmit: Using effectiveAdminId:", effectiveAdminId);
      
      if (actionType === 'approve') {
        await bookingService.approveBooking(id, effectiveAdminId, true, actionComment);
        toast({
          title: 'Booking approved',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
      } else if (actionType === 'reject') {
        await bookingService.approveBooking(id, effectiveAdminId, false, actionComment);
        toast({
          title: 'Booking rejected',
          status: 'info',
          duration: 3000,
          isClosable: true,
        });
      } else if (actionType === 'complete') {
        await bookingService.updateBookingStatus(id, 'completed');
        toast({
          title: 'Booking marked as completed',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
      } else if (actionType === 'cancel') {
        await bookingService.updateBookingStatus(id, 'cancelled');
        toast({
          title: 'Booking cancelled',
          status: 'info',
          duration: 3000,
          isClosable: true,
        });
      }
      
      // Refresh booking details
      fetchBookingDetails();
      onClose();
    } catch (error) {
      console.error("Admin BookingDetail - handleActionSubmit: Error:", error);
      toast({
        title: 'Action failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingAction(false);
    }
  };
  
  // Utility to parse various timestamp formats to a Date object
  const parseTimestampToDate = (timestampInput, fieldName = "timestamp") => {
    if (timestampInput === null || typeof timestampInput === 'undefined') {
      console.warn(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Input is null or undefined.`);
      return null;
    }
    if (timestampInput instanceof Date && !isNaN(timestampInput)) {
      // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Input is already a valid Date object:`, timestampInput);
      return timestampInput;
    }

    // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Attempting to parse input:`, JSON.stringify(timestampInput), `(type: ${typeof timestampInput})`);

    let date = null;

    if (typeof timestampInput === 'object') {
      if (typeof timestampInput.seconds === 'number') {
        date = new Date(timestampInput.seconds * 1000 + (timestampInput.nanos || 0) / 1000000);
        // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Parsed from {seconds, nanos} to:`, date);
      } else if (typeof timestampInput.seconds === 'string') {
        const seconds = Number(timestampInput.seconds);
        const nanos = timestampInput.nanos ? Number(timestampInput.nanos) : 0;
        if (!isNaN(seconds)) {
          date = new Date(seconds * 1000 + nanos / 1000000);
          // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Parsed from string {seconds, nanos} to:`, date);
        }
      }
    } else if (typeof timestampInput === 'string') {
      // Try parsing common string formats
      date = new Date(timestampInput);
      if (isNaN(date.getTime())) { // If standard parsing fails, try specific formats if necessary
        // Example: if dates are like "DD/MM/YYYY", you might need custom parsing here
        // console.warn(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Standard string parsing failed for:`, timestampInput);
        date = null; // Reset if parsing failed
      } else {
        // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Parsed from string to:`, date);
      }
    } else if (typeof timestampInput === 'number') { // Assuming epoch milliseconds
      date = new Date(timestampInput);
      // console.log(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: Parsed from number to:`, date);
    }
    
    if (date && !isNaN(date.getTime())) {
      return date;
    }
    
    console.warn(`Admin BookingDetail - parseTimestampToDate for [${fieldName}]: COULD NOT PARSE timestamp. Original input:`, JSON.stringify(timestampInput));
    return null;
  };

  // Helper to display date
  const formatDate = (timestampInput, fieldName = "date") => {
    const date = parseTimestampToDate(timestampInput, fieldName);
    if (!date) return 'N/A';
    return date.toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric'
    });
  };
  
  // Helper to display date with time
  const formatDateTime = (timestampInput, fieldName = "datetime") => {
    const date = parseTimestampToDate(timestampInput, fieldName);
    if (!date) return 'N/A';
    return date.toLocaleString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };
  
  // Helper to get status color
  const getStatusColor = (status) => {
    switch (status) {
      case 'approved': return 'green';
      case 'pending': return 'yellow';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      case 'completed': return 'blue';
      default: return 'gray';
    }
  };
  
  // Helper to get status icon
  const getStatusIcon = (status) => {
    switch (status) {
      case 'approved': return FiCheckCircle;
      case 'pending': return FiClock;
      case 'rejected': return FiXCircle;
      case 'cancelled': return FiX;
      case 'completed': return FiCheck;
      default: return FiInfo;
    }
  };
  
  // Calculate booking duration in days
  const calculateDuration = (startDateInput, endDateInput) => {
    console.log("Admin BookingDetail - calculateDuration: Inputs - Start:", JSON.stringify(startDateInput), "End:", JSON.stringify(endDateInput));
    const start = parseTimestampToDate(startDateInput, "duration_start_date");
    const end = parseTimestampToDate(endDateInput, "duration_end_date");

    if (!start || !end) {
      console.warn('Admin BookingDetail - calculateDuration: Invalid or missing start/end dates AFTER parsing. Parsed Start:', start, "Parsed End:", end);
      return 'N/A';
    }
    
    const diffTime = Math.abs(end.getTime() - start.getTime());
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
     if (isNaN(diffDays)) {
      console.warn('Admin BookingDetail - calculateDuration: diffDays is NaN. Parsed Start:', start, "Parsed End:", end);
      return 'N/A';
    }
    if (diffDays === 0 && booking?.room?.rentalType === 'harian') {
        return '1 day';
    }
    if (diffDays < 0) { // Should not happen
        console.warn('Admin BookingDetail - calculateDuration: Negative duration, returning N/A. Start:', start, 'End:', end);
        return 'N/A';
    }
    return `${diffDays} day${diffDays !== 1 ? 's' : ''}`;
  };
    // Calculate amount based on room rate and duration
  const calculateAmount = () => {
    if (!booking || !booking.room || typeof booking.room.rate !== 'number') {
      console.warn('Admin BookingDetail - calculateAmount: Pre-condition failed - Missing booking, room, or room rate. Booking:', booking);
      return 'N/A';
    }

    // If we have totalAmount directly on the booking, use that instead of calculating
    if (booking.totalAmount && typeof booking.totalAmount === 'number') {
      return new Intl.NumberFormat('id-ID', {
        style: 'currency', 
        currency: 'IDR',
        maximumFractionDigits: 0
      }).format(booking.totalAmount);
    }

    // If we need to calculate it manually (fallback)
    // Try common variations for date field names
    const startDateValue = booking.startDate || booking.start_date || booking.check_in || booking.checkIn;
    const endDateValue = booking.endDate || booking.end_date || booking.check_out || booking.checkOut;
    console.log("Admin BookingDetail - calculateAmount: Raw date values for calculation - Start:", JSON.stringify(startDateValue), "End:", JSON.stringify(endDateValue));
    
    const startDate = parseTimestampToDate(startDateValue, "amount_start_date");
    const endDate = parseTimestampToDate(endDateValue, "amount_end_date");

    if (!startDate || !endDate) {
      console.warn('Admin BookingDetail - calculateAmount: Invalid or missing start/end dates for amount calculation AFTER parsing. Parsed StartDate:', startDate, 'Parsed EndDate:', endDate);
      return 'N/A';
    }
    
    const diffTime = Math.abs(endDate.getTime() - startDate.getTime());
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
    
    // Get rental type, handling both snake_case and camelCase, and object values
    const rentalTypeObj = booking.room.rental_type || booking.room.rentalType;
    const rentalType = getStringValue(rentalTypeObj);
    
    if (diffDays <= 0 && rentalType === 'harian') { 
        console.warn('calculateAmount: Duration is zero or negative for daily rental:', diffDays);
    }

    const dailyRate = Number(booking.room.rate);
    if (isNaN(dailyRate)) {
        console.warn('calculateAmount: Room rate is not a valid number:', booking.room.rate);
        return 'Amount N/A (Invalid Rate)';
    }
    
    // For daily rentals, if diffDays is 0 (e.g. same day check-in/out), charge for 1 day.
    // For monthly, it's a flat rate.
    const billingDays = rentalType === 'harian' ? Math.max(1, diffDays) : 1;
    const amount = dailyRate * billingDays;
    
    return new Intl.NumberFormat('id-ID', {
      style: 'currency', 
      currency: 'IDR',
      maximumFractionDigits: 0
    }).format(amount);
  };
  
  const getStatusStep = (status) => {
    switch (status) {
      case 'pending': return 0;
      case 'approved': return 1;
      case 'completed': return 2;
      case 'rejected':
      case 'cancelled':
      default:
        return -1; // Special handling for rejected/cancelled
    }
  };

  if (loading) {
    return (
      <Flex justify="center" align="center" height="400px">
        <Spinner size="xl" color="brand.500" />
      </Flex>
    );
  }

  if (error || !booking) {
    return (
      <Box p={5}>
        <Alert status="error" variant="left-accent" borderRadius="md">
          <AlertIcon />
          <Box>
            <Heading size="md" mb={1}>Error Loading Booking</Heading>
            <Text>{error || 'Booking not found or an error occurred. Please ensure all booking data, especially dates and room information, is correctly populated in the database.'}</Text>
          </Box>
        </Alert>
        <Button mt={4} onClick={() => navigate('/admin/bookings')} leftIcon={<FiArrowLeft />}>
          Back to Bookings
        </Button>
      </Box>
    );
  }

  // YOU MUST VERIFY THESE FIELD NAMES AGAINST THE CONSOLE LOG of the `booking` object.
  const bookingIdDisplay = booking.bookingId || booking.booking_id || booking.id || 'N/A';
  const bookingStatus = booking.status || 'pending';

  // Date fields - prioritize proto names (camelCase), fallback to common alternatives / DB names (snake_case)
  // Log the source of each date field before attempting to parse/format
  const startDateRaw = booking.startDate || booking.start_date || booking.check_in || booking.checkIn;
  console.log(`Admin BookingDetail - startDateRaw selected:`, JSON.stringify(startDateRaw), `(from booking.startDate, booking.start_date, booking.check_in, or booking.checkIn)`);

  const endDateRaw = booking.endDate || booking.end_date || booking.check_out || booking.checkOut;
  console.log(`Admin BookingDetail - endDateRaw selected:`, JSON.stringify(endDateRaw), `(from booking.endDate, booking.end_date, booking.check_out, or booking.checkOut)`);
  
  const createdAtRaw = booking.createdAt || booking.created_at || booking.createdDate || booking.booking_created_at; // Added booking_created_at
  console.log(`Admin BookingDetail - createdAtRaw selected:`, JSON.stringify(createdAtRaw), `(from booking.createdAt, booking.created_at, booking.createdDate, or booking.booking_created_at)`);
  
  const formattedStartDate = formatDate(startDateRaw, "booking_start_date_display");
  const formattedEndDate = formatDate(endDateRaw, "booking_end_date_display");
  const formattedCreatedAt = formatDateTime(createdAtRaw, "booking_created_at_display");
  const durationDisplay = calculateDuration(startDateRaw, endDateRaw);
  const amountDisplay = calculateAmount();

  const statusStep = getStatusStep(bookingStatus);
  
  return (
    <Box p={5}>
      {/* Top navigation and header */}
      <Flex 
        justifyContent="space-between" 
        alignItems="center" 
        mb={5} 
        flexWrap={{base: "wrap", md: "nowrap"}}
        gap={4}
      >
        <Box>
          <Button 
            variant="outline" 
            leftIcon={<FiArrowLeft />}
            mb={2}
            onClick={() => navigate('/admin/bookings')} 
          >
            Back to Bookings
          </Button>
          <Heading as="h1" size="lg">
            Booking #{bookingIdDisplay}
          </Heading>
          <Text color="gray.500" fontSize="sm">Created {formattedCreatedAt}</Text>
        </Box>
        
        <HStack spacing={2} alignItems="center">
          <Badge 
            fontSize="md" 
            colorScheme={getStatusColor(bookingStatus)} 
            px={3} 
            py={1} 
            borderRadius="md"
            display="flex"
            alignItems="center"
          >
            <Icon as={getStatusIcon(bookingStatus)} mr={1} />
            {bookingStatus?.toUpperCase()}
          </Badge>
          
          <Menu>
            <MenuButton
              as={Button}
              variant="outline"
              rightIcon={<FiMoreVertical />}
            >
              Actions
            </MenuButton>
            <MenuList>
              {booking.status === 'pending' && (
                <>
                  <MenuItem 
                    icon={<FiCheckCircle color="green.500" />} 
                    onClick={() => handleActionClick('approve')}
                  >
                    Approve Booking
                  </MenuItem>
                  <MenuItem 
                    icon={<FiXCircle color="red.500" />} 
                    onClick={() => handleActionClick('reject')}
                  >
                    Reject Booking
                  </MenuItem>
                </>
              )}
              {booking.status === 'approved' && (
                <MenuItem 
                  icon={<FiCheck />} 
                  onClick={() => handleActionClick('complete')}
                >
                  Mark as Completed
                </MenuItem>
              )}
              {(booking.status === 'pending' || booking.status === 'approved') && (
                <MenuItem 
                  icon={<FiX />} 
                  onClick={() => handleActionClick('cancel')}
                >
                  Cancel Booking
                </MenuItem>
              )}
              <MenuItem icon={<FiPrinter />} onClick={() => window.print()}>
                Print Details
              </MenuItem>
              <MenuItem 
                icon={<FiEdit />} 
                onClick={() => toast({
                  title: 'Edit action not implemented yet',
                  status: 'info',
                  duration: 2000
                })}
              >
                Edit Booking
              </MenuItem>
            </MenuList>
          </Menu>
        </HStack>
      </Flex>
      
      {/* Status Timeline */}
      {bookingStatus !== 'rejected' && bookingStatus !== 'cancelled' && (
        <Card bg={bgColor} mb={5} borderWidth="1px" borderColor={borderColor}>
          <CardBody px={4} py={5}>
            <Text fontWeight="medium" mb={4}>Booking Progress</Text>
            <Grid
              templateColumns="repeat(3, 1fr)"
              position="relative"
              mb={2}
            >
              {/* Connecting Line */}
              <Box
                position="absolute"
                top="15px"
                left="40px"
                right="40px"
                height="2px"
                bg={borderColor}
                zIndex={0}
              />
              
              {/* Pending Step */}
              <Box
                position="relative"
                textAlign="center"
              >
                <Flex
                  align="center"
                  justify="center"
                  w="32px"
                  h="32px"
                  borderRadius="50%"
                  bg={statusStep >= 0 ? timelineActiveBg : timelineBg}
                  border="2px solid"
                  borderColor={statusStep >= 0 ? iconColor : borderColor}
                  color={statusStep >= 0 ? iconColor : "gray.500"}
                  mx="auto"
                  mb={2}
                >
                  <Icon as={FiClock} />
                </Flex>
                <Text fontSize="sm" fontWeight={statusStep === 0 ? "bold" : "normal"}>Pending</Text>
              </Box>
              
              {/* Approved Step */}
              <Box
                position="relative"
                textAlign="center"
              >
                <Flex
                  align="center"
                  justify="center"
                  w="32px"
                  h="32px"
                  borderRadius="50%"
                  bg={statusStep >= 1 ? timelineActiveBg : timelineBg}
                  border="2px solid"
                  borderColor={statusStep >= 1 ? iconColor : borderColor}
                  color={statusStep >= 1 ? iconColor : "gray.500"}
                  mx="auto"
                  mb={2}
                >
                  <Icon as={FiCheckCircle} />
                </Flex>
                <Text fontSize="sm" fontWeight={statusStep === 1 ? "bold" : "normal"}>Approved</Text>
              </Box>
              
              {/* Completed Step */}
              <Box
                position="relative"
                textAlign="center"
              >
                <Flex
                  align="center"
                  justify="center"
                  w="32px"
                  h="32px"
                  borderRadius="50%"
                  bg={statusStep >= 2 ? timelineActiveBg : timelineBg}
                  border="2px solid"
                  borderColor={statusStep >= 2 ? iconColor : borderColor}
                  color={statusStep >= 2 ? iconColor : "gray.500"}
                  mx="auto"
                  mb={2}
                >
                  <Icon as={FiCheck} />
                </Flex>
                <Text fontSize="sm" fontWeight={statusStep === 2 ? "bold" : "normal"}>Completed</Text>
              </Box>
            </Grid>
          </CardBody>
        </Card>
      )}
      
      {/* Main Content */}
      <SimpleGrid columns={{ base: 1, lg: 12 }} spacing={5}>
        {/* Left Column - 8 units */}
        <GridItem colSpan={{ base: 1, lg: 8 }}>
          <VStack spacing={5} align="stretch">
            {/* Booking Details */}
            <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
              <CardHeader bg={iconBgColor} py={3} px={4}>
                <Flex align="center">
                  <Icon as={FiFileText} mr={2} boxSize={5} />
                  <Heading size="md">Booking Details</Heading>
                </Flex>
              </CardHeader>
              <CardBody px={5} py={4}>
                <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={6}>
                  <Box>
                    <Grid templateColumns="1fr 2fr" rowGap={3}>
                      <Text fontWeight="semibold" color="gray.600">Check-in:</Text>
                      <Flex align="center">
                        <Icon as={FiCalendar} mr={1} color={iconColor} />
                        <Text>{formattedStartDate}</Text>
                      </Flex>
                      
                      <Text fontWeight="semibold" color="gray.600">Check-out:</Text>
                      <Flex align="center">
                        <Icon as={FiCalendar} mr={1} color={iconColor} />
                        <Text>{formattedEndDate}</Text>
                      </Flex>
                      
                      <Text fontWeight="semibold" color="gray.600">Duration:</Text>
                      <Flex align="center">
                        <Icon as={FiClock} mr={1} color={iconColor} />
                        <Text>{durationDisplay}</Text>
                      </Flex>
                    </Grid>
                  </Box>
                  
                  <Box>
                    <Grid templateColumns="1fr 2fr" rowGap={3}>
                      <Text fontWeight="semibold" color="gray.600">Amount:</Text>
                      <Flex align="center">
                        <Icon as={FiDollarSign} mr={1} color={iconColor} />
                        <Text fontWeight="bold">{amountDisplay}</Text>
                      </Flex>
                        {booking.invoice && (
                        <>
                          <Text fontWeight="semibold" color="gray.600">Invoice:</Text>
                          <Flex align="center">
                            <Badge colorScheme={getStatusColor(booking.invoice.status)}>
                              {booking.invoice.status}
                            </Badge>
                            {/* Use our utility functions for invoice ID validation */}
                            <Button 
                              as={Link} 
                              to={`/admin/invoices/${getInvoiceId(booking.invoice) || ''}`}
                              variant="link"
                              colorScheme="brand"
                              size="sm"
                              ml={2}
                              isDisabled={!isValidInvoiceId(getInvoiceId(booking.invoice))}
                              onClick={(e) => {
                                if (!isValidInvoiceId(getInvoiceId(booking.invoice))) {
                                  e.preventDefault();
                                  toast({
                                    title: 'Cannot view invoice',
                                    description: 'Invoice ID is missing or invalid',
                                    status: 'error',
                                    duration: 3000
                                  });
                                }
                              }}
                            >
                              View Invoice
                            </Button>
                          </Flex>
                        </>
                      )}
                      
                      <Text fontWeight="semibold" color="gray.600">Booked On:</Text>
                      <Text>{formatDate(createdAtRaw, "booked_on_date_display")}</Text>
                    </Grid>
                  </Box>
                </SimpleGrid>
                
                {/* Booking Approvals Section */}
                {booking.approvals && booking.approvals.length > 0 && (
                  <Box mt={6}>
                    <Text fontWeight="semibold" mb={2}>Approval History</Text>
                    <Divider mb={3} />
                    <VStack spacing={3} align="stretch">
                      {booking.approvals.map((approval, index) => {
                        const actedAtRaw = approval.acted_at || approval.actedAt || approval.action_time; // Added approval.action_time
                        console.log(`Admin BookingDetail - Approval ${index} actedAtRaw selected:`, JSON.stringify(actedAtRaw));
                        return (
                          <Card 
                            key={index} 
                            bg={approval.approved ? "green.50" : "red.50"} 
                            p={3} 
                            borderRadius="md"
                          >
                            <HStack justifyContent="space-between">
                              <HStack>
                                <Icon 
                                  as={approval.approved ? FiCheckCircle : FiXCircle} 
                                  color={approval.approved ? "green.500" : "red.500"}
                                />
                                <Text fontWeight="medium">
                                  {approval.approved ? 'Approved' : 'Rejected'} by {approval.approver?.name || 'Admin'}
                                </Text>
                              </HStack>
                              <Text fontSize="sm" color="gray.600">
                                {formatDateTime(actedAtRaw, `approval_${index}_acted_at`)}
                              </Text>
                            </HStack>
                            {approval.comments && (
                              <Text mt={1} pl={6} fontStyle="italic">
                                "{approval.comments}"
                              </Text>
                            )}
                          </Card>
                        );
                      })}
                    </VStack>
                  </Box>
                )}
              </CardBody>
            </Card>
            
            {/* Room Details */}
            <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
              <CardHeader bg={iconBgColor} py={3} px={4}>
                <Flex align="center">
                  <Icon as={FiHome} mr={2} boxSize={5} />
                  <Heading size="md">Room Information</Heading>
                </Flex>
              </CardHeader>
              <CardBody p={0}>
                {booking.room ? (
                  <Flex direction={{ base: 'column', md: 'row' }}>
                    {/* Replace the image with a logo icon */}
                    <Box 
                      display="flex" 
                      justifyContent="center" 
                      alignItems="center"
                      bg={iconBgColor}
                      maxW={{ base: '100%', md: '200px' }}
                      minW={{ md: '200px' }}
                      height={{ base: '180px', md: 'auto' }}
                    >
                      <Icon 
                        as={FiHome} 
                        boxSize="80px" 
                        color={iconColor} 
                        opacity={0.8} 
                        p={4}
                      />
                    </Box>
                    
                    <Box p={5}>
                      <HStack justifyContent="space-between" mb={3} flexWrap="wrap">
                        <Heading size="md">{getStringValue(booking.room.name) || 'Room Name Missing'}</Heading>
                        <HStack>
                          <Badge colorScheme="purple">{getStringValue(booking.room.classification) || 'N/A'}</Badge>
                          <Badge colorScheme="blue">{getStringValue(booking.room.rental_type || booking.room.rentalType) || 'N/A'}</Badge>
                        </HStack>
                      </HStack>
                      
                      <Grid templateColumns="1fr 2fr" rowGap={2}>
                        <Text fontWeight="semibold" color="gray.600">Rate:</Text>
                        <Text fontWeight="bold" color="brand.500">
                          {typeof booking.room.rate === 'number' ? new Intl.NumberFormat('id-ID', {
                            style: 'currency',
                            currency: 'IDR',
                            maximumFractionDigits: 0
                          }).format(booking.room.rate) : 'Rate N/A'}
                          <Box as="span" fontWeight="normal" fontSize="sm" color="gray.500">
                            /{getStringValue(booking.room.rentalType) === 'harian' ? 'day' : getStringValue(booking.room.rentalType) || 'period'}
                          </Box>
                        </Text>
                        
                        <Text fontWeight="semibold" color="gray.600">Capacity:</Text>
                        <Text>{booking.room.capacity || 'N/A'} person{booking.room.capacity !== 1 ? 's' : ''}</Text>
                        
                        <Text fontWeight="semibold" color="gray.600">Description:</Text>
                        <Text>{booking.room.description || 'No description available.'}</Text>
                      </Grid>
                      
                      <Button 
                        as={Link}
                        to={`/admin/rooms/${booking.room.room_id || booking.room.id}`}
                        mt={4} 
                        size="sm"
                        colorScheme="brand"
                        variant="outline"
                        leftIcon={<FiHome />}
                      >
                        View Room Details
                      </Button>
                    </Box>
                  </Flex>
                ) : (
                  <Box p={5}>
                    <Text>Room information not available.</Text>
                  </Box>
                )}
              </CardBody>
            </Card>
          </VStack>
        </GridItem>
        
        {/* Right Column - 4 units */}
        <GridItem colSpan={{ base: 1, lg: 4 }}>
          <VStack spacing={5} align="stretch">
            {/* Tenant Details */}
            <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
              <CardHeader bg={iconBgColor} py={3} px={4}>
                <Flex align="center">
                  <Icon as={FiUser} mr={2} boxSize={5} />
                  <Heading size="md">Tenant Information</Heading>
                </Flex>
              </CardHeader>
              <CardBody px={5} py={4}>
                {booking.tenant ? (
                  <VStack spacing={4} align="stretch">
                    <Flex alignItems="center" justifyContent="space-between">
                      <HStack>
                        <Avatar 
                          name={booking.tenant?.user?.fullName || booking.tenant?.name || 'Tenant Name Missing'} 
                          size="md" 
                          bg="brand.500" 
                        />
                        <Box>
                          <Heading size="sm">{getTenantName(booking.tenant)}</Heading>
                          <Text fontSize="sm" color="gray.500">
                            {getTenantTypeString(booking.tenant?.tenantType?.name || booking.tenant?.type_id || 'unknown') || 'Type N/A'}
                          </Text>
                        </Box>
                      </HStack>
                      
                      <Badge colorScheme={booking.tenant?.gender === 'P' ? "pink" : booking.tenant?.gender === 'L' ? "blue" : "gray"}>
                        {booking.tenant?.gender === 'P' ? 'Female' : booking.tenant?.gender === 'L' ? 'Male' : 'Gender N/A'}
                      </Badge>
                    </Flex>
                    
                    <Divider />
                    
                    <VStack spacing={2} align="stretch">
                      <Flex>
                        <Icon as={FiMail} mt={1} mr={2} color={iconColor} />
                        <Box>
                          <Text fontSize="xs" color="gray.500">Email</Text>
                          <Text>{getTenantEmail(booking.tenant)}</Text>
                        </Box>
                      </Flex>
                      
                      <Flex>
                        <Icon as={FiPhone} mt={1} mr={2} color={iconColor} />
                        <Box>
                          <Text fontSize="xs" color="gray.500">Phone</Text>
                          <Text>{booking.tenant.phone || 'Not provided'}</Text>
                        </Box>
                      </Flex>
                      
                      <Flex>
                        <Icon as={FiHome} mt={1} mr={2} color={iconColor} />
                        <Box>
                          <Text fontSize="xs" color="gray.500">Address</Text>
                          <Text>{booking.tenant.address || 'Address N/A'}</Text>
                        </Box>
                      </Flex>
                    </VStack>
                    
                    <Button 
                      as={Link}
                      to={`/admin/tenants/view/${booking.tenant.id || booking.tenant.tenant_id || ''}`}
                      size="sm"
                      colorScheme="brand"
                      variant="outline"
                      leftIcon={<FiUser />}
                      mt={2}
                      isDisabled={!booking.tenant.id && !booking.tenant.tenant_id}
                    >
                      View Tenant Profile
                    </Button>
                  </VStack>
                ) : (
                  <Text>Tenant information not available.</Text>
                )}
              </CardBody>
            </Card>
            
            {/* Payment Information */}
            {booking.invoice && (
              <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
                <CardHeader bg={iconBgColor} py={3} px={4}>
                  <Flex align="center">
                    <Icon as={FiDollarSign} mr={2} boxSize={5} />
                    <Heading size="md">Payment Information</Heading>
                  </Flex>
                </CardHeader>
                <CardBody px={5} py={4}>
                  <VStack spacing={3} align="stretch">
                    <HStack justifyContent="space-between">
                      <Text color="gray.600">Invoice ID:</Text>
                      <Text fontWeight="semibold">{booking.invoice.invoice_no || booking.invoice.invoice_id || 'Invoice ID N/A'}</Text>
                    </HStack>
                    
                    <HStack justifyContent="space-between">
                      <Text color="gray.600">Status:</Text>
                      <Badge colorScheme={getStatusColor(booking.invoice.status)}>
                        {(booking.invoice.status || 'N/A').toUpperCase()}
                      </Badge>
                    </HStack>
                    
                    <HStack justifyContent="space-between">
                      <Text color="gray.600">Amount:</Text>
                      <Text fontWeight="bold">
                        {typeof booking.invoice.amount === 'number' ? new Intl.NumberFormat('id-ID', {
                          style: 'currency',
                          currency: 'IDR',
                          maximumFractionDigits: 0
                        }).format(booking.invoice.amount) : 'Amount N/A'}
                      </Text>
                    </HStack>
                    
                    <HStack justifyContent="space-between">
                      <Text color="gray.600">Payment Method:</Text>
                      <Text>{booking.invoice.payment_method || 'N/A'}</Text>
                    </HStack>
                    
                    <HStack justifyContent="space-between">
                      <Text color="gray.600">Due Date:</Text>
                      {/* Ensure 'due_date' or 'dueDate' matches the field in your invoice object */}
                      <Text>{formatDate(booking.invoice.due_date || booking.invoice.dueDate || booking.invoice.payment_due_date, "invoice_due_date")}</Text>
                    </HStack>
                    
                    {booking.invoice.paid_at && (
                      <HStack justifyContent="space-between">
                        <Text color="gray.600">Paid Date:</Text>
                        {/* Ensure 'paid_at' or 'paidAt' matches the field in your invoice object */}
                        <Text>{formatDate(booking.invoice.paid_at || booking.invoice.paidAt || booking.invoice.payment_date, "invoice_paid_at")}</Text>
                      </HStack>
                    )}                      <Button 
                      as={Link}
                      to={`/admin/invoices/${getInvoiceId(booking.invoice) || ''}`}
                      colorScheme="brand"
                      leftIcon={<FiFileText />}
                      mt={2}
                      isDisabled={!isValidInvoiceId(getInvoiceId(booking.invoice))}
                      onClick={(e) => {
                        if (!isValidInvoiceId(getInvoiceId(booking.invoice))) {
                          e.preventDefault();
                          toast({
                            title: 'Cannot view invoice',
                            description: 'Invoice ID is missing or invalid',
                            status: 'error',
                            duration: 3000
                          });
                        }
                      }}
                    >
                      View Complete Invoice
                    </Button>
                  </VStack>
                </CardBody>
              </Card>
            )}
            
            {/* Quick Stats Card */}
            <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
              <CardHeader py={3} px={4}>
                <Heading size="md">Quick Stats</Heading>
              </CardHeader>
              <CardBody px={5} py={4}>
                <SimpleGrid columns={2} spacing={4}>
                  <Stat>
                    <StatLabel fontSize="sm">Duration</StatLabel>
                    <StatNumber fontSize="2xl">{durationDisplay}</StatNumber>
                    <StatHelpText>
                      {formattedStartDate} - {formattedEndDate}
                    </StatHelpText>
                  </Stat>
                  
                  <Stat>
                    <StatLabel fontSize="sm">Amount</StatLabel>
                    <StatNumber fontSize="2xl">
                      {booking.totalAmount ? new Intl.NumberFormat('id-ID', {
                        style: 'currency',
                        currency: 'IDR',
                        maximumFractionDigits: 0,
                        notation: 'compact'
                      }).format(booking.totalAmount) : 'N/A'}
                    </StatNumber>
                    <StatHelpText>
                      {booking.room ? `${typeof booking.room.rate === 'number' ? new Intl.NumberFormat('id-ID', {
                        style: 'currency',
                        currency: 'IDR',
                        maximumFractionDigits: 0
                      }).format(booking.room.rate) : 'N/A'} per ${getStringValue(booking.room.rentalType) === 'harian' ? 'day' : getStringValue(booking.room.rentalType) || 'period'}` : 'No rate info'}
                    </StatHelpText>
                  </Stat>
                </SimpleGrid>
              </CardBody>
            </Card>
          </VStack>
        </GridItem>
      </SimpleGrid>
      
      {/* Action Modal */}
      <Modal isOpen={isOpen} onClose={onClose} isCentered>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {actionType === 'approve' && 'Approve Booking'}
            {actionType === 'reject' && 'Reject Booking'}
            {actionType === 'complete' && 'Complete Booking'}
            {actionType === 'cancel' && 'Cancel Booking'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {(actionType === 'approve' || actionType === 'reject') && (
              <FormControl>
                <FormLabel>
                  {actionType === 'approve' ? 'Approval Comments (Optional)' : 'Reason for Rejection'}
                </FormLabel>
                <Textarea
                  value={actionComment}
                  onChange={(e) => setActionComment(e.target.value)}
                  placeholder={actionType === 'approve' ? 
                    "Add any comments about your approval..." : 
                    "Please provide a reason for rejection..."}
                />
              </FormControl>
            )}
            
            {actionType === 'complete' && (
              <Text>
                Are you sure you want to mark this booking as completed? 
                This confirms the tenant has checked out.
              </Text>
            )}
            
            {actionType === 'cancel' && (
              <FormControl>
                <FormLabel>Reason for Cancellation</FormLabel>
                <Textarea
                  value={actionComment}
                  onChange={(e) => setActionComment(e.target.value)}
                  placeholder="Please provide a reason for cancellation..."
                />
              </FormControl>
            )}
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme={actionType === 'reject' || actionType === 'cancel' ? "red" : "brand"}
              onClick={handleActionSubmit}
              isLoading={processingAction}
              isDisabled={(actionType === 'reject' && !actionComment)}
            >
              {actionType === 'approve' && 'Approve'}
              {actionType === 'reject' && 'Reject'}
              {actionType === 'complete' && 'Complete'}
              {actionType === 'cancel' && 'Cancel Booking'}
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Box>
  );
};

export default BookingDetail;
