import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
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
  Input,
  InputGroup,
  InputLeftElement,
  Select,
  HStack,
  Text,
  useToast,
} from '@chakra-ui/react';
import { 
  FiSearch, 
  FiMoreVertical, 
  FiEye, 
  FiCheck, 
  FiX, 
  FiMessageSquare,
  FiFilter
} from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import { Pagination } from '../../components/common/Pagination';

// Sample data for issues
const sampleIssues = [
  {
    id: 1,
    tenant: { id: 101, name: 'John Doe' },
    room: { id: 201, name: 'Room 101' },
    category: 'maintenance',
    description: 'Water leak in bathroom',
    status: 'open',
    priority: 'high',
    createdAt: '2023-07-12T14:30:00Z'
  },
  {
    id: 2,
    tenant: { id: 102, name: 'Jane Smith' },
    room: { id: 202, name: 'Room 203' },
    category: 'electrical',
    description: 'Power outlet not working',
    status: 'in_progress',
    priority: 'medium',
    createdAt: '2023-07-11T09:45:00Z'
  },
  {
    id: 3,
    tenant: { id: 103, name: 'Michael Brown' },
    room: { id: 203, name: 'Room 305' },
    category: 'furniture',
    description: 'Broken chair needs replacement',
    status: 'resolved',
    priority: 'low',
    createdAt: '2023-07-10T16:20:00Z'
  },
  {
    id: 4,
    tenant: { id: 104, name: 'Sarah Williams' },
    room: { id: 204, name: 'Room 402' },
    category: 'plumbing',
    description: 'Sink is clogged',
    status: 'open',
    priority: 'medium',
    createdAt: '2023-07-09T11:30:00Z'
  },
  {
    id: 5,
    tenant: { id: 105, name: 'Robert Johnson' },
    room: { id: 205, name: 'Room 105' },
    category: 'security',
    description: 'Door lock is broken',
    status: 'closed',
    priority: 'high',
    createdAt: '2023-07-08T13:15:00Z'
  }
];

const IssuesList = () => {
  const [issues, setIssues] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [categoryFilter, setCategoryFilter] = useState('');
  const [priorityFilter, setPriorityFilter] = useState('');
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Fetch issues (simulated)
  useEffect(() => {
    const fetchIssues = async () => {
      setLoading(true);
      try {
        // This would be an API call in a real application
        setTimeout(() => {
          setIssues(sampleIssues);
          setTotalPages(Math.ceil(sampleIssues.length / 10));
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error('Error fetching issues:', error);
        toast({
          title: 'Error',
          description: 'Failed to load issues',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };
    
    fetchIssues();
  }, [toast]);
  
  // Filter issues based on search and filters
  const filteredIssues = issues.filter(issue => {
    // Search text filter (tenant name, room name, description)
    const matchesSearch = 
      issue.tenant.name.toLowerCase().includes(searchText.toLowerCase()) ||
      issue.room.name.toLowerCase().includes(searchText.toLowerCase()) ||
      issue.description.toLowerCase().includes(searchText.toLowerCase());
    
    // Status filter
    const matchesStatus = statusFilter ? issue.status === statusFilter : true;
    
    // Category filter
    const matchesCategory = categoryFilter ? issue.category === categoryFilter : true;
    
    // Priority filter
    const matchesPriority = priorityFilter ? issue.priority === priorityFilter : true;
    
    return matchesSearch && matchesStatus && matchesCategory && matchesPriority;
  });
  
  const handleViewIssue = (id) => {
    navigate(`/admin/issues/${id}`);
  };
  
  const handleUpdateStatus = (id, newStatus) => {
    // This would call an API to update the issue status
    const updatedIssues = issues.map(issue => 
      issue.id === id ? { ...issue, status: newStatus } : issue
    );
    setIssues(updatedIssues);
    
    toast({
      title: 'Status updated',
      description: `Issue #${id} status set to ${newStatus.replace('_', ' ')}.`,
      status: 'success',
      duration: 3000,
      isClosable: true,
    });
  };
  
  const getStatusColor = (status) => {
    switch (status) {
      case 'open':
        return 'red';
      case 'in_progress':
        return 'yellow';
      case 'resolved':
        return 'green';
      case 'closed':
        return 'gray';
      default:
        return 'gray';
    }
  };
  
  const getPriorityColor = (priority) => {
    switch (priority) {
      case 'high':
        return 'red';
      case 'medium':
        return 'orange';
      case 'low':
        return 'blue';
      default:
        return 'gray';
    }
  };
  
  const getCategoryBadge = (category) => {
    let color;
    let displayName;
    
    switch (category) {
      case 'maintenance':
        color = 'blue';
        displayName = 'Maintenance';
        break;
      case 'electrical':
        color = 'yellow';
        displayName = 'Electrical';
        break;
      case 'plumbing':
        color = 'cyan';
        displayName = 'Plumbing';
        break;
      case 'furniture':
        color = 'purple';
        displayName = 'Furniture';
        break;
      case 'security':
        color = 'red';
        displayName = 'Security';
        break;
      default:
        color = 'gray';
        displayName = category.charAt(0).toUpperCase() + category.slice(1);
    }
    
    return (
      <Badge colorScheme={color}>{displayName}</Badge>
    );
  };
  
  return (
    <AdminLayout>
      <Box>
        <Heading mb={5} size="lg">Issue Management</Heading>
        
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
              placeholder="Search issues..."
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              bg="white"
            />
          </InputGroup>
          
          <HStack spacing={4} flexWrap="wrap">
            <Select
              bg="white"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              placeholder="Status"
              maxW="150px"
            >
              <option value="open">Open</option>
              <option value="in_progress">In Progress</option>
              <option value="resolved">Resolved</option>
              <option value="closed">Closed</option>
            </Select>
            
            <Select
              bg="white"
              value={categoryFilter}
              onChange={(e) => setCategoryFilter(e.target.value)}
              placeholder="Category"
              maxW="150px"
            >
              <option value="maintenance">Maintenance</option>
              <option value="electrical">Electrical</option>
              <option value="plumbing">Plumbing</option>
              <option value="furniture">Furniture</option>
              <option value="security">Security</option>
            </Select>
            
            <Select
              bg="white"
              value={priorityFilter}
              onChange={(e) => setPriorityFilter(e.target.value)}
              placeholder="Priority"
              maxW="150px"
            >
              <option value="high">High</option>
              <option value="medium">Medium</option>
              <option value="low">Low</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Issues Table */}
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
                <Th>Tenant</Th>
                <Th>Room</Th>
                <Th>Description</Th>
                <Th>Category</Th>
                <Th>Priority</Th>
                <Th>Status</Th>
                <Th>Created</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={9} textAlign="center" py={4}>
                    Loading issues...
                  </Td>
                </Tr>
              ) : filteredIssues.length > 0 ? (
                filteredIssues.map(issue => (
                  <Tr key={issue.id}>
                    <Td>#{issue.id}</Td>
                    <Td>{issue.tenant.name}</Td>
                    <Td>{issue.room.name}</Td>
                    <Td>{issue.description}</Td>
                    <Td>{getCategoryBadge(issue.category)}</Td>
                    <Td>
                      <Badge 
                        colorScheme={getPriorityColor(issue.priority)} 
                        variant="subtle"
                      >
                        {issue.priority.charAt(0).toUpperCase() + issue.priority.slice(1)}
                      </Badge>
                    </Td>
                    <Td>
                      <Badge 
                        colorScheme={getStatusColor(issue.status)} 
                        variant="solid"
                      >
                        {issue.status.replace('_', ' ').charAt(0).toUpperCase() + 
                         issue.status.replace('_', ' ').slice(1)}
                      </Badge>
                    </Td>
                    <Td>{format(new Date(issue.createdAt), 'MMM d, yyyy')}</Td>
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
                            onClick={() => handleViewIssue(issue.id)}
                          >
                            View Details
                          </MenuItem>
                          
                          <MenuItem 
                            icon={<FiMessageSquare />} 
                            onClick={() => handleViewIssue(issue.id)}
                          >
                            Add Comment
                          </MenuItem>
                          
                          {issue.status === 'open' && (
                            <MenuItem 
                              icon={<FiCheck />} 
                              onClick={() => handleUpdateStatus(issue.id, 'in_progress')}
                            >
                              Mark In Progress
                            </MenuItem>
                          )}
                          
                          {issue.status === 'in_progress' && (
                            <MenuItem 
                              icon={<FiCheck />} 
                              onClick={() => handleUpdateStatus(issue.id, 'resolved')}
                            >
                              Mark Resolved
                            </MenuItem>
                          )}
                          
                          {(issue.status === 'resolved' || issue.status === 'open') && (
                            <MenuItem 
                              icon={<FiX />} 
                              onClick={() => handleUpdateStatus(issue.id, 'closed')}
                            >
                              Close Issue
                            </MenuItem>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              ) : (
                <Tr>
                  <Td colSpan={9} textAlign="center" py={4}>
                    No issues found matching the filters.
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        <Flex justify="flex-end" mt={4}>
          <Pagination
            currentPage={currentPage}
            totalPages={totalPages}
            onPageChange={setCurrentPage}
          />
        </Flex>
      </Box>
    </AdminLayout>
  );
};

export default IssuesList;
