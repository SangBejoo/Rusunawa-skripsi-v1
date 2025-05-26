import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  Image,
  Grid,
  GridItem,
  VStack,
  HStack,
  Badge,
  Divider,
  Icon,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  useColorModeValue,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  Input,
  FormControl,
  FormLabel,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { FaBed, FaUsers, FaWifi, FaShower, FaCalendar, FaMoneyBillWave, FaCheck } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';
import { useTenantAuth } from '../../context/tenantAuthContext';
import { createBookingPayload, validateDateRange } from '../../../utils/bookingUtils';

const RoomDetail = () => {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isAvailable, setIsAvailable] = useState(true);
  const [bookingDates, setBookingDates] = useState({
    startDate: '',
    endDate: ''
  });
  const [checkingAvailability, setCheckingAvailability] = useState(false);
  const [bookingInProgress, setBookingInProgress] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const { isAuthenticated, tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  // Move all useColorModeValue calls to top level
  const bgColor = useColorModeValue('gray.50', 'gray.800');
  const boxBgColor = useColorModeValue('white', 'gray.800');
  const popoverBgColor = useColorModeValue('white', 'gray.800');

  // Room images based on classification (placeholder)
  const roomImages = {
    perempuan: [
      'https://images.unsplash.com/photo-1555854877-bab0e564b8d5?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1560448204-603b3fc33ddc?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1617325710236-4a036ac050c2?ixlib=rb-4.0.3'
    ],
    laki_laki: [
      'https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1513694203232-719a280e022f?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1595526051245-4506e0005bd0?ixlib=rb-4.0.3'
    ],
    VIP: [
      'https://images.unsplash.com/photo-1631049307264-da0ec9d70304?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1618773928121-c32242e63f39?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1590490359683-658d3d23f972?ixlib=rb-4.0.3'
    ],
    ruang_rapat: [
      'https://images.unsplash.com/photo-1517502884422-41eaead166d4?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1517457373958-b7bdd4587205?ixlib=rb-4.0.3',
      'https://images.unsplash.com/photo-1497366754035-f200968a6e72?ixlib=rb-4.0.3'
    ]
  };

  useEffect(() => {
    const fetchRoomDetails = async () => {
      setLoading(true);
      try {
        const response = await roomService.getRoom(roomId);
        setRoom(response.room);
      } catch (error) {
        console.error('Failed to fetch room details:', error);
        setError('Failed to load room details. Please try again later.');
      } finally {
        setLoading(false);
      }
    };
    
    fetchRoomDetails();
  }, [roomId]);

  const handleDateChange = (e) => {
    const { name, value } = e.target;
    setBookingDates({
      ...bookingDates,
      [name]: value
    });
  };

  const checkAvailability = async () => {
    if (!bookingDates.startDate || !bookingDates.endDate) {
      toast({
        title: 'Please select both check-in and check-out dates',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    setCheckingAvailability(true);
    try {
      const response = await roomService.checkAvailability(
        roomId, 
        bookingDates.startDate, 
        bookingDates.endDate
      );
      setIsAvailable(response.availability && response.availability.every(date => date.is_available));
      
      if (response.availability && response.availability.every(date => date.is_available)) {
        toast({
          title: 'Room is available for selected dates!',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
      } else {
        toast({
          title: 'Room is not available for the selected dates',
          description: 'Please choose different dates',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      }
    } catch (error) {
      console.error('Failed to check availability:', error);
      toast({
        title: 'Failed to check availability',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setCheckingAvailability(false);
    }
  };

  const handleBookNow = () => {
    if (!isAuthenticated) {
      // Save intended booking details in session storage
      sessionStorage.setItem('pendingBooking', JSON.stringify({
        roomId,
        startDate: bookingDates.startDate,
        endDate: bookingDates.endDate
      }));
      
      // Redirect to login
      navigate('/tenant/login', { 
        state: { from: `/tenant/rooms/${roomId}` } 
      });
      return;
    }

    // Show booking confirmation modal
    onOpen();
  };

  // Update the booking submit function to handle dates safely
  const handleBookingSubmit = async () => {
    try {
      // Validate dates before proceeding
      const dateErrors = validateDateRange(bookingDates.startDate, bookingDates.endDate);
      if (Object.keys(dateErrors).length > 0) {
        // Show error messages
        if (dateErrors.startDate) {
          setError(dateErrors.startDate);
        } else if (dateErrors.endDate) {
          setError(dateErrors.endDate);
        }
        return;
      }
      
      setSubmitting(true);
      setError('');
      
      // Use utility function to create booking data with safe date handling
      let bookingData;
      try {
        bookingData = createBookingPayload(
          tenant?.id,
          room?.room_id,
          bookingDates.startDate,
          bookingDates.endDate
        );
        
        console.log('Prepared booking data:', bookingData);
      } catch (error) {
        console.error('Error creating booking data:', error);
        toast({
          title: 'Booking failed',
          description: error.message || 'Please check selected dates and try again.',
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
        setSubmitting(false);
        return;
      }
      
      // Make API call
      const response = await bookingService.createBooking(bookingData);
      
      toast({
        title: 'Booking successful',
        description: 'Your booking has been submitted and is awaiting approval.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to booking details page if we have a booking ID
      if (response?.booking?.booking_id) {
        navigate(`/tenant/bookings/${response.booking.booking_id}`);
      } else {
        navigate('/tenant/bookings');
      }
    } catch (error) {
      console.error('Booking error:', error);
      toast({
        title: 'Booking failed',
        description: error.message || 'An unexpected error occurred. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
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

  // Get human-readable classification
  const getClassificationLabel = (classification) => {
    switch(classification) {
      case 'perempuan': return 'Female Students';
      case 'laki_laki': return 'Male Students';
      case 'VIP': return 'VIP Room';
      case 'ruang_rapat': return 'Meeting Room';
      default: return classification;
    }
  };
  
  // Get badge color based on classification
  const getBadgeColor = (classification) => {
    switch(classification) {
      case 'perempuan': return 'pink';
      case 'laki_laki': return 'blue';
      case 'VIP': return 'purple';
      case 'ruang_rapat': return 'orange';
      default: return 'gray';
    }
  };

  // Get rental period label
  const getRentalTypeLabel = (rentalType) => {
    switch(rentalType) {
      case 'harian': return 'per day';
      case 'bulanan': return 'per month';
      default: return rentalType;
    }
  };

  // Get relevant room images
  const getRoomImages = (classification) => {
    return roomImages[classification] || roomImages.perempuan;
  };

  // Add validation for the booking form
  const validateBookingForm = (values) => {
    const errors = {};
    
    if (!values.startDate) {
      errors.startDate = 'Check-in date is required';
    }
    
    if (!values.endDate) {
      errors.endDate = 'Check-out date is required';
    }
    
    // Ensure both dates exist and are valid
    if (values.startDate && values.endDate) {
      // Make sure endDate is after startDate
      if (values.startDate >= values.endDate) {
        errors.endDate = 'Check-out date must be after check-in date';
      }
      
      // Check that startDate is not in the past
      const today = new Date();
      today.setHours(0, 0, 0, 0);
      
      if (values.startDate < today) {
        errors.startDate = 'Check-in date cannot be in the past';
      }
    }
    
    return errors;
  };

  if (loading) {
    return (
      <TenantLayout>
        <Flex justify="center" align="center" height="400px">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </TenantLayout>
    );
  }

  if (error || !room) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Room not found'}
          </Alert>
          <Button
            mt={4}
            colorScheme="brand"
            onClick={() => navigate('/tenant/rooms')}
          >
            Back to Rooms
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  const roomImageList = getRoomImages(room.classification);

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Box mb={6}>
          <Button
            size="sm"
            variant="outline"
            onClick={() => navigate('/tenant/rooms')}
            mb={4}
          >
            ← Back to Rooms
          </Button>
          <Heading as="h1" size="xl" mb={2}>{room.name}</Heading>
          <Flex align="center" gap={4} flexWrap="wrap">
            <Badge
              colorScheme={getBadgeColor(room.classification)}
              fontSize="md"
              py={1}
              px={2}
              borderRadius="md"
            >
              {getClassificationLabel(room.classification)}
            </Badge>
            <HStack>
              <Icon as={FaUsers} />
              <Text>{room.capacity} {room.capacity > 1 ? 'persons' : 'person'}</Text>
            </HStack>
          </Flex>
        </Box>
        
        {/* Room Images */}
        <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4} mb={8}>
          <Image
            src={roomImageList[0]}
            alt={room.name}
            height="400px"
            width="100%"
            objectFit="cover"
            borderRadius="md"
          />
          <SimpleGrid columns={2} spacing={4}>
            {roomImageList.slice(1, 3).map((img, idx) => (
              <Image
                key={idx}
                src={img}
                alt={`${room.name} view ${idx + 1}`}
                height="195px"
                width="100%"
                objectFit="cover"
                borderRadius="md"
              />
            ))}
          </SimpleGrid>
        </SimpleGrid>
        
        <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={8}>
          {/* Left side: Room details */}
          <GridItem>
            <Box
              bg={boxBgColor}
              p={6}
              borderRadius="md"
              boxShadow="sm"
              mb={6}
            >
              <Heading as="h2" size="lg" mb={4}>Room Details</Heading>
              <Text mb={4}>{room.description || "A comfortable room with all the amenities you need for a pleasant stay."}</Text>
              
              <Divider my={6} />
              
              <Heading as="h3" size="md" mb={4}>Features & Amenities</Heading>
              <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={6}>
                <HStack>
                  <Icon as={FaBed} color="brand.500" boxSize={5} />
                  <Text>Comfortable beds</Text>
                </HStack>
                <HStack>
                  <Icon as={FaWifi} color="brand.500" boxSize={5} />
                  <Text>Free WiFi</Text>
                </HStack>
                <HStack>
                  <Icon as={FaShower} color="brand.500" boxSize={5} />
                  <Text>Clean bathroom</Text>
                </HStack>
                <HStack>
                  <Icon as={FaUsers} color="brand.500" boxSize={5} />
                  <Text>Capacity: {room.capacity}</Text>
                </HStack>
              </SimpleGrid>
              
              <Divider my={6} />
              
              <Heading as="h3" size="md" mb={4}>Room Rules</Heading>
              <VStack align="start" spacing={3}>
                <HStack>
                  <Icon as={FaCheck} color="green.500" />
                  <Text>Check-in time: 2:00 PM</Text>
                </HStack>
                <HStack>
                  <Icon as={FaCheck} color="green.500" />
                  <Text>Check-out time: 12:00 PM</Text>
                </HStack>
                <HStack>
                  <Icon as={FaCheck} color="green.500" />
                  <Text>No smoking</Text>
                </HStack>
                <HStack>
                  <Icon as={FaCheck} color="green.500" />
                  <Text>No pets allowed</Text>
                </HStack>
              </VStack>
            </Box>
            
            <Box
              bg={boxBgColor}
              p={6}
              borderRadius="md"
              boxShadow="sm"
            >
              <Heading as="h3" size="md" mb={4}>Location</Heading>
              <Text mb={4}>Rusunawa Campus Area, University Complex</Text>
              <Box
                height="250px"
                bg="gray.100"
                borderRadius="md"
                display="flex"
                justifyContent="center"
                alignItems="center"
              >
                <Text color="gray.500">Map placeholder</Text>
              </Box>
            </Box>
          </GridItem>
          
          {/* Right side: Booking panel */}
          <GridItem>
            <Box
              position={{ base: 'static', lg: 'sticky' }}
              top="100px"
              bg={boxBgColor}
              p={6}
              borderRadius="md"
              boxShadow="md"
            >
              <Stat mb={4}>
                <StatLabel>Rate</StatLabel>
                <StatNumber color="brand.500" fontSize="2xl">
                  {formatCurrency(room.rate)}
                  <Box as="span" fontSize="lg" color="gray.500" fontWeight="normal">
                    {' '}{getRentalTypeLabel(room.rental_type)}
                  </Box>
                </StatNumber>
              </Stat>
              
              <Divider my={4} />
              
              <VStack spacing={4} align="stretch">
                <FormControl>
                  <FormLabel>Check-in Date</FormLabel>
                  <Input
                    type="date"
                    name="startDate"
                    value={bookingDates.startDate}
                    onChange={handleDateChange}
                    min={new Date().toISOString().split('T')[0]}
                  />
                </FormControl>
                
                <FormControl>
                  <FormLabel>Check-out Date</FormLabel>
                  <Input
                    type="date"
                    name="endDate"
                    value={bookingDates.endDate}
                    onChange={handleDateChange}
                    min={bookingDates.startDate || new Date().toISOString().split('T')[0]}
                  />
                </FormControl>
                
                <Button 
                  colorScheme="green" 
                  leftIcon={<FaCalendar />}
                  onClick={checkAvailability}
                  isLoading={checkingAvailability}
                  isDisabled={!bookingDates.startDate || !bookingDates.endDate}
                >
                  Check Availability
                </Button>
              </VStack>
              
              <Divider my={4} />
              
              {bookingDates.startDate && bookingDates.endDate && (
                <VStack spacing={3} align="stretch" mb={4}>
                  <Heading as="h4" size="sm">
                    Booking Summary
                  </Heading>
                  <HStack justify="space-between">
                    <Text>Room:</Text>
                    <Text>{room.name}</Text>
                  </HStack>
                  <HStack justify="space-between">
                    <Text>Check-in:</Text>
                    <Text>{new Date(bookingDates.startDate).toLocaleDateString()}</Text>
                  </HStack>
                  <HStack justify="space-between">
                    <Text>Check-out:</Text>
                    <Text>{new Date(bookingDates.endDate).toLocaleDateString()}</Text>
                  </HStack>
                  
                  <Divider />
                  
                  <HStack justify="space-between" fontWeight="bold">
                    <Text>Total:</Text>
                    <Text>
                      {formatCurrency(
                        // Calculate based on date difference and rental type
                        room.rental_type === 'harian'
                          ? room.rate * getDaysBetweenDates(bookingDates.startDate, bookingDates.endDate)
                          : room.rate * getMonthsBetweenDates(bookingDates.startDate, bookingDates.endDate)
                      )}
                    </Text>
                  </HStack>
                </VStack>
              )}
              
              <Button
                colorScheme="brand"
                size="lg"
                width="full"
                leftIcon={<FaMoneyBillWave />}
                mt={4}
                onClick={handleBookNow}
                isDisabled={!isAvailable || !bookingDates.startDate || !bookingDates.endDate}
              >
                Book Now
              </Button>
              
              {!isAuthenticated && (
                <Text fontSize="sm" color="gray.500" mt={2} textAlign="center">
                  You'll need to log in to complete booking
                </Text>
              )}
            </Box>
          </GridItem>
        </Grid>
      </Container>
      
      {/* Booking Confirmation Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Confirm Booking</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Text mb={4}>
              Please confirm your booking details:
            </Text>
            <VStack align="start" spacing={3}>
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Room:</Text>
                <Text>{room.name}</Text>
              </HStack>
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Type:</Text>
                <Badge colorScheme={getBadgeColor(room.classification)}>
                  {getClassificationLabel(room.classification)}
                </Badge>
              </HStack>
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Check-in:</Text>
                <Text>{new Date(bookingDates.startDate).toLocaleDateString()}</Text>
              </HStack>
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Check-out:</Text>
                <Text>{new Date(bookingDates.endDate).toLocaleDateString()}</Text>
              </HStack>
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Rate:</Text>
                <Text>{formatCurrency(room.rate)} {getRentalTypeLabel(room.rental_type)}</Text>
              </HStack>
              <Divider />
              <HStack justify="space-between" width="100%">
                <Text fontWeight="bold">Total Amount:</Text>
                <Text fontWeight="bold" color="brand.500">
                  {formatCurrency(
                    room.rental_type === 'harian'
                      ? room.rate * getDaysBetweenDates(bookingDates.startDate, bookingDates.endDate)
                      : room.rate * getMonthsBetweenDates(bookingDates.startDate, bookingDates.endDate)
                  )}
                </Text>
              </HStack>
            </VStack>
            <Alert status="info" mt={4} borderRadius="md">
              <AlertIcon />
              <Box>
                <Text fontWeight="bold">Note:</Text>
                <Text fontSize="sm">
                  Your booking is subject to approval. You'll receive a notification once approved.
                </Text>
              </Box>
            </Alert>
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme="brand" 
              onClick={handleBookingSubmit} 
              isLoading={submitting}
            >
              Confirm Booking
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

// Helper function to calculate days between two dates
function getDaysBetweenDates(startDate, endDate) {
  const start = new Date(startDate);
  const end = new Date(endDate);
  const diffTime = Math.abs(end - start);
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
  return diffDays || 1; // Minimum 1 day
}

// Helper function to calculate months between two dates
function getMonthsBetweenDates(startDate, endDate) {
  const start = new Date(startDate);
  const end = new Date(endDate);
  const months = (end.getFullYear() - start.getFullYear()) * 12 +
               (end.getMonth() - start.getMonth());
  return months || 1; // Minimum 1 month
}

export default RoomDetail;
