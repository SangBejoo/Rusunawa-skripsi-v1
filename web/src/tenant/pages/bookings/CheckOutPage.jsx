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
  Textarea,
  useToast,
  useColorModeValue
} from '@chakra-ui/react';
import { FaArrowLeft, FaCheckCircle, FaSignOutAlt, FaClipboardCheck, FaKey } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import bookingService from '../../services/bookingService';
import { formatDate } from '../../components/helpers/dateFormatter';

const CheckOutPage = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  const [feedback, setFeedback] = useState('');
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    const fetchBooking = async () => {
      try {
        setLoading(true);
        const response = await bookingService.getBooking(bookingId);
        if (!response?.booking) {
          throw new Error('Booking not found');
        }
        
        // Check if booking is in a valid state for check-out
        if (response.booking.status !== 'checked_in') {
          throw new Error('This booking is not ready for check-out yet');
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
  
  const handleCheckOut = async () => {
    if (!acceptedTerms) {
      toast({
        title: 'Agreement Required',
        description: 'Please read and accept the check-out terms to continue',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    try {
      setSubmitting(true);
      
      // Update booking status to completed
      const response = await bookingService.updateBookingStatus(bookingId, 'completed');
      
      if (!response?.booking) {
        throw new Error('Failed to complete check-out');
      }
      
      toast({
        title: 'Check-out Successful',
        description: 'You have successfully checked out. Thank you for staying with us!',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to booking details page
      navigate(`/tenant/bookings/${bookingId}`);
      
    } catch (err) {
      console.error('Check-out error:', err);
      toast({
        title: 'Check-out Failed',
        description: err.message || 'Failed to complete check-out',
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
            <Heading size="lg">Check-Out</Heading>
            <Box
              bg="blue.100"
              color="blue.700"
              px={3}
              py={1}
              borderRadius="full"
              fontSize="sm"
              fontWeight="bold"
            >
              Ready for Check-Out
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
              <Text fontWeight="bold">Check-Out Date:</Text>
              <Text>{formatDate(booking.check_out_date)}</Text>
            </HStack>
            
            <Alert status="info" borderRadius="md">
              <AlertIcon />
              <VStack align="start" spacing={1}>
                <Text fontWeight="medium">Important Information</Text>
                <Text fontSize="sm">
                  Please complete the check-out process in person at the front desk.
                  Make sure to return all keys and access cards before leaving.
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
        >
          <Heading size="md" mb={4}>Check-Out Terms & Conditions</Heading>
          <VStack align="stretch" spacing={4}>
            <Text>
              By checking out, you confirm that:
            </Text>
            
            <Box p={4} bg="gray.50" borderRadius="md">
              <VStack align="start" spacing={3}>
                <Text>1. You have removed all personal belongings from the room</Text>
                <Text>2. You have returned all keys and access cards to the front desk</Text>
                <Text>3. The room is in the same condition as when you checked in</Text>
                <Text>4. You have paid all outstanding charges</Text>
                <Text>5. You understand that any damages or missing items will be charged</Text>
              </VStack>
            </Box>
            
            <Checkbox 
              isChecked={acceptedTerms} 
              onChange={(e) => setAcceptedTerms(e.target.checked)}
              colorScheme="brand"
            >
              I have read and agree to the check-out terms and conditions
            </Checkbox>
          </VStack>
        </Box>
        
        <Box
          bg={bgColor}
          p={6}
          borderRadius="lg"
          boxShadow="md"
          mb={6}
        >
          <Heading size="md" mb={4}>Your Feedback</Heading>
          <Text mb={4}>We'd love to hear about your stay experience!</Text>
          <Textarea
            value={feedback}
            onChange={(e) => setFeedback(e.target.value)}
            placeholder="Please share your thoughts, suggestions, or any issues you encountered during your stay"
            resize="vertical"
            rows={5}
          />
        </Box>
        
        <Flex justify="center">
          <Button
            colorScheme="brand"
            size="lg"
            rightIcon={<FaSignOutAlt />}
            isLoading={submitting}
            isDisabled={!acceptedTerms}
            onClick={handleCheckOut}
          >
            Complete Check-Out
          </Button>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default CheckOutPage;
