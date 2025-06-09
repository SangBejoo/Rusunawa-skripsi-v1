import React, { useState, useEffect, useRef } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Input,
  Select,
  VStack,
  Heading,
  Text,
  Flex,
  IconButton,
  Image,
  Alert,
  AlertIcon,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  useToast,
  Container,
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import { FiUpload, FiFile, FiX, FiArrowLeft } from 'react-icons/fi';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import documentService from '../../services/documentService';
import tenantService from '../../services/tenantService';

const DocumentUpload = () => {
  const [formData, setFormData] = useState({
    docType: '',
    tenantId: '',
    description: '',
  });
  const [errors, setErrors] = useState({});
  const [file, setFile] = useState(null);
  const [filePreview, setFilePreview] = useState(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [documentTypes, setDocumentTypes] = useState([]);
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const fileInputRef = useRef(null);
  const toast = useToast();
  const navigate = useNavigate();
  
  // Fetch document types and tenant list
  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      try {
        // Fetch document types
        const typesResponse = await documentService.getDocumentTypes();
        setDocumentTypes(typesResponse.data || []);
        
        // Fetch tenants
        const tenantsResponse = await tenantService.getTenants();
        setTenants(tenantsResponse.data || []);
        
        setError(null);
      } catch (error) {
        console.error('Error fetching form data:', error);
        setError(error.message || 'Failed to load form data');
      } finally {
        setLoading(false);
      }
    };
    
    fetchData();
  }, []);
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear errors when field is edited
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: null }));
    }
  };
  
  const handleFileChange = (e) => {
    const selectedFile = e.target.files[0];
    if (!selectedFile) return;
    
    // Validate file size (max 5MB)
    const maxSize = 5 * 1024 * 1024; // 5MB in bytes
    if (selectedFile.size > maxSize) {
      setErrors(prev => ({ ...prev, file: 'File size exceeds 5MB limit' }));
      return;
    }
    
    // Validate file type
    const validTypes = ['image/jpeg', 'image/png', 'image/jpg', 'application/pdf'];
    if (!validTypes.includes(selectedFile.type)) {
      setErrors(prev => ({ ...prev, file: 'Only JPEG, PNG, and PDF files are allowed' }));
      return;
    }
    
    setFile(selectedFile);
    setErrors(prev => ({ ...prev, file: null }));
    
    // Create preview for images
    if (selectedFile.type.startsWith('image/')) {
      const reader = new FileReader();
      reader.onloadend = () => {
        setFilePreview(reader.result);
      };
      reader.readAsDataURL(selectedFile);
    } else {
      setFilePreview(null);
    }
  };
  
  const handleRemoveFile = () => {
    setFile(null);
    setFilePreview(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.docType) {
      newErrors.docType = 'Document type is required';
    }
    
    if (!formData.tenantId) {
      newErrors.tenantId = 'Tenant is required';
    }
    
    if (!file) {
      newErrors.file = 'Document file is required';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      toast({
        title: 'Form error',
        description: 'Please fill in all required fields correctly',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    try {
      const documentData = {
        docType: formData.docType,
        description: formData.description,
      };
      
      await documentService.uploadDocument(formData.tenantId, documentData, file);
      
      toast({
        title: 'Success',
        description: 'Document uploaded successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate('/admin/documents');
    } catch (error) {
      console.error('Error uploading document:', error);
      toast({
        title: 'Upload failed',
        description: error.message || 'Failed to upload document',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  return (
    <AdminLayout>
      <Container maxW="container.md" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/documents">Documents</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Upload Document</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading as="h1" size="lg" mb={6}>Upload New Document</Heading>
        
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        <Box bg="white" p={6} borderRadius="lg" shadow="md">
          <form onSubmit={handleSubmit}>
            <VStack spacing={4} align="stretch">
              <FormControl isRequired isInvalid={errors.docType}>
                <FormLabel>Document Type</FormLabel>
                <Select
                  name="docType"
                  placeholder="Select document type"
                  value={formData.docType}
                  onChange={handleChange}
                >
                  {documentTypes.map(type => (
                    <option key={type.id} value={type.code}>
                      {type.name || type.code.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase())}
                    </option>
                  ))}
                </Select>
                <FormErrorMessage>{errors.docType}</FormErrorMessage>
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.tenantId}>
                <FormLabel>Tenant</FormLabel>
                <Select
                  name="tenantId"
                  placeholder="Select tenant"
                  value={formData.tenantId}
                  onChange={handleChange}
                >
                  {tenants.map(tenant => (
                    <option key={tenant.id} value={tenant.id}>
                      {tenant.name} ({tenant.email})
                    </option>
                  ))}
                </Select>
                <FormErrorMessage>{errors.tenantId}</FormErrorMessage>
              </FormControl>
              
              <FormControl>
                <FormLabel>Description</FormLabel>
                <Input
                  name="description"
                  placeholder="Brief description of the document"
                  value={formData.description}
                  onChange={handleChange}
                />
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.file}>
                <FormLabel>Upload Document</FormLabel>
                {file ? (
                  <Flex 
                    align="center" 
                    p={4} 
                    border="1px dashed" 
                    borderColor="gray.200" 
                    borderRadius="md"
                  >
                    {filePreview ? (
                      <Image 
                        src={filePreview} 
                        alt="Document preview" 
                        boxSize="100px" 
                        objectFit="cover"
                        borderRadius="md"
                        mr={4}
                      />
                    ) : (
                      <Box 
                        bg="gray.100" 
                        p={4} 
                        borderRadius="md" 
                        mr={4}
                      >
                        <FiFile size="2em" />
                      </Box>
                    )}
                    <Box flex="1">
                      <Text fontWeight="medium">{file.name}</Text>
                      <Text fontSize="sm" color="gray.500">
                        {(file.size / (1024 * 1024)).toFixed(2)} MB
                      </Text>
                    </Box>
                    <IconButton
                      aria-label="Remove file"
                      icon={<FiX />}
                      onClick={handleRemoveFile}
                      variant="ghost"
                    />
                  </Flex>
                ) : (
                  <Flex
                    direction="column"
                    align="center"
                    justify="center"
                    p={6}
                    border="2px dashed"
                    borderColor="gray.200"
                    borderRadius="md"
                    bg="gray.50"
                    cursor="pointer"
                    onClick={() => fileInputRef.current.click()}
                  >
                    <FiUpload size="2em" color="gray" />
                    <Text mt={2}>Click to upload or drag & drop</Text>
                    <Text fontSize="xs" color="gray.500" mt={1}>
                      JPG, PNG or PDF (max 5MB)
                    </Text>
                  </Flex>
                )}
                <Input
                  type="file"
                  ref={fileInputRef}
                  hidden
                  accept=".jpg,.jpeg,.png,.pdf"
                  onChange={handleFileChange}
                />
                <FormErrorMessage>{errors.file}</FormErrorMessage>
              </FormControl>
              
              <Flex justify="flex-end" mt={4}>
                <Button
                  leftIcon={<FiArrowLeft />}
                  variant="ghost"
                  mr={4}
                  onClick={() => navigate('/admin/documents')}
                >
                  Cancel
                </Button>
                <Button
                  colorScheme="blue"
                  type="submit"
                  isLoading={isSubmitting}
                  loadingText="Uploading..."
                >
                  Upload Document
                </Button>
              </Flex>
            </VStack>
          </form>
        </Box>
      </Container>
    </AdminLayout>
  );
};

export default DocumentUpload;
