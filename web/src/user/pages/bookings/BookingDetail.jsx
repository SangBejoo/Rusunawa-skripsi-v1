import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Heading,
  Text,
  Stack,
  Badge,
  Button,
  Flex,
  Divider,
  Grid,
  GridItem,
  Spinner,
  Alert,
  AlertIcon,
  useToast,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  FormControl,
  FormLabel,
  Textarea,
} from '@chakra-ui/react';
import { FiArrowLeft, FiCheck, FiX, FiUser, FiCalendar, FiHome, FiClock } from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import bookingService from '../../services/bookingService';
import { sendBookingApprovalNotification } from '../../utils/notificationHelper';

// This is a placeholder component - implement actual API integration later
const BookingDetail = () => {
  const { bookingId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [booking, setBooking] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isApprovalModalOpen, setIsApprovalModalOpen] = useState(false);
  const [isRejectionModalOpen, setIsRejectionModalOpen] = useState(false);
  const [approvalComment, setApprovalComment] = useState('');
  const [rejectionReason, setRejectionReason] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    // Simulated API call
    setTimeout(() => {
      // Mock data for development
      const mockBooking = {
        id: bookingId,
        tenant: {
          id: 101,
          name: "John Doe",
          email: "john@example.com",
          phone: "081234567890"
        },
        room: {
          id: 201,
          name: "Room 101",
          classification: "Female",
          rate: 350000
        },
        checkInDate: "2023-08-15",
        checkOutDate: "2023-09-15",
        totalAmount: 350000,
        status: "pending",
        createdAt: "2023-08-01T09:30:00Z"
      };
      
      setBooking(mockBooking);
      setIsLoading(false);
    }, 1000);
  }, [bookingId]);

  const handleApprove = async () => {
    setIsSubmitting(true);
    try {
      const response = await bookingService.updateBookingStatus(bookingId, 'approved');
      
      // Send notification to tenant
      if (response.data?.tenant?.id) {
        await sendBookingApprovalNotification(
          bookingId, 
          response.data.tenant.id, 
          true
        );
      }
      
      toast({
        title: "Booking approved",
        status: "success",
        duration: 3000,
        isClosable: true,
      });
      
      setBooking({...booking, status: "approved"});
      setIsApprovalModalOpen(false);
    } catch (error) {
      toast({
        title: "Error approving booking",
        description: error.message,
        status: "error",
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleReject = async () => {
    if (!rejectionReason.trim()) {
      toast({
        title: "Rejection reason is required",
        status: "warning",
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    try {
      const response = await bookingService.updateBookingStatus(
        bookingId, 
        'rejected', 
        rejectionReason
      );
      
      // Send notification to tenant
      if (response.data?.tenant?.id) {
        await sendBookingApprovalNotification(
          bookingId, 
          response.data.tenant.id, 
          false
        );
      }
      
      toast({
        title: "Booking rejected",
        status: "info",
        duration: 3000,
        isClosable: true,
      });
      setBooking({...booking, status: "rejected"});
      setIsRejectionModalOpen(false);
    } catch (error) {
      toast({
        title: "Error rejecting booking",
        description: error.message,
        status: "error",
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  if (isLoading) {
    return (
      <AdminLayout>
        <Flex justify="center" align="center" height="50vh">
          <Spinner size="xl" />
        </Flex>
      </AdminLayout>
    );
  }

  if (error) {
    return (
      <AdminLayout>
        <Alert status="error" my={4}>
          <AlertIcon />
          {error}
        </Alert>
        <Button leftIcon={<FiArrowLeft />} onClick={() => navigate('/admin/bookings')}>
          Back to Bookings
        </Button>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <Button leftIcon={<FiArrowLeft />} onClick={() => navigate('/admin/bookings')}>
            Back to Bookings
          </Button>
          <Badge colorScheme={
            booking?.status === 'approved' ? 'green' :
            booking?.status === 'rejected' ? 'red' :
            booking?.status === 'cancelled' ? 'orange' :
            'blue'
          } fontSize="md" px={3} py={1}>
            {booking?.status?.toUpperCase()}
          </Badge>
        </Flex>
        
        <Box bg="white" borderRadius="lg" p={6} shadow="md">
          <Heading size="lg" mb={4}>Booking #{booking?.id}</Heading>
          
          <Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap={6}>
            <GridItem>
              <Stack spacing={4}>
                <Heading size="md">Tenant Information</Heading>
                <Flex align="center">
                  <Box as={FiUser} mr={2} color="gray.500" />
                  <Text fontWeight="bold">{booking?.tenant.name}</Text>
                </Flex>
                <Text ml={6}>Email: {booking?.tenant.email}</Text>
                <Text ml={6}>Phone: {booking?.tenant.phone}</Text>
                
                <Divider my={2} />
                
                <Heading size="md">Room Information</Heading>
                <Flex align="center">
                  <Box as={FiHome} mr={2} color="gray.500" />
                  <Text fontWeight="bold">{booking?.room.name}</Text>
                </Flex>
                <Text ml={6}>Type: {booking?.room.classification}</Text>
                <Text ml={6}>Rate: Rp {booking?.room.rate?.toLocaleString()}</Text>
              </Stack>
            </GridItem>
            
            <GridItem>
              <Stack spacing={4}>
                <Heading size="md">Booking Details</Heading>
                <Flex align="center">
                  <Box as={FiCalendar} mr={2} color="gray.500" />
                  <Text>Check-in: {booking?.checkInDate}</Text>
                </Flex>
                <Flex align="center">
                  <Box as={FiCalendar} mr={2} color="gray.500" />
                  <Text>Check-out: {booking?.checkOutDate}</Text>
                </Flex>
                
                <Divider my={2} />
                
                <Heading size="md">Payment</Heading>
                <Text fontWeight="bold">Total: Rp {booking?.totalAmount?.toLocaleString()}</Text>
                
                <Flex align="center">
                  <Box as={FiClock} mr={2} color="gray.500" />
                  <Text>Booked on: {new Date(booking?.createdAt).toLocaleString()}</Text>
                </Flex>
              </Stack>
            </GridItem>
          </Grid>
          
          {booking?.status === 'pending' && (
            <Flex mt={6} justify="flex-end" gap={4}>
              <Button 
                colorScheme="red" 
                onClick={() => setIsRejectionModalOpen(true)}
              >
                <Box as={FiX} mr={2} />
                Reject
              </Button>
              <Button 
                colorScheme="green" 
                onClick={() => setIsApprovalModalOpen(true)}
              >
                <Box as={FiCheck} mr={2} />
                Approve
              </Button>
            </Flex>
          )}
        </Box>
      </Box>
      
      {/* Approval Modal */}
      <Modal isOpen={isApprovalModalOpen} onClose={() => setIsApprovalModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Approve Booking</ModalHeader>
          <ModalBody>
            <Text mb={4}>Are you sure you want to approve this booking?</Text>
            <FormControl>
              <FormLabel>Comments (Optional)</FormLabel>
              <Textarea 
                value={approvalComment}
                onChange={(e) => setApprovalComment(e.target.value)}
                placeholder="Add any additional notes or comments"
              />
            </FormControl>
          </ModalBody>
          <ModalFooter>
            <Button mr={3} onClick={() => setIsApprovalModalOpen(false)}>Cancel</Button>
            <Button 
              colorScheme="green" 
              onClick={handleApprove} 
              isLoading={isSubmitting}
            >
              Approve
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Rejection Modal */}
      <Modal isOpen={isRejectionModalOpen} onClose={() => setIsRejectionModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Reject Booking</ModalHeader>
          <ModalBody>
            <Text mb={4}>Are you sure you want to reject this booking?</Text>
            <FormControl isRequired>
              <FormLabel>Reason for Rejection</FormLabel>
              <Textarea 
                value={rejectionReason}
                onChange={(e) => setRejectionReason(e.target.value)}
                placeholder="Please provide a reason for rejecting this booking"
              />
            </FormControl>
          </ModalBody>
          <ModalFooter>
            <Button mr={3} onClick={() => setIsRejectionModalOpen(false)}>Cancel</Button>
            <Button 
              colorScheme="red" 
              onClick={handleReject} 
              isLoading={isSubmitting}
              isDisabled={!rejectionReason.trim()}
            >
              Reject
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </AdminLayout>
  );
};

export default BookingDetail;
