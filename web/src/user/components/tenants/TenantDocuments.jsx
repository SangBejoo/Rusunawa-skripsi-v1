import React, { useState } from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
  Text,
  Stack,
  Image,
  Badge,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea,
  Select,
  useDisclosure,
  useToast,
  SimpleGrid,
  Alert,
  AlertIcon,
  Spinner,
  IconButton,
  useColorModeValue,
} from '@chakra-ui/react';
import { FiEye, FiCheck, FiX, FiDownload } from 'react-icons/fi';

/**
 * TenantDocuments component to display and manage tenant documents
 * @param {Object} props Component props
 * @param {Array} props.documents List of tenant documents
 * @param {Function} props.onApprove Function to approve a document
 * @param {Function} props.onReject Function to reject a document
 * @param {Function} props.onView Function to view a document (optional)
 * @param {boolean} props.isLoading Whether documents are loading
 */
const TenantDocuments = ({ 
  documents = [], 
  onApprove, 
  onReject, 
  onView, 
  isLoading = false 
}) => {
  const [selectedDoc, setSelectedDoc] = useState(null);
  const [reviewComment, setReviewComment] = useState('');
  const [reviewStatus, setReviewStatus] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const viewerDisclosure = useDisclosure();
  const toast = useToast();
  
  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  
  // Handle document review submission
  const handleReviewSubmit = async () => {
    if (!reviewStatus) {
      toast({
        title: "Status required",
        description: "Please select an approval status",
        status: "error",
        duration: 3000,
      });
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      if (reviewStatus === 'approved' && onApprove) {
        await onApprove(selectedDoc.id, reviewComment);
      } else if (reviewStatus === 'rejected' && onReject) {
        await onReject(selectedDoc.id, reviewComment);
      }
      
      toast({
        title: `Document ${reviewStatus}`,
        description: `The document has been ${reviewStatus} successfully.`,
        status: "success",
        duration: 3000,
      });
      
      onClose();
      // Reset the form
      setReviewComment('');
      setReviewStatus('');
    } catch (error) {
      toast({
        title: "Error",
        description: error.message || "Failed to process document review",
        status: "error",
        duration: 3000,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  // Open document review modal
  const openReviewModal = (document) => {
    setSelectedDoc(document);
    setReviewComment('');
    setReviewStatus('');
    onOpen();
  };
  
  // Open document viewer modal
  const openViewer = (document) => {
    setSelectedDoc(document);
    if (onView) {
      onView(document);
    }
    viewerDisclosure.onOpen();
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status?.toLowerCase()) {
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'pending': return 'yellow';
      default: return 'gray';
    }
  };
  
  // Get document type display name
  const getDocumentTypeName = (docType) => {
    switch (docType) {
      case 'ktp': return 'ID Card (KTP)';
      case 'surat_perjanjian': return 'Agreement Letter';
      default: return docType?.replace(/_/g, ' ').replace(/\b\w/g, l => l.toUpperCase()) || 'Unknown';
    }
  };
  
  if (isLoading) {
    return (
      <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor} textAlign="center">
        <Spinner size="xl" my={8} color="blue.500" />
        <Text>Loading documents...</Text>
      </Box>
    );
  }
  
  if (!documents || documents.length === 0) {
    return (
      <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor}>
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          No documents have been uploaded by this tenant yet.
        </Alert>
      </Box>
    );
  }
  
  return (
    <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor}>
      <Heading size="md" mb={4}>Tenant Documents</Heading>
      
      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={4}>
        {documents.map(doc => (
          <Box 
            key={doc.id} 
            borderWidth="1px" 
            borderRadius="lg" 
            overflow="hidden" 
            bg={bgColor}
            borderColor={borderColor}
          >
            {doc.isImage && doc.thumbnailUrl ? (
              <Image 
                src={doc.thumbnailUrl || doc.fileUrl} 
                alt={doc.fileName}
                objectFit="cover"
                h="150px"
                w="100%"
              />
            ) : (
              <Flex 
                h="100px" 
                bg="gray.100" 
                color="gray.500" 
                align="center" 
                justify="center"
                fontSize="sm"
              >
                {doc.fileType || 'Document'}
              </Flex>
            )}
            
            <Stack p={4} spacing={2}>
              <Flex justify="space-between" align="center">
                <Text fontWeight="semibold" isTruncated>
                  {getDocumentTypeName(doc.docType)}
                </Text>
                <Badge colorScheme={getStatusColor(doc.status)}>
                  {doc.status}
                </Badge>
              </Flex>
              
              <Text fontSize="sm" color="gray.500" isTruncated>
                {doc.fileName || `Uploaded: ${new Date(doc.uploadedAt).toLocaleDateString()}`}
              </Text>
              
              <Flex justify="space-between" mt={2}>
                <IconButton
                  icon={<FiEye />}
                  size="sm"
                  aria-label="View document"
                  onClick={() => openViewer(doc)}
                />
                
                {doc.status === 'pending' && (
                  <ButtonGroup size="sm" variant="outline">
                    <IconButton
                      icon={<FiCheck />}
                      colorScheme="green"
                      aria-label="Approve"
                      onClick={() => openReviewModal(doc)}
                    />
                    <IconButton
                      icon={<FiX />}
                      colorScheme="red"
                      aria-label="Reject"
                      onClick={() => openReviewModal(doc)}
                    />
                  </ButtonGroup>
                )}
                
                {doc.status !== 'pending' && (
                  <IconButton
                    icon={<FiDownload />}
                    size="sm"
                    variant="outline"
                    colorScheme="blue"
                    aria-label="Download"
                    as="a"
                    href={doc.fileUrl}
                    download={doc.fileName}
                    target="_blank"
                  />
                )}
              </Flex>
            </Stack>
          </Box>
        ))}
      </SimpleGrid>
      
      {/* Document Review Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Review Document</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedDoc && (
              <Stack spacing={4}>
                <Text fontWeight="bold">
                  {getDocumentTypeName(selectedDoc.docType)}
                </Text>
                
                <FormControl isRequired>
                  <FormLabel>Status</FormLabel>
                  <Select 
                    placeholder="Select status"
                    value={reviewStatus}
                    onChange={(e) => setReviewStatus(e.target.value)}
                  >
                    <option value="approved">Approve</option>
                    <option value="rejected">Reject</option>
                  </Select>
                </FormControl>
                
                <FormControl>
                  <FormLabel>Comments</FormLabel>
                  <Textarea 
                    placeholder="Add comments (optional)"
                    value={reviewComment}
                    onChange={(e) => setReviewComment(e.target.value)}
                  />
                </FormControl>
              </Stack>
            )}
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme={reviewStatus === 'approved' ? 'green' : 'red'} 
              onClick={handleReviewSubmit}
              isLoading={isSubmitting}
            >
              Submit
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Document Viewer Modal */}
      <Modal 
        isOpen={viewerDisclosure.isOpen} 
        onClose={viewerDisclosure.onClose}
        size="xl"
      >
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {selectedDoc && getDocumentTypeName(selectedDoc.docType)}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedDoc && selectedDoc.isImage ? (
              <Image 
                src={selectedDoc.fileUrl} 
                alt={selectedDoc.fileName}
                maxH="70vh"
                mx="auto"
              />
            ) : (
              <Box p={10} textAlign="center">
                <Text>This document cannot be previewed directly.</Text>
                <Button 
                  as="a"
                  href={selectedDoc?.fileUrl}
                  target="_blank"
                  download={selectedDoc?.fileName}
                  leftIcon={<FiDownload />}
                  mt={4}
                  colorScheme="blue"
                >
                  Download Document
                </Button>
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button onClick={viewerDisclosure.onClose}>Close</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Box>
  );
};

// ButtonGroup component for document actions
const ButtonGroup = ({ children, ...props }) => {
  return (
    <Flex {...props}>
      {React.Children.map(children, (child, index) => (
        <Box ml={index > 0 ? 1 : 0}>
          {child}
        </Box>
      ))}
    </Flex>
  );
};

export default TenantDocuments;
