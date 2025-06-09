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
  Link,
} from '@chakra-ui/react';
import { FiEye, FiCheck, FiX, FiDownload } from 'react-icons/fi';
import documentService from '../../services/documentService';
import { sendDocumentApprovalNotification } from '../../utils/notificationHelper';

/**
 * TenantDocuments component to display and manage tenant documents
 * @param {Object} props Component props
 * @param {Array} props.documents List of tenant documents
 * @param {Function} props.onApprove Function to approve a document
 * @param {Function} props.onReject Function to reject a document
 * @param {Function} props.onView Function to view a document (optional)
 * @param {boolean} props.isLoading Whether documents are loading
 * @param {Function} props.refreshDocuments Function to refresh documents list
 */
const TenantDocuments = ({ 
  documents = [], 
  onApprove, 
  onReject, 
  onView, 
  isLoading = false,
  refreshDocuments,
  tenantId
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
      let response;
      if (reviewStatus === 'approved') {
        response = await documentService.approveDocument(selectedDoc.id, reviewComment);
        
        // Send notification if we have tenant ID
        if (selectedDoc.tenantId) {
          await sendDocumentApprovalNotification(
            selectedDoc.id, 
            selectedDoc.tenantId, 
            true
          );
        }
      } else if (reviewStatus === 'rejected') {
        if (!reviewComment.trim()) {
          toast({
            title: "Reason required",
            description: "Please provide a reason for rejection",
            status: "error",
            duration: 3000,
          });
          setIsSubmitting(false);
          return;
        }
        response = await documentService.rejectDocument(selectedDoc.id, reviewComment);
        
        // Send notification if we have tenant ID
        if (selectedDoc.tenantId) {
          await sendDocumentApprovalNotification(
            selectedDoc.id, 
            selectedDoc.tenantId, 
            false
          );
        }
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
      
      // Refresh documents list
      if (refreshDocuments) {
        refreshDocuments();
      }
      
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
  
  // Handle document download
  const handleDownload = async (document) => {
    try {
      const blob = await documentService.downloadDocument(document.id);
      
      // Create download link and click it
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = document.fileName || `document-${document.id}`;
      document.body.appendChild(link);
      link.click();
      
      // Cleanup
      window.URL.revokeObjectURL(url);
      document.body.removeChild(link);
    } catch (error) {
      toast({
        title: "Download failed",
        description: error.message || "Failed to download document",
        status: "error",
        duration: 3000,
      });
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
      case 'pas_foto': return 'Passport Photo';
      case 'ijazah': return 'Diploma/Certificate';
      case 'surat_keterangan': return 'Reference Letter';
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
  
  return (
    <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor}>
      <Flex justify="space-between" align="center" mb={4}>
        <Heading size="md">Tenant Documents</Heading>
        {tenantId && (
          <Button 
            size="sm" 
            colorScheme="blue"
            onClick={() => {
              // Navigate to upload document page or open upload modal
              // This would be implemented based on your application flow
            }}
          >
            Upload New Document
          </Button>
        )}
      </Flex>
      
      {(!documents || documents.length === 0) ? (
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          No documents have been uploaded by this tenant yet.
        </Alert>
      ) : (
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
                  {doc.fileName || `Uploaded: ${new Date(doc.uploadedAt || doc.createdAt).toLocaleDateString()}`}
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
                      onClick={() => handleDownload(doc)}
                    />
                  )}
                </Flex>
              </Stack>
            </Box>
          ))}
        </SimpleGrid>
      )}
      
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
                
                <FormControl isRequired={reviewStatus === 'rejected'}>
                  <FormLabel>
                    {reviewStatus === 'rejected' ? 'Reason for rejection' : 'Comments'}
                  </FormLabel>
                  <Textarea 
                    placeholder={reviewStatus === 'rejected' 
                      ? "Please provide a reason for rejection (required)" 
                      : "Add comments (optional)"}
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
              isDisabled={reviewStatus === 'rejected' && !reviewComment.trim()}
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
            ) : selectedDoc ? (
              <Box p={10} textAlign="center">
                <Text mb={4}>This document cannot be previewed directly.</Text>
                <Button 
                  onClick={() => handleDownload(selectedDoc)}
                  leftIcon={<FiDownload />}
                  colorScheme="blue"
                >
                  Download Document
                </Button>
              </Box>
            ) : null}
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
