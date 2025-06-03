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
  Divider,
  Card,
  CardHeader,
  CardBody,
  CardFooter,
  Input,
  FormControl,
  FormLabel,
  FormHelperText,
  Alert,
  AlertIcon,
  useToast,
  Spinner,
  Image,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  useColorModeValue,
  Icon,
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { 
  FaArrowLeft, FaMoneyBillWave, FaUpload, FaCheck, FaInfoCircle, FaClock, FaFilePdf
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import paymentService from '../../services/paymentService';
import invoiceService from '../../../services/invoiceService';

const ManualPayment = () => {
  const { paymentId } = useParams();
  const [payment, setPayment] = useState(null);
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [uploadLoading, setUploadLoading] = useState(false);
  const [error, setError] = useState(null);
  const [receiptFile, setReceiptFile] = useState(null);
  const [previewUrl, setPreviewUrl] = useState(null);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const navigate = useNavigate();
  const toast = useToast();
  
  const cardBgColor = useColorModeValue('white', 'gray.700');
  const instructionsBgColor = useColorModeValue('gray.50', 'gray.700');

  useEffect(() => {
    async function fetchData() {
      setLoading(true);
      try {
        // Fetch payment details
        const paymentResponse = await paymentService.getPayment(paymentId);
        setPayment(paymentResponse.payment);
        
        if (paymentResponse.payment?.invoice_id) {
          // Fetch invoice details
          const invoiceResponse = await invoiceService.getInvoice(paymentResponse.payment.invoice_id);
          setInvoice(invoiceResponse.invoice);
        }
        
      } catch (error) {
        console.error('Error fetching payment data:', error);
        setError('Failed to load payment information. Please try again later.');
      } finally {
        setLoading(false);
      }
    }
    
    fetchData();
  }, [paymentId]);
  
  const handleFileChange = (e) => {
    if (e.target.files && e.target.files[0]) {
      const file = e.target.files[0];
      setReceiptFile(file);
      
      // Create preview URL
      const reader = new FileReader();
      reader.onloadend = () => {
        setPreviewUrl(reader.result);
      };
      reader.readAsDataURL(file);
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
      await paymentService.uploadReceipt(
        parseInt(paymentId),
        receiptFile
      );
      
      toast({
        title: 'Receipt uploaded successfully',
        description: 'Your payment is being processed.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      onClose();
      // Refresh payment data
      const paymentResponse = await paymentService.getPayment(paymentId);
      setPayment(paymentResponse.payment);
      
    } catch (error) {
      console.error('Failed to upload receipt:', error);
      toast({
        title: 'Failed to upload receipt',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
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

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Flex justify="center" align="center" minH="400px">
            <Spinner size="xl" color="brand.500" />
          </Flex>
        </Container>
      </TenantLayout>
    );
  }

  if (error || !payment) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Payment information not found'}
          </Alert>
          <Button 
            mt={4}
            colorScheme="brand"
            leftIcon={<FaArrowLeft />}
            onClick={() => navigate('/tenant/invoices')}
          >
            Back to Invoices
          </Button>
        </Container>
      </TenantLayout>
    );
  }

  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Button
          size="sm"
          variant="outline"
          leftIcon={<FaArrowLeft />}
          onClick={() => navigate(`/tenant/invoices/${payment.invoice_id}`)}
          mb={6}
        >
          Back to Invoice
        </Button>
        
        <Heading as="h1" size="xl" mb={2}>Manual Payment Instructions</Heading>
        <Text mb={6} color="gray.500">Please follow these instructions to complete your payment</Text>
        
        <Flex direction={{ base: 'column', md: 'row' }} gap={6}>
          <Box flex="2">
            <Card bg={cardBgColor} mb={6}>
              <CardHeader pb={0}>
                <Heading size="md">Bank Transfer Instructions</Heading>
              </CardHeader>
              <CardBody>
                <VStack spacing={6} align="stretch">
                  <Alert status="info" borderRadius="md">
                    <AlertIcon />
                    Make your payment to the following bank account by the due date to avoid booking cancellation.
                  </Alert>
                  
                  <Box 
                    bg={instructionsBgColor} 
                    p={6} 
                    borderRadius="md"
                  >
                    <VStack spacing={4} align="stretch">
                      <HStack justify="space-between">
                        <Text fontWeight="bold">Bank Name:</Text>
                        <Text>Bank Central Asia (BCA)</Text>
                      </HStack>
                      
                      <HStack justify="space-between">
                        <Text fontWeight="bold">Account Number:</Text>
                        <Text fontWeight="bold">1234-5678-9012</Text>
                      </HStack>
                      
                      <HStack justify="space-between">
                        <Text fontWeight="bold">Account Name:</Text>
                        <Text>PT Rusunawa Sejahtera</Text>
                      </HStack>
                      
                      <HStack justify="space-between">
                        <Text fontWeight="bold">Amount:</Text>
                        <Text fontWeight="bold" color="green.500">{formatCurrency(invoice?.amount || 0)}</Text>
                      </HStack>
                      
                      <HStack justify="space-between">
                        <Text fontWeight="bold">Payment Reference:</Text>
                        <Text fontWeight="bold" color="red.500">INV-{invoice?.invoice_no}</Text>
                      </HStack>
                    </VStack>
                  </Box>
                  
                  <Divider />
                  
                  <VStack spacing={4} align="stretch">
                    <Heading size="sm">Payment Steps:</Heading>
                    
                    <HStack align="flex-start">
                      <Flex 
                        minW="2rem"
                        h="2rem"
                        borderRadius="full"
                        bg="brand.500"
                        color="white"
                        justify="center"
                        align="center"
                      >
                        1
                      </Flex>
                      <Text>Transfer the exact amount shown above to our bank account.</Text>
                    </HStack>
                    
                    <HStack align="flex-start">
                      <Flex 
                        minW="2rem"
                        h="2rem"
                        borderRadius="full"
                        bg="brand.500"
                        color="white"
                        justify="center"
                        align="center"
                      >
                        2
                      </Flex>
                      <Text>Include the Payment Reference number in your transfer description.</Text>
                    </HStack>
                    
                    <HStack align="flex-start">
                      <Flex 
                        minW="2rem"
                        h="2rem"
                        borderRadius="full"
                        bg="brand.500"
                        color="white"
                        justify="center"
                        align="center"
                      >
                        3
                      </Flex>
                      <Text>After making the payment, take a screenshot or photo of the payment receipt.</Text>
                    </HStack>
                    
                    <HStack align="flex-start">
                      <Flex 
                        minW="2rem"
                        h="2rem"
                        borderRadius="full"
                        bg="brand.500"
                        color="white"
                        justify="center"
                        align="center"
                      >
                        4
                      </Flex>
                      <Text>Click the "Upload Payment Receipt" button and upload your payment evidence.</Text>
                    </HStack>
                    
                    <HStack align="flex-start">
                      <Flex 
                        minW="2rem"
                        h="2rem"
                        borderRadius="full"
                        bg="brand.500"
                        color="white"
                        justify="center"
                        align="center"
                      >
                        5
                      </Flex>
                      <Text>Wait for our team to verify your payment (usually within 24 hours).</Text>
                    </HStack>
                  </VStack>
                </VStack>
              </CardBody>
              <CardFooter>
                {payment.status === 'pending' ? (
                  <Button 
                    colorScheme="brand" 
                    leftIcon={<FaUpload />}
                    onClick={onOpen}
                    width="full"
                  >
                    Upload Payment Receipt
                  </Button>
                ) : payment.status === 'processing' ? (
                  <Button 
                    colorScheme="yellow" 
                    leftIcon={<FaClock />}
                    isDisabled
                    width="full"
                  >
                    Payment Verification in Progress
                  </Button>
                ) : payment.status === 'completed' ? (
                  <Button 
                    colorScheme="green" 
                    leftIcon={<FaCheck />}
                    isDisabled
                    width="full"
                  >
                    Payment Verified
                  </Button>
                ) : (
                  <Button 
                    colorScheme="red" 
                    isDisabled
                    width="full"
                  >
                    Payment {payment.status}
                  </Button>
                )}
              </CardFooter>
            </Card>
            
            {payment.receipt_url && (
              <Card bg={cardBgColor}>
                <CardHeader pb={0}>
                  <Heading size="md">Uploaded Receipt</Heading>
                </CardHeader>
                <CardBody>
                  <VStack spacing={4} align="stretch">
                    <Box borderWidth="1px" borderRadius="md" overflow="hidden">
                      <Image 
                        src={payment.receipt_url}
                        alt="Payment Receipt"
                        fallback={
                          <Flex 
                            height="200px" 
                            align="center" 
                            justify="center"
                            bg="gray.100"
                            color="gray.500"
                          >
                            <Icon as={FaFilePdf} boxSize="40px" />
                          </Flex>
                        }
                      />
                    </Box>
                    
                    <Text fontSize="sm" color="gray.500" align="center">
                      Receipt uploaded on {new Date(payment.receipt_uploaded_at).toLocaleString()}
                    </Text>
                  </VStack>
                </CardBody>
              </Card>
            )}
          </Box>
          
          <Box flex="1">
            <Card bg={cardBgColor} position={{ base: 'static', md: 'sticky' }} top="100px">
              <CardHeader pb={2}>
                <Heading size="md">Payment Status</Heading>
              </CardHeader>
              <CardBody>
                <VStack spacing={4} align="stretch">
                  <Box>
                    <HStack>
                      <Icon as={FaInfoCircle} color="brand.500" />
                      <Text fontWeight="bold">Payment Status</Text>
                    </HStack>
                    <HStack mt={2} bg={
                      payment.status === 'pending' ? 'yellow.50' :
                      payment.status === 'processing' ? 'blue.50' :
                      payment.status === 'completed' ? 'green.50' :
                      'red.50'
                    } p={3} borderRadius="md">
                      <Icon as={
                        payment.status === 'pending' ? FaClock :
                        payment.status === 'processing' ? FaClock :
                        payment.status === 'completed' ? FaCheck :
                        FaInfoCircle
                      } color={
                        payment.status === 'pending' ? 'yellow.500' :
                        payment.status === 'processing' ? 'blue.500' :
                        payment.status === 'completed' ? 'green.500' :
                        'red.500'
                      } />
                      <Text color={
                        payment.status === 'pending' ? 'yellow.500' :
                        payment.status === 'processing' ? 'blue.500' :
                        payment.status === 'completed' ? 'green.500' :
                        'red.500'
                      } fontWeight="medium" textTransform="capitalize">
                        {payment.status}
                      </Text>
                    </HStack>
                  </Box>
                  
                  <Divider />
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Invoice Number</Text>
                    <Text fontWeight="medium">#{invoice?.invoice_no}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Amount Due</Text>
                    <Text fontWeight="bold" fontSize="xl" color="green.500">
                      {formatCurrency(invoice?.amount || 0)}
                    </Text>
                  </Box>
                  
                  <Box>
                    <Text fontSize="sm" color="gray.500">Due Date</Text>
                    <Text>{new Date(invoice?.due_date).toLocaleDateString()}</Text>
                  </Box>
                  
                  <Alert status="warning" borderRadius="md" size="sm">
                    <AlertIcon />
                    <Text fontSize="sm">
                      Please complete your payment before the due date to avoid booking cancellation.
                    </Text>
                  </Alert>
                </VStack>
              </CardBody>
              <CardFooter pt={0}>
                <Button
                  variant="outline"
                  colorScheme="brand"
                  width="full"
                  onClick={() => navigate(`/tenant/invoices/${payment.invoice_id}`)}
                >
                  Back to Invoice
                </Button>
              </CardFooter>
            </Card>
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
            <FormControl mb={4}>
              <FormLabel>Payment Receipt</FormLabel>
              <Input
                type="file"
                accept="image/*,.pdf"
                onChange={handleFileChange}
                py={1}
              />
              <FormHelperText>
                Upload a screenshot or photo of your payment receipt.
                Supported formats: JPEG, PNG, PDF (max 5MB)
              </FormHelperText>
            </FormControl>
            
            {previewUrl && previewUrl.startsWith('data:image') && (
              <Box mt={4} borderWidth="1px" borderRadius="md" overflow="hidden">
                <Image
                  src={previewUrl}
                  alt="Receipt preview"
                  maxH="200px"
                  mx="auto"
                />
              </Box>
            )}
            
            <Alert status="info" mt={4} size="sm" borderRadius="md">
              <AlertIcon />
              <Text fontSize="sm">
                Your payment will be verified by our team within 24 hours.
              </Text>
            </Alert>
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
              isDisabled={!receiptFile}
            >
              Upload Receipt
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

export default ManualPayment;
