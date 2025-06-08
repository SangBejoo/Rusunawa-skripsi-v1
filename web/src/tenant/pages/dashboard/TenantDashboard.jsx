import React, { useState, useEffect } from 'react';
import { Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Flex,
  Grid,
  GridItem,
  Heading,
  Text,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  SimpleGrid,
  Badge,
  Icon,
  Divider,
  List,
  ListItem,
  Stack,
  Skeleton,
  Alert,
  AlertIcon,
  useColorModeValue,
  Progress
} from '@chakra-ui/react';
import { 
  FaCalendarAlt, 
  FaFileInvoice, 
  FaCreditCard, 
  FaBed, 
  FaUserCircle,
  FaMapMarkerAlt,
  FaInfoCircle,
  FaExclamationTriangle,
  FaPlusCircle,
  FaCheckCircle,
  FaArrowRight
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import { useTenantAuth } from '../../context/tenantAuthContext';
import bookingService from '../../services/bookingService';
import invoiceService from '../../services/invoiceService';
import { formatCurrency } from '../../components/helpers/typeConverters';
import { formatDate, formatDateRange } from '../../components/helpers/dateFormatter';

const TenantDashboard = () => {
  const { tenant } = useTenantAuth();
  const [bookings, setBookings] = useState([]);
  const [activeBooking, setActiveBooking] = useState(null);
  const [invoices, setInvoices] = useState([]);
  const [pendingInvoice, setPendingInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  // Color mode values
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const statCardBg = useColorModeValue('gray.50', 'gray.800');
  const highlightColor = useColorModeValue('brand.50', 'brand.900');
  
  useEffect(() => {
    fetchDashboardData();
  }, []);
  
  const fetchDashboardData = async () => {
    try {
      setLoading(true);
      
      // Fetch bookings
      const bookingsResponse = await bookingService.getTenantBookings({ limit: 5 });
      setBookings(bookingsResponse.bookings || []);
      
      // Find active booking (first with status approved, checked_in, or pending)
      const active = bookingsResponse.bookings?.find(
        booking => ['approved', 'checked_in', 'pending'].includes(booking.status?.toLowerCase())
      );
      setActiveBooking(active);
      
      // Fetch invoices
      const invoicesResponse = await invoiceService.getTenantInvoices({ limit: 5 });
      setInvoices(invoicesResponse.invoices || []);
      
      // Find pending invoice
      const pending = invoicesResponse.invoices?.find(
        invoice => invoice.status?.toLowerCase() === 'pending'
      );
      setPendingInvoice(pending);
      
    } catch (err) {
      console.error('Error fetching dashboard data:', err);
      setError('Failed to load dashboard data. Please try again.');
    } finally {
      setLoading(false);
    }
  };
  
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'approved': return 'green';
      case 'pending': return 'yellow';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      case 'completed': return 'blue';
      case 'checked_in': return 'teal';
      default: return 'gray';
    }
  };
  
  const renderWelcomeSection = () => (
    <Card bg={cardBg} borderRadius="lg" boxShadow="md" mb={6}>
      <CardBody>
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          align={{ base: 'flex-start', md: 'center' }} 
          justify="space-between"
        >
          <Box>
            <Heading size="lg" mb={2}>Welcome back, {tenant?.name || 'Guest'}</Heading>
            <Text color="gray.500">
              Manage your bookings and payments from your dashboard
            </Text>
          </Box>
          <Button
            as={RouterLink}
            to="/tenant/profile"
            colorScheme="brand"
            variant="outline"
            leftIcon={<FaUserCircle />}
            mt={{ base: 4, md: 0 }}
          >
            Your Profile
          </Button>
        </Flex>
      </CardBody>
    </Card>
  );
  
  const renderStatsSection = () => (
    <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
      <Stat bg={statCardBg} p={4} borderRadius="lg" boxShadow="sm">
        <Flex align="center" mb={2}>
          <Icon as={FaBed} color="brand.500" boxSize={5} mr={2} />
          <StatLabel>Bookings</StatLabel>
        </Flex>
        <StatNumber>{bookings?.length || 0}</StatNumber>
        <StatHelpText>
          {bookings?.filter(b => b.status?.toLowerCase() === 'approved').length || 0} active
        </StatHelpText>
      </Stat>
      
      <Stat bg={statCardBg} p={4} borderRadius="lg" boxShadow="sm">
        <Flex align="center" mb={2}>
          <Icon as={FaFileInvoice} color="purple.500" boxSize={5} mr={2} />
          <StatLabel>Invoices</StatLabel>
        </Flex>
        <StatNumber>{invoices?.length || 0}</StatNumber>
        <StatHelpText>
          {invoices?.filter(i => i.status?.toLowerCase() === 'pending').length || 0} pending
        </StatHelpText>
      </Stat>
      
      <Stat bg={statCardBg} p={4} borderRadius="lg" boxShadow="sm">
        <Flex align="center" mb={2}>
          <Icon as={FaCreditCard} color="green.500" boxSize={5} mr={2} />
          <StatLabel>Payments</StatLabel>
        </Flex>
        <StatNumber>
          {invoices?.filter(i => i.status?.toLowerCase() === 'paid').length || 0}
        </StatNumber>
        <StatHelpText>completed</StatHelpText>
      </Stat>
      
      <Stat bg={statCardBg} p={4} borderRadius="lg" boxShadow="sm">
        <Flex align="center" mb={2}>
          <Icon as={FaExclamationTriangle} color="orange.500" boxSize={5} mr={2} />
          <StatLabel>Alerts</StatLabel>
        </Flex>
        <StatNumber>
          {(pendingInvoice ? 1 : 0) + 
           (bookings?.filter(b => b.status?.toLowerCase() === 'pending').length || 0)}
        </StatNumber>
        <StatHelpText>require attention</StatHelpText>
      </Stat>
    </SimpleGrid>
  );
  
  const renderActiveBooking = () => {
    if (!activeBooking) {
      return (
        <Card bg={cardBg} borderRadius="lg" boxShadow="md" mb={6}>
          <CardHeader pb={0}>
            <Heading size="md">Your Active Booking</Heading>
          </CardHeader>
          <CardBody>
            <Text>You don't have any active bookings.</Text>
          </CardBody>
          <CardFooter pt={0}>
            <Button
              as={RouterLink}
              to="/tenant/rooms"
              colorScheme="brand"
              rightIcon={<FaArrowRight />}
            >
              Browse Rooms
            </Button>
          </CardFooter>
        </Card>
      );
    }
    
    return (
      <Card 
        bg={cardBg} 
        borderRadius="lg" 
        boxShadow="md" 
        mb={6}
        borderWidth="1px"
        borderColor={activeBooking.status?.toLowerCase() === 'approved' ? 'green.200' : borderColor}
      >
        <CardHeader pb={0}>
          <Flex justify="space-between" align="center">
            <Heading size="md">Your Active Booking</Heading>
            <Badge
              colorScheme={getStatusColor(activeBooking.status)}
              fontSize="0.8em"
              px={2}
              py={1}
              borderRadius="full"
            >
              {activeBooking.status}
            </Badge>
          </Flex>
        </CardHeader>
        <CardBody>
          <Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap={4}>
            <Box>
              <Text fontWeight="bold">{activeBooking.room?.name}</Text>
              <Flex align="center" mt={2}>
                <Icon as={FaCalendarAlt} color="brand.500" mr={2} />
                <Text>
                  {formatDateRange(
                    activeBooking.check_in || activeBooking.start_date, 
                    activeBooking.check_out || activeBooking.end_date
                  )}
                </Text>
              </Flex>
              <Flex align="center" mt={2}>
                <Icon as={FaMapMarkerAlt} color="brand.500" mr={2} />
                <Text>Rusunawa PNJ</Text>
              </Flex>
            </Box>
            <Box>
              <Flex justify={{ base: "flex-start", md: "flex-end" }} mb={2}>
                <Text fontWeight="bold" fontSize="lg">
                  {formatCurrency(activeBooking.total_amount)}
                </Text>
              </Flex>
              <Flex justify={{ base: "flex-start", md: "flex-end" }} mt={2}>
                <Badge colorScheme={activeBooking.invoice?.status === 'paid' ? 'green' : 'yellow'}>
                  {activeBooking.invoice?.status === 'paid' ? 'Paid' : 'Payment Pending'}
                </Badge>
              </Flex>
            </Box>
          </Grid>
          
          {activeBooking.status?.toLowerCase() === 'approved' && !activeBooking.is_checked_in && (
            <Alert status="info" mt={4} borderRadius="md">
              <AlertIcon />
              You can check-in to your room on {formatDate(activeBooking.check_in || activeBooking.start_date)}
            </Alert>
          )}
          
          {activeBooking.status?.toLowerCase() === 'pending' && (
            <Alert status="warning" mt={4} borderRadius="md">
              <AlertIcon />
              Your booking is waiting for approval
            </Alert>
          )}
        </CardBody>
        <CardFooter pt={0}>
          <Button
            as={RouterLink}
            to={`/tenant/bookings/${activeBooking.booking_id}`}
            colorScheme="brand"
            rightIcon={<FaInfoCircle />}
          >
            View Details
          </Button>
          
          {activeBooking.invoice && activeBooking.invoice.status === 'pending' && (
            <Button
              as={RouterLink}
              to={`/tenant/invoices/${activeBooking.invoice.invoice_id}`}
              colorScheme="green"
              ml={3}
              rightIcon={<FaCreditCard />}
            >
              Pay Now
            </Button>
          )}
          
          {activeBooking.status?.toLowerCase() === 'approved' && 
           activeBooking.invoice?.status === 'paid' && 
           !activeBooking.is_checked_in && (
            <Button
              as={RouterLink}
              to={`/tenant/bookings/${activeBooking.booking_id}/check-in`}
              colorScheme="purple"
              ml={3}
              rightIcon={<FaCheckCircle />}
            >
              Check In
            </Button>
          )}
        </CardFooter>
      </Card>
    );
  };
  
  const renderRecentBookingsSection = () => (
    <Card bg={cardBg} borderRadius="lg" boxShadow="md" mb={6}>
      <CardHeader pb={0}>
        <Flex justify="space-between" align="center">
          <Heading size="md">Recent Bookings</Heading>
          <Button
            as={RouterLink}
            to="/tenant/bookings"
            variant="link"
            colorScheme="brand"
            rightIcon={<FaArrowRight />}
            size="sm"
          >
            View All
          </Button>
        </Flex>
      </CardHeader>
      <CardBody>
        {loading ? (
          <Stack spacing={4}>
            {[...Array(3)].map((_, i) => (
              <Skeleton key={i} height="60px" borderRadius="md" />
            ))}
          </Stack>
        ) : bookings.length === 0 ? (
          <Text>You have no bookings yet.</Text>
        ) : (
          <List spacing={3}>
            {bookings.slice(0, 3).map(booking => (
              <ListItem key={booking.booking_id}>
                <Flex 
                  justify="space-between" 
                  align="center" 
                  p={3} 
                  borderWidth="1px" 
                  borderRadius="md"
                  _hover={{ bg: highlightColor }}
                >
                  <Flex direction="column">
                    <Text fontWeight="bold">{booking.room?.name || 'Room'}</Text>
                    <Text fontSize="sm">
                      {formatDateRange(
                        booking.check_in || booking.start_date, 
                        booking.check_out || booking.end_date
                      )}
                    </Text>
                  </Flex>
                  <Flex align="center">
                    <Badge colorScheme={getStatusColor(booking.status)}>
                      {booking.status}
                    </Badge>
                    <Button
                      as={RouterLink}
                      to={`/tenant/bookings/${booking.booking_id}`}
                      size="sm"
                      variant="ghost"
                      ml={3}
                    >
                      View
                    </Button>
                  </Flex>
                </Flex>
              </ListItem>
            ))}
          </List>
        )}
      </CardBody>
      {!loading && bookings.length === 0 && (
        <CardFooter pt={0}>
          <Button
            as={RouterLink}
            to="/tenant/rooms"
            colorScheme="brand"
            leftIcon={<FaPlusCircle />}
          >
            Book a Room
          </Button>
        </CardFooter>
      )}
    </Card>
  );
  
  const renderPaymentsAndInvoicesSection = () => (
    <Card bg={cardBg} borderRadius="lg" boxShadow="md">
      <CardHeader pb={0}>
        <Flex justify="space-between" align="center">
          <Heading size="md">Payments & Invoices</Heading>
          <Button
            as={RouterLink}
            to="/tenant/invoices"
            variant="link"
            colorScheme="brand"
            rightIcon={<FaArrowRight />}
            size="sm"
          >
            View All
          </Button>
        </Flex>
      </CardHeader>
      <CardBody>
        {loading ? (
          <Stack spacing={4}>
            {[...Array(3)].map((_, i) => (
              <Skeleton key={i} height="60px" borderRadius="md" />
            ))}
          </Stack>
        ) : invoices.length === 0 ? (
          <Text>You have no invoices yet.</Text>
        ) : (
          <List spacing={3}>
            {invoices.slice(0, 3).map(invoice => (
              <ListItem key={invoice.invoice_id}>
                <Flex 
                  justify="space-between" 
                  align="center" 
                  p={3} 
                  borderWidth="1px" 
                  borderRadius="md"
                  _hover={{ bg: highlightColor }}
                >
                  <Flex direction="column">
                    <Text fontWeight="bold">Invoice #{invoice.invoice_id}</Text>
                    <Text fontSize="sm">
                      Issued: {formatDate(invoice.issued_at)}
                    </Text>
                  </Flex>
                  <Flex align="center">
                    <Text fontWeight="medium" mr={3}>
                      {formatCurrency(invoice.amount)}
                    </Text>
                    <Badge 
                      colorScheme={
                        invoice.status?.toLowerCase() === 'paid' ? 'green' : 
                        invoice.status?.toLowerCase() === 'pending' ? 'yellow' : 'red'
                      }
                    >
                      {invoice.status}
                    </Badge>
                    <Button
                      as={RouterLink}
                      to={`/tenant/invoices/${invoice.invoice_id}`}
                      size="sm"
                      variant="ghost"
                      ml={3}
                    >
                      View
                    </Button>
                  </Flex>
                </Flex>
              </ListItem>
            ))}
          </List>
        )}
      </CardBody>
    </Card>
  );
  
  const renderActionNeededSection = () => {
    const hasPendingInvoice = invoices?.some(invoice => invoice.status?.toLowerCase() === 'pending');
    const hasPendingBooking = bookings?.some(booking => booking.status?.toLowerCase() === 'pending');
    
    if (!hasPendingInvoice && !hasPendingBooking) {
      return null;
    }
    
    return (
      <Box 
        bg="yellow.50" 
        p={4} 
        borderRadius="md" 
        borderLeft="4px solid" 
        borderColor="yellow.400" 
        mb={6}
      >
        <Heading size="sm" mb={2} color="yellow.700">
          <Flex align="center">
            <Icon as={FaExclamationTriangle} mr={2} />
            Action Needed
          </Flex>
        </Heading>
        <List spacing={2}>
          {hasPendingInvoice && (
            <ListItem>
              <Flex justify="space-between" align="center">
                <Text>You have pending invoice(s) that need payment</Text>
                <Button
                  as={RouterLink}
                  to="/tenant/invoices"
                  size="sm"
                  colorScheme="yellow"
                  variant="outline"
                >
                  View Invoices
                </Button>
              </Flex>
            </ListItem>
          )}
          {hasPendingBooking && (
            <ListItem>
              <Flex justify="space-between" align="center">
                <Text>Your booking request is waiting for approval</Text>
                <Button
                  as={RouterLink}
                  to="/tenant/bookings"
                  size="sm"
                  colorScheme="yellow"
                  variant="outline"
                >
                  View Bookings
                </Button>
              </Flex>
            </ListItem>
          )}
        </List>
      </Box>
    );
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        {renderWelcomeSection()}
        
        {renderActionNeededSection()}
        
        {renderStatsSection()}
        
        <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
          <Box>
            {renderActiveBooking()}
            {renderRecentBookingsSection()}
          </Box>
          <Box>
            {renderPaymentsAndInvoicesSection()}
          </Box>
        </SimpleGrid>
      </Container>
    </TenantLayout>
  );
};

export default TenantDashboard;
