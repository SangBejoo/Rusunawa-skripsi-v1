import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  SimpleGrid,
  Flex,
  Spinner,
  Alert,
  AlertIcon,
  Badge,
  VStack,
  HStack,
  Card,
  CardBody,
  CardHeader,
  Divider,
  useColorModeValue,
  useToast,
  Image
} from '@chakra-ui/react';
import { FiChevronLeft, FiCalendar, FiDollarSign, FiClock, FiDownload, FiCheck, FiX, FiFileText } from 'react-icons/fi';
import { useParams, useNavigate, Link } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import invoiceService from '../../../services/invoiceService';

const InvoiceDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [processingAction, setProcessingAction] = useState(false);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    fetchInvoiceDetails();
  }, [id]);
  
  const fetchInvoiceDetails = async () => {
    setLoading(true);
    try {
      const response = await invoiceService.getInvoice(id);
      setInvoice(response.invoice);
    } catch (error) {
      console.error('Failed to fetch invoice details:', error);
      setError('Failed to load invoice details. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleMarkAsPaid = async () => {
    setProcessingAction(true);
    try {
      await invoiceService.updateInvoiceStatus(id, 'paid', null, new Date().toISOString());
      
      toast({
        title: 'Invoice marked as paid',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      fetchInvoiceDetails();
    } catch (error) {
      toast({
        title: 'Action failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingAction(false);
    }
  };
  
  const handleMarkAsFailed = async () => {
    setProcessingAction(true);
    try {
      await invoiceService.updateInvoiceStatus(id, 'failed');
      
      toast({
        title: 'Invoice marked as failed',
        status: 'info',
        duration: 3000,
        isClosable: true,
      });
      
      fetchInvoiceDetails();
    } catch (error) {
      toast({
        title: 'Action failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingAction(false);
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
  
  // Format date
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    try {
      const date = timestamp.seconds
        ? new Date(timestamp.seconds * 1000)
        : new Date(timestamp);
      
      return date.toLocaleDateString();
    } catch (e) {
      return 'Invalid date';
    }
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'paid': return 'green';
      case 'failed': return 'red';
      case 'refunded': return 'purple';
      default: return 'gray';
    }
  };
  
  // Check if invoice is overdue
  const isOverdue = (invoice) => {
    if (!invoice || invoice.status !== 'pending') return false;
    const dueDate = invoice.due_date?.seconds 
      ? new Date(invoice.due_date.seconds * 1000)
      : new Date(invoice.due_date);
    return new Date() > dueDate;
  };
  
  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" minH="400px">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </DashboardLayout>
    );
  }
  
  if (error || !invoice) {
    return (
      <DashboardLayout>
        <Box p={4}>
          <Button 
            leftIcon={<FiChevronLeft />} 
            onClick={() => navigate('/admin/invoices')} 
            mb={4}
          >
            Back to Invoices
          </Button>
          
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Invoice not found'}
          </Alert>
        </Box>
      </DashboardLayout>
    );
  }
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Button 
          leftIcon={<FiChevronLeft />} 
          onClick={() => navigate('/admin/invoices')} 
          mb={4}
          variant="outline"
        >
          Back to Invoices
        </Button>
        
        <Flex 
          justifyContent="space-between" 
          alignItems="center" 
          mb={6}
        >
          <Box>
            <Heading as="h1" size="lg">Invoice Details</Heading>
            <Text color="gray.500">{invoice.invoice_no}</Text>
          </Box>
          
          <Badge 
            colorScheme={getStatusColor(invoice.status)} 
            fontSize="md" 
            px={3} 
            py={1} 
            borderRadius="md"
          >
            {invoice.status.toUpperCase()}
          </Badge>
        </Flex>
        
        <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
          {/* Left column - Invoice info */}
          <VStack spacing={4} align="stretch">
            <Card bg={bgColor}>
              <CardHeader pb={0}>
                <Heading size="md">Invoice Information</Heading>
              </CardHeader>
              <CardBody>
                <SimpleGrid columns={2} spacing={4}>
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Invoice Number</Text>
                    <Text>{invoice.invoice_no}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Status</Text>
                    <Badge colorScheme={getStatusColor(invoice.status)}>
                      {invoice.status.toUpperCase()}
                    </Badge>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Amount</Text>
                    <HStack>
                      <FiDollarSign />
                      <Text fontWeight="bold">{formatCurrency(invoice.amount)}</Text>
                    </HStack>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Payment Method</Text>
                    <Text>{invoice.payment_method || 'Bank Transfer'}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Issued Date</Text>
                    <HStack>
                      <FiCalendar />
                      <Text>{formatDate(invoice.issued_at)}</Text>
                    </HStack>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Due Date</Text>
                    <HStack>
                      <FiClock />
                      <Text color={isOverdue(invoice) ? "red.500" : "inherit"}>
                        {formatDate(invoice.due_date)}
                        {isOverdue(invoice) && " (Overdue)"}
                      </Text>
                    </HStack>
                  </Box>
                  
                  {invoice.paid_at && (
                    <Box>
                      <Text fontWeight="bold" fontSize="sm" color="gray.500">Paid Date</Text>
                      <Text>{formatDate(invoice.paid_at)}</Text>
                    </Box>
                  )}
                </SimpleGrid>
                
                {invoice.status === 'pending' && (
                  <Box mt={6} pt={4} borderTopWidth={1} borderColor="gray.200">
                    <Heading size="sm" mb={3}>Actions</Heading>
                    <HStack spacing={3}>
                      <Button 
                        colorScheme="green"
                        leftIcon={<FiCheck />}
                        onClick={handleMarkAsPaid}
                        isLoading={processingAction}
                      >
                        Mark as Paid
                      </Button>
                      <Button
                        colorScheme="red"
                        variant="outline"
                        leftIcon={<FiX />}
                        onClick={handleMarkAsFailed}
                        isLoading={processingAction}
                      >
                        Mark as Failed
                      </Button>
                    </HStack>
                  </Box>
                )}
                
                {invoice.status === 'paid' && (
                  <Button 
                    mt={4} 
                    leftIcon={<FiDownload />}
                    colorScheme="brand"
                    onClick={() => invoiceService.downloadInvoice(invoice)}
                  >
                    Download Receipt
                  </Button>
                )}
              </CardBody>
            </Card>
            
            {/* Payment Receipt if available */}
            {invoice.receipt_url && (
              <Card bg={bgColor}>
                <CardHeader pb={0}>
                  <Heading size="md">Payment Receipt</Heading>
                </CardHeader>
                <CardBody>
                  <Box maxHeight="400px" overflow="auto" textAlign="center" p={2} borderWidth={1} borderRadius="md">
                    <Image 
                      src={invoice.receipt_url} 
                      alt="Payment Receipt" 
                      maxH="400px" 
                      mx="auto"
                      onError={(e) => {
                        e.target.onerror = null;
                        e.target.src = "https://via.placeholder.com/400x300?text=Receipt+Not+Available";
                      }}
                    />
                  </Box>
                  
                  <Button 
                    mt={4} 
                    leftIcon={<FiDownload />} 
                    colorScheme="brand" 
                    variant="outline"
                    as="a" 
                    href={invoice.receipt_url} 
                    target="_blank" 
                    download
                  >
                    Download Original Receipt
                  </Button>
                </CardBody>
              </Card>
            )}
          </VStack>
          
          {/* Right column - Booking & Tenant info */}
          <VStack spacing={4} align="stretch">
            {/* Booking Information */}
            <Card bg={bgColor}>
              <CardHeader pb={0}>
                <Heading size="md">Booking Information</Heading>
              </CardHeader>
              <CardBody>
                {invoice.booking ? (
                  <>
                    <SimpleGrid columns={2} spacing={4}>
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Booking ID</Text>
                        <Text>#{invoice.booking.booking_id}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Status</Text>
                        <Badge colorScheme={getStatusColor(invoice.booking.status)}>
                          {invoice.booking.status}
                        </Badge>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Check-in Date</Text>
                        <Text>{formatDate(invoice.booking.start_date)}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Check-out Date</Text>
                        <Text>{formatDate(invoice.booking.end_date)}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Room</Text>
                        <Text>{invoice.booking.room?.name || 'N/A'}</Text>
                      </Box>
                    </SimpleGrid>
                    
                    <Button 
                      as={Link}
                      to={`/admin/bookings/${invoice.booking_id}`}
                      mt={4}
                      leftIcon={<FiFileText />}
                    >
                      View Booking Details
                    </Button>
                  </>
                ) : (
                  <Text>Booking information not available</Text>
                )}
              </CardBody>
            </Card>
            
            {/* Tenant Information */}
            <Card bg={bgColor}>
              <CardHeader pb={0}>
                <Heading size="md">Tenant Information</Heading>
              </CardHeader>
              <CardBody>
                {invoice.booking?.tenant ? (
                  <>
                    <SimpleGrid columns={2} spacing={4}>
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Name</Text>
                        <Text>{invoice.booking.tenant.name}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Email</Text>
                        <Text>{invoice.booking.tenant.email}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Phone</Text>
                        <Text>{invoice.booking.tenant.phone || 'Not provided'}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Tenant Type</Text>
                        <Text>{invoice.booking.tenant.tenant_type || 'Not specified'}</Text>
                      </Box>
                    </SimpleGrid>
                    
                    <Button 
                      mt={4}
                      size="sm"
                      variant="outline"
                      as={Link}
                      to={`/admin/tenants/view/${invoice.booking.tenant.id}`}
                    >
                      View Tenant Profile
                    </Button>
                  </>
                ) : (
                  <Text>Tenant information not available</Text>
                )}
              </CardBody>
            </Card>
          </VStack>
        </SimpleGrid>
      </Box>
    </DashboardLayout>
  );
};

export default InvoiceDetail;
