import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import {
  Box,
  Heading,
  Text,
  Spinner,
  Alert,
  AlertIcon,
  VStack,
  HStack,
  Tag,
  Divider,
  Button,
  Card,
  CardHeader,
  CardBody,
  SimpleGrid,
  GridItem,
  useToast,
  Flex
} from '@chakra-ui/react';
import bookingService from '../../../services/bookingService';
import { isValidBookingId } from '../../../utils/bookingUtils'; // Ensure this path is correct
import { FiArrowLeft, FiEdit, FiPrinter } from 'react-icons/fi';

const BookingDetail = () => {
  const { id } = useParams(); // This 'id' comes from the URL path e.g., /admin/bookings/:id
  const navigate = useNavigate();
  const toast = useToast();

  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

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

    const fetchBookingDetails = async () => {
      setLoading(true);
      setError(null);
      try {
        console.log("Admin BookingDetail: Attempting to fetch booking with validated ID:", id);
        const response = await bookingService.getBooking(id);
        console.log("Admin BookingDetail: Raw API response from getBooking:", JSON.stringify(response, null, 2));

        if (response && response.booking) {
          // Log the structure of the received booking object
          console.log("Admin BookingDetail: Received booking object:", JSON.stringify(response.booking, null, 2));
          if (response.booking.bookingId === undefined && response.booking.id === undefined) {
             console.warn("Admin BookingDetail: Booking object from API does not have 'bookingId' or 'id'. Full object:", response.booking);
          }
          setBooking(response.booking);
        } else {
          console.error("Admin BookingDetail: Invalid or unexpected response structure from getBooking:", response);
          throw new Error('Booking data not found in API response.');
        }
      } catch (err) {
        console.error("Admin BookingDetail: Error fetching booking details:", err);
        const errorMessage = err.message || 'Could not retrieve booking details.';
        toast({
          title: 'Error fetching booking',
          description: errorMessage,
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
        setError(errorMessage);
      } finally {
        setLoading(false);
      }
    };

    fetchBookingDetails();
  }, [id, navigate, toast]);

  if (loading) {
    return <Flex justify="center" align="center" height="200px"><Spinner size="xl" /></Flex>;
  }

  if (error && !booking) { // Show error only if booking data couldn't be loaded
    return (
      <Box p={5}>
        <Alert status="error">
          <AlertIcon />
          {error}
        </Alert>
        <Button mt={4} onClick={() => navigate('/admin/bookings')} leftIcon={<FiArrowLeft />}>
          Back to Bookings
        </Button>
      </Box>
    );
  }

  if (!booking) {
    // This case should ideally be handled by the error state or redirection
    return (
      <Box p={5}>
        <Text>Booking not found or an error occurred.</Text>
        <Button mt={4} onClick={() => navigate('/admin/bookings')} leftIcon={<FiArrowLeft />}>
          Back to Bookings
        </Button>
      </Box>
    );
  }
  
  // Helper to display date
  const formatDate = (timestamp) => {
    if (!timestamp || !timestamp.seconds) return 'N/A';
    return new Date(timestamp.seconds * 1000).toLocaleDateString();
  };

  return (
    <Box p={5}>
      <Flex justifyContent="space-between" alignItems="center" mb={5}>
        <Heading as="h1" size="lg">
          Booking Details (ID: {booking.bookingId || booking.id || 'N/A'})
        </Heading>
        <Button onClick={() => navigate('/admin/bookings')} leftIcon={<FiArrowLeft />}>
          Back to List
        </Button>
      </Flex>

      <SimpleGrid columns={{ base: 1, md: 2 }} spacing={5}>
        <GridItem>
          <Card>
            <CardHeader><Heading size="md">Booking Information</Heading></CardHeader>
            <CardBody>
              <VStack spacing={3} align="start">
                <HStack><Text fontWeight="bold">Booking ID:</Text><Text>{booking.bookingId || booking.id || 'N/A'}</Text></HStack>
                <HStack><Text fontWeight="bold">Status:</Text><Tag colorScheme={booking.status === 'approved' ? 'green' : 'orange'}>{booking.status || 'N/A'}</Tag></HStack>
                <HStack><Text fontWeight="bold">Check-in:</Text><Text>{formatDate(booking.startDate)}</Text></HStack>
                <HStack><Text fontWeight="bold">Check-out:</Text><Text>{formatDate(booking.endDate)}</Text></HStack>
                <HStack><Text fontWeight="bold">Booked On:</Text><Text>{formatDate(booking.createdAt)}</Text></HStack>
              </VStack>
            </CardBody>
          </Card>
        </GridItem>

        <GridItem>
          <Card>
            <CardHeader><Heading size="md">Tenant Details</Heading></CardHeader>
            <CardBody>
              {booking.tenant ? (
                <VStack spacing={3} align="start">
                  <HStack><Text fontWeight="bold">Name:</Text><Text>{booking.tenant.name || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Email:</Text><Text>{booking.tenant.email || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Phone:</Text><Text>{booking.tenant.phone || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Type:</Text><Text>{booking.tenant.tenantType || 'N/A'}</Text></HStack>
                </VStack>
              ) : <Text>Tenant information not available.</Text>}
            </CardBody>
          </Card>
        </GridItem>

        <GridItem colSpan={{ base: 1, md: 2 }}>
          <Card>
            <CardHeader><Heading size="md">Room Details</Heading></CardHeader>
            <CardBody>
              {booking.room ? (
                <VStack spacing={3} align="start">
                  <HStack><Text fontWeight="bold">Room Name:</Text><Text>{booking.room.name || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Classification:</Text><Text>{booking.room.classification || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Rental Type:</Text><Text>{booking.room.rentalType || 'N/A'}</Text></HStack>
                  <HStack><Text fontWeight="bold">Rate:</Text><Text>Rp {booking.room.rate?.toLocaleString() || 'N/A'}</Text></HStack>
                </VStack>
              ) : <Text>Room information not available.</Text>}
            </CardBody>
          </Card>
        </GridItem>
      </SimpleGrid>
      
      <Flex mt={5} justifyContent="flex-end">
        <Button colorScheme="brand" leftIcon={<FiEdit />} mr={3} onClick={() => toast({ title: 'Edit action not implemented yet.', status: 'info'})}>
          Edit Booking
        </Button>
        <Button colorScheme="gray" leftIcon={<FiPrinter />} onClick={() => toast({ title: 'Print action not implemented yet.', status: 'info'})}>
          Print Details
        </Button>
      </Flex>
    </Box>
  );
};

export default BookingDetail;
