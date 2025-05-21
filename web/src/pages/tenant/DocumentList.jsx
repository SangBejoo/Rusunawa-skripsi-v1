import React, { useEffect, useState } from 'react';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Flex,
  Select,
  Spinner,
  Icon,
  Alert,
  AlertIcon,
  Link,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  useToast,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { FiFilter, FiEye, FiDownload, FiRefreshCw, FiMoreVertical, FiUpload, FiFile, FiFileText } from 'react-icons/fi';
import { useTenantAuth } from '../../utils/tenantAuthContext';
import documentService from '../../services/documentService';
import { Image } from '@chakra-ui/react';

const DocumentList = () => {
  const { currentTenant } = useTenantAuth();
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState('');
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [error, setError] = useState(null);
  const [selectedDocument, setSelectedDocument] = useState(null);
  const [isLoadingPreview, setIsLoadingPreview] = useState(false);
  const [isDirectViewOpen, setIsDirectViewOpen] = useState(false);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();
  
  const fetchDocuments = async () => {
    if (!currentTenant?.id) return;
    
    setLoading(true);
    setError(null);
    try {
      const response = await documentService.getDocuments(currentTenant.id, filter, page, 10);
      
      if (response && response.documents) {
        setDocuments(response.documents);
        setTotalCount(response.total_count);
      }
    } catch (err) {
      console.error("Failed to fetch documents:", err);
      setError("Failed to load documents. Please try again.");
    } finally {
      setLoading(false);
    }
  };
  
  useEffect(() => {
    if (currentTenant?.id) {
      fetchDocuments();
    }
  }, [currentTenant, page, filter]);
  
  const getStatusBadge = (status) => {
    switch (status.toLowerCase()) {
      case 'approved':
        return <Badge colorScheme="green">Approved</Badge>;
      case 'rejected':
        return <Badge colorScheme="red">Rejected</Badge>;
      case 'pending':
      default:
        return <Badge colorScheme="yellow">Pending</Badge>;
    }
  };
  
  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleDateString();
  };
  
  const handleDocumentView = async (document) => {
    try {
      setSelectedDocument(document); // Set initial document data
      setIsLoadingPreview(true);
      onOpen();
      
      console.log('Fetching details for document:', document.id);
      
      // Fetch the complete document with content
      const response = await documentService.getDocumentById(document.id);
      console.log('Document response received:', response);
      
      if (response && response.document) {
        setSelectedDocument(response.document);
      } else {
        toast({
          title: "Warning",
          description: "Could not load complete document details",
          status: "warning",
          duration: 5000,
          isClosable: true,
        });
      }
    } catch (error) {
      console.error("Error fetching document details:", error);
      toast({
        title: "Error",
        description: "Failed to load document details: " + (error.message || 'Unknown error'),
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsLoadingPreview(false);
    }
  };
  
  // Add this helper function for detecting image content from base64 data
  const detectImageType = (content) => {
    // Check for common image signatures in the first few bytes
    if (!content || content.length < 5) return null;
    
    // Convert first few characters to check signature
    const signature = content.substring(0, 10);
    
    if (signature.startsWith('/9j/')) {
      return 'image/jpeg';
    } else if (signature.startsWith('iVBORw0K')) {
      return 'image/png';
    } else if (signature.startsWith('R0lGOD')) {
      return 'image/gif';
    } else if (signature.startsWith('UklGR')) {
      return 'image/webp';
    } else if (signature.startsWith('JVBERi0')) {
      return 'application/pdf';
    }
    
    return null;
  };
  
  return (
    <Container maxW="container.xl">
      <Box mb={6}>
        <Flex justifyContent="space-between" alignItems="center" mb={4}>
          <Box>
            <Heading as="h1" size="lg">My Documents</Heading>
            <Text color="gray.500">View and manage your uploaded documents</Text>
          </Box>
          <Button
            as={RouterLink}
            to="/tenant/upload"
            colorScheme="orange"
            leftIcon={<FiUpload />}
          >
            Upload New Document
          </Button>
        </Flex>
      </Box>
      
      <Flex mb={5} justifyContent="space-between" alignItems="center">
        <Flex alignItems="center">
          <Icon as={FiFilter} mr={2} />
          <Select
            placeholder="Filter by status"
            maxW="200px"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
          >
            <option value="">All documents</option>
            <option value="pending">Pending</option>
            <option value="approved">Approved</option>
            <option value="rejected">Rejected</option>
          </Select>
        </Flex>
        
        <Button
          leftIcon={<FiRefreshCw />}
          variant="outline"
          onClick={fetchDocuments}
        >
          Refresh
        </Button>
      </Flex>
      
      {error && (
        <Alert status="error" mb={5}>
          <AlertIcon />
          {error}
        </Alert>
      )}
      
      {loading ? (
        <Flex justifyContent="center" alignItems="center" height="200px">
          <Spinner size="xl" color="orange.500" />
        </Flex>
      ) : (
        <>
          {documents.length === 0 ? (
            <Box textAlign="center" py={10} px={6}>
              <Heading as="h2" size="lg">
                No Documents Found
              </Heading>
              <Text mt={4} mb={6} color="gray.500">
                {filter 
                  ? `You don't have any ${filter} documents yet.` 
                  : "You haven't uploaded any documents yet."}
              </Text>
              <Button
                as={RouterLink}
                to="/tenant/upload"
                colorScheme="orange"
                leftIcon={<FiUpload />}
              >
                Upload Your First Document
              </Button>
            </Box>
          ) : (
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>Document Name</Th>
                    <Th>Type</Th>
                    <Th>Uploaded On</Th>
                    <Th>Status</Th>
                    <Th width="150px">Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {documents.map((doc) => (
                    <Tr key={doc.id}>
                      <Td>{doc.fileName || doc.file_name || "N/A"}</Td>
                      <Td>
                        <Badge colorScheme="blue">
                          {doc.documentType || doc.document_type || "N/A"}
                        </Badge>
                      </Td>
                      <Td>
                        {(doc.createdAt || doc.created_at) ? formatDate(doc.createdAt || doc.created_at) : "N/A"}
                      </Td>
                      <Td>{getStatusBadge(doc.status || 'pending')}</Td>
                      <Td>
                        <Menu>
                          <MenuButton
                            as={IconButton}
                            icon={<FiMoreVertical />}
                            variant="ghost"
                            size="sm"
                          />
                          <MenuList>
                            <MenuItem 
                              icon={<FiEye />} 
                              onClick={() => handleDocumentView(doc)}
                            >
                              View Details
                            </MenuItem>
                            {(doc.status === 'approved') && (
                              <MenuItem icon={<FiDownload />}>
                                Download
                              </MenuItem>
                            )}
                          </MenuList>
                        </Menu>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
          )}
        </>
      )}
      
      {/* Document Details Modal */}
      <Modal isOpen={isOpen} onClose={onClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Document Details</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedDocument && (
              <Box>
                <Flex justify="space-between" align="center" mb={4}>
                  <Heading size="md">{selectedDocument.file_name}</Heading>
                  {getStatusBadge(selectedDocument.status)}
                </Flex>
                
                {/* Document Preview */}
                <Box mb={5} borderWidth="1px" borderRadius="lg" overflow="hidden">
                  {isLoadingPreview ? (
                    <Flex justify="center" align="center" height="200px">
                      <Spinner size="xl" color="orange.500" />
                    </Flex>
                  ) : selectedDocument.content ? (
                    <Box p={2} bg="gray.50" borderRadius="md">
                      {/* Debug info for development */}
                      <Text fontSize="xs" color="gray.500" mb={2}>
                        File type: {selectedDocument.file_type || 'Unknown'} | 
                        Content length: {selectedDocument.content ? selectedDocument.content.length : 0} bytes
                      </Text>

                      {(() => {
                        // Try to detect file type if it's unknown
                        const fileType = selectedDocument.file_type || detectImageType(selectedDocument.content);
                        
                        if (fileType && fileType.startsWith('image/')) {
                          return (
                            <Box textAlign="center">
                              <Image 
                                src={`data:${fileType};base64,${selectedDocument.content}`}
                                alt={selectedDocument.file_name || 'Document preview'}
                                maxHeight="400px"
                                mx="auto"
                                onError={(e) => {
                                  console.error("Image loading failed");
                                  e.target.style.display = 'none';
                                  toast({
                                    title: "Preview Error",
                                    description: "Could not load image preview",
                                    status: "error",
                                    duration: 3000,
                                    isClosable: true,
                                  });
                                }}
                              />
                            </Box>
                          );
                        } else if (fileType === 'application/pdf') {
                          return (
                            <Box textAlign="center" py={6}>
                              <Icon as={FiFileText} boxSize={12} color="red.500" />
                              <Text mt={2}>PDF document</Text>
                              <Link 
                                href={`data:application/pdf;base64,${selectedDocument.content}`} 
                                target="_blank"
                                color="blue.500"
                                download={selectedDocument.file_name || 'document.pdf'}
                              >
                                Open PDF
                              </Link>
                            </Box>
                          );
                        } else {
                          // Try to show as image regardless of file type if content exists
                          return (
                            <>
                              <Box textAlign="center" py={3}>
                                <Icon as={FiFile} boxSize={12} color="blue.500" />
                                <Text mt={2}>{selectedDocument.file_type || 'Unknown file type'}</Text>
                              </Box>
                              <Box textAlign="center" py={3} mt={3} borderTop="1px solid" borderColor="gray.200">
                                <Text fontSize="sm" fontWeight="medium" mb={2}>Attempting image preview:</Text>
                                <Image 
                                  src={`data:image/jpeg;base64,${selectedDocument.content}`}
                                  alt={selectedDocument.file_name || 'Document preview'}
                                  maxHeight="400px"
                                  mx="auto"
                                  onError={(e) => {
                                    e.target.style.display = 'none';
                                    console.log("JPEG attempt failed, trying PNG...");
                                    
                                    // Try as PNG if JPEG fails
                                    const pngImg = document.createElement('img');
                                    pngImg.src = `data:image/png;base64,${selectedDocument.content}`;
                                    pngImg.alt = selectedDocument.file_name || 'Document preview';
                                    pngImg.style.maxHeight = '400px';
                                    pngImg.style.margin = '0 auto';
                                    pngImg.style.display = 'block';
                                    
                                    // Replace the failed image if the PNG loads
                                    pngImg.onload = () => {
                                      e.target.parentNode.appendChild(pngImg);
                                    };
                                  }}
                                />
                              </Box>
                            </>
                          );
                        }
                      })()}
                    </Box>
                  ) : (
                    <Box textAlign="center" py={6}>
                      <Icon as={FiFile} boxSize={12} color="gray.400" />
                      <Text mt={2}>No preview available</Text>
                      <Text fontSize="sm" color="gray.500" mt={1}>
                        The document content could not be loaded
                      </Text>
                    </Box>
                  )}
                </Box>
                
                <Text fontWeight="bold" mb={1}>Document Type:</Text>
                <Text mb={3}>{selectedDocument.document_type || 'Not specified'}</Text>
                
                <Text fontWeight="bold" mb={1}>Uploaded On:</Text>
                <Text mb={3}>{selectedDocument.created_at ? formatDate(selectedDocument.created_at) : 'Unknown'}</Text>
                
                <Text fontWeight="bold" mb={1}>Last Updated:</Text>
                <Text mb={3}>{selectedDocument.updated_at ? formatDate(selectedDocument.updated_at) : 'Unknown'}</Text>
                
                {selectedDocument.notes && (
                  <>
                    <Text fontWeight="bold" mb={1}>Notes:</Text>
                    <Text mb={3}>{selectedDocument.notes}</Text>
                  </>
                )}
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Close
            </Button>
            {selectedDocument && selectedDocument.status === 'approved' && selectedDocument.content && (
              <Button 
                colorScheme="blue" 
                leftIcon={<FiDownload />}
                as="a"
                href={selectedDocument.content && selectedDocument.file_type 
                  ? `data:${selectedDocument.file_type || 'application/octet-stream'};base64,${selectedDocument.content}`
                  : '#'}
                download={selectedDocument.file_name || 'document'}
              >
                Download
              </Button>
            )}
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Add Direct View Modal */}
      <Modal isOpen={isDirectViewOpen} onClose={() => setIsDirectViewOpen(false)} size="xl" isCentered>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Document Direct View</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedDocument && selectedDocument.content && (
              <Box overflowX="auto" textAlign="center">
                {(() => {
                  // Try multiple image formats since file type is unknown
                  const formats = ['image/jpeg', 'image/png', 'image/gif'];
                  return (
                    <>
                      {formats.map((format, index) => (
                        <Box key={index} mb={4} display={index > 0 ? 'none' : 'block'} 
                          className="image-attempt">
                          <Image
                            src={`data:${format};base64,${selectedDocument.content}`}
                            alt={`${selectedDocument.file_name || 'Document'} (${format})`}
                            maxW="100%"
                            onLoad={(e) => {
                              // Hide all other attempts if this one succeeds
                              document.querySelectorAll('.image-attempt').forEach(el => {
                                el.style.display = 'none';
                              });
                              e.target.parentNode.style.display = 'block';
                            }}
                            onError={(e) => {
                              e.target.parentNode.style.display = 'none';
                              // Show next attempt
                              if (index < formats.length - 1) {
                                const nextAttempt = document.querySelectorAll('.image-attempt')[index + 1];
                                if (nextAttempt) nextAttempt.style.display = 'block';
                              }
                            }}
                          />
                        </Box>
                      ))}
                    </>
                  );
                })()}
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button colorScheme="blue" onClick={() => setIsDirectViewOpen(false)}>
              Close
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Container>
  );
};

export default DocumentList;
