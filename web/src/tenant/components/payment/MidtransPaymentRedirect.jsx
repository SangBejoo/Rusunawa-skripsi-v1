import React, { useEffect, useState } from 'react';
import {
  Box, 
  Heading, 
  Text, 
  Button, 
  VStack,
  Spinner,
  Alert,
  AlertIcon,
  Link as ChakraLink,
  useToast
} from '@chakra-ui/react';
import { ExternalLinkIcon } from '@chakra-ui/icons';
import { useNavigate } from 'react-router-dom';
import paymentService from '../../services/paymentService';

/**
 * Component to handle Midtrans payment redirection
 * 
 * @param {Object} props Component props
 * @param {string} props.paymentUrl Midtrans payment URL
 * @param {string} props.orderId Midtrans order ID or transaction ID
 * @param {number} props.invoiceId Invoice ID
 * @param {Function} props.onCancel Callback when user cancels
 * @param {Function} props.onComplete Callback when payment is completed
 */
const MidtransPaymentRedirect = ({ paymentUrl, orderId, invoiceId, onCancel, onComplete }) => {
  const [isOpening, setIsOpening] = useState(true);
  const [checkingStatus, setCheckingStatus] = useState(false);
  const toast = useToast();
  const navigate = useNavigate();

  // Open the payment URL in a new tab when component mounts
  useEffect(() => {
    if (paymentUrl) {
      // Set a small delay so the user can see what's happening
      const timer = setTimeout(() => {
        try {
          // Open the payment URL in a new window
          const paymentWindow = window.open(paymentUrl, '_blank');
          
          // Check if window opened successfully
          if (!paymentWindow || paymentWindow.closed || typeof paymentWindow.closed === 'undefined') {
            toast({
              title: 'Pop-up Blocked',
              description: 'Please enable pop-ups for this website to proceed with payment.',
              status: 'warning',
              duration: 5000,
              isClosable: true,
            });
          }
          
          setIsOpening(false);
        } catch (error) {
          console.error('Error opening payment window:', error);
          setIsOpening(false);
          
          toast({
            title: 'Payment Error',
            description: 'Failed to open payment window. Please try the manual link below.',
            status: 'error',
            duration: 5000,
            isClosable: true,
          });
        }
      }, 1000);
      
      return () => clearTimeout(timer);
    }
  }, [paymentUrl, toast]);
  // Handle checking payment status
  const handleCheckStatus = () => {
    setCheckingStatus(true);
    
    // Extract transaction ID if needed
    let transactionId = orderId;
    
    // Try to extract transaction ID from payment URL if not provided
    if (!transactionId && paymentUrl) {
      // Payment URLs might contain the transaction ID in different formats
      // Example: https://app.midtrans.com/payment-links/xxx or https://app.sandbox.midtrans.com/snap/v2/vtweb/xxx
      const urlTransactionIdMatch = paymentUrl.match(/\/([^/]+)$/);
      transactionId = urlTransactionIdMatch ? urlTransactionIdMatch[1] : null;
    }
      // Navigate to the payment status page
    if (transactionId && invoiceId) {
      navigate(`/payments/status/${invoiceId}?transaction_id=${transactionId}`);
    } else if (transactionId) {
      navigate(`/payments/status?transaction_id=${transactionId}`);
    } else {
      toast({
        title: 'Error',
        description: 'Could not determine payment details for status check.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
      setCheckingStatus(false);
    }
  };

  return (
    <Box p={5} borderWidth="1px" borderRadius="lg" bg="white" shadow="md">
      <VStack spacing={5} align="stretch">
        <Heading size="md" color="brand.700">Midtrans Payment</Heading>
        
        {isOpening ? (
          <Box textAlign="center" py={4}>
            <Spinner size="lg" color="brand.500" thickness="3px" speed="0.65s" />
            <Text mt={3}>Opening Midtrans payment window...</Text>
          </Box>
        ) : (
          <>
            <Alert status="info" borderRadius="md">
              <AlertIcon />
              Complete your payment in the newly opened window. If no window appeared, click the link below.
            </Alert>
            
            <Box textAlign="center">
              <ChakraLink 
                href={paymentUrl} 
                isExternal 
                color="brand.500" 
                fontWeight="bold"
                fontSize="md"
              >
                Open Midtrans Payment Page <ExternalLinkIcon mx="2px" />
              </ChakraLink>
              
              <Text mt={3} fontSize="sm" color="gray.600">
                After completing payment, return to this page
              </Text>
            </Box>
            
            <Box mt={4} pt={4} borderTopWidth="1px" borderColor="gray.200">
              <Text fontWeight="medium" mb={3}>
                What's next?
              </Text>
              
              <VStack spacing={3}>
                <Button
                  onClick={handleCheckStatus}
                  colorScheme="brand"
                  isLoading={checkingStatus}
                  loadingText="Checking..."
                  width="full"
                >
                  I've Completed Payment
                </Button>
                
                <Button 
                  onClick={onCancel} 
                  variant="outline"
                  width="full"
                >
                  Cancel Payment
                </Button>
              </VStack>
            </Box>
          </>
        )}
      </VStack>
    </Box>
  );
};

export default MidtransPaymentRedirect;
