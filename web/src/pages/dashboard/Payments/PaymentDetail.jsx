import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  Grid,
  GridItem,
  VStack,
  HStack,
  Divider,
  Badge,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  Image,
  Alert,
  AlertIcon,
  Spinner,
  useToast,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Textarea,
  FormControl,
  FormLabel,
  useDisclosure,
  Icon,
  useColorModeValue
} from '@chakra-ui/react';
import { 
  FiArrowLeft, 
  FiCheck, 
  FiX, 
  FiCalendar, 
  FiClock, 
  FiCheckCircle, 
  FiXCircle, 
  FiAlertTriangle, 
  FiDownload,
  FiFileText,
  FiUser,
  FiDollarSign,
  FiCreditCard
} from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import paymentService from '../../../services/adminPaymentService';
import { formatCurrency } from '../../../utils/formatters';

const PaymentDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  
  const [payment, setPayment] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [actionType, setActionType] = useState('');
  const [rejectReason, setRejectReason] = useState('');
  const [processing, setProcessing] = useState(false);
  
  // Move all useColorModeValue hooks to the top level
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const iconBgColor = useColorModeValue('gray.50', 'gray.700');
  const headerBgColor = useColorModeValue('gray.50', 'gray.700');
  
  useEffect(() => {
    fetchPaymentDetails();
  }, [id]);
  
  const fetchPaymentDetails = async () => {
    setLoading(true);
    try {
      const response = await paymentService.getPaymentById(id);
      if (response && response.payment) {
        setPayment(response.payment);
      } else {
        throw new Error('Payment not found');
      }
    } catch (error) {
      console.error('Error fetching payment:', error);
      setError(error.message || 'Failed to load payment details');
    } finally {
      setLoading(false);
    }
  };
  
  const handleAction = (type) => {
    setActionType(type);
    setRejectReason('');
    onOpen();
  };
  
  const handleConfirmAction = async () => {
    setProcessing(true);
    try {
      if (actionType === 'approve') {
        await paymentService.approveManualPayment(id);
        toast({
          title: 'Payment approved',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
      } else if (actionType === 'reject') {
        if (!rejectReason) {
          toast({
            title: 'Rejection reason required',
            description: 'Please provide a reason for rejecting this payment',
            status: 'warning',
            duration: 3000,
            isClosable: true,
          });
          setProcessing(false);
          return;
        }
        await paymentService.rejectManualPayment(id, rejectReason);
        toast({
          title: 'Payment rejected',
          status: 'info',
          duration: 3000,
          isClosable: true,
        });
      }
      
      // Refresh payment details
      fetchPaymentDetails();
      onClose();
    } catch (error) {
      console.error('Error processing payment action:', error);
      toast({
        title: 'Action failed',
        description: error.message || 'Failed to process action. Please try again later.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessing(false);
    }
  };
  
  const getStatusColor = (status) => {
    switch(status) {
      case 'success': return 'green';
      case 'pending': return 'yellow';
      case 'waiting_approval': return 'blue';
      case 'failed': return 'red';
      case 'expired': return 'gray';
      case 'refunded': return 'purple';
      default: return 'gray';
    }
  };
  
  const getStatusIcon = (status) => {
    switch(status) {
      case 'success': return FiCheckCircle;
      case 'pending': return FiClock;
      case 'waiting_approval': return FiAlertTriangle;
      case 'failed': return FiXCircle;
      case 'expired': return FiClock;
      default: return FiAlertTriangle;
    }
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleString();
  };
  
  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" height="60vh">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </DashboardLayout>
    );
  }
  
  if (error || !payment) {
    return (
      <DashboardLayout>
        <Box p={5}>
          <Alert status="error" mb={4}>
            <AlertIcon />
            {error || 'Payment not found'}
          </Alert>
          <Button onClick={() => navigate('/admin/payments')} leftIcon={<FiArrowLeft />}>
            Back to Payments List
          </Button>
        </Box>
      </DashboardLayout>
    );
  }
  
  return (
    <DashboardLayout>
      <Box p={5}>
        {/* Header Section */}
        <Flex 
          direction={{ base: "column", md: "row" }} 
          justifyContent="space-between" 
          alignItems={{ base: "flex-start", md: "center" }}
          mb={6}
          gap={4}
        >
          <Box>
            <Button 
              leftIcon={<FiArrowLeft />} 
              variant="outline" 
              mb={3} 
              onClick={() => navigate('/admin/payments')}
            >
              Back to Payments
            </Button>
            <Heading size="lg">Payment #{payment.payment_id}</Heading>
            <Text color="gray.500">{formatDate(payment.created_at)}</Text>
          </Box>
          
          <HStack spacing={3}>
            <Badge 
              colorScheme={getStatusColor(payment.status)}
              fontSize="lg"
              px={3}
              py={1}
              borderRadius="md"
            >
              <Flex align="center">
                <Icon as={getStatusIcon(payment.status)} mr={2} />
                {payment.status?.replace('_', ' ').toUpperCase()}
              </Flex>
            </Badge>
            
            {payment.status === 'waiting_approval' && (
              <>
                <Button 
                  colorScheme="green" 
                  leftIcon={<FiCheck />}
                  onClick={() => handleAction('approve')}
                >
                  Approve
                </Button>
                <Button 
                  colorScheme="red" 
                  leftIcon={<FiX />}
                  onClick={() => handleAction('reject')}
                >
                  Reject
                </Button>
              </>
            )}
          </HStack>
        </Flex>

        <Grid templateColumns={{ base: "1fr", lg: "2fr 1fr" }} gap={6}>
          {/* Left Column */}
          <GridItem>
            <Card bg={cardBg} mb={6} borderColor={borderColor} borderWidth="1px">
              <CardHeader bg={headerBgColor} borderBottomWidth="1px">
                <Heading size="md">Payment Details</Heading>
              </CardHeader>
              <CardBody>
                <Grid templateColumns={{ base: "1fr", sm: "1fr 1fr" }} gap={4}>
                  <Box>
                    <Text color="gray.500" fontSize="sm">Payment ID</Text>
                    <Text fontWeight="bold">#{payment.payment_id}</Text>
                  </Box>
                  
                  <Box>
                    <Text color="gray.500" fontSize="sm">Transaction ID</Text>
                    <Text fontWeight="bold" isTruncated title={payment.transaction_id}>
                      {payment.transaction_id || 'N/A'}
                    </Text>
                  </Box>

                  <Box>
                    <Text color="gray.500" fontSize="sm">Payment Method</Text>
                    <HStack>
                      <Icon as={FiCreditCard} color="brand.500" />
                      <Text>
                        {payment.payment_method?.replace('midtrans_', '').replace('_', ' ').toUpperCase() || 'Bank Transfer'}
                      </Text>
                    </HStack>
                  </Box>
                  
                  <Box>
                    <Text color="gray.500" fontSize="sm">Amount</Text>
                    <Text fontWeight="bold" fontSize="lg" color="green.500">
                      {formatCurrency(payment.amount)}
                    </Text>
                  </Box>
                  
                  <Box>
                    <Text color="gray.500" fontSize="sm">Payment Date</Text>
                    <HStack>
                      <Icon as={FiCalendar} color="brand.500" />
                      <Text>{formatDate(payment.created_at)}</Text>
                    </HStack>
                  </Box>
                  
                  {payment.paid_at && payment.status === 'success' && (
                    <Box>
                      <Text color="gray.500" fontSize="sm">Completion Date</Text>
                      <HStack>
                        <Icon as={FiCalendar} color="green.500" />
                        <Text>{formatDate(payment.paid_at)}</Text>
                      </HStack>
                    </Box>
                  )}

                </Grid>
                
                <Divider my={4} />

                {payment.status === 'waiting_approval' && (
                  <Box mb={4}>
                    <Heading size="sm" mb={2}>Manual Payment Receipt</Heading>
                    {payment.receipt_url ? (
                      <Box borderWidth="1px" borderRadius="md" overflow="hidden" maxW="400px">
                        <Image 
                          src={payment.receipt_url} 
                          alt="Payment Receipt" 
                          fallback={<Box p={10} bg="gray.100" textAlign="center">Receipt Image</Box>}
                        />
                        <Button 
                          w="full" 
                          leftIcon={<FiDownload />} 
                          onClick={() => window.open(payment.receipt_url, '_blank')}
                        >
                          Download Receipt
                        </Button>
                      </Box>
                    ) : (
                      <Alert status="warning">
                        <AlertIcon />
                        No receipt uploaded for this payment.
                      </Alert>
                    )}
                  </Box>
                )}
                
                {payment.notes && (
                  <Box>
                    <Text color="gray.500" fontSize="sm">Payment Notes</Text>
                    <Alert status="info" mt={1}>
                      <AlertIcon />
                      {payment.notes}
                    </Alert>
                  </Box>
                )}
              </CardBody>
              {payment.invoice_id && (
                <CardFooter borderTopWidth="1px">
                  <Button
                    leftIcon={<FiFileText />}
                    as={Link}
                    to={`/admin/invoices/${payment.invoice_id}`}
                    colorScheme="brand"
                  >
                    View Invoice Details
                  </Button>
                </CardFooter>
              )}
            </Card>

            {/* Payment History */}
            <Card bg={cardBg} mb={6} borderColor={borderColor} borderWidth="1px">
              <CardHeader bg={headerBgColor} borderBottomWidth="1px">
                <Heading size="md">Payment Status History</Heading>
              </CardHeader>
              <CardBody>
                {payment.history && payment.history.length > 0 ? (
                  <VStack spacing={4} align="stretch">
                    {payment.history.map((item, index) => (
                      <HStack key={index} spacing={4}>
                        <Box 
                          bg={getStatusColor(item.status) + '.100'} 
                          color={getStatusColor(item.status) + '.500'}
                          p={2}
                          borderRadius="md"
                        >
                          <Icon as={getStatusIcon(item.status)} boxSize={5} />
                        </Box>
                        <Box flex="1">
                          <Text fontWeight="bold">
                            Status changed to {item.status.replace('_', ' ').toUpperCase()}
                          </Text>
                          <Text fontSize="sm" color="gray.500">{formatDate(item.timestamp)}</Text>
                          {item.notes && <Text fontSize="sm" mt={1}>{item.notes}</Text>}
                        </Box>
                      </HStack>
                    ))}
                  </VStack>
                ) : (
                  <Text>No status history available</Text>
                )}
              </CardBody>
            </Card>
          </GridItem>
          
          {/* Right Column */}
          <GridItem>
            {/* Invoice Info Card */}
            <Card bg={cardBg} mb={6} borderColor={borderColor} borderWidth="1px">
              <CardHeader bg={headerBgColor} borderBottomWidth="1px">
                <Heading size="md">Invoice Information</Heading>
              </CardHeader>
              <CardBody>
                {payment.invoice ? (
                  <VStack spacing={3} align="stretch">
                    <Box>
                      <Text color="gray.500" fontSize="sm">Invoice Number</Text>
                      <Link to={`/admin/invoices/${payment.invoice_id}`}>
                        <Text color="brand.500" fontWeight="bold">
                          {payment.invoice.invoice_no || `INV-${payment.invoice_id}`}
                        </Text>
                      </Link>
                    </Box>
                    
                    <Box>
                      <Text color="gray.500" fontSize="sm">Status</Text>
                      <Badge colorScheme={getStatusColor(payment.invoice.status)}>
                        {payment.invoice.status.toUpperCase()}
                      </Badge>
                    </Box>
                    
                    <Box>
                      <Text color="gray.500" fontSize="sm">Invoice Date</Text>
                      <Text>{formatDate(payment.invoice.issued_at)}</Text>
                    </Box>
                    
                    <Box>
                      <Text color="gray.500" fontSize="sm">Due Date</Text>
                      <Text>{formatDate(payment.invoice.due_date)}</Text>
                    </Box>
                    
                    <Divider />
                    
                    <Box>
                      <Text color="gray.500" fontSize="sm">Amount</Text>
                      <Text fontWeight="bold" fontSize="lg">{formatCurrency(payment.invoice.amount)}</Text>
                    </Box>
                  </VStack>
                ) : (
                  <Alert status="warning">
                    <AlertIcon />
                    No invoice information available.
                  </Alert>
                )}
              </CardBody>
            </Card>

            {/* Tenant Info Card */}
            <Card bg={cardBg} borderColor={borderColor} borderWidth="1px">
              <CardHeader bg={headerBgColor} borderBottomWidth="1px">
                <Heading size="md">Tenant Information</Heading>
              </CardHeader>
              <CardBody>
                {payment.tenant ? (
                  <VStack spacing={3} align="stretch">
                    <Box>
                      <Text color="gray.500" fontSize="sm">Tenant Name</Text>
                      <HStack>
                        <Icon as={FiUser} color="brand.500" />
                        <Text fontWeight="bold">{payment.tenant.name}</Text>
                      </HStack>
                    </Box>
                    
                    <Box>
                      <Text color="gray.500" fontSize="sm">Tenant ID</Text>
                      <Link to={`/admin/tenants/${payment.tenant.tenant_id}`}>
                        <Text color="brand.500">#{payment.tenant.tenant_id}</Text>
                      </Link>
                    </Box>
                    
                    {payment.booking && (
                      <Box>
                        <Text color="gray.500" fontSize="sm">Related Booking</Text>
                        <Link to={`/admin/bookings/${payment.booking.booking_id}`}>
                          <Text color="brand.500">View Booking #{payment.booking.booking_id}</Text>
                        </Link>
                      </Box>
                    )}
                  </VStack>
                ) : (
                  <Alert status="warning">
                    <AlertIcon />
                    No tenant information available.
                  </Alert>
                )}
              </CardBody>
            </Card>
          </GridItem>
        </Grid>
      </Box>
      
      {/* Action Confirmation Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {actionType === 'approve' ? 'Approve Payment?' : 'Reject Payment?'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {actionType === 'approve' ? (
              <Alert status="info">
                <AlertIcon />
                Approving this payment will mark the invoice as paid and complete the payment process.
              </Alert>
            ) : (
              <>
                <Alert status="warning" mb={4}>
                  <AlertIcon />
                  Rejecting this payment will mark it as failed and return the invoice to pending status.
                </Alert>
                <FormControl isRequired>
                  <FormLabel>Reason for Rejection</FormLabel>
                  <Textarea 
                    value={rejectReason}
                    onChange={(e) => setRejectReason(e.target.value)}
                    placeholder="Please provide a reason for rejection"
                  />
                </FormControl>
              </>
            )}
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme={actionType === 'approve' ? 'green' : 'red'} 
              onClick={handleConfirmAction}
              isLoading={processing}
              isDisabled={actionType === 'reject' && !rejectReason}
            >
              {actionType === 'approve' ? 'Approve' : 'Reject'}
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </DashboardLayout>
  );
};

export default PaymentDetail;
