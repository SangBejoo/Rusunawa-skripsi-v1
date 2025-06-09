import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
  Text,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  IconButton,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Image,
  InputGroup,
  InputLeftElement,
  Input,
  Select,
  HStack,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea,
  useDisclosure,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { 
  FiSearch, 
  FiMoreVertical, 
  FiEye, 
  FiCheck, 
  FiX, 
  FiDownload,
  FiUpload, 
  FiFilter
} from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import documentService from '../../services/documentService';
import { Pagination } from '../../components/common/Pagination';

const DocumentsList = () => {
  const [documents, setDocuments] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [selectedDocument, setSelectedDocument] = useState(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [documentTypes, setDocumentTypes] = useState([]);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [rejectionReason, setRejectionReason] = useState('');
  const [approvalComment, setApprovalComment] = useState('');
  
  const { 
    isOpen: isViewerOpen, 
    onOpen: onViewerOpen, 
    onClose: onViewerClose 
  } = useDisclosure();
  
  const { 
    isOpen: isApproveModalOpen, 
    onOpen: onApproveModalOpen, 
    onClose: onApproveModalClose 
  } = useDisclosure();
  
  const {
    isOpen: isRejectModalOpen,
    onOpen: onRejectModalOpen,
    onClose: onRejectModalClose
  } = useDisclosure();
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Fetch documents and document types
  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      try {
        // Fetch document types for filter options
        const typesResponse = await documentService.getDocumentTypes();
        setDocumentTypes(typesResponse.data || []);
        
        // Fetch documents with filters
        const params = {
          page: currentPage,
          limit: 10,
          status: statusFilter || undefined,
          type: typeFilter || undefined,
          search: searchText || undefined
        };
        
        const documentsResponse = await documentService.getAllDocuments(params);
        setDocuments(documentsResponse.data || []);
        setTotalPages(documentsResponse.metadata?.totalPages || 1);
        setError(null);
      } catch (error) {
        console.error('Error fetching documents data:', error);
        setError(error.message || 'Failed to load documents');
        toast({
          title: 'Error',
          description: 'Failed to load documents',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      } finally {
        setLoading(false);
      }
    };
    
    fetchData();
  }, [toast, currentPage, statusFilter, typeFilter, searchText]);
  
  const handleViewDocument = (document) => {
    setSelectedDocument(document);
    onViewerOpen();
  };
  
  const handleApproveDocument = async () => {
    if (!selectedDocument) return;
    
    setIsSubmitting(true);
    try {
      await documentService.approveDocument(selectedDocument.id, approvalComment);
      
      // Update documents list
      setDocuments(prevDocs => 
        prevDocs.map(doc => 
          doc.id === selectedDocument.id 
            ? { ...doc, status: 'approved' } 
            : doc
        )
      );
      
      toast({
        title: 'Document approved',
        description: 'Document has been approved successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      onApproveModalClose();
      setApprovalComment('');
    } catch (error) {
      console.error('Error approving document:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to approve document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  const handleRejectDocument = async () => {
    if (!selectedDocument || !rejectionReason.trim()) return;
    
    setIsSubmitting(true);
    try {
      await documentService.rejectDocument(selectedDocument.id, rejectionReason);
      
      // Update documents list
      setDocuments(prevDocs => 
        prevDocs.map(doc => 
          doc.id === selectedDocument.id 
            ? { ...doc, status: 'rejected' } 
            : doc
        )
      );
      
      toast({
        title: 'Document rejected',
        description: 'Document has been rejected',
        status: 'info',
        duration: 3000,
        isClosable: true,
      });
      
      onRejectModalClose();
      setRejectionReason('');
    } catch (error) {
      console.error('Error rejecting document:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to reject document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  const handleDownloadDocument = async (document) => {
    try {
      const blob = await documentService.downloadDocument(document.id);
      
      // Create download link and trigger download
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = document.fileName || `document-${document.id}.pdf`;
      document.body.appendChild(link);
      link.click();
      
      // Clean up
      window.URL.revokeObjectURL(url);
      document.body.removeChild(link);
      
      toast({
        title: 'Download started',
        description: 'Document is being downloaded',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Error downloading document:', error);
      toast({
        title: 'Download failed',
        description: error.message || 'Failed to download document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      default: return 'gray';
    }
  };
  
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
  
  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <Heading size="lg">Document Management</Heading>
          <Button 
            leftIcon={<FiUpload />}
            colorScheme="blue"
            onClick={() => navigate('/admin/documents/upload')}
          >
            Upload Document
          </Button>
        </Flex>
        
        {/* Filters */}
        <Flex
          direction={{ base: "column", md: "row" }}
          mb={6}
          gap={4}
          justify="space-between"
        >
          <InputGroup maxW={{ md: "320px" }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input
              placeholder="Search documents..."
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              bg="white"
            />
          </InputGroup>
          
          <HStack spacing={4}>
            <Select
              bg="white"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              placeholder="All Statuses"
              maxW="150px"
            >
              <option value="pending">Pending</option>
              <option value="approved">Approved</option>
              <option value="rejected">Rejected</option>
            </Select>
            
            <Select
              bg="white"
              value={typeFilter}
              onChange={(e) => setTypeFilter(e.target.value)}
              placeholder="All Types"
              maxW="180px"
            >
              {documentTypes.map(type => (
                <option key={type.id} value={type.code}>
                  {getDocumentTypeName(type.code)}
                </option>
              ))}
            </Select>
          </HStack>
        </Flex>
        
        {error && (
          <Alert status="error" mb={5}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        {/* Documents Table */}
        <Box
          bg="white"
          shadow="sm"
          borderRadius="lg"
          overflowX="auto"
        >
          <Table variant="simple">
            <Thead bg="gray.50">
              <Tr>
                <Th>ID</Th>
                <Th>Document Type</Th>
                <Th>Tenant</Th>
                <Th>File Name</Th>
                <Th>Status</Th>
                <Th>Uploaded</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={7} textAlign="center" py={4}>
                    <Spinner size="md" color="blue.500" />
                    <Text mt={2}>Loading documents...</Text>
                  </Td>
                </Tr>
              ) : documents.length > 0 ? (
                documents.map(doc => (
                  <Tr key={doc.id}>
                    <Td>#{doc.id}</Td>
                    <Td>{getDocumentTypeName(doc.docType)}</Td>
                    <Td>{doc.tenant?.name || 'N/A'}</Td>
                    <Td maxW="200px" isTruncated>{doc.fileName}</Td>
                    <Td>
                      <Badge colorScheme={getStatusColor(doc.status)}>
                        {doc.status.charAt(0).toUpperCase() + doc.status.slice(1)}
                      </Badge>
                    </Td>
                    <Td>{doc.uploadedAt ? format(new Date(doc.uploadedAt), 'MMM d, yyyy') : '-'}</Td>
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
                            onClick={() => handleViewDocument(doc)}
                          >
                            View Document
                          </MenuItem>
                          
                          <MenuItem 
                            icon={<FiDownload />} 
                            onClick={() => handleDownloadDocument(doc)}
                          >
                            Download
                          </MenuItem>
                          
                          {doc.status === 'pending' && (
                            <>
                              <MenuItem 
                                icon={<FiCheck />} 
                                color="green.500"
                                onClick={() => {
                                  setSelectedDocument(doc);
                                  onApproveModalOpen();
                                }}
                              >
                                Approve
                              </MenuItem>
                              
                              <MenuItem 
                                icon={<FiX />} 
                                color="red.500"
                                onClick={() => {
                                  setSelectedDocument(doc);
                                  onRejectModalOpen();
                                }}
                              >
                                Reject
                              </MenuItem>
                            </>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              ) : (
                <Tr>
                  <Td colSpan={7} textAlign="center" py={4}>
                    <Text>No documents found matching the filters.</Text>
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        {totalPages > 1 && (
          <Flex justify="center" mt={4}>
            <Pagination
              currentPage={currentPage}
              totalPages={totalPages}
              onPageChange={setCurrentPage}
            />
          </Flex>
        )}
        
        {/* Document Viewer Modal */}
        <Modal isOpen={isViewerOpen} onClose={onViewerClose} size="xl">
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>
              {selectedDocument && getDocumentTypeName(selectedDocument.docType)}
            </ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              {selectedDocument?.isImage ? (
                <Image
                  src={selectedDocument.fileUrl}
                  alt={selectedDocument.fileName}
                  maxHeight="70vh"
                  mx="auto"
                />
              ) : (
                <Box p={10} textAlign="center">
                  <Text mb={4}>
                    This document type cannot be previewed directly.
                  </Text>
                  <Button
                    leftIcon={<FiDownload />}
                    colorScheme="blue"
                    onClick={() => handleDownloadDocument(selectedDocument)}
                  >
                    Download Document
                  </Button>
                </Box>
              )}
            </ModalBody>
            <ModalFooter>
              <HStack spacing={4}>
                {selectedDocument?.status === 'pending' && (
                  <>
                    <Button
                      colorScheme="red"
                      onClick={() => {
                        onViewerClose();
                        onRejectModalOpen();
                      }}
                    >
                      Reject
                    </Button>
                    <Button
                      colorScheme="green"
                      onClick={() => {
                        onViewerClose();
                        onApproveModalOpen();
                      }}
                    >
                      Approve
                    </Button>
                  </>
                )}
                <Button onClick={onViewerClose}>Close</Button>
              </HStack>
            </ModalFooter>
          </ModalContent>
        </Modal>
        
        {/* Approval Modal */}
        <Modal isOpen={isApproveModalOpen} onClose={onApproveModalClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Approve Document</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              <Text mb={4}>Are you sure you want to approve this document?</Text>
              <FormControl>
                <FormLabel>Comments (Optional)</FormLabel>
                <Textarea
                  placeholder="Add any notes or comments"
                  value={approvalComment}
                  onChange={(e) => setApprovalComment(e.target.value)}
                />
              </FormControl>
            </ModalBody>
            <ModalFooter>
              <Button variant="ghost" mr={3} onClick={onApproveModalClose}>
                Cancel
              </Button>
              <Button
                colorScheme="green"
                onClick={handleApproveDocument}
                isLoading={isSubmitting}
              >
                Approve
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>
        
        {/* Rejection Modal */}
        <Modal isOpen={isRejectModalOpen} onClose={onRejectModalClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Reject Document</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              <Text mb={4}>Please provide a reason for rejecting this document:</Text>
              <FormControl isRequired>
                <FormLabel>Rejection Reason</FormLabel>
                <Textarea
                  placeholder="e.g., Document is unclear, Missing information, etc."
                  value={rejectionReason}
                  onChange={(e) => setRejectionReason(e.target.value)}
                />
              </FormControl>
            </ModalBody>
            <ModalFooter>
              <Button variant="ghost" mr={3} onClick={onRejectModalClose}>
                Cancel
              </Button>
              <Button
                colorScheme="red"
                onClick={handleRejectDocument}
                isLoading={isSubmitting}
                isDisabled={!rejectionReason.trim()}
              >
                Reject
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>
      </Box>
    </AdminLayout>
  );
};

export default DocumentsList;
