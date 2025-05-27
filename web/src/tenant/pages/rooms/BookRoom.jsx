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
  FormControl,
  FormLabel,
  FormHelperText,
  FormErrorMessage,
  Input,
  Select,
  Textarea,
  Radio,
  RadioGroup,
  Checkbox,
  Stack,
  Divider,
  Alert,
  AlertIcon,
  Spinner,
  useColorModeValue,
  useToast,
  useSteps,
  Step,
  StepDescription,
  StepIcon,
  StepIndicator,
  StepNumber,
  StepSeparator,
  StepStatus,
  StepTitle,
  Stepper,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  Image,
  Badge, // Added Badge component import
} from '@chakra-ui/react';
import { useParams, useNavigate, useLocation } from 'react-router-dom';
import { FaCalendarAlt, FaInfo, FaFileInvoice, FaCheck } from 'react-icons/fa';
import { DatePicker } from 'chakra-ui-date-input';
import TenantLayout from '../../components/layout/TenantLayout';
import { useTenantAuth } from '../../context/tenantAuthContext';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';

const steps = [
  { title: 'Room Details', description: 'Check room information', icon: FaInfo },
  { title: 'Select Dates', description: 'Choose your stay period', icon: FaCalendarAlt },
  { title: 'Review & Pay', description: 'Confirm your booking', icon: FaFileInvoice },
  { title: 'Confirmation', description: 'Booking complete', icon: FaCheck }
];

const BookRoom = () => {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [availability, setAvailability] = useState([]);
  const [bookingDates, setBookingDates] = useState({
    startDate: '',
    endDate: ''
  });
  const [calculatedAmount, setCalculatedAmount] = useState(0);
  const [termsAccepted, setTermsAccepted] = useState(false);
  const [formErrors, setFormErrors] = useState({});
  const [processingBooking, setProcessingBooking] = useState(false);
  const [createdBooking, setCreatedBooking] = useState(null);
  
  const { activeStep, setActiveStep } = useSteps({
    index: 0,
    count: steps.length,
  });
  
  const { tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  const location = useLocation();
  
  const cardBgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  // Get query parameters
  useEffect(() => {
    const params = new URLSearchParams(location.search);
    const checkIn = params.get('checkIn');
    const checkOut = params.get('checkOut');
    
    if (checkIn) {
      setBookingDates(prev => ({ ...prev, startDate: checkIn }));
    }
    
    if (checkOut) {
      setBookingDates(prev => ({ ...prev, endDate: checkOut }));
    }
  }, [location]);
  
  useEffect(() => {
    fetchRoomDetails();
  }, [roomId]);
  
  useEffect(() => {
    if (room && bookingDates.startDate && bookingDates.endDate) {
      calculateTotal();
    }
  }, [room, bookingDates.startDate, bookingDates.endDate]);
  
  const fetchRoomDetails = async () => {
    setLoading(true);
    try {
      // Get room details
      const response = await roomService.getRoom(roomId);
      setRoom(response.room);
      
      // Get availability
      const today = new Date();
      const threeMonthsLater = new Date();
      threeMonthsLater.setMonth(today.getMonth() + 3);
      
      const availabilityResponse = await roomService.getRoomAvailability(
        roomId,
        today,
        threeMonthsLater
      );
      
      setAvailability(availabilityResponse.availability || []);
    } catch (error) {
      console.error('Failed to fetch room details:', error);
      setError('Failed to load room details. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const calculateTotal = () => {
    if (!room || !bookingDates.startDate || !bookingDates.endDate) return 0;
    
    const startDate = new Date(bookingDates.startDate);
    const endDate = new Date(bookingDates.endDate);
    const days = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
    
    let amount = room.rate;
    
    if (room.rental_type === 'harian') {
      amount = room.rate * days;
    } else if (room.rental_type === 'bulanan') {
      // For monthly rate, calculate based on months or partial months
      const months = Math.ceil(days / 30);
      amount = room.rate * months;
    }
    
    setCalculatedAmount(amount);
    return amount;
  };
  
  const validateForm = () => {
    const errors = {};
    
    if (activeStep === 1) {
      if (!bookingDates.startDate) {
        errors.startDate = 'Please select a check-in date';
      }
      
      if (!bookingDates.endDate) {
        errors.endDate = 'Please select a check-out date';
      } else if (bookingDates.startDate && bookingDates.endDate) {
        const start = new Date(bookingDates.startDate);
        const end = new Date(bookingDates.endDate);
        
        if (start >= end) {
          errors.endDate = 'Check-out date must be after check-in date';
        }
      }
    } else if (activeStep === 2) {
      if (!termsAccepted) {
        errors.terms = 'You must accept the terms and conditions';
      }
    }
    
    setFormErrors(errors);
    return Object.keys(errors).length === 0;
  };
  
  const handleNext = () => {
    if (!validateForm()) return;
    
    if (activeStep === 2) {
      handleBookingSubmit();
      return;
    }
    
    setActiveStep(activeStep + 1);
  };
  
  const handleBack = () => {
    setActiveStep(activeStep - 1);
  };
  
  const handleBookingSubmit = async () => {
    if (!validateForm()) {
      return;
    }
    
    if (!tenant) {
      toast({
        title: 'Authentication required',
        description: 'Please login to book a room',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      navigate('/tenant/login');
      return;
    }
    
    setProcessingBooking(true);
    try {
      // Parse dates to ensure they're valid
      const startDate = new Date(bookingDates.startDate);
      const endDate = new Date(bookingDates.endDate);
      
      // Check if dates are valid
      if (isNaN(startDate.getTime()) || isNaN(endDate.getTime())) {
        throw new Error("Invalid date format. Please select valid dates.");
      }
      
      // Prepare booking data
      const bookingData = {
        tenant_id: tenant.id,
        room_id: parseInt(roomId),
        start_date: startDate.toISOString(),
        end_date: endDate.toISOString()
      };
      
      console.log('Submitting booking with data:', JSON.stringify(bookingData, null, 2));
      
      const response = await bookingService.createBooking(bookingData);
      
      console.log('Booking response received:', response);
      
      // Validate response structure before proceeding
      if (!response || !response.status) {
        throw new Error("Invalid response from server");
      }
      
      if (response.status.status !== 'success') {
        throw new Error(response.status.message || 'Failed to create booking');
      }
      
      // Safely extract booking data with fallback
      const bookingResult = response.booking || {
        booking_id: null,
        room_id: parseInt(roomId),
        start_date: startDate,
        end_date: endDate
      };
      
      setCreatedBooking(bookingResult);
      
      toast({
        title: 'Booking successful!',
        description: 'Your booking has been created successfully',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Move to next step even if booking_id is missing
      setActiveStep(activeStep + 1);
      
      // Store booking ID in session storage as fallback
      if (bookingResult.booking_id) {
        sessionStorage.setItem('last_booking_id', bookingResult.booking_id);
      }
    } catch (error) {
      console.error('Failed to create booking:', error);
      
      toast({
        title: 'Booking failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingBooking(false);
    }
  };
  
  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };
  
  // Get room image based on classification
  const getRoomImage = (classification) => {
    switch(classification) {
      case 'perempuan': return 'https://images.unsplash.com/photo-1555854877-bab0e564b8d5?ixlib=rb-4.0.3';
      case 'laki_laki': return 'https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?ixlib=rb-4.0.3';
      case 'VIP': return 'https://images.unsplash.com/photo-1631049307264-da0ec9d70304?ixlib=rb-4.0.3';
      case 'ruang_rapat': return 'https://images.unsplash.com/photo-1517502884422-41eaead166d4?ixlib=rb-4.0.3';
      default: return 'https://images.unsplash.com/photo-1522771739844-6a9f6d5f14af?ixlib=rb-4.0.3';
    }
  };
  
  // Render step content
  const renderStepContent = () => {
    switch (activeStep) {
      case 0:
        return (
          <Card bg={cardBgColor}>
            <CardHeader>
              <Heading size="md">Room Details</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                <Box>
                  <Image
                    src={getRoomImage(room.classification)}
                    alt={room.name}
                    borderRadius="md"
                    objectFit="cover"
                    width="100%"
                    height="300px"
                  />
                </Box>
                <Box>
                  <VStack align="start" spacing={4}>
                    <Heading as="h2" size="lg">{room.name}</Heading>
                    <Badge colorScheme={
                      room.classification === 'VIP' ? 'purple' : 
                      room.classification === 'ruang_rapat' ? 'orange' :
                      room.classification === 'perempuan' ? 'pink' : 'blue'
                    }>
                      {room.classification}
                    </Badge>
                    
                    <Divider />
                    
                    <Text>{room.description}</Text>
                    
                    <SimpleGrid columns={2} spacing={4} width="100%">
                      <Box>
                        <Text fontWeight="bold">Rate</Text>
                        <Text>{formatCurrency(room.rate)} / {room.rental_type}</Text>
                      </Box>
                      <Box>
                        <Text fontWeight="bold">Capacity</Text>
                        <Text>{room.capacity} person{room.capacity > 1 ? 's' : ''}</Text>
                      </Box>
                    </SimpleGrid>
                  </VStack>
                </Box>
              </SimpleGrid>
            </CardBody>
            <CardFooter>
              <Button 
                colorScheme="brand" 
                width="full" 
                onClick={handleNext}
              >
                Continue to Select Dates
              </Button>
            </CardFooter>
          </Card>
        );
      
      case 1:
        return (
          <Card bg={cardBgColor}>
            <CardHeader>
              <Heading size="md">Select Stay Dates</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                <FormControl isInvalid={formErrors.startDate}>
                  <FormLabel>Check-in Date</FormLabel>
                  <Input 
                    type="date" 
                    value={bookingDates.startDate} 
                    min={new Date().toISOString().split('T')[0]}
                    onChange={(e) => setBookingDates({...bookingDates, startDate: e.target.value})}
                  />
                  <FormErrorMessage>{formErrors.startDate}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={formErrors.endDate}>
                  <FormLabel>Check-out Date</FormLabel>
                  <Input 
                    type="date" 
                    value={bookingDates.endDate} 
                    min={bookingDates.startDate || new Date().toISOString().split('T')[0]}
                    onChange={(e) => setBookingDates({...bookingDates, endDate: e.target.value})}
                  />
                  <FormErrorMessage>{formErrors.endDate}</FormErrorMessage>
                </FormControl>
              </SimpleGrid>
              
              <Box mt={6}>
                <Text fontWeight="bold" mb={2}>Price Details:</Text>
                <HStack justify="space-between">
                  <Text>{room.name} ({room.rental_type} rate)</Text>
                  <Text>{formatCurrency(calculatedAmount)}</Text>
                </HStack>
              </Box>
            </CardBody>
            <CardFooter>
              <HStack width="full" justify="space-between">
                <Button 
                  variant="outline" 
                  onClick={handleBack}
                >
                  Back
                </Button>
                <Button 
                  colorScheme="brand" 
                  onClick={handleNext}
                  isDisabled={!bookingDates.startDate || !bookingDates.endDate}
                >
                  Continue to Review
                </Button>
              </HStack>
            </CardFooter>
          </Card>
        );
      
      case 2:
        return (
          <Card bg={cardBgColor}>
            <CardHeader>
              <Heading size="md">Review & Pay</Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={6} align="stretch">
                <Box borderWidth="1px" borderRadius="md" p={4}>
                  <Heading size="sm" mb={2}>Room Details</Heading>
                  <SimpleGrid columns={2} spacing={4}>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Room</Text>
                      <Text>{room.name}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Classification</Text>
                      <Text>{room.classification}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Rental Type</Text>
                      <Text>{room.rental_type}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Capacity</Text>
                      <Text>{room.capacity} person(s)</Text>
                    </Box>
                  </SimpleGrid>
                </Box>
                
                <Box borderWidth="1px" borderRadius="md" p={4}>
                  <Heading size="sm" mb={2}>Booking Details</Heading>
                  <SimpleGrid columns={2} spacing={4}>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Check-in Date</Text>
                      <Text>{new Date(bookingDates.startDate).toLocaleDateString()}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Check-out Date</Text>
                      <Text>{new Date(bookingDates.endDate).toLocaleDateString()}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Duration</Text>
                      <Text>
                        {Math.ceil(
                          (new Date(bookingDates.endDate) - new Date(bookingDates.startDate)) / 
                          (1000 * 60 * 60 * 24)
                        )} days
                      </Text>
                    </Box>
                  </SimpleGrid>
                </Box>
                
                <Box borderWidth="1px" borderRadius="md" p={4}>
                  <Heading size="sm" mb={2}>Payment Details</Heading>
                  <VStack spacing={2} align="stretch">
                    <Flex justify="space-between">
                      <Text>Room Rate</Text>
                      <Text>{formatCurrency(calculatedAmount)}</Text>
                    </Flex>
                    <Divider />
                    <Flex justify="space-between">
                      <Text fontWeight="bold">Total Amount</Text>
                      <Text fontWeight="bold" fontSize="lg" color="brand.500">
                        {formatCurrency(calculatedAmount)}
                      </Text>
                    </Flex>
                  </VStack>
                </Box>
                
                <Alert status="info" borderRadius="md">
                  <AlertIcon />
                  <Text fontSize="sm">
                    You will be asked to make payment after your booking is approved.
                  </Text>
                </Alert>
                
                <FormControl isInvalid={formErrors.terms}>
                  <Checkbox 
                    isChecked={termsAccepted} 
                    onChange={(e) => setTermsAccepted(e.target.checked)}
                  >
                    I agree to the terms and conditions
                  </Checkbox>
                  <FormErrorMessage>{formErrors.terms}</FormErrorMessage>
                </FormControl>
              </VStack>
            </CardBody>
            <CardFooter>
              <HStack width="full" justify="space-between">
                <Button 
                  variant="outline" 
                  onClick={handleBack}
                >
                  Back
                </Button>
                <Button 
                  colorScheme="brand" 
                  onClick={handleNext}
                  isLoading={processingBooking}
                  loadingText="Submitting..."
                >
                  Confirm Booking
                </Button>
              </HStack>
            </CardFooter>
          </Card>
        );
      
      case 3:
        return (
          <Card bg={cardBgColor}>
            <CardHeader>
              <Heading size="md">Booking Confirmation</Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={6} align="center">
                <Box 
                  rounded="full" 
                  bg="green.100" 
                  p={4}
                  color="green.500"
                  fontSize="5xl"
                >
                  <FaCheck />
                </Box>
                
                <Heading size="lg">Booking Successful!</Heading>
                
                <Text align="center">
                  Your booking has been submitted and is awaiting approval.
                  You will receive a notification when your booking is approved.
                </Text>
                
                <Box borderWidth="1px" borderRadius="md" p={4} width="full">
                  <Heading size="sm" mb={2}>Booking Details</Heading>
                  <SimpleGrid columns={2} spacing={4}>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Booking ID</Text>
                      <Text>{createdBooking?.booking_id || 'N/A'}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Status</Text>
                      <Badge colorScheme="yellow">{createdBooking?.status || 'PENDING'}</Badge>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Room</Text>
                      <Text>{room.name}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Dates</Text>
                      <Text>
                        {new Date(bookingDates.startDate).toLocaleDateString()} - {' '}
                        {new Date(bookingDates.endDate).toLocaleDateString()}
                      </Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold" fontSize="sm">Total Amount</Text>
                      <Text>{formatCurrency(calculatedAmount)}</Text>
                    </Box>
                  </SimpleGrid>
                </Box>
              </VStack>
            </CardBody>
            <CardFooter>
              <VStack width="full" spacing={3}>
                <Button 
                  as="a" 
                  href={`/tenant/bookings/${createdBooking?.booking_id}`} 
                  colorScheme="brand" 
                  width="full"
                >
                  View Booking Details
                </Button>
                <Button 
                  as="a" 
                  href="/tenant/bookings" 
                  variant="outline" 
                  width="full"
                >
                  Go to My Bookings
                </Button>
              </VStack>
            </CardFooter>
          </Card>
        );
      
      default:
        return null;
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
  
  if (error || !room) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Room not found. Please try again with a different room.'}
          </Alert>
          <Button 
            as="a" 
            href="/tenant/rooms" 
            mt={4} 
            colorScheme="brand"
          >
            Back to Room List
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Box mb={8}>
          <Stepper size={{ base: 'sm', md: 'md' }} index={activeStep} colorScheme="brand">
            {steps.map((step, index) => (
              <Step key={index}>
                <StepIndicator>
                  <StepStatus
                    complete={<StepIcon />}
                    incomplete={<StepNumber />}
                    active={<StepNumber />}
                  />
                </StepIndicator>
                <Box flexShrink="0">
                  <StepTitle>{step.title}</StepTitle>
                  <StepDescription>{step.description}</StepDescription>
                </Box>
                <StepSeparator />
              </Step>
            ))}
          </Stepper>
        </Box>
        
        {renderStepContent()}
      </Container>
    </TenantLayout>
  );
};

export default BookRoom;
