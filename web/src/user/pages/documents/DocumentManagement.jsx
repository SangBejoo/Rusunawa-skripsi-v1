import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Text,
  Button,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Input,
  Select,
  InputGroup,
  InputLeftElement,
  HStack,
  VStack,
  IconButton,
  useDisclosure,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  useToast,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Grid,
  GridItem,
  Card,
  CardBody,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Avatar,
  Progress,
  SimpleGrid,
  Checkbox
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiEye,
  FiCheck,
  FiX,
  FiDownload,
  FiMoreVertical,
  FiCalendar,
  FiUser,
  FiFile,
  FiAlertCircle,
  FiCheckCircle,
  FiFileText,
  FiClock,
  FiUpload,
  FiEdit,
  FiTrash2,
  FiRefreshCw
} from 'react-icons/fi';
import documentService from '../../services/documentService';
import DocumentDetailModal from '../../components/modals/DocumentDetailModal';
import AdminLayout from '../../components/layout/AdminLayout'; // Add this import

const DocumentManagement = () => {
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [dateFilter, setDateFilter] = useState('');
  const [selectedDocuments, setSelectedDocuments] = useState(new Set());
  const [selectedDocument, setSelectedDocument] = useState(null);
  const [stats, setStats] = useState({
    total: 0,
    pending: 0,
    verified: 0,
    rejected: 0,
    expired: 0
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const toast = useToast();

  useEffect(() => {
    fetchDocuments();
    fetchDocumentStats();
  }, []);

  const fetchDocuments = async () => {
    try {
      setLoading(true);
      const response = await documentService.getAllDocuments();
      setDocuments(response.data || []);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch documents',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const fetchDocumentStats = async () => {
    try {
      const response = await documentService.getDocumentStats();
      setStats(response.data || {
        total: 0,
        pending: 0,
        verified: 0,
        rejected: 0,
        expired: 0
      });
    } catch (error) {
      console.error('Failed to fetch document stats:', error);
    }
  };

  const handleViewDocument = (document) => {
    setSelectedDocument(document);
    onDetailOpen();
  };

  const handleVerifyDocument = async (documentId) => {
    try {
      await documentService.verifyDocument(documentId);
      toast({
        title: 'Success',
        description: 'Document verified successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchDocuments();
      fetchDocumentStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to verify document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectDocument = async (documentId, reason) => {
    try {
      await documentService.rejectDocument(documentId, { reason });
      toast({
        title: 'Success',
        description: 'Document rejected successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchDocuments();
      fetchDocumentStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to reject document',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleBulkAction = async (action) => {
    if (selectedDocuments.size === 0) {
      toast({
        title: 'Warning',
        description: 'Please select documents to perform bulk action',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      const documentIds = Array.from(selectedDocuments);
      await documentService.bulkAction(action, documentIds);
      toast({
        title: 'Success',
        description: `Bulk ${action} completed successfully`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      setSelectedDocuments(new Set());
      fetchDocuments();
      fetchDocumentStats();
    } catch (error) {
      toast({
        title: 'Error',
        description: `Failed to perform bulk ${action}`,
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleSelectDocument = (documentId, checked) => {
    const newSelected = new Set(selectedDocuments);
    if (checked) {
      newSelected.add(documentId);
    } else {
      newSelected.delete(documentId);
    }
    setSelectedDocuments(newSelected);
  };

  const handleSelectAll = (checked) => {
    if (checked) {
      setSelectedDocuments(new Set(filteredDocuments.map(doc => doc.id)));
    } else {
      setSelectedDocuments(new Set());
    }
  };

  const filteredDocuments = documents.filter(document => {
    const matchesSearch = document.tenant_name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         document.document_type?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         document.filename?.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = !statusFilter || document.status === statusFilter;
    const matchesType = !typeFilter || document.document_type === typeFilter;
    const matchesDate = !dateFilter || 
                       (dateFilter === 'today' && isToday(document.uploaded_at)) ||
                       (dateFilter === 'week' && isThisWeek(document.uploaded_at)) ||
                       (dateFilter === 'month' && isThisMonth(document.uploaded_at)) ||
                       (dateFilter === 'expired' && isExpired(document.expiry_date));
    
    return matchesSearch && matchesStatus && matchesType && matchesDate;
  });

  const isToday = (date) => {
    const today = new Date();
    const docDate = new Date(date);
    return docDate.toDateString() === today.toDateString();
  };

  const isThisWeek = (date) => {
    const now = new Date();
    const weekAgo = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000);
    const docDate = new Date(date);
    return docDate >= weekAgo && docDate <= now;
  };

  const isThisMonth = (date) => {
    const now = new Date();
    const docDate = new Date(date);
    return docDate.getMonth() === now.getMonth() && 
           docDate.getFullYear() === now.getFullYear();
  };

  const isExpired = (expiryDate) => {
    if (!expiryDate) return false;
    const today = new Date();
    const expiry = new Date(expiryDate);
    return expiry < today;
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'orange';
      case 'verified': return 'green';
      case 'rejected': return 'red';
      case 'expired': return 'red';
      case 'under_review': return 'blue';
      default: return 'gray';
    }
  };

  const getDocumentTypeColor = (type) => {
    switch (type) {
      case 'id_card': return 'blue';
      case 'student_id': return 'purple';
      case 'transcript': return 'green';
      case 'financial_statement': return 'orange';
      case 'guarantee_letter': return 'red';
      case 'health_certificate': return 'pink';
      default: return 'gray';
    }
  };

  const onDocumentUpdated = () => {
    fetchDocuments();
    fetchDocumentStats();
  };

  // Wrap the loading state with AdminLayout
  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  // Wrap the component content with AdminLayout
  return (
    <AdminLayout>
      <Box p={6}>
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Document Management</Text>
            <Text color="gray.600">Review and verify tenant documents</Text>
          </VStack>
          <HStack spacing={3}>
            <Button 
              leftIcon={<FiRefreshCw />} 
              variant="outline"
              onClick={fetchDocuments}
            >
              Refresh
            </Button>
            <Button 
              leftIcon={<FiDownload />} 
              colorScheme="blue" 
              variant="outline"
            >
              Export Report
            </Button>
          </HStack>
        </Flex>

        {/* Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={6} mb={6}>
          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Total Documents</StatLabel>
                <StatNumber>{stats.total}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiFileText />
                    <Text>All documents</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Pending Review</StatLabel>
                <StatNumber color="orange.500">{stats.pending}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiClock />
                    <Text>Awaiting verification</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Verified</StatLabel>
                <StatNumber color="green.500">{stats.verified}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiCheckCircle />
                    <Text>Approved documents</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Rejected</StatLabel>
                <StatNumber color="red.500">{stats.rejected}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiX />
                    <Text>Need resubmission</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Expired</StatLabel>
                <StatNumber color="red.500">{stats.expired}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiAlertCircle />
                    <Text>Expired documents</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>
        </Grid>

        {/* Filters */}
        <Card mb={6}>
          <CardBody>
            <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
              <GridItem>
                <InputGroup>
                  <InputLeftElement pointerEvents="none">
                    <FiSearch color="gray.300" />
                  </InputLeftElement>
                  <Input
                    placeholder="Search by tenant, type, or filename..."
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                  />
                </InputGroup>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by status"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <option value="pending">Pending</option>
                  <option value="under_review">Under Review</option>
                  <option value="verified">Verified</option>
                  <option value="rejected">Rejected</option>
                  <option value="expired">Expired</option>
                </Select>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by type"
                  value={typeFilter}
                  onChange={(e) => setTypeFilter(e.target.value)}
                >
                  <option value="id_card">ID Card</option>
                  <option value="student_id">Student ID</option>
                  <option value="transcript">Transcript</option>
                  <option value="financial_statement">Financial Statement</option>
                  <option value="guarantee_letter">Guarantee Letter</option>
                  <option value="health_certificate">Health Certificate</option>
                </Select>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by date"
                  value={dateFilter}
                  onChange={(e) => setDateFilter(e.target.value)}
                >
                  <option value="today">Uploaded Today</option>
                  <option value="week">This Week</option>
                  <option value="month">This Month</option>
                  <option value="expired">Expired</option>
                </Select>
              </GridItem>
            </Grid>
          </CardBody>
        </Card>

        {/* Bulk Actions */}
        {selectedDocuments.size > 0 && (
          <Card mb={6}>
            <CardBody>
              <HStack spacing={4}>
                <Text fontWeight="medium">
                  {selectedDocuments.size} document(s) selected
                </Text>
                <Button
                  size="sm"
                  leftIcon={<FiCheck />}
                  colorScheme="green"
                  onClick={() => handleBulkAction('verify')}
                >
                  Bulk Verify
                </Button>
                <Button
                  size="sm"
                  leftIcon={<FiX />}
                  colorScheme="red"
                  variant="outline"
                  onClick={() => handleBulkAction('reject')}
                >
                  Bulk Reject
                </Button>
                <Button
                  size="sm"
                  leftIcon={<FiDownload />}
                  variant="outline"
                  onClick={() => handleBulkAction('download')}
                >
                  Bulk Download
                </Button>
              </HStack>
            </CardBody>
          </Card>
        )}

        {/* Document Table */}
        <Card>
          <CardBody p={0}>
            {filteredDocuments.length === 0 ? (
              <Center p={8}>
                <VStack>
                  <FiFileText size={48} color="gray.300" />
                  <Text fontSize="lg" color="gray.500">No documents found</Text>
                  <Text color="gray.400">Try adjusting your search filters</Text>
                </VStack>
              </Center>
            ) : (
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead bg="gray.50">
                    <Tr>
                      <Th width="40px">
                        <Checkbox
                          isChecked={selectedDocuments.size === filteredDocuments.length}
                          isIndeterminate={selectedDocuments.size > 0 && selectedDocuments.size < filteredDocuments.length}
                          onChange={(e) => handleSelectAll(e.target.checked)}
                        />
                      </Th>
                      <Th>Document</Th>
                      <Th>Tenant</Th>
                      <Th>Type</Th>
                      <Th>Upload Date</Th>
                      <Th>Expiry Date</Th>
                      <Th>Status</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredDocuments.map((document) => (
                      <Tr key={document.id} _hover={{ bg: 'gray.50' }}>
                        <Td>
                          <Checkbox
                            isChecked={selectedDocuments.has(document.id)}
                            onChange={(e) => handleSelectDocument(document.id, e.target.checked)}
                          />
                        </Td>
                        <Td>
                          <VStack align="start" spacing={1}>
                            <Text fontWeight="medium" fontSize="sm">
                              {document.filename}
                            </Text>
                            <Text fontSize="xs" color="gray.500">
                              {(document.file_size / 1024 / 1024).toFixed(2)} MB
                            </Text>
                          </VStack>
                        </Td>
                        <Td>
                          <HStack>
                            <Avatar 
                              size="sm" 
                              name={document.tenant_name}
                              src={document.tenant_photo}
                            />
                            <VStack align="start" spacing={0}>
                              <Text fontSize="sm" fontWeight="medium">
                                {document.tenant_name}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {document.tenant_email}
                              </Text>
                            </VStack>
                          </HStack>
                        </Td>
                        <Td>
                          <Badge colorScheme={getDocumentTypeColor(document.document_type)}>
                            {document.document_type?.replace('_', ' ')}
                          </Badge>
                        </Td>
                        <Td>
                          <VStack align="start" spacing={0}>
                            <Text fontSize="sm">
                              {new Date(document.uploaded_at).toLocaleDateString()}
                            </Text>
                            <Text fontSize="xs" color="gray.500">
                              {new Date(document.uploaded_at).toLocaleTimeString()}
                            </Text>
                          </VStack>
                        </Td>
                        <Td>
                          {document.expiry_date ? (
                            <Text 
                              fontSize="sm"
                              color={isExpired(document.expiry_date) ? 'red.500' : 'inherit'}
                            >
                              {new Date(document.expiry_date).toLocaleDateString()}
                            </Text>
                          ) : (
                            <Text fontSize="sm" color="gray.500">No expiry</Text>
                          )}
                        </Td>
                        <Td>
                          <Badge colorScheme={getStatusColor(document.status)}>
                            {document.status}
                          </Badge>
                        </Td>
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
                                onClick={() => handleViewDocument(document)}
                              >
                                View Details
                              </MenuItem>
                              <MenuItem 
                                icon={<FiDownload />}
                                onClick={() => window.open(document.file_url, '_blank')}
                              >
                                Download
                              </MenuItem>
                              {document.status === 'pending' && (
                                <>
                                  <MenuItem 
                                    icon={<FiCheck />}
                                    color="green.500"
                                    onClick={() => handleVerifyDocument(document.id)}
                                  >
                                    Verify Document
                                  </MenuItem>
                                  <MenuItem 
                                    icon={<FiX />}
                                    color="red.500"
                                    onClick={() => handleRejectDocument(document.id, 'Document verification failed')}
                                  >
                                    Reject Document
                                  </MenuItem>
                                </>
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
          </CardBody>
        </Card>

        {/* Modal */}
        <DocumentDetailModal
          isOpen={isDetailOpen}
          onClose={onDetailClose}
          document={selectedDocument}
          onDocumentUpdated={onDocumentUpdated}
        />
      </Box>
    </AdminLayout>
  );
};

export default DocumentManagement;
