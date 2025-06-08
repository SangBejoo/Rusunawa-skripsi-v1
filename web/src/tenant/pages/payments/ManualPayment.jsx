import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, useLocation } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  VStack,
  Button,
  FormControl,
  FormLabel,
  Input,
  Textarea,
  Alert,
  AlertIcon,
  useToast,
  Spinner,
  Image,
  Card,
  CardHeader,
  CardBody,
  Divider,
  HStack,
  Badge,
  Link,
  useColorModeValue
} from '@chakra-ui/react';
import { ExternalLinkIcon } from '@chakra-ui/icons';
import TenantLayout from '../../components/layout/TenantLayout';
import invoiceService from '../../services/invoiceService';
import bookingService from '../../services/bookingService';
import { formatCurrency } from '../../utils/formatUtils';

const ManualPayment = () => {
  const { invoiceId } = useParams();
  const location = useLocation();
  const navigate = useNavigate();
  const toast = useToast();

  // Parse the bookingId from query parameters if available
  const queryParams = new URLSearchParams(location.search);
  const bookingIdFromQuery = queryParams.get('bookingId');
  
  const [invoice, setInvoice] = useState(null);
  const [booking, setBooking] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState(null);
  
  const [receiptFile, setReceiptFile] = useState(null);
  const [notes, setNotes] = useState('');
  
  // Colors
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  useEffect(() => {
    const fetchData = async () => {
      setIsLoading(true);
      setError(null);
      
      try {
        let invoiceData = null;
        let bookingData = null;
        
        // Try to fetch invoice if we have an invoice ID
        if (invoiceId && invoiceId !== 'undefined') {
          try {
            const response = await invoiceService.getInvoice(invoiceId);
            invoiceData = response.invoice;
          } catch (err) {
            console.error("Error fetching invoice:", err);
          }
        }
        
        // If we have a booking ID from either the invoice or query params, fetch booking details
        const bookingId = invoiceData?.bookingId || bookingIdFromQuery;
        if (bookingId) {
          try {
            const response = await bookingService.getBooking(bookingId);
            bookingData = response.booking;
          } catch (err) {
            console.error("Error fetching booking:", err);
          }
        }
        
        // Update state with whatever data we could retrieve
        setInvoice(invoiceData);
        setBooking(bookingData);
        
        // If we have neither invoice nor booking, show an error
        if (!invoiceData && !bookingData) {
          throw new Error("Could not retrieve payment information");
        }
      } catch (err) {
        console.error("Error fetching payment data:", err);
        setError(err.message || "Failed to load payment information");
        
        toast({
          title: "Error",
          description: err.message || "Failed to load payment information",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
      } finally {
        setIsLoading(false);
      }
    };
    
    fetchData();
  }, [invoiceId, bookingIdFromQuery, toast]);
  
  const handleFileChange = (e) => {
    const file = e.target.files[0];
    if (file) {
      if (file.size > 5 * 1024 * 1024) { // 5MB limit
        toast({
          title: "File too large",
          description: "Maximum file size is 5MB",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
        return;
      }
      
      setReceiptFile(file);
    }
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!receiptFile) {
      toast({
        title: "Missing receipt",
        description: "Please upload a payment receipt",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    setError(null);
    
    try {
      // Convert file to base64
      const base64 = await convertFileToBase64(receiptFile);
      
      // Create receipt data object
      const receiptData = {
        file_name: receiptFile.name,
        file_type: receiptFile.type,
        content: base64.split(',')[1], // Remove data:image/jpeg;base64, prefix
        notes: notes
      };
      
      // Upload receipt
      const response = await invoiceService.uploadReceipt(invoiceId, receiptData);
      
      toast({
        title: "Success",
        description: "Payment receipt uploaded successfully",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to bookings page after submission
      navigate('/tenant/bookings');
    } catch (err) {
      console.error("Error uploading receipt:", err);
      setError(err.message || "Failed to upload payment receipt");
      
      toast({
        title: "Error",
        description: err.message || "Failed to upload payment receipt",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  const convertFileToBase64 = (file) => {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.readAsDataURL(file);
      reader.onload = () => resolve(reader.result);
      reader.onerror = (error) => reject(error);
    });
  };
  
  if (isLoading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8} centerContent>
          <Spinner size="xl" />
          <Text mt={4}>Loading payment information...</Text>
        </Container>
      </TenantLayout>
    );
  }

  const displayInvoiceInfo = invoice && (
    <Card bg={bgColor} mb={6} boxShadow="md">
      <CardHeader pb={0}>
        <Heading size="md">Invoice Details</Heading>
      </CardHeader>
      <CardBody>
        <VStack align="stretch" spacing={3}>
          <HStack justify="space-between">
            <Text fontWeight="bold">Invoice Number:</Text>
            <Text>{invoice.invoiceNo}</Text>
          </HStack>
          <HStack justify="space-between">
            <Text fontWeight="bold">Amount:</Text>
            <Text>{formatCurrency(invoice.amount)}</Text>
          </HStack>
          <HStack justify="space-between">
            <Text fontWeight="bold">Status:</Text>
            <Badge colorScheme={invoice.status === 'paid' ? 'green' : 'yellow'}>
              {invoice.status}
            </Badge>
          </HStack>
        </VStack>
      </CardBody>
    </Card>
  );

  const displayBookingInfo = booking && (
    <Card bg={bgColor} mb={6} boxShadow="md">
      <CardHeader pb={0}>
        <Heading size="md">Booking Details</Heading>
      </CardHeader>
      <CardBody>
        <VStack align="stretch" spacing={3}>
          <HStack justify="space-between">
            <Text fontWeight="bold">Booking ID:</Text>
            <Text>#{booking.bookingId}</Text>
          </HStack>
          <HStack justify="space-between">
            <Text fontWeight="bold">Room:</Text>
            <Text>{booking.room?.name || 'N/A'}</Text>
          </HStack>
          <HStack justify="space-between">
            <Text fontWeight="bold">Amount:</Text>
            <Text>{formatCurrency(booking.totalAmount)}</Text>
          </HStack>
          <HStack justify="space-between">
            <Text fontWeight="bold">Status:</Text>
            <Badge colorScheme={booking.status === 'approved' ? 'green' : 'yellow'}>
              {booking.status}
            </Badge>
          </HStack>
        </VStack>
      </CardBody>
    </Card>
  );

  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Heading as="h1" size="xl" mb={6}>Manual Payment</Heading>
        
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        {/* Display invoice details if available */}
        {displayInvoiceInfo}
        
        {/* Display booking details if available and no invoice */}
        {!invoice && displayBookingInfo}
        
        {/* Instructions */}
        <Box bg={bgColor} p={5} borderRadius="md" mb={6} boxShadow="md">
          <Heading as="h3" size="md" mb={3}>Payment Instructions</Heading>
          <VStack align="stretch" spacing={4}>
            <Text>Please transfer the payment to one of the following accounts:</Text>
            
            <Box p={3} borderWidth="1px" borderRadius="md" borderColor={borderColor}>
              <Text fontWeight="bold">Bank BNI</Text>
              <Text>Account: 0123456789</Text>
              <Text>Name: Rusunawa PNJ</Text>
            </Box>
            
            <Box p={3} borderWidth="1px" borderRadius="md" borderColor={borderColor}>
              <Text fontWeight="bold">Bank Mandiri</Text>
              <Text>Account: 9876543210</Text>
              <Text>Name: Rusunawa PNJ</Text>
            </Box>
            
            <Alert status="info">
              <AlertIcon />
              <Box>
                <Text fontWeight="bold">Important:</Text>
                <Text>After making the payment, please upload the receipt below. Your booking will be confirmed once the payment is verified.</Text>
              </Box>
            </Alert>
          </VStack>
        </Box>
        
        {/* Upload Receipt Form */}
        <Box as="form" onSubmit={handleSubmit} bg={bgColor} p={5} borderRadius="md" boxShadow="md">
          <Heading as="h3" size="md" mb={3}>Upload Payment Receipt</Heading>
          
          <VStack spacing={4} align="stretch">
            <FormControl isRequired>
              <FormLabel>Receipt Image</FormLabel>
              <Input 
                type="file" 
                accept="image/jpeg,image/png,image/gif,application/pdf" 
                onChange={handleFileChange}
                p={1}
              />
              <Text fontSize="sm" color="gray.500" mt={1}>
                Maximum file size: 5MB. Supported formats: JPEG, PNG, GIF, PDF
              </Text>
            </FormControl>
            
            <FormControl>
              <FormLabel>Notes (Optional)</FormLabel>
              <Textarea 
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Add any additional information here"
              />
            </FormControl>
            
            <Button 
              type="submit"
              colorScheme="blue"
              isLoading={isSubmitting}
              loadingText="Uploading..."
              mt={4}
            >
              Submit Payment Receipt
            </Button>
          </VStack>
        </Box>
      </Container>
    </TenantLayout>
  );
};

export default ManualPayment;
