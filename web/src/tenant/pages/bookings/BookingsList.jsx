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
  Select,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  Stack,
  Image,
  useToast
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { FaCalendar, FaMoneyBillWave, FaHotel, FaInfoCircle } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import bookingService from '../../services/bookingService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const BookingsList = () => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const { tenant } = useTenantAuth();
  const toast = useToast();
  const boxBgColor = useColorModeValue('white', 'gray.800'); // Move hook to top level
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'approved', 'completed', 'cancelled'];
  
  useEffect(() => {
    fetchBookings();
  }, [tabIndex, tenant]);
  
  const fetchBookings = async () => {
    if (!tenant) return;
    
    setLoading(true);
    try {
      const status = statusFilters[tabIndex];
      const response = await bookingService.getTenantBookings(tenant.id, status);
      setBookings(response.bookings || []);
    } catch (error) {
      console.error('Failed to fetch bookings:', error);
      setError('Failed to load bookings. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleCancelBooking = async (bookingId) => {
    try {
      await bookingService.cancelBooking(bookingId);
      toast({
        title: 'Booking cancelled',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchBookings(); // Refresh list
    } catch (error) {
      console.error('Failed to cancel booking:', error);
      toast({
        title: 'Failed to cancel booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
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
  
  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Heading as="h1" size="xl" mb={6}>My Bookings</Heading>
        
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => setTabIndex(index)}
          mb={6}
        >
          <TabList>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Approved</Tab>
            <Tab>Completed</Tab>
            <Tab>Cancelled</Tab>
          </TabList>
        </Tabs>
        
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : bookings.length === 0 ? (
          <Box 
            textAlign="center" 
            p={10} 
            bg={boxBgColor}
            borderRadius="lg"
            boxShadow="sm"
          >
            <VStack spacing={4}>
              <Text fontSize="lg">No bookings found</Text>
              <Button
                as={RouterLink}
                to="/tenant/rooms"
                colorScheme="brand"
                leftIcon={<FaCalendar />}
              >
                Browse Rooms
              </Button>
            </VStack>
          </Box>
        ) : (
          <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
            {bookings.map((booking) => (
              <Card
                key={booking.booking_id}
                direction={{ base: 'column', sm: 'row' }}
                overflow='hidden'
                variant='outline'
                boxShadow="sm"
              >
                <Image
                  objectFit='cover'
                  maxW={{ base: '100%', sm: '200px' }}
                  src={getRoomImage(booking.room.classification)}
                  alt={booking.room.name}
                />

                <Stack w="full">
                  <CardHeader pb={0}>
                    <Flex justifyContent="space-between" alignItems="center">
                      <Heading size='md'>{booking.room.name}</Heading>
                      <Badge colorScheme={getStatusColor(booking.status)}>
                        {booking.status.charAt(0).toUpperCase() + booking.status.slice(1)}
                      </Badge>
                    </Flex>
                  </CardHeader>

                  <CardBody py={3}>
                    <VStack align="start" spacing={3}>
                      <HStack>
                        <FaCalendar />
                        <Text>
                          {new Date(booking.start_date.seconds * 1000).toLocaleDateString()} to {' '}
                          {new Date(booking.end_date.seconds * 1000).toLocaleDateString()}
                        </Text>
                      </HStack>
                      <HStack>
                        <FaMoneyBillWave />
                        <Text>{formatCurrency(booking.room.rate)} {booking.room.rental_type === 'harian' ? 'per day' : 'per month'}</Text>
                      </HStack>
                    </VStack>
                  </CardBody>

                  <CardFooter pt={0}>
                    <HStack spacing={2}>
                      <Button
                        as={RouterLink}
                        to={`/tenant/bookings/${booking.booking_id}`}
                        variant='solid'
                        colorScheme='brand'
                        leftIcon={<FaInfoCircle />}
                        size="sm"
                      >
                        Details
                      </Button>
                      
                      {booking.status === 'pending' && (
                        <Button
                          variant='outline'
                          colorScheme='red'
                          size="sm"
                          onClick={() => handleCancelBooking(booking.booking_id)}
                        >
                          Cancel
                        </Button>
                      )}
                    </HStack>
                  </CardFooter>
                </Stack>
              </Card>
            ))}
          </SimpleGrid>
        )}
      </Container>
    </TenantLayout>
  );
};

export default BookingsList;
