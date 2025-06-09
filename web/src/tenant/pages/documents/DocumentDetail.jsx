import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box, Container, Heading, Text, VStack, HStack, Badge, 
  Button, Flex, Image, Spinner, Alert, AlertIcon, Divider,
  useColorModeValue, Icon, Link
} from '@chakra-ui/react';
import { 
  FaArrowLeft, FaCheckCircle, FaTimesCircle, FaClock, 
  FaFileAlt, FaFilePdf, FaFileImage, FaDownload, FaUpload
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import documentService from '../../services/documentService';
import { formatDate } from '../../utils/dateUtils';

const DocumentDetail = () => {
  const { documentId } = useParams();
  const navigate = useNavigate();
  
  const [document, setDocument] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  // Move ALL useColorModeValue hooks to the top level of the component
  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const notesBgColor = useColorModeValue('gray.50', 'gray.700'); // For the notes background
  
  useEffect(() => {
    fetchDocument();
  }, [documentId]);
  
  const fetchDocument = async () => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await documentService.getDocument(documentId);
      setDocument(response.document);
    } catch (err) {
      console.error('Failed to fetch document:', err);
      setError(err.message || 'Failed to load document details');
    } finally {
      setLoading(false);
    }
  };
  
  // Get file icon based on file type
  const getFileIcon = () => {
    if (!document) return FaFileAlt;
    
    const fileType = document.file_type?.toLowerCase() || '';
    
    if (fileType.includes('pdf')) {
      return FaFilePdf;
    } else if (fileType.includes('image') || fileType.includes('jpg') || fileType.includes('png')) {
      return FaFileImage;
    } else {
      return FaFileAlt;
    }
  };
  
  // Get status badge properties
  const getStatusBadge = () => {
    if (!document) return { colorScheme: 'gray', icon: FaFileAlt, text: 'Unknown' };
    
    switch(document.status) {
      case 'approved':
        return { colorScheme: 'green', icon: FaCheckCircle, text: 'Approved' };
      case 'rejected':
        return { colorScheme: 'red', icon: FaTimesCircle, text: 'Rejected' };
      case 'pending':
      default:
        return { colorScheme: 'yellow', icon: FaClock, text: 'Pending Review' };
    }
  };
  
  const FileIcon = getFileIcon();
  const statusInfo = getStatusBadge();
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <VStack spacing={8} align="center">
            <Spinner size="xl" thickness="4px" color="brand.500" />
            <Text>Loading document details...</Text>
          </VStack>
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
          onClick={() => navigate('/tenant/documents')}
        >
          Back to Documents
        </Button>
        
        {error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : (
          <VStack spacing={6} align="stretch">
            <Box bg={bgColor} p={6} borderRadius="lg" borderWidth="1px" borderColor={borderColor}>
              <Flex 
                direction={{ base: 'column', md: 'row' }}
                justify="space-between"
                align={{ base: 'flex-start', md: 'center' }}
                mb={4}
              >
                <Heading size="lg">
                  {document.doc_type?.name || 'Document'}
                </Heading>
                
                <Badge 
                  colorScheme={statusInfo.colorScheme} 
                  fontSize="md" 
                  px={3} 
                  py={1} 
                  borderRadius="md"
                  mt={{ base: 2, md: 0 }}
                >
                  <Flex align="center">
                    <Icon as={statusInfo.icon} mr={2} />
                    {statusInfo.text}
                  </Flex>
                </Badge>
              </Flex>
              
              <Divider mb={4} />
              
              <VStack spacing={4} align="stretch">
                <HStack>
                  <Text fontWeight="bold" width="150px">File Name:</Text>
                  <Text>{document.file_name || 'N/A'}</Text>
                </HStack>
                
                <HStack>
                  <Text fontWeight="bold" width="150px">Uploaded On:</Text>
                  <Text>{formatDate(document.uploaded_at)}</Text>
                </HStack>
                
                {document.status === 'approved' && document.approved_at && (
                  <HStack>
                    <Text fontWeight="bold" width="150px">Approved On:</Text>
                    <Text>{formatDate(document.approved_at)}</Text>
                  </HStack>
                )}
                
                {document.notes && (
                  <Box>
                    <Text fontWeight="bold" mb={1}>Notes:</Text>
                    {/* Use the pre-defined notesBgColor variable here instead of calling useColorModeValue again */}
                    <Box p={3} bg={notesBgColor} borderRadius="md">
                      {document.notes}
                    </Box>
                  </Box>
                )}
              </VStack>
              
              <Divider my={4} />
              
              <Box>
                <Text fontWeight="bold" mb={3}>Document Preview:</Text>
                
                {document.is_image ? (
                  <Image 
                    src={document.file_url} 
                    alt={document.file_name}
                    maxH="600px"
                    mx="auto"
                    borderRadius="md"
                    border="1px"
                    borderColor={borderColor}
                  />
                ) : (
                  <Flex 
                    direction="column" 
                    align="center" 
                    justify="center"
                    py={10}
                    bg={notesBgColor}
                    borderRadius="md"
                  >
                    <Icon as={FileIcon} boxSize="80px" color="brand.500" />
                    <Text mt={4}>{document.file_name}</Text>
                    <Text fontSize="sm" color="gray.500" mt={1}>
                      {document.file_type}
                    </Text>
                  </Flex>
                )}
              </Box>
              
              <HStack justify="flex-end" mt={6}>
                {document.file_url && (
                  <Button
                    as={Link}
                    href={document.file_url}
                    target="_blank"
                    leftIcon={<FaDownload />}
                    colorScheme="brand"
                  >
                    Download Document
                  </Button>
                )}
                
                {document.status === 'rejected' && (
                  <Button
                    leftIcon={<FaUpload />}
                    onClick={() => navigate('/tenant/documents', { state: { reupload: document.doc_type_id } })}
                  >
                    Re-upload Document
                  </Button>
                )}
              </HStack>
            </Box>
          </VStack>
        )}
      </Container>
    </TenantLayout>
  );
};

export default DocumentDetail;
