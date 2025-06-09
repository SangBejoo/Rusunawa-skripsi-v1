import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box, Button, Container, Heading, Text, VStack, HStack, Divider,
  FormControl, FormLabel, FormErrorMessage, SimpleGrid,
  Image, Badge, Card, CardBody, CardHeader, CardFooter,
  Spinner, Alert, AlertIcon, AlertTitle, AlertDescription,
  useSteps, Step, StepIcon, StepIndicator, StepNumber, StepStatus,
  StepTitle, StepDescription, Stepper, Flex, useToast,
  Input, Icon
} from '@chakra-ui/react';
import { FaInfo, FaCalendarAlt, FaFileInvoice, FaCheck } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import { useTenantAuth } from '../../context/tenantAuthContext';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';
import { isRoomAvailable } from '../../utils/roomUtils';

const steps = [
  { title: 'Room Details', description: 'Check room information', icon: FaInfo },
  { title: 'Select Dates', description: 'Choose your stay period', icon: FaCalendarAlt },
  { title: 'Review & Pay', description: 'Confirm your booking', icon: FaFileInvoice },
  { title: 'Confirmation', description: 'Booking complete', icon: FaCheck }
];

const BookRoom = () => {
  const { roomId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { tenant } = useTenantAuth();
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [roomAvailability, setRoomAvailability] = useState([]);
  const [bookingDates, setBookingDates] = useState({
    startDate: '',
    endDate: ''
  });
  const [calculatedAmount, setCalculatedAmount] = useState(0);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { activeStep, setActiveStep } = useSteps({
    index: 0,
    count: steps.length,
  });

  // Fetch room details when component loads
  useEffect(() => {
    const fetchRoomDetails = async () => {
      setLoading(true);
      setError(null);
      
      try {
        // Fetch room details
        const roomResponse = await roomService.getRoom(roomId);
        setRoom(roomResponse.room);
        
        // Get query parameters for dates if available
        const params = new URLSearchParams(window.location.search);
        const startParam = params.get('startDate');
        const endParam = params.get('endDate');
        
        if (startParam && endParam) {
          setBookingDates({
            startDate: startParam,
            endDate: endParam
          });
          
          // Calculate price based on dates
          if (roomResponse.room) {
            calculateTotalPrice(
              roomResponse.room, 
              new Date(startParam), 
              new Date(endParam)
            );
          }
          
          // Fetch room availability for the date range
          const availabilityResponse = await roomService.getRoomAvailability(
            roomId,
            startParam,
            endParam
          );
          
          setRoomAvailability(availabilityResponse.availability || []);
        }
      } catch (err) {
        console.error("Error fetching room details:", err);
        setError(err.message || "Failed to load room details");
        
        toast({
          title: "Error",
          description: err.message || "Failed to load room details",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
      } finally {
        setLoading(false);
      }
    };
    
    fetchRoomDetails();
  }, [roomId, toast]);

  // Calculate amount when dates change
  useEffect(() => {
    if (room && bookingDates.startDate && bookingDates.endDate) {
      calculateAmount();
    }
  }, [room, bookingDates]);

  const calculateTotalPrice = (room, startDate, endDate) => {
    if (!room || !startDate || !endDate) return 0;
    
    const start = new Date(startDate);
    const end = new Date(endDate);
    
    // Calculate number of days
    const daysDiff = Math.ceil((end - start) / (1000 * 60 * 60 * 24));
    
    // For monthly rentals, convert to months (assuming 30 days per month for simplicity)
    const isMonthly = room.rental_type?.name === 'bulanan';
    const multiplier = isMonthly ? Math.ceil(daysDiff / 30) : daysDiff;
    
    return room.rate * multiplier;
  };

  const calculateAmount = () => {
    if (!room || !bookingDates.startDate || !bookingDates.endDate) return;
    
    const startDate = new Date(bookingDates.startDate);
    const endDate = new Date(bookingDates.endDate);
    
    // Calculate the difference in days or months depending on rental type
    let amount = 0;
    const isDaily = room.rentalType === 'harian' || room.rental_type === 'harian';
    
    if (isDaily) {
      // Calculate days difference
      const diffTime = Math.abs(endDate - startDate);
      const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
      amount = room.rate * diffDays;
    } else {
      // Calculate months difference
      const diffMonths = 
        (endDate.getFullYear() - startDate.getFullYear()) * 12 + 
        (endDate.getMonth() - startDate.getMonth());
      amount = room.rate * Math.max(1, diffMonths);
    }
    
    setCalculatedAmount(amount);
  };

  const handleDateChange = (name, date) => {
    setBookingDates(prev => ({
      ...prev,
      [name]: date
    }));
  };

  const isDateAvailable = (date) => {
    // If no availability data, assume available
    if (!roomAvailability || roomAvailability.length === 0) return true;
    
    const dateToCheck = new Date(date);
    const foundDate = roomAvailability.find(a => 
      new Date(a.date).toDateString() === dateToCheck.toDateString()
    );
    
    return foundDate ? foundDate.isAvailable : true;
  };

  const validateDates = () => {
    if (!bookingDates.startDate || !bookingDates.endDate) {
      return "Both start and end dates are required";
    }
    
    const startDate = new Date(bookingDates.startDate);
    const endDate = new Date(bookingDates.endDate);
    
    if (startDate >= endDate) {
      return "End date must be after start date";
    }
    
    // Check if the selected dates are available
    const currentDate = new Date(startDate);
    while (currentDate <= endDate) {
      if (!isDateAvailable(currentDate)) {
        return `The date ${currentDate.toLocaleDateString()} is not available`;
      }
      currentDate.setDate(currentDate.getDate() + 1);
    }
    
    return null;
  };

  const handleNextStep = () => {
    if (activeStep === 1) {
      const dateError = validateDates();
      if (dateError) {
        toast({
          title: "Date Selection Error",
          description: dateError,
          status: "error",
          duration: 3000,
          isClosable: true
        });
        return;
      }
    }
    
    setActiveStep(prev => Math.min(prev + 1, steps.length - 1));
  };

  const handlePrevStep = () => {
    setActiveStep(prev => Math.max(prev - 1, 0));
  };

  const checkRoomAvailability = () => {
    if (!room || !bookingDates.startDate || !bookingDates.endDate) return false;
    
    const isAvailable = isRoomAvailable(
      room, 
      new Date(bookingDates.startDate), 
      new Date(bookingDates.endDate), 
      roomAvailability
    );
    
    if (!isAvailable) {
      setError("The room is not available for the selected dates.");
    }
    
    return isAvailable;
  };

  const handleSubmitBooking = async () => {
    if (!tenant) {
      toast({
        title: "Authentication Required",
        description: "Please login to book a room",
        status: "warning",
        duration: 3000,
        isClosable: true
      });
      navigate('/tenant/login');
      return;
    }
    
    setIsSubmitting(true);
    try {
      const bookingData = {
        tenantId: tenant.tenantId,
        roomId: parseInt(roomId),
        checkInDate: new Date(bookingDates.startDate).toISOString(),
        checkOutDate: new Date(bookingDates.endDate).toISOString()
      };
      
      // Check room availability before submitting
      if (!checkRoomAvailability()) {
        toast({
          title: "Room Unavailable",
          description: "This room is not available for the selected dates.",
          status: "error",
          duration: 5000,
          isClosable: true
        });
        return;
      }
      
      const response = await bookingService.createBooking(bookingData);
      
      toast({
        title: "Booking Created Successfully",
        description: "Your room booking has been submitted",
        status: "success",
        duration: 3000,
        isClosable: true
      });
      
      setActiveStep(3); // Move to confirmation step
    } catch (err) {
      console.error("Error creating booking:", err);
      toast({
        title: "Booking Failed",
        description: "Could not complete your booking. Please try again later.",
        status: "error",
        duration: 3000,
        isClosable: true
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex justify="center" align="center" height="300px">
            <Spinner size="xl" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error && !room) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" variant="subtle" flexDirection="column" alignItems="center" justifyContent="center" textAlign="center" p={5}>
            <AlertIcon boxSize="40px" mr={0} />
            <AlertTitle mt={4} mb={1} fontSize="lg">Room Not Found</AlertTitle>
            <AlertDescription maxWidth="sm">{error}</AlertDescription>
            <Button mt={4} onClick={() => navigate('/tenant/rooms')} colorScheme="brand">
              Browse Other Rooms
            </Button>
          </Alert>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Stepper index={activeStep} mb={8}>
          {steps.map((step, index) => (
            <Step key={index}>
              <StepIndicator>
                <StepStatus complete={<StepIcon />} incomplete={<StepNumber />} active={<StepNumber />} />
              </StepIndicator>
              <Box flexShrink='0'>
                <StepTitle>{step.title}</StepTitle>
                <StepDescription>{step.description}</StepDescription>
              </Box>
            </Step>
          ))}
        </Stepper>

        {activeStep === 0 && room && (
          <Card>
            <CardHeader>
              <Heading as="h2" size="lg">{room.name}</Heading>
              <HStack mt={2}>
                <Badge colorScheme="blue">{room.classification?.name || room.classification}</Badge>
                <Badge colorScheme="green">{room.rentalType?.name || room.rentalType}</Badge>
              </HStack>
            </CardHeader>
            <CardBody>
              <Text mb={4}>{room.description}</Text>
              
              <Box mb={4}>
                <Heading as="h3" size="md" mb={2}>Price</Heading>
                <Text fontSize="xl" fontWeight="bold">
                  Rp {room.rate?.toLocaleString()}
                  <Text as="span" fontSize="md" fontWeight="normal">
                    {' '}/{room.rentalType === 'harian' || room.rental_type === 'harian' ? 'day' : 'month'}
                  </Text>
                </Text>
              </Box>
              
              <Box mb={4}>
                <Heading as="h3" size="md" mb={2}>Amenities</Heading>
                {room.amenities && room.amenities.length > 0 ? (
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                    {room.amenities.map((amenity, index) => (
                      <HStack key={index}>
                        <Text fontWeight="bold">{amenity.quantity}x</Text>
                        <Text>{amenity.feature?.name || 'Amenity'}</Text>
                      </HStack>
                    ))}
                  </SimpleGrid>
                ) : (
                  <Text>Information about amenities is not available</Text>
                )}
              </Box>
            </CardBody>
            <CardFooter>
              <Button colorScheme="brand" onClick={handleNextStep}>Select Dates</Button>
            </CardFooter>
          </Card>
        )}

        {activeStep === 1 && (
          <Card>
            <CardHeader>
              <Heading as="h2" size="md">Select Your Stay Period</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                <FormControl isRequired>
                  <FormLabel>Check-in Date</FormLabel>
                  <Input
                    type="date"
                    name="startDate"
                    value={bookingDates.startDate}
                    onChange={(e) => handleDateChange('startDate', e.target.value)}
                    min={new Date().toISOString().split('T')[0]}
                  />
                </FormControl>
                
                <FormControl isRequired>
                  <FormLabel>Check-out Date</FormLabel>
                  <Input
                    type="date"
                    name="endDate"
                    value={bookingDates.endDate}
                    onChange={(e) => handleDateChange('endDate', e.target.value)}
                    min={bookingDates.startDate || new Date().toISOString().split('T')[0]}
                  />
                </FormControl>
              </SimpleGrid>
              
              {roomAvailability.length === 0 && (
                <Alert status="warning" mt={4}>
                  <AlertIcon />
                  Availability data couldn't be loaded. Some dates may not be available.
                </Alert>
              )}

              {calculatedAmount > 0 && (
                <Box mt={6} p={4} borderWidth={1} borderRadius="md">
                  <Heading as="h3" size="md" mb={2}>Price Summary</Heading>
                  <Text>
                    Rate: Rp {room.rate?.toLocaleString()} 
                    {room.rentalType === 'harian' || room.rental_type === 'harian' ? '/day' : '/month'}
                  </Text>
                  <Text fontWeight="bold" fontSize="lg" mt={2}>
                    Total: Rp {calculatedAmount.toLocaleString()}
                  </Text>
                </Box>
              )}
            </CardBody>
            <CardFooter>
              <HStack spacing={4}>
                <Button onClick={handlePrevStep}>Back</Button>
                <Button 
                  colorScheme="brand" 
                  onClick={handleNextStep}
                  isDisabled={!bookingDates.startDate || !bookingDates.endDate || calculatedAmount <= 0}
                >
                  Continue
                </Button>
              </HStack>
            </CardFooter>
          </Card>
        )}

        {activeStep === 2 && (
          <Card>
            <CardHeader>
              <Heading as="h2" size="md">Review Booking</Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={4} align="stretch">
                <Box>
                  <Heading as="h3" size="sm">Room Details</Heading>
                  <Text>{room.name}</Text>
                  <Text>{room.classification?.name || room.classification}</Text>
                </Box>
                
                <Divider />
                
                <Box>
                  <Heading as="h3" size="sm">Stay Period</Heading>
                  <Text>Check-in: {new Date(bookingDates.startDate).toLocaleDateString()}</Text>
                  <Text>Check-out: {new Date(bookingDates.endDate).toLocaleDateString()}</Text>
                </Box>
                
                <Divider />
                
                <Box>
                  <Heading as="h3" size="sm">Payment Details</Heading>
                  <Text fontWeight="bold" fontSize="lg">
                    Total: Rp {calculatedAmount.toLocaleString()}
                  </Text>
                </Box>

                {!tenant && (
                  <Alert status="warning">
                    <AlertIcon />
                    You need to be logged in to complete your booking.
                  </Alert>
                )}
              </VStack>
            </CardBody>
            <CardFooter>
              <HStack spacing={4}>
                <Button onClick={handlePrevStep}>Back</Button>
                <Button 
                  colorScheme="brand" 
                  onClick={handleSubmitBooking}
                  isLoading={isSubmitting}
                  loadingText="Submitting"
                  isDisabled={!tenant}
                >
                  Complete Booking
                </Button>
              </HStack>
            </CardFooter>
          </Card>
        )}

        {activeStep === 3 && (
          <Card>
            <CardHeader>
              <Heading as="h2" size="md" textAlign="center" color="green.500">
                Booking Confirmed!
              </Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={6}>
                <Box textAlign="center">
                  <Icon as={FaCheck} w={12} h={12} color="green.500" mb={4} />
                  <Text fontSize="lg">
                    Your booking has been successfully submitted.
                  </Text>
                  <Text mt={2}>
                    You will receive a confirmation email shortly with all the details.
                  </Text>
                </Box>
                
                <Box width="100%">
                  <Divider my={4} />
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                    <Box>
                      <Text fontWeight="bold">Room:</Text>
                      <Text>{room.name}</Text>
                    </Box>
                    <Box>
                      <Text fontWeight="bold">Stay Period:</Text>
                      <Text>
                        {new Date(bookingDates.startDate).toLocaleDateString()} to {new Date(bookingDates.endDate).toLocaleDateString()}
                      </Text>
                    </Box>
                  </SimpleGrid>
                  <Divider my={4} />
                  <Box>
                    <Text fontWeight="bold">Total Amount:</Text>
                    <Text fontSize="lg">Rp {calculatedAmount.toLocaleString()}</Text>
                  </Box>
                </Box>
              </VStack>
            </CardBody>
            <CardFooter>
              <HStack spacing={4} width="100%" justify="center">
                <Button onClick={() => navigate('/tenant/bookings')}>
                  View My Bookings
                </Button>
                <Button colorScheme="brand" onClick={() => navigate('/tenant/rooms')}>
                  Browse More Rooms
                </Button>
              </HStack>
            </CardFooter>
          </Card>
        )}
      </Container>
    </TenantLayout>
  );
};

export default BookRoom;
