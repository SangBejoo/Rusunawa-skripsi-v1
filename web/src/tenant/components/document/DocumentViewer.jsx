import React, { useState } from 'react';
import {
  Box,
  VStack,
  Heading,
  Text,
  Image,
  Button,
  HStack,
  Spinner,
  useColorModeValue,
  Badge,
  Link,
  Flex,
  Alert,
  AlertIcon,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalCloseButton,
  ModalBody,
  ModalFooter,
  useDisclosure,
  IconButton,
  Divider,
} from '@chakra-ui/react';
import { FaDownload, FaEye, FaFileAlt, FaFilePdf, FaTrash, FaUpload } from 'react-icons/fa';
import { MdFullscreen } from 'react-icons/md';
import { formatDate } from '../../utils/dateUtils';

/**
 * Component to view document details and preview
 */
const DocumentViewer = ({ document, onDelete, onReplace }) => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const { isOpen, onOpen, onClose } = useDisclosure();
  
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const textColor = useColorModeValue('gray.700', 'gray.200');
  
  // Get status display properties
  const getStatusDisplay = () => {
    switch (document?.status) {
      case 'approved':
        return { color: 'green', text: 'Approved' };
      case 'rejected':
        return { color: 'red', text: 'Rejected' };
      case 'pending':
        return { color: 'yellow', text: 'Pending Review' };
      default:
        return { color: 'gray', text: 'Unknown' };
    }
  };
  
  const statusDisplay = getStatusDisplay();
  
  // Handle document deletion
  const handleDelete = async () => {
    setLoading(true);
    setError(null);
    
    try {
      if (onDelete) {
        await onDelete(document?.docId);
      }
    } catch (err) {
      console.error('Error deleting document:', err);
      setError('Failed to delete document. Please try again.');
    } finally {
      setLoading(false);
    }
  };
  
  // Handle document replacement
  const handleReplace = () => {
    if (onReplace) {
      onReplace(document?.docId);
    }
  };
  
  // Handle document download
  const handleDownload = () => {
    if (document?.fileUrl) {
      window.open(document.fileUrl, '_blank');
    }
  };
  
  // Determine if document is an image that can be previewed
  const isViewable = document?.isImage || document?.fileType?.includes('image') || false;
  
  // Function to render preview based on file type
  const renderPreview = () => {
    if (loading) {
      return <Spinner size="xl" />;
    }
    
    if (error) {
      return (
        <Alert status="error">
          <AlertIcon />
          {error}
        </Alert>
      );
    }
    
    if (isViewable && document?.fileUrl) {
      return (
        <Box 
          position="relative" 
          width="100%" 
          height={{ base: "250px", md: "350px" }}
          borderRadius="md"
          overflow="hidden"
          borderWidth={1}
          borderColor={borderColor}
          bg="gray.50"
        >
          <Image
            src={document.fileUrl}
            alt={document.fileName || 'Document preview'}
            objectFit="contain"
            width="100%"
            height="100%"
            fallback={<Spinner />}
          />
          
          {/* Fullscreen button */}
          <IconButton 
            icon={<MdFullscreen />}
            position="absolute"
            top={2}
            right={2}
            colorScheme="brand"
            onClick={onOpen}
            aria-label="View fullscreen"
            size="sm"
          />
        </Box>
      );
    }
    
    // Non-image document preview
    return (
      <Flex
        width="100%"
        height={{ base: "200px", md: "300px" }}
        borderRadius="md"
        borderWidth={1}
        borderColor={borderColor}
        bg="gray.50"
        justifyContent="center"
        alignItems="center"
        direction="column"
      >
        <Box fontSize="5xl" mb={4}>
          {document?.fileType?.includes('pdf') ? <FaFilePdf color="#D14836" /> : <FaFileAlt color="#2B6CB0" />}
        </Box>
        <Text fontWeight="medium">{document?.fileName || 'Document'}</Text>
        
        {document?.fileUrl && (
          <Button
            mt={4}
            leftIcon={<FaEye />}
            onClick={() => window.open(document.fileUrl, '_blank')}
            size="sm"
            colorScheme="blue"
          >
            Open Document
          </Button>
        )}
      </Flex>
    );
  };
  
  if (!document) {
    return (
      <Box p={6} textAlign="center">
        <Text>No document selected.</Text>
      </Box>
    );
  }
  
  return (
    <>
      <Box bg={cardBg} p={6} borderRadius="lg" boxShadow="sm" width="100%">
        <VStack spacing={6} align="stretch">
          <Flex justifyContent="space-between" alignItems="center" flexWrap="wrap" gap={2}>
            <Heading size="md">{document.docTypeName || 'Document'}</Heading>
            <Badge colorScheme={statusDisplay.color} px={2} py={1} borderRadius="full">
              {statusDisplay.text}
            </Badge>
          </Flex>
          
          <Divider />
          
          <Box>
            <Text fontSize="sm" color="gray.500" mb={1}>
              File Name
            </Text>
            <Text fontWeight="medium">{document.fileName || 'No file name'}</Text>
          </Box>
          
          <HStack>
            <Box flex="1">
              <Text fontSize="sm" color="gray.500" mb={1}>
                Uploaded
              </Text>
              <Text>{formatDate(document.uploadedAt || document.createdAt)}</Text>
            </Box>
            
            {document.status === 'approved' && document.approvedAt && (
              <Box flex="1">
                <Text fontSize="sm" color="gray.500" mb={1}>
                  Approved
                </Text>
                <Text>{formatDate(document.approvedAt)}</Text>
              </Box>
            )}
          </HStack>
          
          {document.status === 'rejected' && document.notes && (
            <Alert status="error" variant="left-accent" borderRadius="md">
              <AlertIcon />
              <Box>
                <Text fontWeight="bold">Rejection Reason:</Text>
                <Text>{document.notes}</Text>
              </Box>
            </Alert>
          )}
          
          {/* Document Preview */}
          {renderPreview()}
          
          {/* Actions */}
          <HStack spacing={4} justify="space-between">
            <Button 
              leftIcon={<FaDownload />}
              variant="outline" 
              size="sm"
              onClick={handleDownload}
              isDisabled={!document.fileUrl}
            >
              Download
            </Button>
            
            <HStack>
              {document.status === 'rejected' && (
                <Button 
                  leftIcon={<FaUpload />}
                  colorScheme="brand" 
                  size="sm"
                  onClick={handleReplace}
                >
                  Replace
                </Button>
              )}
              
              <Button 
                leftIcon={<FaTrash />}
                colorScheme="red" 
                variant="ghost" 
                size="sm"
                onClick={handleDelete}
                isLoading={loading}
              >
                Delete
              </Button>
            </HStack>
          </HStack>
        </VStack>
      </Box>
      
      {/* Fullscreen modal */}
      <Modal isOpen={isOpen} onClose={onClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>{document.docTypeName || 'Document'}</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {isViewable && document?.fileUrl ? (
              <Image
                src={document.fileUrl}
                alt={document.fileName || 'Document preview'}
                objectFit="contain"
                width="100%"
              />
            ) : (
              <Box textAlign="center" p={6}>
                <Text>Preview not available for this document type.</Text>
                {document?.fileUrl && (
                  <Link href={document.fileUrl} isExternal color="brand.500" mt={2} display="inline-block">
                    Open document in new tab
                  </Link>
                )}
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button onClick={onClose}>Close</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </>
  );
};

export default DocumentViewer;
