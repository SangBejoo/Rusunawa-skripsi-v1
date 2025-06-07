import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Button,
  VStack,
  HStack,
  Alert,
  AlertIcon,
  Spinner,
  Checkbox,
  Divider,
  Flex,
  useToast,
  useColorModeValue
} from '@chakra-ui/react';
import { FaQrcode, FaCheckCircle, FaArrowLeft, FaKey, FaClipboardCheck } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import bookingService from '../../services/bookingService';
import { formatDate } from '../../components/helpers/dateFormatter';

const CheckInPage = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchBooking = async () => {
      try {
        setLoading(true);
        const response = await bookingService.getBooking(bookingId);
        if (!response?.booking) {
          throw new Error('Booking not found');
        }
        
        // Check if booking is in a valid state for check-in
        if (response.booking.status !== 'approved' && response.booking.status !== 'ready_for_checkin') {
          throw new Error('This booking is not ready for check-in yet');
        }
        
        setBooking(response.booking);
        setError(null);
      } catch (err) {
        console.error('Error fetching booking:', err);
        setError(err.message || 'Failed to load booking details');
      } finally {
        setLoading(false);
      }
    };
    
    fetchBooking();
  }, [bookingId]);
  
  const handleCheckIn = async () => {
    if (!acceptedTerms) {
      toast({
        title: 'Agreement Required',
        description: 'Please read and accept the check-in terms to continue',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    try {
      setSubmitting(true);
      
      // Update booking status to checked_in
      const response = await bookingService.updateBookingStatus(bookingId, 'checked_in');
      
      if (!response?.booking) {
        throw new Error('Failed to complete check-in');
      }
      
      toast({
        title: 'Check-in Successful',
        description: 'You have successfully checked in to your room',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to booking details page
      navigate(`/tenant/bookings/${bookingId}`);
      
    } catch (err) {
      console.error('Check-in error:', err);
      toast({
        title: 'Check-in Failed',
        description: err.message || 'Failed to complete check-in',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8} textAlign="center">
          <Spinner size="xl" color="brand.500" />
          <Text mt={4}>Loading booking information...</Text>
        </Container>
      </TenantLayout>
    );
  }
  
  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Alert status="error" borderRadius="md" mb={4}>
            <AlertIcon />
            {error}
          </Alert>
          <Button 
            leftIcon={<FaArrowLeft />} 
            colorScheme="brand" 
            variant="outline"
            onClick={() => navigate('/tenant/bookings')}
          >
            Return to Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Button
          leftIcon={<FaArrowLeft />}
          colorScheme="brand"
          variant="outline"
          mb={6}
          onClick={() => navigate(`/tenant/bookings/${bookingId}`)}
        >
          Back to Booking
        </Button>
        
        <Box
          bg={bgColor}
          p={6}
          borderRadius="lg"
          boxShadow="md"
          mb={6}
        >
          <Flex justify="space-between" align="center" mb={4}>
            <Heading size="lg">Check-In</Heading>
            <Box
              bg="green.100"
              color="green.700"
              px={3}
              py={1}
              borderRadius="full"
              fontSize="sm"
              fontWeight="bold"
            >
              Ready for Check-In
            </Box>
          </Flex>
          
          <VStack align="stretch" spacing={4}>
            <HStack>
              <FaKey />
              <Text fontWeight="bold">Room:</Text>
              <Text>{booking.room?.name}</Text>
            </HStack>
            
            <HStack>
              <FaClipboardCheck />
              <Text fontWeight="bold">Check-In Date:</Text>
              <Text>{formatDate(booking.check_in_date)}</Text>
            </HStack>
            
            <Alert status="info" borderRadius="md">
              <AlertIcon />
              <VStack align="start" spacing={1}>
                <Text fontWeight="medium">Important Information</Text>
                <Text fontSize="sm">
                  Please complete the check-in process in person at the front desk.
                  You will need to show your ID card and the QR code below.
                </Text>
              </VStack>
            </Alert>
          </VStack>
        </Box>
        
        <Box
          bg={bgColor}
          p={6}
          borderRadius="lg"
          boxShadow="md"
          mb={6}
          textAlign="center"
        >
          <Heading size="md" mb={4}>Your Check-In Code</Heading>
          <Box
            bg="gray.100"
            p={8}
            borderRadius="md"
            mx="auto"
            maxW="240px"
            mb={4}
          >
            {/* QR Code would go here, for now just show an icon */}
            <FaQrcode size={160} style={{ margin: '0 auto' }} />
          </Box>
          <Text color="gray.500" fontSize="sm" mb={2}>
            Booking ID: {booking.booking_id}
          </Text>
          <Button colorScheme="gray" size="sm" leftIcon={<FaQrcode />}>
            Show Full Screen
          </Button>
        </Box>
        
        <Box
          bg={bgColor}
          p={6}
          borderRadius="lg"
          boxShadow="md"
          mb={6}
        >
          <Heading size="md" mb={4}>Check-In Terms & Conditions</Heading>
          <VStack align="stretch" spacing={4}>
            <Text>
              By checking in, you agree to the following terms:
            </Text>
            
            <Box p={4} bg="gray.50" borderRadius="md">
              <VStack align="start" spacing={3}>
                <Text>1. You will follow all rusunawa rules and regulations</Text>
                <Text>2. You will be responsible for any damage to the property</Text>
                <Text>3. You will respect the privacy and comfort of other residents</Text>
                <Text>4. Room key must be returned upon check-out</Text>
                <Text>5. You will vacate the room by the check-out date and time</Text>
              </VStack>
            </Box>
            
            <Checkbox 
              isChecked={acceptedTerms} 
              onChange={(e) => setAcceptedTerms(e.target.checked)}
              colorScheme="brand"
            >
              I have read and agree to the check-in terms and conditions
            </Checkbox>
          </VStack>
        </Box>
        
        <Flex justify="center">
          <Button
            colorScheme="brand"
            size="lg"
            rightIcon={<FaCheckCircle />}
            isLoading={submitting}
            isDisabled={!acceptedTerms}
            onClick={handleCheckIn}
          >
            Complete Check-In
          </Button>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default CheckInPage;
