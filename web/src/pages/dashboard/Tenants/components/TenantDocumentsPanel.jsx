import React, { useState, useEffect } from 'react';
import {
  Box,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Text,
  Button,
  SimpleGrid,
  VStack,
  HStack,
  Badge,
  Flex,
  Spinner,
  Alert,
  AlertIcon,
  Image,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalCloseButton,
  ModalFooter,
  useDisclosure,
  useToast,
  useColorModeValue,
  Select,
  ButtonGroup,
  IconButton,
  Tooltip,
  Textarea,
  FormControl,
  FormLabel,
  Progress
} from '@chakra-ui/react';
import { ViewIcon, CheckIcon, CloseIcon, ChevronLeftIcon, ChevronRightIcon, AttachmentIcon } from '@chakra-ui/icons';
import documentService from '../../../../services/documentService';
import { formatDate } from '../../../../utils/formatters';
import { useAuth } from '../../../../utils/authContext';

const TenantDocumentsPanel = ({ tenantId }) => {
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedDocument, setSelectedDocument] = useState(null);
  const [documentContent, setDocumentContent] = useState(null);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(6);  // Default to 6 for a 2x3 grid on desktop
  const [totalCount, setTotalCount] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [documentTypeFilter, setDocumentTypeFilter] = useState('');
  const [adminNotes, setAdminNotes] = useState('');
    const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();
  const { user } = useAuth();
  
  // For upload modal
  const { 
    isOpen: isUploadOpen, 
    onOpen: onUploadOpen, 
    onClose: onUploadClose 
  } = useDisclosure();
  const [uploadFile, setUploadFile] = useState(null);
  const [uploadType, setUploadType] = useState('');
  const [uploadLoading, setUploadLoading] = useState(false);
  const [uploadProgress, setUploadProgress] = useState(0);
  const [filePreviewUrl, setFilePreviewUrl] = useState(null);
  
  const cardBg = useColorModeValue('white', 'gray.700');
    useEffect(() => {
    // Check if tenantId is valid before making API call
    if (!tenantId) {
      console.error('TenantDocumentsPanel: Invalid tenant ID', tenantId);
      setError('Cannot load documents: Invalid tenant ID');
      setLoading(false);
      return;
    }
    fetchDocuments();
  }, [tenantId, page, limit, documentTypeFilter]);
  
  const fetchDocuments = async () => {
    try {
      setLoading(true);
      console.log('Fetching documents for tenant ID:', tenantId);
      const response = await documentService.getTenantDocuments(tenantId, page, limit, documentTypeFilter);
      setDocuments(response.documents || []);
      setTotalCount(response.total_count || response.documents?.length || 0);
      setTotalPages(Math.ceil((response.total_count || response.documents?.length || 0) / limit));
      setError(null);
    } catch (error) {
      console.error('Failed to fetch documents:', error);
      setError('Failed to load tenant documents. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
    const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const handleLimitChange = (newLimit) => {
    setLimit(Number(newLimit));
    setPage(1); // Reset to first page when changing items per page
  };
  
  const handleFilterChange = (value) => {
    setDocumentTypeFilter(value);
    setPage(1); // Reset to first page when changing filter
  };
  
  const handleFileChange = (e) => {
    if (e.target.files && e.target.files.length > 0) {
      const file = e.target.files[0];
      
      // Basic validation for file size (5MB limit)
      if (file.size > 5 * 1024 * 1024) {
        toast({
          title: 'File too large',
          description: 'The maximum file size is 5MB. Please select a smaller file.',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      // Check file type
      const acceptedImageTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/jpg'];
      const acceptedDocTypes = ['application/pdf', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'];
      
      if (!acceptedImageTypes.includes(file.type) && !acceptedDocTypes.includes(file.type)) {
        toast({
          title: 'Unsupported file type',
          description: 'Please upload an image (JPG, PNG, GIF) or document (PDF, DOC, DOCX).',
          status: 'warning',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      setUploadFile(file);
      
      // Generate preview for image files
      if (acceptedImageTypes.includes(file.type)) {
        const reader = new FileReader();
        reader.onloadend = () => {
          setFilePreviewUrl(reader.result);
        };
        reader.readAsDataURL(file);
      } else {
        setFilePreviewUrl(null);
      }
    }
  };
  
  const handleUploadDocument = async () => {
    if (!uploadFile || !uploadType) {
      toast({
        title: 'Missing Information',
        description: 'Please select a file and document type.',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    try {
      setUploadLoading(true);
      setUploadProgress(0);
      
      const formData = new FormData();
      formData.append('file', uploadFile);
      formData.append('document_type', uploadType);
      
      // Upload document with progress tracking
      await documentService.uploadDocument(tenantId, formData, (progressEvent) => {
        const { loaded, total } = progressEvent;
        if (total > 0) {
          const percent = Math.round((loaded * 100) / total);
          setUploadProgress(percent);
        }
      });
      
      toast({
        title: 'Document Uploaded',
        description: 'The document has been successfully uploaded.',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      // Reset the form
      setUploadFile(null);
      setUploadType('');
      setFilePreviewUrl(null);
      onUploadClose();
      
      // Refresh documents list
      fetchDocuments();
    } catch (error) {
      console.error('Failed to upload document:', error);
      toast({
        title: 'Upload Failed',
        description: error.message || 'An error occurred while uploading the document.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setUploadLoading(false);
    }
  };
  const handleViewDocument = async (document) => {
    try {
      setSelectedDocument(document);
      setDocumentContent(null); // Reset content
      setAdminNotes(''); // Reset notes
      
      // Fetch document content if needed
      const detailResponse = await documentService.getDocument(document.id);
      
      if (detailResponse.document && detailResponse.document.content) {
        // For image documents
        if (document.file_type && document.file_type.startsWith('image/')) {
          try {
            setDocumentContent(detailResponse.document.content);
          } catch (imageError) {
            console.error('Error processing image content:', imageError);
            toast({
              title: 'Image Processing Error',
              description: 'The image could not be processed. It may be corrupted.',
              status: 'error',
              duration: 3000,
              isClosable: true,
            });
          }
        } else {
          // For other types, could implement different viewers
          setDocumentContent(null);
        }
      } else {
        toast({
          title: 'Document Content Not Available',
          description: 'The document content could not be retrieved.',
          status: 'info',
          duration: 3000,
          isClosable: true,
        });
      }
      
      onOpen();
    } catch (error) {
      console.error('Failed to load document content:', error);
      toast({
        title: 'Error',
        description: 'Failed to load document content. Please try again later.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  const handleUpdateStatus = async (documentId, status, notes = '') => {
    try {
      // Get admin ID from authenticated user
      const adminId = user?.id || user?.user_id;
      
      // Use a fallback ID for development environments if user ID is not available
      const effectiveAdminId = process.env.NODE_ENV === 'development' && !adminId ? '1' : adminId;
      
      if (!effectiveAdminId) {
        toast({
          title: 'Authentication Error',
          description: 'Admin ID not available. Please log out and log in again.',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      await documentService.reviewDocument(documentId, effectiveAdminId, status, notes);
      
      // Update document in the list
      setDocuments(documents.map(doc => 
        doc.id === documentId ? { ...doc, status: status, notes: notes } : doc
      ));
      
      toast({
        title: status === 'approved' ? 'Document Approved' : 'Document Rejected',
        status: status === 'approved' ? 'success' : 'info',
        duration: 3000,
        isClosable: true,
      });
      
      if (isOpen && selectedDocument && selectedDocument.id === documentId) {
        setSelectedDocument({ ...selectedDocument, status: status });
      }
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to update document status.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  if (loading) {
    return (
      <Box textAlign="center" py={6}>
        <Spinner size="xl" />
      </Box>
    );
  }
  
  if (error) {
    return (
      <Alert status="error" borderRadius="md">
        <AlertIcon />
        {error}
      </Alert>
    );
  }
  
  if (documents.length === 0) {
    return (
      <Box>
        <Flex justifyContent="space-between" alignItems="center" mb={4}>
          {documentTypeFilter && (
            <Select 
              value={documentTypeFilter}
              onChange={(e) => handleFilterChange(e.target.value)}
              maxW="250px"
            >
              <option value="">All documents</option>
              <option value="identity_card">KTP/ID Card</option>
              <option value="student_card">Kartu Mahasiswa</option>
              <option value="family_card">Kartu Keluarga</option>
              <option value="academic_proof">Bukti Akademik</option>
              <option value="payment_proof">Bukti Pembayaran</option>
              <option value="approval_letter">Surat Persetujuan</option>
              <option value="certificate">Sertifikat</option>
              <option value="photo">Foto</option>
              <option value="other">Dokumen Lainnya</option>
            </Select>
          )}
          
          <Button 
            colorScheme="brand" 
            size="sm"
            onClick={onUploadOpen}
            leftIcon={<AttachmentIcon />}
          >
            Upload Document
          </Button>
        </Flex>
        
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          {documentTypeFilter 
            ? `No ${documentService.getDocumentTypeLabel(documentTypeFilter)} documents found for this tenant.` 
            : 'No documents found for this tenant. You can upload a new document.'}
        </Alert>
        
        {/* Document Upload Modal */}
        <Modal isOpen={isUploadOpen} onClose={onUploadClose}>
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
                    value={uploadType}
                    onChange={(e) => setUploadType(e.target.value)}
                  >
                    <option value="identity_card">KTP/ID Card</option>
                    <option value="student_card">Kartu Mahasiswa</option>
                    <option value="family_card">Kartu Keluarga</option>
                    <option value="academic_proof">Bukti Akademik</option>
                    <option value="payment_proof">Bukti Pembayaran</option>
                    <option value="approval_letter">Surat Persetujuan</option>
                    <option value="certificate">Sertifikat</option>
                    <option value="photo">Foto</option>
                    <option value="other">Dokumen Lainnya</option>
                  </Select>
                </FormControl>
                
                <FormControl isRequired>
                  <FormLabel>Document File</FormLabel>
                  <Box
                    border="1px dashed"
                    borderColor="gray.300"
                    borderRadius="md"
                    p={4}
                    textAlign="center"
                  >
                    <input
                      type="file"
                      id="document-upload"
                      onChange={handleFileChange}
                      style={{ display: 'none' }}
                      accept="image/*,.pdf,.doc,.docx"
                    />
                    <Button
                      as="label"
                      htmlFor="document-upload"
                      colorScheme="blue"
                      variant="outline"
                      cursor="pointer"
                      leftIcon={<AttachmentIcon />}
                    >
                      Select File
                    </Button>
                    <Text mt={2} fontSize="sm">
                      {uploadFile ? uploadFile.name : 'No file selected'}
                    </Text>
                    {uploadFile && (
                      <Text fontSize="xs" color="gray.500">
                        Size: {(uploadFile.size / 1024).toFixed(2)} KB
                      </Text>
                    )}
                  </Box>
                </FormControl>
                
                {/* File preview */}
                {filePreviewUrl && (
                  <Box w="100%" borderWidth="1px" borderRadius="md" p={2}>
                    <Text fontSize="sm" fontWeight="medium" mb={2}>Preview:</Text>
                    <Image 
                      src={filePreviewUrl}
                      alt="Document preview"
                      maxH="200px"
                      objectFit="contain"
                      mx="auto"
                    />
                  </Box>
                )}
                
                {/* Upload progress */}
                {uploadLoading && (
                  <Box w="100%">
                    <Text fontSize="sm" mb={2}>
                      Uploading: {uploadProgress}%
                    </Text>
                    <Progress value={uploadProgress} size="sm" colorScheme="green" />
                  </Box>
                )}
              </VStack>
            </ModalBody>
            
            <ModalFooter>
              <Button variant="ghost" mr={3} onClick={onUploadClose}>
                Cancel
              </Button>
              <Button 
                colorScheme="brand" 
                onClick={handleUploadDocument}
                isLoading={uploadLoading}
                loadingText="Uploading..."
                isDisabled={!uploadFile || !uploadType}
              >
                Upload
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>
      </Box>
    );
  }
  return (
    <Box>
      {/* Document type filter */}
      <Flex justifyContent="space-between" alignItems="center" mb={4} flexWrap="wrap" gap={2}>
        <HStack>
          <Select 
            placeholder="Filter by document type" 
            value={documentTypeFilter}
            onChange={(e) => handleFilterChange(e.target.value)}
            maxW="250px"
          >
            <option value="">All documents</option>
            <option value="identity_card">KTP/ID Card</option>
            <option value="student_card">Kartu Mahasiswa</option>
            <option value="family_card">Kartu Keluarga</option>
            <option value="academic_proof">Bukti Akademik</option>
            <option value="payment_proof">Bukti Pembayaran</option>
            <option value="approval_letter">Surat Persetujuan</option>
            <option value="certificate">Sertifikat</option>
            <option value="photo">Foto</option>
            <option value="other">Dokumen Lainnya</option>
          </Select>
          
          <Select 
            placeholder="Documents per page" 
            value={limit}
            onChange={(e) => handleLimitChange(e.target.value)}
            maxW="150px"
          >
            <option value={3}>3</option>
            <option value={6}>6</option>
            <option value={9}>9</option>
            <option value={12}>12</option>
          </Select>
        </HStack>
        
        <Button 
          colorScheme="brand" 
          size="sm"
          onClick={onUploadOpen}
          leftIcon={<AttachmentIcon />}
        >
          Upload Document
        </Button>
      </Flex>
      
      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={4}>
        {documents.map(doc => (
          <Card key={doc.id} variant="outline" bg={cardBg} boxShadow="sm">
            <CardHeader pb={2}>
              <Heading size="sm" noOfLines={1} title={doc.file_name}>
                {documentService.getDocumentTypeLabel(doc.document_type)}
              </Heading>
              <Text fontSize="xs" color="gray.500">
                {doc.file_name}
              </Text>
            </CardHeader>
            
            <CardBody pt={0}>
              <VStack align="start" spacing={2}>
                <HStack justifyContent="space-between" width="100%">
                  <Badge colorScheme={documentService.getStatusColor(doc.status)}>
                    {doc.status.charAt(0).toUpperCase() + doc.status.slice(1)}
                  </Badge>
                  <Text fontSize="xs" color="gray.500">
                    {formatDate(doc.created_at)}
                  </Text>
                </HStack>
                
                <HStack mt={2} spacing={2}>
                  <Button 
                    size="sm" 
                    leftIcon={<ViewIcon />}
                    onClick={() => handleViewDocument(doc)}
                  >
                    View
                  </Button>
                  
                  {doc.status === 'pending' && (
                    <>
                      <Button 
                        size="sm" 
                        colorScheme="green" 
                        leftIcon={<CheckIcon />}
                        onClick={() => handleUpdateStatus(doc.id, 'approved')}
                      >
                        Approve
                      </Button>
                      <Button 
                        size="sm" 
                        colorScheme="red" 
                        leftIcon={<CloseIcon />}
                        onClick={() => handleUpdateStatus(doc.id, 'rejected')}
                      >
                        Reject
                      </Button>
                    </>
                  )}
                </HStack>
              </VStack>
            </CardBody>
          </Card>
        ))}      </SimpleGrid>
      
      {/* Pagination */}
      {documents.length > 0 && (
        <Flex justifyContent="center" mt={6}>
          <ButtonGroup variant="outline" spacing="2">
            <Tooltip label="Previous Page">
              <IconButton
                icon={<ChevronLeftIcon h={5} w={5} />}
                onClick={() => handlePageChange(page - 1)}
                isDisabled={page <= 1}
                aria-label="Previous Page"
              />
            </Tooltip>
            
            {totalPages <= 5 ? (
              // Show all pages if total pages are 5 or less
              [...Array(totalPages)].map((_, i) => (
                <Button
                  key={i}
                  onClick={() => handlePageChange(i + 1)}
                  colorScheme={page === i + 1 ? 'brand' : undefined}
                  variant={page === i + 1 ? 'solid' : 'outline'}
                >
                  {i + 1}
                </Button>
              ))
            ) : (
              // Show limited pages with ellipsis for large page counts
              <>
                <Button
                  onClick={() => handlePageChange(1)}
                  colorScheme={page === 1 ? 'brand' : undefined}
                  variant={page === 1 ? 'solid' : 'outline'}
                >
                  1
                </Button>
                
                {page > 3 && <Text>...</Text>}
                
                {page > 2 && (
                  <Button
                    onClick={() => handlePageChange(page - 1)}
                  >
                    {page - 1}
                  </Button>
                )}
                
                {page !== 1 && page !== totalPages && (
                  <Button
                    colorScheme="brand"
                  >
                    {page}
                  </Button>
                )}
                
                {page < totalPages - 1 && (
                  <Button
                    onClick={() => handlePageChange(page + 1)}
                  >
                    {page + 1}
                  </Button>
                )}
                
                {page < totalPages - 2 && <Text>...</Text>}
                
                <Button
                  onClick={() => handlePageChange(totalPages)}
                  colorScheme={page === totalPages ? 'brand' : undefined}
                  variant={page === totalPages ? 'solid' : 'outline'}
                >
                  {totalPages}
                </Button>
              </>
            )}
            
            <Tooltip label="Next Page">
              <IconButton
                icon={<ChevronRightIcon h={5} w={5} />}
                onClick={() => handlePageChange(page + 1)}
                isDisabled={page >= totalPages}
                aria-label="Next Page"
              />
            </Tooltip>
          </ButtonGroup>
        </Flex>
      )}
      
      {/* Document Viewer Modal */}
      <Modal isOpen={isOpen} onClose={onClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {selectedDocument && documentService.getDocumentTypeLabel(selectedDocument.document_type)}
            <Text fontSize="sm" fontWeight="normal" mt={1}>
              {selectedDocument?.file_name}
            </Text>
          </ModalHeader>
          <ModalCloseButton />
          
          <ModalBody>
            {selectedDocument && (
              <VStack spacing={4} align="start">
                <HStack>
                  <Text fontWeight="medium">Status:</Text>
                  <Badge colorScheme={documentService.getStatusColor(selectedDocument.status)}>
                    {selectedDocument.status.charAt(0).toUpperCase() + selectedDocument.status.slice(1)}
                  </Badge>
                </HStack>
                  <Box w="100%">
                  {documentContent && selectedDocument.file_type.startsWith('image/') ? (
                    <Box position="relative">
                      <Image 
                        src={`data:${selectedDocument.file_type};base64,${documentContent}`}
                        alt={selectedDocument.file_name}
                        w="100%"
                        objectFit="contain"
                        borderRadius="md"
                        fallback={
                          <Alert status="error" borderRadius="md">
                            <AlertIcon />
                            Image failed to load. The format may be unsupported.
                          </Alert>
                        }
                      />
                      <Text mt={2} fontSize="sm" color="gray.500" textAlign="center">
                        Document ID: {selectedDocument.id} • Type: {selectedDocument.file_type}
                      </Text>
                    </Box>
                  ) : (
                    <Alert status="info">
                      <AlertIcon />
                      {selectedDocument.file_type.startsWith('image/') 
                        ? 'Image content could not be loaded. Please try again later.'
                        : `Document preview not available for ${selectedDocument.file_type} files.`}
                    </Alert>
                  )}
                </Box>
                
                {selectedDocument.notes && (
                  <Box>
                    <Text fontWeight="medium">Notes:</Text>
                    <Text>{selectedDocument.notes}</Text>
                  </Box>
                )}
                  {selectedDocument.status === 'pending' && (
                  <VStack mt={4} spacing={4} w="100%">
                    <FormControl>
                      <FormLabel>Admin Notes</FormLabel>
                      <Textarea 
                        placeholder="Add notes about this document (optional)"
                        value={adminNotes}
                        onChange={(e) => setAdminNotes(e.target.value)}
                      />
                    </FormControl>
                    
                    <HStack width="100%" justifyContent="space-between">
                      <Button 
                        colorScheme="green" 
                        leftIcon={<CheckIcon />}
                        onClick={() => handleUpdateStatus(selectedDocument.id, 'approved', adminNotes)}
                      >
                        Approve
                      </Button>
                      <Button 
                        colorScheme="red" 
                        leftIcon={<CloseIcon />}
                        onClick={() => handleUpdateStatus(selectedDocument.id, 'rejected', adminNotes)}
                      >
                        Reject
                      </Button>
                    </HStack>
                  </VStack>
                )}
              </VStack>
            )}
          </ModalBody>
          
          <ModalFooter>
            <Button onClick={onClose}>Close</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
      
      {/* Document Upload Modal */}
      <Modal isOpen={isUploadOpen} onClose={onUploadClose}>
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
                  value={uploadType}
                  onChange={(e) => setUploadType(e.target.value)}
                >
                  <option value="identity_card">KTP/ID Card</option>
                  <option value="student_card">Kartu Mahasiswa</option>
                  <option value="family_card">Kartu Keluarga</option>
                  <option value="academic_proof">Bukti Akademik</option>
                  <option value="payment_proof">Bukti Pembayaran</option>
                  <option value="approval_letter">Surat Persetujuan</option>
                  <option value="certificate">Sertifikat</option>
                  <option value="photo">Foto</option>
                  <option value="other">Dokumen Lainnya</option>
                </Select>
              </FormControl>
              
              <FormControl isRequired>
                <FormLabel>Document File</FormLabel>
                <Box
                  border="1px dashed"
                  borderColor="gray.300"
                  borderRadius="md"
                  p={4}
                  textAlign="center"
                >
                  <input
                    type="file"
                    id="document-upload"
                    onChange={handleFileChange}
                    style={{ display: 'none' }}
                    accept="image/*,.pdf,.doc,.docx"
                  />
                  <Button
                    as="label"
                    htmlFor="document-upload"
                    colorScheme="blue"
                    variant="outline"
                    cursor="pointer"
                    leftIcon={<AttachmentIcon />}
                  >
                    Select File
                  </Button>
                  <Text mt={2} fontSize="sm">
                    {uploadFile ? uploadFile.name : 'No file selected'}
                  </Text>
                  {uploadFile && (
                    <Text fontSize="xs" color="gray.500">
                      Size: {(uploadFile.size / 1024).toFixed(2)} KB
                    </Text>
                  )}
                </Box>
              </FormControl>
              
              {/* File preview for images */}
              {filePreviewUrl && (
                <Box w="100%" borderWidth="1px" borderRadius="md" p={2}>
                  <Text fontSize="sm" fontWeight="medium" mb={2}>Preview:</Text>
                  <Image 
                    src={filePreviewUrl}
                    alt="Document preview"
                    maxH="200px"
                    objectFit="contain"
                    mx="auto"
                  />
                </Box>
              )}
              
              {/* Upload progress */}
              {uploadLoading && (
                <Box w="100%">
                  <Text fontSize="sm" mb={2}>
                    Uploading: {uploadProgress}%
                  </Text>
                  <Progress value={uploadProgress} size="sm" colorScheme="green" />
                </Box>
              )}
            </VStack>
          </ModalBody>
          
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onUploadClose}>
              Cancel
            </Button>
            <Button 
              colorScheme="brand" 
              onClick={handleUploadDocument}
              isLoading={uploadLoading}
              loadingText="Uploading..."
              isDisabled={!uploadFile || !uploadType}
            >
              Upload
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Box>
  );
};

export default TenantDocumentsPanel;
