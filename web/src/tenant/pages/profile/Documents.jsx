import React, { useState, useEffect } from 'react';
import { Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  Button,
  VStack,
  HStack,
  Card,
  CardBody,
  CardHeader,
  Icon,
  Spinner,
  SimpleGrid,
  Badge,
  Flex,
  useColorModeValue,
  Image,
  Alert,
  AlertIcon,
  useToast,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  useDisclosure
} from '@chakra-ui/react';
import { 
  FaFileAlt, 
  FaIdCard, 
  FaFileContract, 
  FaUpload,
  FaEye,
  FaTrash,
  FaPlus
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import documentService from '../../services/documentService';

const Documents = () => {
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedDocument, setSelectedDocument] = useState(null);
  const [deleting, setDeleting] = useState(false);
  
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const deleteModal = useDisclosure();
  
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  // Fetch documents on load
  useEffect(() => {
    const fetchDocuments = async () => {
      try {
        setLoading(true);
        const response = await documentService.getTenantDocuments();
        setDocuments(response.documents || []);
      } catch (err) {
        console.error('Error fetching documents:', err);
        setError(err.message || 'Failed to load documents');
      } finally {
        setLoading(false);
      }
    };
    
    fetchDocuments();
  }, []);
  
  // Get document icon based on type
  const getDocumentIcon = (docType) => {
    switch (docType?.toLowerCase()) {
      case 'ktp':
        return FaIdCard;
      case 'surat_perjanjian':
        return FaFileContract;
      default:
        return FaFileAlt;
    }
  };
  
  // Get document status badge
  const getStatusBadge = (status) => {
    let color;
    
    switch (status?.toLowerCase()) {
      case 'approved':
        color = 'green';
        break;
      case 'rejected':
        color = 'red';
        break;
      case 'pending':
      default:
        color = 'yellow';
        break;
    }
    
    return (
      <Badge colorScheme={color}>
        {status || 'Pending'}
      </Badge>
    );
  };
  
  // View document
  const handleViewDocument = async (document) => {
    try {
      setSelectedDocument(document);
      onOpen();
    } catch (err) {
      console.error('Error viewing document:', err);
      toast({
        title: 'Error',
        description: 'Failed to load document preview',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  // Delete document
  const handleDeleteDocument = async () => {
    if (!selectedDocument) return;
    
    try {
      setDeleting(true);
      
      await documentService.deleteDocument(selectedDocument.doc_id);
      
      setDocuments(prev => prev.filter(doc => doc.doc_id !== selectedDocument.doc_id));
      
      toast({
        title: 'Document Deleted',
        description: 'The document has been successfully removed',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      deleteModal.onClose();
    } catch (err) {
      console.error('Error deleting document:', err);
      toast({
        title: 'Error',
        description: err.message || 'Failed to delete document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setDeleting(false);
    }
  };
  
  // Open delete confirmation modal
  const confirmDelete = (document) => {
    setSelectedDocument(document);
    deleteModal.onOpen();
  };

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <HStack justify="space-between" mb={6}>
          <Heading size="xl" display="flex" alignItems="center">
            <Icon as={FaFileAlt} mr={3} color="brand.500" />
            My Documents
          </Heading>
          
          <Button
            as={RouterLink}
            to="/tenant/documents/upload"
            leftIcon={<FaPlus />}
            colorScheme="brand"
          >
            Upload New Document
          </Button>
        </HStack>
        
        {loading ? (
          <Flex justify="center" py={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" mb={6} borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : documents.length === 0 ? (
          <Card bg={cardBg} borderColor={borderColor} borderWidth="1px">
            <CardBody textAlign="center" py={10}>
              <Icon as={FaFileAlt} boxSize={12} color="gray.400" mb={4} />
              <Heading size="md" mb={2}>No Documents Uploaded</Heading>
              <Text mb={6}>
                You haven't uploaded any documents yet. Upload your documents to complete your profile.
              </Text>
              <Button
                as={RouterLink}
                to="/tenant/documents/upload"
                colorScheme="brand"
                leftIcon={<FaUpload />}
              >
                Upload Document
              </Button>
            </CardBody>
          </Card>
        ) : (
          <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
            {documents.map(document => (
              <Card key={document.doc_id} bg={cardBg} borderColor={borderColor} borderWidth="1px">
                <CardHeader pb={0}>
                  <Flex justify="space-between" align="flex-start">
                    <Icon 
                      as={getDocumentIcon(document.doc_type)} 
                      boxSize={8} 
                      color="brand.500" 
                    />
                    {getStatusBadge(document.status)}
                  </Flex>
                </CardHeader>
                
                <CardBody pt={3}>
                  <Text fontWeight="bold" fontSize="lg">
                    {document.doc_type === 'ktp' ? 'Identity Card (KTP)' : 
                     document.doc_type === 'surat_perjanjian' ? 'Tenant Agreement' : 
                     document.file_name || 'Document'}
                  </Text>
                  
                  {document.file_name && (
                    <Text fontSize="sm" color="gray.500" mb={4}>
                      {document.file_name}
                    </Text>
                  )}
                  
                  {document.thumbnail_url && (
                    <Box
                      mt={2}
                      mb={4}
                      borderRadius="md"
                      overflow="hidden"
                      borderWidth="1px"
                      borderColor={borderColor}
                    >
                      <Image
                        src={document.thumbnail_url}
                        alt={document.doc_type || 'Document preview'}
                        width="100%"
                        height="120px"
                        objectFit="cover"
                      />
                    </Box>
                  )}
                  
                  <HStack spacing={4} mt={4}>
                    <Button
                      leftIcon={<FaEye />}
                      size="sm"
                      onClick={() => handleViewDocument(document)}
                      flex={1}
                    >
                      View
                    </Button>
                    <Button
                      leftIcon={<FaTrash />}
                      size="sm"
                      colorScheme="red"
                      variant="outline"
                      onClick={() => confirmDelete(document)}
                      flex={1}
                    >
                      Delete
                    </Button>
                  </HStack>
                </CardBody>
              </Card>
            ))}
          </SimpleGrid>
        )}
      </Container>
      
      {/* Document Preview Modal */}
      <Modal isOpen={isOpen} onClose={onClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {selectedDocument?.doc_type === 'ktp' ? 'Identity Card (KTP)' : 
             selectedDocument?.doc_type === 'surat_perjanjian' ? 'Tenant Agreement' : 
             selectedDocument?.file_name || 'Document'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedDocument?.file_url ? (
              <Image 
                src={selectedDocument.file_url} 
                alt={selectedDocument.doc_type || 'Document'} 
                width="100%" 
              />
            ) : (
              <Alert status="warning">
                <AlertIcon />
                Document preview not available
              </Alert>
            )}
          </ModalBody>
          <ModalFooter>
            <Button onClick={onClose}>Close</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Delete Confirmation Modal */}
      <Modal isOpen={deleteModal.isOpen} onClose={deleteModal.onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Delete Document</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Alert status="warning" borderRadius="md">
              <AlertIcon />
              Are you sure you want to delete this document? This action cannot be undone.
            </Alert>
          </ModalBody>
          <ModalFooter>
            <Button mr={3} onClick={deleteModal.onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme="red" 
              onClick={handleDeleteDocument}
              isLoading={deleting}
              loadingText="Deleting..."
            >
              Delete
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

export default Documents;
