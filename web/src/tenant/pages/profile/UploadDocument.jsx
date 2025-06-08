import React, { useState, useRef } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Button,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Input,
  Select,
  Flex,
  VStack,
  Image,
  Icon,
  Alert,
  AlertIcon,
  useToast,
  useColorModeValue,
  Card,
  CardBody,
  CardHeader,
  CardFooter
} from '@chakra-ui/react';
import { FaFileAlt, FaUpload, FaArrowLeft, FaCamera } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import documentService from '../../services/documentService';

const UploadDocument = () => {
  const navigate = useNavigate();
  const toast = useToast();
  const fileInputRef = useRef();
  
  const [docType, setDocType] = useState('');
  const [file, setFile] = useState(null);
  const [filePreview, setFilePreview] = useState(null);
  const [notes, setNotes] = useState('');
  const [uploading, setUploading] = useState(false);
  const [errors, setErrors] = useState({});
  
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const hoverBgColor = useColorModeValue('gray.50', 'gray.700');
  
  // Handle file selection
  const handleFileChange = (e) => {
    const selectedFile = e.target.files[0];
    if (!selectedFile) return;
    
    // Validate file type
    const allowedTypes = ['image/jpeg', 'image/png', 'image/jpg', 'application/pdf'];
    if (!allowedTypes.includes(selectedFile.type)) {
      setErrors({ file: 'Please upload a JPEG, PNG, or PDF file' });
      return;
    }
    
    // Validate file size (max 5MB)
    const maxSize = 5 * 1024 * 1024; // 5MB
    if (selectedFile.size > maxSize) {
      setErrors({ file: 'File size should not exceed 5MB' });
      return;
    }
    
    // Clear previous errors
    setErrors({});
    setFile(selectedFile);
    
    // Create file preview if it's an image
    if (selectedFile.type.startsWith('image/')) {
      const reader = new FileReader();
      reader.onload = () => {
        setFilePreview(reader.result);
      };
      reader.readAsDataURL(selectedFile);
    } else {
      setFilePreview(null);
    }
  };
  
  // Handle document type selection
  const handleDocTypeChange = (e) => {
    setDocType(e.target.value);
    if (errors.docType) {
      setErrors({ ...errors, docType: undefined });
    }
  };
  
  // Form validation
  const validateForm = () => {
    const newErrors = {};
    
    if (!docType) {
      newErrors.docType = 'Please select a document type';
    }
    
    if (!file) {
      newErrors.file = 'Please select a file to upload';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  // Handle form submission
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }
    
    try {
      setUploading(true);
      
      // Prepare form data
      const formData = new FormData();
      formData.append('doc_type', docType);
      formData.append('document', file);
      formData.append('notes', notes);
      
      // Upload document
      await documentService.uploadDocument(formData);
      
      toast({
        title: 'Document Uploaded',
        description: 'Your document has been uploaded successfully',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      navigate('/tenant/documents');
    } catch (error) {
      console.error('Error uploading document:', error);
      toast({
        title: 'Upload Failed',
        description: error.message || 'Failed to upload document',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setUploading(false);
    }
  };

  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Button 
          leftIcon={<FaArrowLeft />} 
          mb={6} 
          onClick={() => navigate('/tenant/documents')}
        >
          Back to Documents
        </Button>
        
        <Heading size="xl" mb={6} display="flex" alignItems="center">
          <Icon as={FaFileAlt} mr={3} color="brand.500" />
          Upload Document
        </Heading>
        
        <Card bg={bgColor} borderColor={borderColor} borderWidth="1px">
          <CardHeader pb={0}>
            <Text>Upload your documents for verification and compliance with housing requirements.</Text>
          </CardHeader>
          
          <CardBody>
            <form onSubmit={handleSubmit}>
              <VStack spacing={6} align="stretch">
                <FormControl isInvalid={!!errors.docType} isRequired>
                  <FormLabel>Document Type</FormLabel>
                  <Select
                    placeholder="Select document type"
                    value={docType}
                    onChange={handleDocTypeChange}
                  >
                    <option value="ktp">Identity Card (KTP)</option>
                    <option value="surat_perjanjian">Tenant Agreement</option>
                  </Select>
                  <FormErrorMessage>{errors.docType}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={!!errors.file} isRequired>
                  <FormLabel>Upload Document</FormLabel>
                  
                  <input
                    type="file"
                    ref={fileInputRef}
                    onChange={handleFileChange}
                    accept="image/jpeg,image/png,image/jpg,application/pdf"
                    style={{ display: 'none' }}
                  />
                  
                  {filePreview ? (
                    <Box mb={4}>
                      <Image
                        src={filePreview}
                        alt="Document preview"
                        maxH="300px"
                        mx="auto"
                        borderRadius="md"
                      />
                      <Button
                        mt={2}
                        onClick={() => fileInputRef.current.click()}
                        leftIcon={<FaCamera />}
                        size="sm"
                        variant="outline"
                      >
                        Change File
                      </Button>
                    </Box>
                  ) : (
                    <Flex
                      direction="column"
                      align="center"
                      justify="center"
                      h="200px"
                      borderWidth="2px"
                      borderStyle="dashed"
                      borderColor={errors.file ? "red.500" : "gray.200"}
                      borderRadius="md"
                      cursor="pointer"
                      onClick={() => fileInputRef.current.click()}
                      _hover={{ bg: hoverBgColor }}
                      transition="all 0.2s"
                    >
                      <Icon as={FaUpload} boxSize={10} color="gray.400" mb={4} />
                      <Text fontWeight="medium" mb={1}>
                        Click to upload or drop a file here
                      </Text>
                      <Text fontSize="sm" color="gray.500">
                        Supported formats: JPEG, PNG, PDF (max 5MB)
                      </Text>
                    </Flex>
                  )}
                  
                  <FormErrorMessage>{errors.file}</FormErrorMessage>
                </FormControl>
                
                <FormControl>
                  <FormLabel>Notes (Optional)</FormLabel>
                  <Input
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="Add any additional information about this document"
                  />
                </FormControl>
                
                <Alert status="info" borderRadius="md">
                  <AlertIcon />
                  Uploaded documents will be reviewed by our staff for verification.
                </Alert>
              </VStack>
              
              <Button
                type="submit"
                colorScheme="brand"
                size="lg"
                leftIcon={<FaUpload />}
                mt={6}
                isLoading={uploading}
                loadingText="Uploading..."
                w="full"
              >
                Upload Document
              </Button>
            </form>
          </CardBody>
        </Card>
      </Container>
    </TenantLayout>
  );
};

export default UploadDocument;
