import React, { useState } from 'react';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  Heading,
  Input,
  Stack,
  Text,
  useColorModeValue,
  FormErrorMessage,
  useToast,
  Select,
  Textarea,
  Card,
  CardBody,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Icon,
  Flex,
} from '@chakra-ui/react';
import { FiUpload, FiFile } from 'react-icons/fi';
import { useTenantAuth } from '../../utils/tenantAuthContext';
import documentService from '../../services/documentService';

const DocumentUpload = () => {
  const cardBg = useColorModeValue('white', 'gray.700');
  const dragBoxBg = useColorModeValue('gray.50', 'gray.700');
  
  const { currentTenant } = useTenantAuth();
  const [file, setFile] = useState(null);
  const [documentType, setDocumentType] = useState('');
  const [description, setDescription] = useState('');
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});
  const [uploadSuccess, setUploadSuccess] = useState(false);
  const toast = useToast();
  
  const validateForm = () => {
    const newErrors = {};
    let isValid = true;
    
    if (!file) {
      newErrors.file = 'Please select a file to upload';
      isValid = false;
    } else {
      // Check file size (max 2MB instead of 5MB to prevent payload issues)
      if (file.size > 2 * 1024 * 1024) {
        newErrors.file = 'File size must be less than 2MB';
        isValid = false;
      }
      
      // Check file type
      const validTypes = ['image/jpeg', 'image/png', 'application/pdf'];
      if (!validTypes.includes(file.type)) {
        newErrors.file = 'Only JPG, PNG, and PDF files are allowed';
        isValid = false;
      }
    }
    
    if (!documentType) {
      newErrors.documentType = 'Document type is required';
      isValid = false;
    }
    
    setErrors(newErrors);
    return isValid;
  };
  
  const handleFileChange = (e) => {
    if (e.target.files.length > 0) {
      setFile(e.target.files[0]);
      setErrors({ ...errors, file: null });
    }
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setLoading(true);
    try {
      const documentData = {
        documentType,
        file,
        description
      };
      
      const response = await documentService.uploadDocument(currentTenant.id, documentData);
      
      setUploadSuccess(true);
      setFile(null);
      setDocumentType('');
      setDescription('');
      
      toast({
        title: "Upload Successful",
        description: "Your document has been uploaded and is pending review",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
    } catch (err) {
      console.error("Upload error details:", err);
      const message = err.message || 'Failed to upload document. Please try again.';
      
      toast({
        title: "Upload Failed",
        description: message,
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };
  
  return (
    <Container maxW="container.md">
      <Box mb={8}>
        <Heading as="h1" size="lg">Upload Document</Heading>
        <Text color="gray.500">Upload documents for verification and approval</Text>
      </Box>
      
      {uploadSuccess && (
        <Alert
          status="success"
          variant="subtle"
          flexDirection="column"
          alignItems="center"
          justifyContent="center"
          textAlign="center"
          borderRadius="md"
          mb={6}
          p={6}
        >
          <AlertIcon boxSize="40px" mr={0} />
          <AlertTitle mt={4} mb={1} fontSize="lg">
            Document Uploaded Successfully!
          </AlertTitle>
          <AlertDescription maxWidth="md">
            Your document has been uploaded and is pending review.
            You can check its status in the document list.
          </AlertDescription>
          <Button 
            onClick={() => setUploadSuccess(false)} 
            mt={4} 
            colorScheme="green"
          >
            Upload Another Document
          </Button>
        </Alert>
      )}
      
      {!uploadSuccess && (
        <Card bg={cardBg} shadow="md" borderRadius="lg">
          <CardBody>
            <form onSubmit={handleSubmit}>
              <Stack spacing={6}>
                <FormControl isInvalid={!!errors.documentType}>
                  <FormLabel>Document Type</FormLabel>
                  <Select
                    placeholder="Select document type"
                    value={documentType}
                    onChange={(e) => setDocumentType(e.target.value)}
                  >
                    <option value="approval">Approval Document</option>
                    <option value="identity">Identity Document</option>
                    <option value="residence">Proof of Residence</option>
                    <option value="income">Proof of Income</option>
                    <option value="other">Other</option>
                  </Select>
                  <FormErrorMessage>{errors.documentType}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={!!errors.file}>
                  <FormLabel>Upload File</FormLabel>
                  <Box
                    border="2px dashed"
                    borderColor={errors.file ? "red.300" : "gray.300"}
                    borderRadius="md"
                    p={6}
                    textAlign="center"
                    bg={dragBoxBg}
                    cursor="pointer"
                    _hover={{
                      borderColor: "orange.300"
                    }}
                    onClick={() => document.getElementById('file-upload').click()}
                  >
                    <Input
                      id="file-upload"
                      type="file"
                      accept=".jpg,.jpeg,.png,.pdf"
                      onChange={handleFileChange}
                      display="none"
                    />
                    {file ? (
                      <Flex align="center" justify="center" direction="column">
                        <Icon as={FiFile} w={8} h={8} color="orange.500" mb={2} />
                        <Text fontWeight="medium">{file.name}</Text>
                        <Text color="gray.500" fontSize="sm">
                          {(file.size / 1024 / 1024).toFixed(2)} MB
                        </Text>
                      </Flex>
                    ) : (
                      <Flex align="center" justify="center" direction="column">
                        <Icon as={FiUpload} w={8} h={8} color="gray.400" mb={2} />
                        <Text fontWeight="medium">Click to upload file</Text>
                        <Text color="gray.500" fontSize="sm">
                          JPG, PNG, or PDF (max 2MB)
                        </Text>
                      </Flex>
                    )}
                  </Box>
                  <FormErrorMessage>{errors.file}</FormErrorMessage>
                </FormControl>
                
                <FormControl>
                  <FormLabel>Description (Optional)</FormLabel>
                  <Textarea
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    placeholder="Add any additional information about this document"
                    rows={4}
                  />
                </FormControl>
                
                <Button
                  type="submit"
                  colorScheme="orange"
                  size="lg"
                  isLoading={loading}
                  loadingText="Uploading..."
                  leftIcon={<FiUpload />}
                >
                  Upload Document
                </Button>
              </Stack>
            </form>
          </CardBody>
        </Card>
      )}
    </Container>
  );
};

export default DocumentUpload;
