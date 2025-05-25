import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  VStack,
  HStack,
  Badge,
  Divider,
  Icon,
  SimpleGrid,
  Spinner,
  Alert,
  AlertIcon,
  useColorModeValue,
  Image,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  useToast,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Input,
  useDisclosure
} from '@chakra-ui/react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FaCalendar, FaMoneyBillWave, FaHotel, FaCheck, FaTimes, FaUpload, FaFileInvoice } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import bookingService from '../../services/bookingService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const BookingDetail = () => {
  const { bookingId } = useParams();
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [uploadLoading, setUploadLoading] = useState(false);
  const [receiptFile, setReceiptFile] = useState(null);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const { tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  // Move color mode values to the top level
  const bgColor = useColorModeValue('white', 'gray.800');
  
  useEffect(() => {
    fetchBookingDetails();
  }, [bookingId]);
  
  const fetchBookingDetails = async () => {
    setLoading(true);
    try {
      const response = await bookingService.getBooking(bookingId);
      setBooking(response.booking);
    } catch (error) {
      console.error('Failed to fetch booking details:', error);
      setError('Failed to load booking details. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleCancelBooking = async () => {
    try {
      await bookingService.cancelBooking(bookingId);
      toast({
        title: 'Booking cancelled',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchBookingDetails(); // Refresh with updated status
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
  
  const handleFileChange = (e) => {
    if (e.target.files && e.target.files[0]) {
      setReceiptFile(e.target.files[0]);
    }
  };
  
  const handleUploadReceipt = async () => {
    if (!receiptFile) {
      toast({
        title: 'No file selected',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setUploadLoading(true);
    try {
      // Assuming you have the invoice ID in the booking object
      await bookingService.uploadPaymentReceipt(
        booking.invoice.invoice_id, 
        receiptFile,
        receiptFile.type
      );
      
      toast({
        title: 'Receipt uploaded successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      onClose();
      fetchBookingDetails(); // Refresh with updated data
    } catch (error) {
      console.error('Failed to upload receipt:', error);
      toast({
        title: 'Failed to upload receipt',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setUploadLoading(false);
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

  if (loading) {
    return (
      <TenantLayout>
        <Flex justify="center" align="center" height="400px">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </TenantLayout>
    );
  }

  if (error || !booking) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Booking not found'}
          </Alert>
          <Button
            mt={4}
            colorScheme="brand"
            onClick={() => navigate('/tenant/bookings')}
          >
            Back to My Bookings
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    // Handle both timestamp object from Firestore and ISO string
    const date = timestamp.seconds 
      ? new Date(timestamp.seconds * 1000) 
      : new Date(timestamp);
      
    return date.toLocaleDateString();
  };

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button
          size="sm"
          variant="outline"
          onClick={() => navigate('/tenant/bookings')}
          mb={4}
        >
          ← Back to Bookings
        </Button>
        
        <Heading as="h1" size="xl" mb={2}>
          Booking Details
        </Heading>
        
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          gap={8} 
          mt={6}
        >
          {/* Main content - Booking details */}
          <Box flex="1">
            <Box 
              bg={bgColor} 
              p={6} 
              borderRadius="md" 
              boxShadow="sm" 
              mb={6}
            >
              <Flex 
                justify="space-between" 
                align={{ base: 'flex-start', sm: 'center' }}
                direction={{ base: 'column', sm: 'row' }}
                gap={2}
                mb={4}
              >
                <Heading as="h2" size="md">Booking Information</Heading>
                <Badge 
                  colorScheme={getStatusColor(booking.status)}
                  fontSize="md"
                  py={1}
                  px={2}
                >
                  {booking.status.charAt(0).toUpperCase() + booking.status.slice(1)}
                </Badge>
              </Flex>
              
              <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={4}>
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">Booking ID</Text>
                  <Text fontSize="md">#{booking.booking_id}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">Created On</Text>
                  <Text fontSize="md">{formatDate(booking.created_at)}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">Check-in Date</Text>
                  <Text fontSize="md">{formatDate(booking.start_date)}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">Check-out Date</Text>
                  <Text fontSize="md">{formatDate(booking.end_date)}</Text>
                </Box>
                
                {booking.invoice && (
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Invoice Status</Text>
                    <Badge colorScheme={
                      booking.invoice.status === 'paid' ? 'green' :
                      booking.invoice.status === 'pending' ? 'yellow' : 'gray'
                    }>
                      {booking.invoice.status.toUpperCase()}
                    </Badge>
                  </Box>
                )}
              </SimpleGrid>
              
              <Divider my={4} />
              
              {booking.status === 'pending' && (
                <Button 
                  colorScheme="red" 
                  variant="outline" 
                  onClick={handleCancelBooking}
                  size="sm"
                >
                  Cancel Booking
                </Button>
              )}
            </Box>
            
            <Box 
              bg={bgColor} 
              p={6} 
              borderRadius="md" 
              boxShadow="sm" 
              mb={6}
            >
              <Heading as="h2" size="md" mb={4}>Room Details</Heading>
              
              <Flex direction={{ base: 'column', sm: 'row' }} gap={4}>
                <Box width={{ base: '100%', sm: '200px' }}>
                  <Image 
                    src={booking.room ? getRoomImage(booking.room.classification) : ''}
                    alt={booking.room ? booking.room.name : 'Room image'}
                    objectFit="cover"
                    width="100%"
                    height="150px"
                    borderRadius="md"
                  />
                </Box>
                
                <Box flex="1">
                  <Heading as="h3" size="sm" mb={2}>{booking.room ? booking.room.name : 'Room'}</Heading>
                  
                  <SimpleGrid columns={{ base: 1, sm: 2 }} spacing={4} my={2}>
                    {booking.room && (
                      <>
                        <Box>
                          <Text fontWeight="bold" fontSize="sm" color="gray.500">Classification</Text>
                          <Badge colorScheme={
                            booking.room.classification === 'VIP' ? 'purple' :
                            booking.room.classification === 'perempuan' ? 'pink' :
                            booking.room.classification === 'laki_laki' ? 'blue' : 'orange'
                          }>
                            {booking.room.classification}
                          </Badge>
                        </Box>
                        
                        <Box>
                          <Text fontWeight="bold" fontSize="sm" color="gray.500">Capacity</Text>
                          <Text fontSize="md">{booking.room.capacity} {booking.room.capacity > 1 ? 'persons' : 'person'}</Text>
                        </Box>
                        
                        <Box>
                          <Text fontWeight="bold" fontSize="sm" color="gray.500">Rental Type</Text>
                          <Text fontSize="md">{booking.room.rental_type === 'harian' ? 'Daily' : 'Monthly'}</Text>
                        </Box>
                        
                        <Box>
                          <Text fontWeight="bold" fontSize="sm" color="gray.500">Rate</Text>
                          <Text fontSize="md" fontWeight="bold" color="brand.500">
                            {formatCurrency(booking.room.rate)}
                            <Box as="span" fontSize="sm" fontWeight="normal" color="gray.500">
                              {' '}/{booking.room.rental_type === 'harian' ? 'day' : 'month'}
                            </Box>
                          </Text>
                        </Box>
                      </>
                    )}
                  </SimpleGrid>
                  
                  <Button
                    as={Link}
                    to={`/tenant/rooms/${booking.room_id}`}
                    colorScheme="brand"
                    variant="outline"
                    size="sm"
                    mt={2}
                  >
                    View Room Details
                  </Button>
                </Box>
              </Flex>
            </Box>
            
            {booking.invoice && (
              <Box 
                bg={bgColor} 
                p={6} 
                borderRadius="md" 
                boxShadow="sm"
              >
                <Flex 
                  justify="space-between" 
                  align={{ base: 'flex-start', sm: 'center' }}
                  direction={{ base: 'column', sm: 'row' }}
                  gap={2}
                  mb={4}
                >
                  <Heading as="h2" size="md">Payment Details</Heading>
                  {booking.invoice.status === 'pending' && (
                    <Button
                      colorScheme="brand"
                      size="sm"
                      leftIcon={<FaUpload />}
                      onClick={onOpen}
                    >
                      Upload Receipt
                    </Button>
                  )}
                </Flex>
                
                <Table variant="simple" size="sm">
                  <Tbody>
                    <Tr>
                      <Td fontWeight="bold" width="40%">Invoice Number</Td>
                      <Td>{booking.invoice.invoice_no}</Td>
                    </Tr>
                    <Tr>
                      <Td fontWeight="bold">Amount</Td>
                      <Td>{formatCurrency(booking.invoice.amount)}</Td>
                    </Tr>
                    <Tr>
                      <Td fontWeight="bold">Status</Td>
                      <Td>
                        <Badge colorScheme={
                          booking.invoice.status === 'paid' ? 'green' :
                          booking.invoice.status === 'pending' ? 'yellow' : 'gray'
                        }>
                          {booking.invoice.status.toUpperCase()}
                        </Badge>
                      </Td>
                    </Tr>
                    <Tr>
                      <Td fontWeight="bold">Issued Date</Td>
                      <Td>{formatDate(booking.invoice.issued_at)}</Td>
                    </Tr>
                    <Tr>
                      <Td fontWeight="bold">Due Date</Td>
                      <Td>{formatDate(booking.invoice.due_date)}</Td>
                    </Tr>
                    {booking.invoice.paid_at && (
                      <Tr>
                        <Td fontWeight="bold">Paid Date</Td>
                        <Td>{formatDate(booking.invoice.paid_at)}</Td>
                      </Tr>
                    )}
                    {booking.invoice.receipt_url && (
                      <Tr>
                        <Td fontWeight="bold">Receipt</Td>
                        <Td>
                          <Button
                            as="a"
                            href={booking.invoice.receipt_url}
                            target="_blank"
                            size="xs"
                            colorScheme="blue"
                            leftIcon={<FaFileInvoice />}
                          >
                            View Receipt
                          </Button>
                        </Td>
                      </Tr>
                    )}
                  </Tbody>
                </Table>
              </Box>
            )}
          </Box>
          
          {/* Right sidebar - Status timeline */}
          <Box 
            width={{ base: '100%', md: '300px' }}
            bg={bgColor}
            p={6}
            borderRadius="md"
            boxShadow="sm"
            height="fit-content"
          >
            <Heading as="h2" size="md" mb={4}>Booking Status</Heading>
            
            <VStack spacing={4} align="stretch">
              <HStack>
                <Box
                  bg={booking.status !== 'cancelled' ? 'green.500' : 'gray.500'}
                  borderRadius="full"
                  p={1}
                >
                  <Icon as={booking.status !== 'cancelled' ? FaCheck : FaTimes} color="white" boxSize={3} />
                </Box>
                <VStack align="start" spacing={0}>
                  <Text fontWeight="bold">Booking Created</Text>
                  <Text fontSize="sm" color="gray.500">{formatDate(booking.created_at)}</Text>
                </VStack>
              </HStack>
              
              <HStack opacity={booking.status === 'pending' || booking.status === 'approved' || booking.status === 'completed' ? 1 : 0.4}>
                <Box
                  bg={booking.status === 'approved' || booking.status === 'completed' ? 'green.500' : 
                      booking.status === 'pending' ? 'yellow.500' : 'gray.500'}
                  borderRadius="full"
                  p={1}
                >
                  <Icon 
                    as={booking.status === 'approved' || booking.status === 'completed' ? FaCheck : 
                        booking.status === 'pending' ? FaCalendar : FaTimes} 
                    color="white" 
                    boxSize={3} 
                  />
                </Box>
                <VStack align="start" spacing={0}>
                  <Text fontWeight="bold">Pending Approval</Text>
                  <Text fontSize="sm" color="gray.500">
                    {booking.status === 'pending' ? 'Awaiting admin approval' : 
                     booking.status === 'approved' || booking.status === 'completed' ? 'Approved' :
                     'Cancelled'}
                  </Text>
                </VStack>
              </HStack>
              
              <HStack opacity={booking.status === 'approved' || booking.status === 'completed' ? 1 : 0.4}>
                <Box
                  bg={booking.status === 'completed' ? 'green.500' : 
                      booking.status === 'approved' ? 'blue.500' : 'gray.500'}
                  borderRadius="full"
                  p={1}
                >
                  <Icon 
                    as={booking.status === 'completed' ? FaCheck : FaCalendar} 
                    color="white" 
                    boxSize={3} 
                  />
                </Box>
                <VStack align="start" spacing={0}>
                  <Text fontWeight="bold">Check-in</Text>
                  <Text fontSize="sm" color="gray.500">{formatDate(booking.start_date)}</Text>
                </VStack>
              </HStack>
              
              <HStack opacity={booking.status === 'completed' ? 1 : 0.4}>
                <Box
                  bg={booking.status === 'completed' ? 'green.500' : 'gray.500'}
                  borderRadius="full"
                  p={1}
                >
                  <Icon 
                    as={booking.status === 'completed' ? FaCheck : FaCalendar} 
                    color="white" 
                    boxSize={3} 
                  />
                </Box>
                <VStack align="start" spacing={0}>
                  <Text fontWeight="bold">Check-out</Text>
                  <Text fontSize="sm" color="gray.500">{formatDate(booking.end_date)}</Text>
                </VStack>
              </HStack>
            </VStack>
          </Box>
        </Flex>
      </Container>
      
      {/* Upload Receipt Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Upload Payment Receipt</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <FormControl isRequired mb={4}>
              <FormLabel>Payment Receipt</FormLabel>
              <Input
                type="file"
                accept="image/*,.pdf"
                onChange={handleFileChange}
                py={1}
              />
              <Text fontSize="sm" color="gray.500" mt={1}>
                Supported formats: JPEG, PNG, PDF (max 5MB)
              </Text>
            </FormControl>
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme="brand" 
              onClick={handleUploadReceipt}
              isLoading={uploadLoading}
              loadingText="Uploading..."
            >
              Upload
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

export default BookingDetail;
