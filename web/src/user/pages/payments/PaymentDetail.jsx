import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Heading,
  Text,
  Stack,
  Flex,
  Badge,
  Image,
  Grid,
  GridItem,
  Divider,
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
import { FiArrowLeft, FiCheck, FiX, FiDownload } from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';

// Placeholder component - implement actual API integration later
const PaymentDetail = () => {
  const { paymentId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [payment, setPayment] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isApproveModalOpen, setIsApproveModalOpen] = useState(false);
  const [isRejectModalOpen, setIsRejectModalOpen] = useState(false);
  const [rejectionReason, setRejectionReason] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  useEffect(() => {
    // Simulated API call
    setTimeout(() => {
      // Mock data for development
      const mockPayment = {
        id: paymentId,
        invoiceId: 201,
        amount: 350000,
        paymentMethod: 'Bank Transfer',
        status: 'waiting_approval',
        paymentDate: '2023-08-10T14:30:00Z',
        receiptUrl: 'https://via.placeholder.com/500x700',
        tenant: {
          id: 101,
          name: 'John Doe',
          email: 'john@example.com'
        },
        booking: {
          id: 301,
          roomName: 'Room 101',
          checkInDate: '2023-08-15',
          checkOutDate: '2023-09-15'
        }
      };
      
      setPayment(mockPayment);
      setIsLoading(false);
    }, 1000);
  }, [paymentId]);

  const handleApprovePayment = () => {
    setIsSubmitting(true);
    // Simulated API call
    setTimeout(() => {
      toast({
        title: "Payment approved",
        description: "The payment has been successfully approved.",
        status: "success",
        duration: 3000,
        isClosable: true,
      });
      setPayment({...payment, status: 'success'});
      setIsApproveModalOpen(false);
      setIsSubmitting(false);
    }, 1000);
  };

  const handleRejectPayment = () => {
    if (!rejectionReason.trim()) {
      toast({
        title: "Error",
        description: "Please provide a reason for rejection.",
        status: "error",
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    // Simulated API call
    setTimeout(() => {
      toast({
        title: "Payment rejected",
        description: "The payment has been rejected.",
        status: "info",
        duration: 3000,
        isClosable: true,
      });
      setPayment({...payment, status: 'failed'});
      setIsRejectModalOpen(false);
      setIsSubmitting(false);
    }, 1000);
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
        <Button leftIcon={<FiArrowLeft />} onClick={() => navigate('/admin/payments')}>
          Back to Payments
        </Button>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <Button leftIcon={<FiArrowLeft />} onClick={() => navigate('/admin/payments')}>
            Back to Payments
          </Button>
          <Badge 
            colorScheme={
              payment?.status === 'success' ? 'green' :
              payment?.status === 'failed' ? 'red' :
              payment?.status === 'waiting_approval' ? 'orange' :
              payment?.status === 'pending' ? 'blue' : 'gray'
            } 
            fontSize="md" 
            px={3} 
            py={1}
          >
            {payment?.status === 'waiting_approval' ? 'WAITING APPROVAL' : payment?.status?.toUpperCase()}
          </Badge>
        </Flex>
        
        <Box bg="white" borderRadius="lg" p={6} shadow="md">
          <Heading size="lg" mb={4}>Payment #{payment?.id}</Heading>
          
          <Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap={6}>
            <GridItem>
              <Stack spacing={4}>
                <Heading size="md">Payment Details</Heading>
                <Text><strong>Invoice ID:</strong> #{payment?.invoiceId}</Text>
                <Text><strong>Amount:</strong> Rp {payment?.amount?.toLocaleString()}</Text>
                <Text><strong>Method:</strong> {payment?.paymentMethod}</Text>
                <Text><strong>Date:</strong> {new Date(payment?.paymentDate).toLocaleString()}</Text>
                
                <Divider my={2} />
                
                <Heading size="md">Tenant Information</Heading>
                <Text><strong>Name:</strong> {payment?.tenant.name}</Text>
                <Text><strong>Email:</strong> {payment?.tenant.email}</Text>
                
                <Divider my={2} />
                
                <Heading size="md">Booking Information</Heading>
                <Text><strong>Booking ID:</strong> #{payment?.booking.id}</Text>
                <Text><strong>Room:</strong> {payment?.booking.roomName}</Text>
                <Text><strong>Check-in:</strong> {payment?.booking.checkInDate}</Text>
                <Text><strong>Check-out:</strong> {payment?.booking.checkOutDate}</Text>
              </Stack>
            </GridItem>
            
            <GridItem>
              <Heading size="md" mb={4}>Receipt</Heading>
              <Box
                width="100%"
                position="relative"
                overflow="hidden"
                borderRadius="md"
                border="1px solid"
                borderColor="gray.200"
              >
                <Image
                  src={payment?.receiptUrl}
                  alt="Payment receipt"
                  width="100%"
                  objectFit="cover"
                />
              </Box>
              <Button 
                mt={4} 
                leftIcon={<FiDownload />} 
                colorScheme="blue" 
                variant="outline"
                width="full"
              >
                Download Receipt
              </Button>
            </GridItem>
          </Grid>
          
          {payment?.status === 'waiting_approval' && (
            <Flex mt={6} justify="flex-end" gap={4}>
              <Button 
                colorScheme="red" 
                onClick={() => setIsRejectModalOpen(true)}
              >
                <Box as={FiX} mr={2} />
                Reject Payment
              </Button>
              <Button 
                colorScheme="green" 
                onClick={() => setIsApproveModalOpen(true)}
              >
                <Box as={FiCheck} mr={2} />
                Approve Payment
              </Button>
            </Flex>
          )}
        </Box>
      </Box>
      
      {/* Approve Modal */}
      <Modal isOpen={isApproveModalOpen} onClose={() => setIsApproveModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Approve Payment</ModalHeader>
          <ModalBody>
            <Text>Are you sure you want to approve this payment? This action cannot be undone.</Text>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={() => setIsApproveModalOpen(false)}>
              Cancel
            </Button>
            <Button 
              colorScheme="green" 
              onClick={handleApprovePayment} 
              isLoading={isSubmitting}
            >
              Approve
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Reject Modal */}
      <Modal isOpen={isRejectModalOpen} onClose={() => setIsRejectModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Reject Payment</ModalHeader>
          <ModalBody>
            <Text mb={4}>Please provide a reason for rejecting this payment:</Text>
            <FormControl isRequired>
              <FormLabel>Rejection Reason</FormLabel>
              <Textarea
                value={rejectionReason}
                onChange={(e) => setRejectionReason(e.target.value)}
                placeholder="e.g., Unclear receipt, incorrect amount, payment information mismatch"
              />
            </FormControl>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={() => setIsRejectModalOpen(false)}>
              Cancel
            </Button>
            <Button 
              colorScheme="red" 
              onClick={handleRejectPayment} 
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

export default PaymentDetail;
