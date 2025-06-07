import React, { useState, useEffect, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  VStack,
  FormControl,
  FormLabel,
  Input,
  Button,
  Text,
  Alert,
  AlertIcon,
  Textarea,
  Image,
  Divider,
  Flex,
  Spinner,
  useToast
} from '@chakra-ui/react';
import { FaUpload, FaArrowLeft } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import { useTenantAuth } from '../../context/tenantAuthContext';
import invoiceService from '../../services/invoiceService';
import { formatCurrency } from '../../components/helpers/typeConverters';

const ManualPayment = () => {
  const { invoiceId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { tenant } = useTenantAuth();
  const fileInputRef = useRef(null);
  
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [notes, setNotes] = useState('');
  const [selectedFile, setSelectedFile] = useState(null);
  const [previewUrl, setPreviewUrl] = useState(null);
  
  useEffect(() => {
    const fetchInvoice = async () => {
      try {
        setLoading(true);
        
        // Fetch invoice details
        const response = await invoiceService.getInvoice(invoiceId);
        if (!response.invoice) {
          throw new Error('Invoice not found');
        }
        setInvoice(response.invoice);
        setError(null);
      } catch (err) {
        console.error('Error fetching invoice:', err);
        setError(err.message || 'Failed to load invoice details');
      } finally {
        setLoading(false);
      }
    };
    
    fetchInvoice();
  }, [invoiceId]);
  
  const handleFileChange = (e) => {
    const file = e.target.files[0];
    if (!file) return;
    
    // Validate file type (only images)
    const validTypes = ['image/jpeg', 'image/png', 'image/jpg'];
    if (!validTypes.includes(file.type)) {
      toast({
        title: 'Invalid file type',
        description: 'Please upload a JPEG or PNG image',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    // Validate file size (max 5MB)
    if (file.size > 5 * 1024 * 1024) {
      toast({
        title: 'File too large',
        description: 'Maximum file size is 5MB',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setSelectedFile(file);
    
    // Create preview URL
    const reader = new FileReader();
    reader.onloadend = () => {
      setPreviewUrl(reader.result);
    };
    reader.readAsDataURL(file);
  };
  
  const handleUploadReceipt = async () => {
    if (!selectedFile) {
      toast({
        title: 'File required',
        description: 'Please select a payment receipt image to upload',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    try {
      setSubmitting(true);
      
      // Upload the receipt
      const response = await invoiceService.uploadPaymentReceipt(
        invoiceId,
        selectedFile,
        notes
      );
      
      toast({
        title: 'Success',
        description: 'Payment receipt uploaded successfully. It will be reviewed shortly.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to invoice details
      navigate(`/tenant/invoices/${invoiceId}`);
      
    } catch (err) {
      console.error('Upload error:', err);
      toast({
        title: 'Upload failed',
        description: err.message || 'Failed to upload payment receipt',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8} textAlign="center">
          <Spinner size="xl" color="brand.500" />
          <Text mt={4}>Loading invoice information...</Text>
        </Container>
      </TenantLayout>
    );
  }
  
  if (error) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
          <Button 
            mt={4} 
            onClick={() => navigate('/tenant/invoices')}
            colorScheme="brand"
            leftIcon={<FaArrowLeft />}
          >
            Back to Invoices
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Button 
          leftIcon={<FaArrowLeft />} 
          variant="outline" 
          mb={6}
          onClick={() => navigate(`/tenant/invoices/${invoiceId}`)}
        >
          Back to Invoice
        </Button>
        
        <Heading as="h1" size="xl" mb={6}>Upload Payment Receipt</Heading>
        
        <Box mb={6}>
          <Alert status="info" borderRadius="md">
            <AlertIcon />
            <VStack align="start" spacing={1}>
              <Text fontWeight="medium">Invoice #{invoice?.invoice_no}</Text>
              <Text>Amount: {formatCurrency(invoice?.amount)}</Text>
              <Text>Please upload a clear image of your payment receipt</Text>
            </VStack>
          </Alert>
        </Box>
        
        <Flex direction={{ base: 'column', md: 'row' }} gap={8}>
          {/* Upload Form */}
          <VStack flex="1" align="stretch" spacing={6}>
            <FormControl isRequired>
              <FormLabel>Payment Receipt</FormLabel>
              <Input
                type="file"
                accept="image/*"
                ref={fileInputRef}
                onChange={handleFileChange}
                display="none"
              />
              <Button
                onClick={() => fileInputRef.current.click()}
                leftIcon={<FaUpload />}
                colorScheme="blue"
                variant="outline"
                width="full"
                height="100px"
                border="2px dashed"
                borderColor="blue.200"
              >
                {selectedFile ? selectedFile.name : 'Click to upload receipt image'}
              </Button>
            </FormControl>
            
            <FormControl>
              <FormLabel>Additional Notes</FormLabel>
              <Textarea
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Add any notes about the payment here"
                rows={4}
              />
            </FormControl>
            
            <Divider />
            
            <Button 
              colorScheme="brand" 
              size="lg"
              isLoading={submitting}
              onClick={handleUploadReceipt}
              isDisabled={!selectedFile}
            >
              Submit Payment Receipt
            </Button>
          </VStack>
          
          {/* Preview */}
          <Box flex="1">
            <Text fontWeight="medium" mb={2}>Receipt Preview</Text>
            {previewUrl ? (
              <Box 
                borderWidth="1px"
                borderRadius="md"
                overflow="hidden"
              >
                <Image src={previewUrl} alt="Receipt preview" />
              </Box>
            ) : (
              <Box 
                borderWidth="1px"
                borderRadius="md"
                height="300px"
                display="flex"
                alignItems="center"
                justifyContent="center"
                color="gray.400"
              >
                <Text>No file selected</Text>
              </Box>
            )}
          </Box>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default ManualPayment;
