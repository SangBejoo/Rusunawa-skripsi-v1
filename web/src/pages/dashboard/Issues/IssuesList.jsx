import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  InputGroup,
  Input,
  InputLeftElement,
  Select,
  Tabs,
  TabList,
  Tab,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  Link as ChakraLink,
  useColorModeValue,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea
} from '@chakra-ui/react';
import { Link, useNavigate } from 'react-router-dom';
import { FiSearch, FiMoreVertical, FiPlus, FiEye, FiCheck, FiArchive, FiRefreshCw } from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import issueService from '../../../services/issueService';

const IssuesList = () => {
  const [issues, setIssues] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedIssue, setSelectedIssue] = useState(null);
  const [actionComment, setActionComment] = useState('');
  const [processing, setProcessing] = useState(false);
  const [actionType, setActionType] = useState('');
  
  const toast = useToast();
  const navigate = useNavigate();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const bgColor = useColorModeValue('white', 'gray.700');
  
  // Status filter based on tab index
  const statusFilters = ['', 'open', 'in_progress', 'resolved', 'closed'];
  const limit = 10;
  
  useEffect(() => {
    fetchIssues();
  }, [tabIndex, page]);
  
  const fetchIssues = async () => {
    setLoading(true);
    try {
      const status = statusFilters[tabIndex];
      const response = await issueService.getIssues(page, limit, status, searchQuery);
      
      setIssues(response.issues || []);
      setTotalCount(response.total_count || 0);
      setError(null);
    } catch (error) {
      console.error('Failed to fetch issues:', error);
      setError('Failed to load issues. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = () => {
    setPage(1);
    fetchIssues();
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const handleActionClick = (issue, type) => {
    setSelectedIssue(issue);
    setActionType(type);
    setActionComment('');
    onOpen();
  };
  
  const handleActionSubmit = async () => {
    if (!selectedIssue) return;
    
    setProcessing(true);
    try {
      let message = '';
      
      switch(actionType) {
        case 'start':
          await issueService.updateIssueStatus(selectedIssue.issueId, 'in_progress', actionComment);
          message = 'Issue marked as in progress';
          break;
        case 'resolve':
          await issueService.updateIssueStatus(selectedIssue.issueId, 'resolved', actionComment);
          message = 'Issue marked as resolved';
          break;
        case 'close':
          await issueService.updateIssueStatus(selectedIssue.issueId, 'closed', actionComment);
          message = 'Issue closed';
          break;
        case 'reopen':
          await issueService.updateIssueStatus(selectedIssue.issueId, 'open', actionComment);
          message = 'Issue reopened';
          break;
      }
      
      toast({
        title: 'Success',
        description: message,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      fetchIssues();
      onClose();
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to update issue status',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessing(false);
    }
  };
  
  // Format date for display
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    try {
      const date = new Date(timestamp);
      return date.toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric'
      });
    } catch (e) {
      return 'Invalid date';
    }
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'open': return 'red';
      case 'in_progress': return 'orange';
      case 'resolved': return 'green';
      case 'closed': return 'gray';
      default: return 'gray';
    }
  };
  
  // Get prettier status display
  const getStatusDisplay = (status) => {
    switch (status) {
      case 'open': return 'Open';
      case 'in_progress': return 'In Progress';
      case 'resolved': return 'Resolved';
      case 'closed': return 'Closed';
      default: return status;
    }
  };
  
  // Calculate total pages
  const totalPages = Math.ceil(totalCount / limit);
  
  // Pagination component
  const Pagination = () => (
    <HStack spacing={2} justifyContent="center" mt={6}>
      <Button 
        onClick={() => handlePageChange(1)} 
        disabled={page === 1}
        size="sm"
      >
        First
      </Button>
      <Button 
        onClick={() => handlePageChange(page - 1)} 
        disabled={page === 1}
        size="sm"
      >
        Previous
      </Button>
      
      <Text mx={2}>
        Page {page} of {totalPages || 1}
      </Text>
      
      <Button 
        onClick={() => handlePageChange(page + 1)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Next
      </Button>
      <Button 
        onClick={() => handlePageChange(totalPages)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Last
      </Button>
    </HStack>
  );

  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">
            Issue Management
          </Heading>
          <Button
            colorScheme="brand"
            leftIcon={<FiPlus />}
            onClick={() => navigate('/admin/issues/create')}
          >
            Create Issue
          </Button>
        </Flex>
        
        {/* Search */}
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          justify="space-between" 
          align={{ base: 'stretch', md: 'center' }}
          mb={4}
          gap={4}
        >
          <InputGroup maxW={{ base: '100%', md: '300px' }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search issues..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') handleSearch();
              }}
            />
          </InputGroup>
          
          <HStack>
            <Select placeholder="Filter by building" size="md">
              <option value="A">Building A</option>
              <option value="B">Building B</option>
              <option value="C">Building C</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Tabs for status filtering */}
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => {
            setTabIndex(index);
            setPage(1); // Reset to first page on tab change
          }}
          mb={4}
        >
          <TabList overflowX="auto" overflowY="hidden" py={1}>
            <Tab>All</Tab>
            <Tab>Open</Tab>
            <Tab>In Progress</Tab>
            <Tab>Resolved</Tab>
            <Tab>Closed</Tab>
          </TabList>
        </Tabs>

        {/* Main content */}
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : issues.length === 0 ? (
          <Box textAlign="center" py={10}>
            <Text fontSize="lg">No issues found matching your criteria.</Text>
          </Box>
        ) : (
          <>
            <Box overflowX="auto" bg={bgColor} borderRadius="md" boxShadow="sm">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>ID</Th>
                    <Th>Description</Th>
                    <Th>Reported By</Th>
                    <Th>Booking ID</Th>
                    <Th>Reported Date</Th>
                    <Th>Status</Th>
                    <Th width="100px">Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {issues.map(issue => (
                    <Tr key={issue.issueId}>
                      <Td fontWeight="medium">#{issue.issueId}</Td>
                      <Td>
                        <Text noOfLines={1}>{issue.description}</Text>
                      </Td>
                      <Td>
                        {issue.reporter?.fullName || 'N/A'}
                      </Td>
                      <Td>
                        <ChakraLink
                          as={Link}
                          to={`/admin/bookings/${issue.bookingId}`}
                          color="brand.500"
                        >
                          #{issue.bookingId}
                        </ChakraLink>
                      </Td>
                      <Td>{formatDate(issue.reportedAt)}</Td>
                      <Td>
                        <Badge colorScheme={getStatusColor(issue.status)}>
                          {getStatusDisplay(issue.status)}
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
                              onClick={() => navigate(`/admin/issues/${issue.issueId}`)}
                            >
                              View Details
                            </MenuItem>
                            
                            {issue.status === 'open' && (
                              <MenuItem 
                                icon={<FiRefreshCw />}
                                onClick={() => handleActionClick(issue, 'start')}
                              >
                                Mark as In Progress
                              </MenuItem>
                            )}
                            
                            {(issue.status === 'open' || issue.status === 'in_progress') && (
                              <MenuItem 
                                icon={<FiCheck />}
                                onClick={() => handleActionClick(issue, 'resolve')}
                              >
                                Mark as Resolved
                              </MenuItem>
                            )}
                            
                            {issue.status === 'resolved' && (
                              <MenuItem 
                                icon={<FiArchive />}
                                onClick={() => handleActionClick(issue, 'close')}
                              >
                                Close Issue
                              </MenuItem>
                            )}
                            
                            {issue.status === 'closed' && (
                              <MenuItem 
                                icon={<FiRefreshCw />}
                                onClick={() => handleActionClick(issue, 'reopen')}
                              >
                                Reopen Issue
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
            
            <Pagination />
          </>
        )}
      </Box>
      
      {/* Action Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {actionType === 'start' && 'Mark Issue as In Progress'}
            {actionType === 'resolve' && 'Mark Issue as Resolved'}
            {actionType === 'close' && 'Close Issue'}
            {actionType === 'reopen' && 'Reopen Issue'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Text mb={4}>
              {actionType === 'start' && 'This will mark the issue as being worked on.'}
              {actionType === 'resolve' && 'This will mark the issue as resolved.'}
              {actionType === 'close' && 'This will close the issue permanently.'}
              {actionType === 'reopen' && 'This will reopen the issue for further action.'}
            </Text>
            
            <FormControl>
              <FormLabel>Comment (optional)</FormLabel>
              <Textarea
                value={actionComment}
                onChange={(e) => setActionComment(e.target.value)}
                placeholder="Add any relevant notes..."
              />
            </FormControl>
          </ModalBody>
          <ModalFooter>
            <Button variant="outline" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme="brand" 
              onClick={handleActionSubmit}
              isLoading={processing}
            >
              Confirm
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </DashboardLayout>
  );
};

export default IssuesList;
