import React, { useState, useEffect } from 'react';
import {
  Box, Container, Heading, Text, SimpleGrid, VStack, HStack, 
  Button, Badge, Divider, Tabs, TabList, Tab, TabPanels, TabPanel,
  useColorModeValue, Spinner, Alert, AlertIcon, useToast,
  Modal, ModalOverlay, ModalContent, ModalHeader, ModalFooter, 
  ModalBody, ModalCloseButton, FormControl, FormLabel, Input,
  FormHelperText, Select
} from '@chakra-ui/react';
import { FaUpload, FaFileAlt, FaCheckCircle, FaTimesCircle, FaClock } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import documentService from '../../services/documentService';
import { useTenantAuth } from '../../context/tenantAuthContext';
import DocumentCard from '../../components/document/DocumentCard';
import PolicyAgreement from '../../components/document/PolicyAgreement';

const DocumentsPage = () => {
  const { tenant } = useTenantAuth();
  const [documents, setDocuments] = useState([]);
  const [policies, setPolicies] = useState([]);
  const [docTypes, setDocTypes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [isUploading, setIsUploading] = useState(false);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const toast = useToast();
  
  // Upload modal state
  const [isUploadModalOpen, setIsUploadModalOpen] = useState(false);
  const [uploadFile, setUploadFile] = useState(null);
  const [uploadDocType, setUploadDocType] = useState('');
  const [uploadDescription, setUploadDescription] = useState('');
  
  // Colors for UI
  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  useEffect(() => {
    fetchData();
  }, [tenant?.id]);
  
  const fetchData = async () => {
    if (!tenant?.id) return;
    
    setLoading(true);
    setError(null);
    
    try {
      // Fetch tenant documents
      const docsResponse = await documentService.getTenantDocuments(tenant.id);
      setDocuments(docsResponse.documents || []);
      
      // Fetch document types
      const typesResponse = await documentService.getDocumentTypes();
      setDocTypes(typesResponse.types || []);
      
      // Fetch policies that need to be signed
      const policiesResponse = await documentService.getPolicies();
      setPolicies(policiesResponse.policies || []);
      
    } catch (err) {
      console.error('Failed to fetch document data:', err);
      setError('Failed to load document information. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  // Handle file selection for upload
  const handleFileChange = (e) => {
    if (e.target.files && e.target.files[0]) {
      setUploadFile(e.target.files[0]);
    }
  };
  
  // Handle document upload
  const handleUploadDocument = async () => {
    if (!uploadFile || !uploadDocType) {
      toast({
        title: 'Required Fields Missing',
        description: 'Please select a file and document type',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
      return;
    }
    
    try {
      setIsUploading(true);
      const formData = new FormData();
      formData.append('file', uploadFile);
      formData.append('doc_type_id', uploadDocType);
      formData.append('tenant_id', tenant.id);
      if (uploadDescription) formData.append('description', uploadDescription);
      
      const response = await documentService.uploadDocument(formData);
      
      toast({
        title: 'Upload Successful',
        description: 'Your document has been uploaded and is pending review',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      // Update documents list
      setDocuments([...documents, response.document]);
      
      // Close the modal and reset form
      setIsUploadModalOpen(false);
      setUploadFile(null);
      setUploadDocType('');
      setUploadDescription('');
      
    } catch (err) {
      toast({
        title: 'Upload Failed',
        description: err.message || 'Failed to upload document',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    } finally {
      setIsUploading(false);
    }
  };
  
  // Handle policy agreement
  const handlePolicyAgreement = async (policyId, agreed) => {
    try {
      await documentService.signPolicy(tenant.id, policyId, agreed);
      
      // Update the policies list
      const updatedPolicies = policies.map(policy => 
        policy.id === policyId ? { ...policy, signed: agreed } : policy
      );
      setPolicies(updatedPolicies);
      
      toast({
        title: 'Policy Agreement Updated',
        description: agreed ? 'You have agreed to the policy' : 'You have declined the policy',
        status: agreed ? 'success' : 'info',
        duration: 5000,
        isClosable: true
      });
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message || 'Failed to update policy agreement',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    }
  };
  
  // Get filtered documents based on status
  const getFilteredDocuments = (status) => {
    if (!status) return documents;
    return documents.filter(doc => doc.status === status);
  };
  
  // Get status badge properties
  const getStatusBadge = (status) => {
    switch(status) {
      case 'approved':
        return { colorScheme: 'green', icon: FaCheckCircle, text: 'Approved' };
      case 'rejected':
        return { colorScheme: 'red', icon: FaTimesCircle, text: 'Rejected' };
      case 'pending':
      default:
        return { colorScheme: 'yellow', icon: FaClock, text: 'Pending Review' };
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <VStack spacing={8} align="center">
            <Spinner size="xl" thickness="4px" color="brand.500" />
            <Text>Loading document information...</Text>
          </VStack>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <VStack spacing={8} align="stretch">
          <Box>
            <Heading size="xl">My Documents</Heading>
            <Text mt={2} color="gray.600">
              Upload required documents and review their status
            </Text>
          </Box>
          
          {error && (
            <Alert status="error" borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
          )}
          
          {/* Policy Agreements Section */}
          {policies.length > 0 && (
            <Box bg={bgColor} p={6} borderRadius="lg" borderWidth="1px" borderColor={borderColor}>
              <Heading size="md" mb={4}>Policy Agreements</Heading>
              <Divider mb={4} />
              
              <VStack spacing={4} align="stretch">
                {policies.map(policy => (
                  <PolicyAgreement 
                    key={policy.id}
                    policy={policy} 
                    onAgree={() => handlePolicyAgreement(policy.id, true)}
                    onDecline={() => handlePolicyAgreement(policy.id, false)}
                  />
                ))}
              </VStack>
            </Box>
          )}
          
          {/* Documents Management Section */}
          <Box bg={bgColor} p={6} borderRadius="lg" borderWidth="1px" borderColor={borderColor}>
            <HStack justify="space-between" mb={4}>
              <Heading size="md">Required Documents</Heading>
              <Button 
                leftIcon={<FaUpload />} 
                colorScheme="brand" 
                onClick={() => setIsUploadModalOpen(true)}
              >
                Upload Document
              </Button>
            </HStack>
            <Divider mb={4} />
            
            <Tabs index={tabIndex} onChange={setTabIndex} colorScheme="brand" variant="enclosed">
              <TabList>
                <Tab>All Documents</Tab>
                <Tab>Pending</Tab>
                <Tab>Approved</Tab>
                <Tab>Rejected</Tab>
              </TabList>
              
              <TabPanels>
                <TabPanel p={0} pt={4}>
                  <DocumentList documents={documents} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <DocumentList documents={getFilteredDocuments('pending')} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <DocumentList documents={getFilteredDocuments('approved')} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <DocumentList documents={getFilteredDocuments('rejected')} />
                </TabPanel>
              </TabPanels>
            </Tabs>
          </Box>
        </VStack>
      </Container>
      
      {/* Document Upload Modal */}
      <Modal isOpen={isUploadModalOpen} onClose={() => setIsUploadModalOpen(false)}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Upload Document</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>Document Type</FormLabel>
                <Select 
                  placeholder="Select document type"
                  value={uploadDocType}
                  onChange={(e) => setUploadDocType(e.target.value)}
                >
                  {docTypes.map(type => (
                    <option key={type.id} value={type.id}>
                      {type.name}
                    </option>
                  ))}
                </Select>
              </FormControl>
              
              <FormControl isRequired>
                <FormLabel>Document File</FormLabel>
                <Input
                  type="file"
                  accept=".pdf,.jpg,.jpeg,.png"
                  onChange={handleFileChange}
                  py={1}
                />
                <FormHelperText>
                  Accepted formats: PDF, JPG, PNG (max 5MB)
                </FormHelperText>
              </FormControl>
              
              <FormControl>
                <FormLabel>Additional Information</FormLabel>
                <Input
                  placeholder="Any notes about this document"
                  value={uploadDescription}
                  onChange={(e) => setUploadDescription(e.target.value)}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={() => setIsUploadModalOpen(false)}>
              Cancel
            </Button>
            <Button 
              colorScheme="brand" 
              leftIcon={<FaUpload />}
              onClick={handleUploadDocument}
              isLoading={isUploading}
              loadingText="Uploading..."
            >
              Upload
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

// Helper component to display document list
const DocumentList = ({ documents }) => {
  if (!documents || documents.length === 0) {
    return (
      <Alert status="info" borderRadius="md">
        <AlertIcon />
        No documents found
      </Alert>
    );
  }
  
  return (
    <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
      {documents.map(document => (
        <DocumentCard 
          key={document.doc_id} 
          document={document} 
        />
      ))}
    </SimpleGrid>
  );
};

export default DocumentsPage;
