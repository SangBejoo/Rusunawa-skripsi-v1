import React, { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  VStack,
  HStack,
  Flex,
  Divider,
  Badge,
  Spinner,
  useColorModeValue,
  useToast,
  Alert,
  AlertIcon,
  Accordion,
  AccordionItem,
  AccordionButton,
  AccordionPanel,
  AccordionIcon,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Image,
  SimpleGrid,
  Card,
  CardBody,
  CardHeader,
  CardFooter,
  Icon,
  List,
  ListItem,
  ListIcon,
  Stat,
  StatLabel,
  StatNumber,
  Center
} from '@chakra-ui/react';
import {
  FaFileInvoice,
  FaMoneyBill,
  FaCheck,
  FaTimes,
  FaClock,
  FaDownload,
  FaArrowLeft,
  FaExternalLinkAlt,
  FaUpload,
  FaHistory,
  FaInfoCircle,
  FaRegCheckCircle,
  FaRegTimesCircle
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import invoiceService from '../../services/invoiceService';
import paymentService from '../../services/paymentService';
import { formatCurrency, getStatusColor } from '../../components/helpers/typeConverters';
import { formatDate, formatDateTime } from '../../components/helpers/dateFormatter';

const InvoiceDetail = () => {
  const { invoiceId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const receiptRef = useRef(null);
  
  const [invoice, setInvoice] = useState(null);
  const [booking, setBooking] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [receiptImage, setReceiptImage] = useState(null);
  const [receiptLoading, setReceiptLoading] = useState(false);
  
  // Colors
  const bg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const paymentBg = useColorModeValue('green.50', 'green.900');
  const pendingBg = useColorModeValue('yellow.50', 'yellow.900');
  // Fetch invoice data
  useEffect(() => {
    const fetchInvoiceData = async () => {
      try {
        setLoading(true);
        
        // Get tenant information from auth context or localStorage
        const tenantData = JSON.parse(localStorage.getItem('tenant') || '{}');
        const tenantId = tenantData.tenantId || tenantData.tenant_id;
        
        if (!tenantId) {
          throw new Error('Tenant information not found');
        }
        
        // Use tenant-specific endpoint with includes
        const response = await invoiceService.getTenantInvoiceById(tenantId, invoiceId, {
          includePayments: true,
          includeItems: true,
          includeProofMetadata: true
        });
        
        if (!response || !response.invoice) {
          throw new Error('Invoice not found');
        }
        
        const invoiceData = response.invoice;
        
        // Map the response fields to match the expected structure
        const mappedInvoice = {
          ...invoiceData,
          invoice_no: invoiceData.invoiceNo || invoiceData.invoice_no,
          invoice_id: invoiceData.invoiceId || invoiceData.invoice_id,
          amount: invoiceData.totalAmount || invoiceData.amount,
          total_amount: invoiceData.totalAmount || invoiceData.amount,
          issued_at: invoiceData.createdAt || invoiceData.issued_at,
          due_date: invoiceData.dueDate || invoiceData.due_date,
          paid_at: invoiceData.paidAt || invoiceData.paid_at,
          booking_id: invoiceData.bookingId || invoiceData.booking_id,
          tenant_id: invoiceData.tenantId || invoiceData.tenant_id
        };
        
        setInvoice(mappedInvoice);
        
        // Fetch related booking data if booking_id exists
        if (mappedInvoice.booking_id || mappedInvoice.bookingId) {
          try {
            const bookingResponse = await fetch(`/v1/bookings/${mappedInvoice.booking_id || mappedInvoice.bookingId}`, {
              headers: {
                'Authorization': `Bearer ${localStorage.getItem('token')}`,
                'Content-Type': 'application/json'
              }
            });
            
            if (bookingResponse.ok) {
              const bookingData = await bookingResponse.json();
              
              // Fetch tenant information
              const tenantResponse = await fetch(`/v1/tenants/${tenantId}`, {
                headers: {
                  'Authorization': `Bearer ${localStorage.getItem('token')}`,
                  'Content-Type': 'application/json'
                }
              });
              
              if (tenantResponse.ok) {
                const tenantData = await tenantResponse.json();
                setBooking({
                  ...bookingData.booking,
                  tenant: tenantData.tenant
                });
              } else {
                setBooking(bookingData.booking);
              }
            }
          } catch (error) {
            console.warn('Could not fetch booking details:', error);
          }
        }
        
        // If invoice has a receipt, load it
        if (response.invoice.receipt_url) {
          await loadReceiptImage(response.invoice);
        }
      } catch (error) {
        console.error('Error fetching invoice details:', error);
        setError(error.message || 'Failed to load invoice details');
      } finally {
        setLoading(false);
      }
    };
    
    fetchInvoiceData();
  }, [invoiceId]);
    // Load receipt image if available
  const loadReceiptImage = async (invoiceData) => {
    // Check if there are payments associated with the invoice
    if (!invoiceData.payments || invoiceData.payments.length === 0) return;
    
    try {
      setReceiptLoading(true);
      
      // Find the first payment with a proof
      const paymentWithProof = invoiceData.payments.find(payment => 
        payment.proof_id || payment.payment_proof || payment.has_proof
      );
      
      if (!paymentWithProof) {
        console.log('No payment proof found');
        return;
      }
      
      const paymentId = paymentWithProof.payment_id || paymentWithProof.id;
      
      // Try to get the payment proof image
      const imageData = await paymentService.getPaymentProofImage(paymentId, {
        format: 'jpeg',
        encoding: 'base64',
        maxWidth: 800,
        maxHeight: 600
      });
      
      if (imageData && imageData.base64Content) {
        setReceiptImage(`data:${imageData.fileType || 'image/jpeg'};base64,${imageData.base64Content}`);
      }
    } catch (error) {
      console.error('Error loading receipt image:', error);
      // Don't show error toast as this is not critical
    } finally {
      setReceiptLoading(false);
    }
  };
  
  // Convert arraybuffer to base64
  const arrayBufferToBase64 = (buffer) => {
    let binary = '';
    const bytes = new Uint8Array(buffer);
    const len = bytes.byteLength;
    
    for (let i = 0; i < len; i++) {
      binary += String.fromCharCode(bytes[i]);
    }
    
    return window.btoa(binary);
  };
  
  // Handle payment
  const handlePayment = () => {
    if (invoice.payment_link_url) {
      // Open payment URL in new tab if available
      window.open(invoice.payment_link_url, '_blank');
    } else if (invoice.method_id === 2) { // Manual payment method
      navigate(`/tenant/invoices/${invoiceId}/manual-payment`);
    } else {
      toast({
        title: 'Payment Method Not Available',
        description: 'Please contact administrator for payment assistance',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };
  
  // Get status badge
  const getStatusBadge = (status) => {
    let color = 'gray';
    let icon = FaClock;
    let text = 'Unknown';
    
    switch (status?.toLowerCase()) {
      case 'paid':
        color = 'green';
        icon = FaCheck;
        text = 'Paid';
        break;
      case 'pending':
        color = 'yellow';
        icon = FaClock;
        text = 'Pending';
        break;
      case 'failed':
        color = 'red';
        icon = FaTimes;
        text = 'Failed';
        break;
      case 'waiting_approval':
        color = 'orange';
        icon = FaClock;
        text = 'Waiting Approval';
        break;
      default:
        break;
    }
    
    return (
      <Badge 
        colorScheme={color} 
        display="flex" 
        alignItems="center" 
        px={2} 
        py={1} 
        borderRadius="md"
      >
        <Icon as={icon} mr={1} boxSize={3} />
        {text}
      </Badge>
    );
  };
  
  // Handle go back
  const handleGoBack = () => {
    navigate('/tenant/invoices');
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex justify="center" align="center" minH="60vh">
            <Spinner size="xl" color="brand.500" thickness="4px" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
          <Button mt={4} onClick={() => navigate('/tenant/invoices')}>
            Back to Invoices
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  const isPaid = invoice.status?.toLowerCase() === 'paid';
  const isPending = invoice.status?.toLowerCase() === 'pending';
  const isWaitingApproval = invoice.status?.toLowerCase() === 'waiting_approval';

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button leftIcon={<FaArrowLeft />} mb={6} onClick={handleGoBack}>
          Back to Invoices
        </Button>
        
        <SimpleGrid columns={{ base: 1, lg: 3 }} spacing={8} templateColumns={{ base: '1fr', lg: '2fr 1fr' }}>
          {/* Main Invoice Content */}
          <Box gridColumn={{ base: 'span 1', lg: 'span 2' }}>
            <VStack spacing={6} align="stretch">
              <Flex 
                justify="space-between" 
                align={{ base: 'flex-start', md: 'center' }} 
                direction={{ base: 'column', md: 'row' }}
                gap={{ base: 4, md: 0 }}
              >                <Box>
                  <Heading as="h1" size="xl" display="flex" alignItems="center">
                    <Icon as={FaFileInvoice} mr={3} color="brand.500" />
                    Invoice #{invoice.invoice_no || 'Unknown'}
                  </Heading>
                  <Text color="gray.500" mt={1}>
                    Issued on {invoice.issued_at || invoice.createdAt ? 
                      formatDate(invoice.issued_at || invoice.createdAt) : 'N/A'}
                  </Text>
                </Box>
                
                {getStatusBadge(invoice.status)}
              </Flex>
              
              {/* Invoice Status Message */}
              {isPaid && (
                <Alert status="success" borderRadius="md">
                  <AlertIcon />
                  Payment completed. Your booking is confirmed.
                </Alert>
              )}
              
              {isWaitingApproval && (
                <Alert status="info" borderRadius="md">
                  <AlertIcon />
                  Your payment receipt has been uploaded and is awaiting verification.
                </Alert>
              )}
              
              {isPending && (
                <Alert status="warning" borderRadius="md">
                  <AlertIcon />
                  Payment is required to confirm your booking.
                </Alert>
              )}
                {/* Invoice Details */}
              <Card bg={bg} borderWidth="1px" borderColor={borderColor} borderRadius="md">
                <CardHeader pb={0}>
                  <Heading size="md">Invoice Details</Heading>
                </CardHeader>
                <CardBody>
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                    <Box>
                      <Text fontWeight="medium" color="gray.500">Bill To</Text>
                      <Text fontWeight="semibold" fontSize="lg" mt={1}>
                        {booking?.tenant?.name || 'Tenant'}
                      </Text>
                      <Text>{booking?.tenant?.email || 'No email'}</Text>
                      <Text>{booking?.tenant?.phone || 'No phone'}</Text>
                    </Box>
                    
                    <Box>
                      <List spacing={3}>
                        <ListItem display="flex" justifyContent="space-between">
                          <Text color="gray.500">Invoice Number:</Text>
                          <Text fontWeight="medium">{invoice.invoice_no || 'N/A'}</Text>
                        </ListItem>
                        <ListItem display="flex" justifyContent="space-between">
                          <Text color="gray.500">Payment Method:</Text>
                          <Text fontWeight="medium">{invoice.payment_method || 'Bank Transfer'}</Text>
                        </ListItem>
                        <ListItem display="flex" justifyContent="space-between">
                          <Text color="gray.500">Due Date:</Text>
                          <Text fontWeight="medium">
                            {invoice.due_date ? formatDate(invoice.due_date) : 'N/A'}
                          </Text>
                        </ListItem>
                        <ListItem display="flex" justifyContent="space-between">
                          <Text color="gray.500">Issue Date:</Text>
                          <Text fontWeight="medium">
                            {invoice.issued_at || invoice.createdAt ? 
                              formatDate(invoice.issued_at || invoice.createdAt) : 'N/A'}
                          </Text>
                        </ListItem>
                        {isPaid && (
                          <ListItem display="flex" justifyContent="space-between">
                            <Text color="gray.500">Paid On:</Text>
                            <Text fontWeight="medium">
                              {invoice.paid_at ? formatDate(invoice.paid_at) : 'N/A'}
                            </Text>
                          </ListItem>
                        )}
                      </List>
                    </Box>
                  </SimpleGrid>
                </CardBody>
              </Card>
              
              {/* Booking Details */}
              {booking && (
                <Card bg={bg} borderWidth="1px" borderColor={borderColor} borderRadius="md">
                  <CardHeader pb={0}>
                    <Heading size="md">Booking Details</Heading>
                  </CardHeader>
                  <CardBody>
                    <Table variant="simple" size="sm">
                      <Thead>
                        <Tr>
                          <Th>Description</Th>
                          <Th isNumeric>Amount</Th>
                        </Tr>
                      </Thead>
                      <Tbody>                        <Tr>
                          <Td>
                            <Text fontWeight="medium">{booking?.room?.name || 'Room Rental'}</Text>
                            <Text fontSize="sm" color="gray.500">
                              {booking?.check_in && booking?.check_out ? 
                                `${formatDate(booking.check_in)} - ${formatDate(booking.check_out)}` :
                                'Service period'
                              }
                            </Text>
                          </Td>
                          <Td isNumeric>
                            {formatCurrency(booking?.total_amount || invoice.amount || invoice.total_amount || 0)}
                          </Td>
                        </Tr>
                      </Tbody>
                    </Table>
                    
                    <Divider my={4} />
                      <Flex justify="flex-end">
                      <Box textAlign="right">
                        <Text color="gray.500">Total Amount</Text>
                        <Text fontWeight="bold" fontSize="xl" color="brand.500">
                          {formatCurrency(invoice.amount || invoice.total_amount || 0)}
                        </Text>
                      </Box>
                    </Flex>
                  </CardBody>
                </Card>
              )}
              
              {/* Payment Receipt */}
              {(isPaid || isWaitingApproval) && (
                <Card bg={bg} borderWidth="1px" borderColor={borderColor} borderRadius="md">
                  <CardHeader pb={0}>
                    <Heading size="md">Payment Receipt</Heading>
                  </CardHeader>
                  <CardBody>
                    {receiptLoading ? (
                      <Center py={8}>
                        <Spinner size="lg" color="brand.500" />
                      </Center>
                    ) : receiptImage ? (
                      <Box ref={receiptRef}>
                        <Image 
                          src={receiptImage} 
                          alt="Payment Receipt" 
                          borderRadius="md" 
                          mx="auto" 
                          maxH="500px"
                          fallback={<Spinner />}
                        />
                      </Box>
                    ) : (
                      <Alert status="info" borderRadius="md">
                        <AlertIcon />
                        Receipt image not available
                      </Alert>
                    )}
                  </CardBody>
                </Card>
              )}
            </VStack>
          </Box>
          
          {/* Sidebar - Payment Actions */}
          <Box>
            <Card 
              bg={isPaid ? paymentBg : isPending ? pendingBg : bg}
              borderWidth="1px" 
              borderColor={borderColor} 
              borderRadius="md"
              position={{ base: 'relative', lg: 'sticky' }}
              top={{ base: 'auto', lg: '100px' }}
            >
              <CardBody>
                <VStack spacing={5} align="stretch">
                  <Flex align="center" gap={3}>
                    <Icon 
                      as={isPaid ? FaRegCheckCircle : FaRegTimesCircle} 
                      boxSize={6}
                      color={isPaid ? 'green.500' : 'orange.500'}
                    />
                    <Box>
                      <Text fontWeight="bold">
                        {isPaid ? 'Payment Completed' : 'Payment Required'}
                      </Text>
                      <Text fontSize="sm">
                        {isPaid 
                          ? 'Thank you for your payment' 
                          : isWaitingApproval 
                            ? 'Your payment is being verified'
                            : 'Please complete the payment'
                        }
                      </Text>
                    </Box>
                  </Flex>
                  
                  <Divider />
                    <Stat>
                    <StatLabel>Total Amount</StatLabel>
                    <StatNumber color={isPaid ? 'green.500' : 'brand.500'}>
                      {formatCurrency(invoice.amount || invoice.total_amount || 0)}
                    </StatNumber>
                  </Stat>
                  
                  {!isPaid && !isWaitingApproval && (
                    <>
                      <Button
                        colorScheme="brand"
                        size="lg"
                        onClick={handlePayment}
                        leftIcon={<FaMoneyBill />}
                        w="100%"
                      >
                        Pay Now
                      </Button>
                      
                      {invoice.method_id !== 2 && invoice.payment_link_url && (
                        <Button
                          as="a"
                          href={invoice.payment_link_url}
                          target="_blank"
                          rel="noopener noreferrer"
                          rightIcon={<FaExternalLinkAlt />}
                          variant="outline"
                          w="100%"
                        >
                          Open Payment Page
                        </Button>
                      )}
                      
                      {invoice.method_id === 2 && (
                        <Button
                          as={RouterLink}
                          to={`/tenant/invoices/${invoiceId}/manual-payment`}
                          rightIcon={<FaUpload />}
                          variant="outline"
                          w="100%"
                          colorScheme="blue"
                        >
                          Upload Payment Receipt
                        </Button>
                      )}
                    </>
                  )}
                  
                  {isWaitingApproval && (
                    <Flex align="center" px={4} py={3} bg="orange.100" borderRadius="md">
                      <Icon as={FaInfoCircle} color="orange.500" mr={2} />
                      <Text fontSize="sm">
                        Your payment receipt is being verified. This usually takes 1-2 business days.
                      </Text>
                    </Flex>
                  )}
                  
                  {isPaid && (
                    <>
                      <Button
                        variant="outline"
                        colorScheme="green"
                        leftIcon={<FaCheck />}
                        isDisabled
                        w="100%"
                      >
                        Paid on {formatDate(invoice.paid_at)}
                      </Button>
                      
                      {booking && (
                        <Button
                          as={RouterLink}
                          to={`/tenant/bookings/${booking.booking_id}`}
                          variant="solid"
                          colorScheme="brand"
                          w="100%"
                        >
                          View Booking
                        </Button>
                      )}
                    </>
                  )}
                  
                  <Divider />
                  
                  <Box fontSize="sm">
                    <Heading size="xs" mb={2}>Need help?</Heading>
                    <Text>
                      If you have any questions about your invoice or payment, please contact our support team
                      at <Text as="span" fontWeight="bold">support@rusunawa.ac.id</Text>.
                    </Text>
                  </Box>
                </VStack>
              </CardBody>
            </Card>
          </Box>
        </SimpleGrid>
      </Container>
    </TenantLayout>
  );
};

export default InvoiceDetail;
