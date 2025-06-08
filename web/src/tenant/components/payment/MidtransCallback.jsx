import React, { useEffect, useState } from 'react';
import {
  Box, 
  Heading, 
  Text, 
  Button, 
  VStack,
  HStack,
  Spinner,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Icon,
  useToast,
  Flex
} from '@chakra-ui/react';
import { CheckCircleIcon, WarningIcon, InfoIcon } from '@chakra-ui/icons';
import { FiCheckCircle, FiAlertCircle, FiClock } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import paymentService from '../../services/paymentService';
import invoiceService from '../../services/invoiceService';

/**
 * Component to handle Midtrans payment callback status checking
 * 
 * @param {Object} props Component props
 * @param {string} props.orderId Midtrans order ID
 * @param {number} props.invoiceId Invoice ID
 * @param {Function} props.onComplete Callback when complete (success or failure)
 */
const MidtransCallback = ({ orderId, invoiceId, onComplete }) => {
  const [status, setStatus] = useState('pending'); // pending, success, failed, expired
  const [isLoading, setIsLoading] = useState(true);
  const [isUpdating, setIsUpdating] = useState(false);
  const [statusMessage, setStatusMessage] = useState('');
  const [paymentDetails, setPaymentDetails] = useState(null);
  const toast = useToast();
  const navigate = useNavigate();

  // Poll for payment status
  useEffect(() => {
    let checkCount = 0;
    const maxChecks = 20; // Maximum number of status checks
    let intervalId;

    const checkPaymentStatus = async () => {
      try {
        if (checkCount >= maxChecks) {
          clearInterval(intervalId);
          setStatus('timeout');
          setStatusMessage('Status checking timed out. Please check your payment status in your account.');
          setIsLoading(false);
          return;
        }
        
        checkCount++;
        
        // Call backend API to check payment status
        const response = await paymentService.checkMidtransPaymentStatus(orderId);
        console.log(`[Check ${checkCount}] Payment status response:`, response);
        
        // Extract transaction status from response
        const transactionStatus = response.transaction_status;
        
        setPaymentDetails(response);
        
        // Handle different transaction statuses
        if (transactionStatus === 'settlement' || transactionStatus === 'capture') {
          // Payment successful
          setStatus('success');
          setStatusMessage('Payment successful!');
          clearInterval(intervalId);
          
          // Update invoice to paid
          if (invoiceId) {
            try {
              setIsUpdating(true);
              await invoiceService.updateInvoiceStatus(invoiceId, 'paid', orderId);
              setIsUpdating(false);
            } catch (updateError) {
              console.error('Error updating invoice status:', updateError);
              // Continue with success status even if update fails
            }
          }
          
          onComplete && onComplete({ status: 'success', data: response });
          setIsLoading(false);
        } else if (transactionStatus === 'pending') {
          // Payment still pending
          setStatus('pending');
          setStatusMessage('Payment is being processed...');
        } else if (transactionStatus === 'deny' || transactionStatus === 'cancel' || transactionStatus === 'failure') {
          // Payment failed
          setStatus('failed');
          setStatusMessage(
            transactionStatus === 'deny' ? 'Payment was denied.' : 
            transactionStatus === 'cancel' ? 'Payment was cancelled.' :
            'Payment failed.'
          );
          clearInterval(intervalId);
          onComplete && onComplete({ status: 'failed', data: response });
          setIsLoading(false);
        } else if (transactionStatus === 'expire') {
          // Payment expired
          setStatus('expired');
          setStatusMessage('Payment has expired.');
          clearInterval(intervalId);
          onComplete && onComplete({ status: 'expired', data: response });
          setIsLoading(false);
        }
      } catch (error) {
        console.error('Error checking payment status:', error);
        // Don't set failed immediately, keep trying
        setStatusMessage('Checking payment status...');
      }
    };

    // Initial check
    checkPaymentStatus();
    
    // Set up polling interval (check every 3 seconds)
    intervalId = setInterval(checkPaymentStatus, 3000);
    
    // Clean up on component unmount
    return () => {
      if (intervalId) clearInterval(intervalId);
    };
  }, [orderId, invoiceId, onComplete]);

  // Handle manual return to bookings
  const handleReturn = () => {
    navigate('/tenant/bookings');
  };

  // Handle viewing invoice
  const handleViewInvoice = () => {
    if (invoiceId) {
      navigate(`/tenant/invoices/${invoiceId}`);
    } else {
      navigate('/tenant/invoices');
    }
  };

  // Render content based on status
  const renderContent = () => {
    switch (status) {
      case 'success':
        return (
          <VStack spacing={4} align="center" py={6}>
            <Icon as={FiCheckCircle} w={16} h={16} color="green.500" />
            <Heading size="lg" textAlign="center" color="green.600">Payment Successful!</Heading>
            <Text align="center">
              Your payment has been successfully processed. Your booking is now confirmed.
            </Text>
            {paymentDetails && (
              <Box w="full" bg="gray.50" p={4} borderRadius="md">
                <VStack spacing={2} align="stretch">
                  <HStack justify="space-between">
                    <Text fontWeight="medium">Order ID:</Text>
                    <Text>{paymentDetails.order_id}</Text>
                  </HStack>
                  {paymentDetails.payment_type && (
                    <HStack justify="space-between">
                      <Text fontWeight="medium">Payment Method:</Text>
                      <Text>{paymentDetails.payment_type.replace('_', ' ')}</Text>
                    </HStack>
                  )}
                  {paymentDetails.gross_amount && (
                    <HStack justify="space-between">
                      <Text fontWeight="medium">Amount:</Text>
                      <Text>Rp {parseFloat(paymentDetails.gross_amount).toLocaleString()}</Text>
                    </HStack>
                  )}
                </VStack>
              </Box>
            )}
            <HStack spacing={4} pt={4}>
              <Button
                onClick={handleViewInvoice}
                colorScheme="brand"
              >
                View Invoice
              </Button>
              <Button
                onClick={handleReturn}
                variant="outline"
              >
                Return to Bookings
              </Button>
            </HStack>
          </VStack>
        );
        
      case 'failed':
        return (
          <VStack spacing={4} align="center" py={6}>
            <Icon as={FiAlertCircle} w={16} h={16} color="red.500" />
            <Heading size="lg" textAlign="center" color="red.600">Payment Failed</Heading>
            <Text align="center">
              Unfortunately, your payment could not be processed. Please try again or choose a different payment method.
            </Text>
            {paymentDetails && paymentDetails.status_message && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                <AlertDescription>{paymentDetails.status_message}</AlertDescription>
              </Alert>
            )}
            <HStack spacing={4} pt={4}>
              <Button
                onClick={handleViewInvoice}
                colorScheme="brand"
              >
                Try Again
              </Button>
              <Button
                onClick={handleReturn}
                variant="outline"
              >
                Return to Bookings
              </Button>
            </HStack>
          </VStack>
        );
      
      case 'expired':
        return (
          <VStack spacing={4} align="center" py={6}>
            <Icon as={FiClock} w={16} h={16} color="orange.500" />
            <Heading size="lg" textAlign="center" color="orange.600">Payment Expired</Heading>
            <Text align="center">
              Your payment session has expired. Please try again to complete your booking.
            </Text>
            <HStack spacing={4} pt={4}>
              <Button
                onClick={handleViewInvoice}
                colorScheme="brand"
              >
                Try Again
              </Button>
              <Button
                onClick={handleReturn}
                variant="outline"
              >
                Return to Bookings
              </Button>
            </HStack>
          </VStack>
        );

      default:
        return (
          <VStack spacing={6} align="center" py={8}>
            <Spinner size="xl" color="brand.500" thickness="4px" speed="0.65s" />
            <VStack spacing={2}>
              <Text fontSize="lg" fontWeight="medium">Checking Payment Status</Text>
              <Text color="gray.600">Please wait while we verify your payment...</Text>
            </VStack>
            {isUpdating && (
              <Alert status="info" borderRadius="md">
                <AlertIcon />
                <AlertDescription>Updating invoice status...</AlertDescription>
              </Alert>
            )}
          </VStack>
        );
    }
  };

  return (
    <Box p={5} borderWidth="1px" borderRadius="lg" bg="white" shadow="md">
      {renderContent()}
    </Box>
  );
};

export default MidtransCallback;
