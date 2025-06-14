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
  Tooltip
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiEye,
  FiMessageSquare,
  FiUser,
  FiMoreVertical,
  FiCalendar,
  FiClock,
  FiAlertCircle,
  FiCheckCircle,
  FiTool,
  FiHome,  
  FiZap,
  FiDroplet,
  FiWifi,
  FiThermometer,
  FiPlus,  FiRefreshCw,
  FiCheck,
  FiX
} from 'react-icons/fi';
import { MdAssignment as FiAssignmentIn } from 'react-icons/md';
import AdminLayout from '../../components/layout/AdminLayout';
import issueService from '../../services/issueService';
import IssueDetailModal from '../../components/modals/IssueDetailModal';
import IssueCreateModal from '../../components/modals/IssueCreateModal';

const IssueManagement = () => {  const [issues, setIssues] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [selectedIssue, setSelectedIssue] = useState(null);
  
  const [stats, setStats] = useState({
    total: 0,
    open: 0,
    in_progress: 0,
    resolved: 0,
    closed: 0,
    high_priority: 0,
    overdue: 0
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();

  const { 
    isOpen: isCreateOpen, 
    onOpen: onCreateOpen, 
    onClose: onCreateClose 
  } = useDisclosure();

  const toast = useToast();

  useEffect(() => {
    fetchIssues();
  }, []);
  const fetchIssues = async () => {
    try {
      setLoading(true);
      const response = await issueService.getIssues();
      const issuesList = response.issues || response.data || [];
      setIssues(issuesList);
      
      // Compute stats from the actual issue list
      const currentDate = new Date();
      const stats = issuesList.reduce((acc, issue) => {
        acc.total++;
        
        // Count by status
        const status = (issue.status || '').toLowerCase();
        switch (status) {
          case 'open':
            acc.open++;
            break;
          case 'in_progress':
            acc.in_progress++;
            break;
          case 'resolved':
            acc.resolved++;
            break;
          case 'closed':
            acc.closed++;
            break;
          default:
            break;
        }
        
        // Count high priority (if you have priority field in future)
        if (issue.priority === 'high' || issue.priority === 'urgent') {
          acc.high_priority++;
        }
        
        // Count overdue issues (if you have due_date field in future)
        if (issue.due_date && new Date(issue.due_date) < currentDate && status !== 'resolved' && status !== 'closed') {
          acc.overdue++;
        }
        
        return acc;
      }, { 
        total: 0, 
        open: 0, 
        in_progress: 0, 
        resolved: 0, 
        closed: 0, 
        high_priority: 0, 
        overdue: 0 
      });
      
      setStats(stats);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch issues',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };
  const handleViewIssue = (issue) => {
    setSelectedIssue(issue);
    onDetailOpen();
  };

  const handleUpdateStatus = async (issueId, status) => {
    try {
      await issueService.updateIssueStatus(issueId, { status });
      toast({
        title: 'Success',
        description: 'Issue status updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchIssues();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to update issue status',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };  const filteredIssues = issues.filter(issue => {
    const matchesSearch = issue.title?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         issue.description?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         issue.reporter_name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         issue.room_number?.toLowerCase().includes(searchTerm.toLowerCase());
    const matchesStatus = !statusFilter || issue.status === statusFilter;
    
    return matchesSearch && matchesStatus;
  });

  const getStatusColor = (status) => {
    switch (status) {
      case 'open': return 'orange';
      case 'in_progress': return 'blue';
      case 'resolved': return 'green';
      case 'closed': return 'gray';
      case 'on_hold': return 'yellow';
      default: return 'gray';
    }
  };

  const getPriorityColor = (priority) => {
    switch (priority) {
      case 'low': return 'green';
      case 'medium': return 'orange';
      case 'high': return 'red';
      case 'urgent': return 'red';
      default: return 'gray';
    }
  };

  const getCategoryIcon = (category) => {
    switch (category) {
      case 'maintenance': return FiTool;
      case 'electrical': return FiZap;
      case 'plumbing': return FiDroplet;
      case 'internet': return FiWifi;
      case 'hvac': return FiThermometer;
      case 'room': return FiHome;
      default: return FiAlertCircle;
    }
  };

  const getCategoryColor = (category) => {
    switch (category) {
      case 'maintenance': return 'orange';
      case 'electrical': return 'yellow';
      case 'plumbing': return 'blue';
      case 'internet': return 'purple';
      case 'hvac': return 'cyan';
      case 'room': return 'green';
      default: return 'gray';
    }
  };

  const isOverdue = (dueDate) => {
    if (!dueDate) return false;
    return new Date(dueDate) < new Date();
  };

  // Component for assignee display based on status (simple approach)
  const AssigneeCell = ({ issue }) => {
    const getAssignmentInfo = (status) => {
      switch (status?.toLowerCase()) {
        case 'in_progress':
          return {
            text: 'Assigned (Working)',
            color: 'blue.500',
            bgColor: 'blue.50',
            icon: FiTool
          };
        case 'resolved':
          return {
            text: 'Completed',
            color: 'green.500',
            bgColor: 'green.50',
            icon: FiCheckCircle
          };
        case 'closed':
          return {
            text: 'Closed',
            color: 'gray.500',
            bgColor: 'gray.50',
            icon: FiX
          };
        case 'open':
        default:
          return {
            text: 'Unassigned',
            color: 'orange.500',
            bgColor: 'orange.50',
            icon: FiClock
          };
      }
    };

    const assignmentInfo = getAssignmentInfo(issue.status);
    const IconComponent = assignmentInfo.icon;

    return (
      <Box
        p={2}
        borderRadius="md"
        bg={assignmentInfo.bgColor}
        borderWidth="1px"
        borderColor={assignmentInfo.color}
        minW="120px"
      >
        <HStack spacing={2}>
          <IconComponent size={14} color={assignmentInfo.color} />
          <Text fontSize="sm" color={assignmentInfo.color} fontWeight="medium">
            {assignmentInfo.text}
          </Text>
        </HStack>
      </Box>
    );
  };

  const onIssueCreated = () => {
    fetchIssues();
    onCreateClose();
  };

  const onIssueUpdated = () => {
    fetchIssues();
  };

  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box p={6}>
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Issue Management</Text>
            <Text color="gray.600">Track and resolve maintenance and facility issues</Text>
          </VStack>
          <HStack spacing={3}>
            <Button 
              leftIcon={<FiRefreshCw />} 
              variant="outline"
              onClick={fetchIssues}
            >
              Refresh
            </Button>
            <Button 
              leftIcon={<FiPlus />} 
              colorScheme="blue"
              onClick={onCreateOpen}
            >
              Create Issue
            </Button>
          </HStack>
        </Flex>

        {/* Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(150px, 1fr))" gap={4} mb={6}>
          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Total Issues</StatLabel>
                <StatNumber>{stats.total}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiAlertCircle />
                    <Text>All issues</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Open</StatLabel>
                <StatNumber color="orange.500">{stats.open}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiClock />
                    <Text>New issues</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>In Progress</StatLabel>
                <StatNumber color="blue.500">{stats.in_progress}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiTool />
                    <Text>Being worked</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Resolved/Closed</StatLabel>
                <StatNumber color="green.500">{stats.resolved + stats.closed}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiCheckCircle />
                    <Text>Fixed issues</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>High Priority</StatLabel>
                <StatNumber color="red.500">{stats.high_priority}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiAlertCircle />
                    <Text>Urgent items</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Overdue</StatLabel>
                <StatNumber color="red.500">{stats.overdue}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiX />
                    <Text>Past due date</Text>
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
                    placeholder="Search issues, reporter, or room..."
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                  />
                </InputGroup>
              </GridItem>              <GridItem>
                <Select
                  placeholder="Filter by status"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <option value="open">Open</option>
                  <option value="in_progress">In Progress</option>
                  <option value="resolved">Resolved</option>
                  <option value="closed">Closed</option>
                  <option value="on_hold">On Hold</option>                </Select>
              </GridItem>
            </Grid>
          </CardBody>
        </Card>

        {/* Issue Table */}
        <Card>
          <CardBody p={0}>
            {filteredIssues.length === 0 ? (
              <Center p={8}>
                <VStack>
                  <FiAlertCircle size={48} color="gray.300" />
                  <Text fontSize="lg" color="gray.500">No issues found</Text>
                  <Text color="gray.400">Try adjusting your search filters</Text>
                </VStack>
              </Center>
            ) : (
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead bg="gray.50">                    <Tr>
                      <Th>Issue</Th>
                      <Th>Reporter</Th>
                      <Th>Room</Th>
                      <Th>Status</Th>                      <Th>Assignment Status</Th>
                      <Th>Due Date</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredIssues.map((issue) => {
                      const CategoryIcon = getCategoryIcon(issue.category);
                      return (
                        <Tr key={issue.issueId} _hover={{ bg: 'gray.50' }}>
                          <Td>
                            <VStack align="start" spacing={1}>
                              <Text fontWeight="medium" fontSize="sm">
                                {issue.title}
                              </Text>
                              <Text fontSize="xs" color="gray.500" noOfLines={2}>
                                {issue.description}
                              </Text>
                              <Text fontSize="xs" color="gray.400">
                                #ID: {issue.issueId}
                              </Text>
                            </VStack>
                          </Td>
                          <Td>
                            <HStack>
                              <Avatar 
                                size="sm" 
                                name={issue.reporter_name}
                                src={issue.reporter_photo}
                              />
                              <VStack align="start" spacing={0}>
                                <Text fontSize="sm" fontWeight="medium">
                                  {issue.reporter_name}
                                </Text>
                                <Text fontSize="xs" color="gray.500">
                                  {issue.reporter_type}
                                </Text>
                              </VStack>
                            </HStack>
                          </Td>                          <Td>
                            <HStack>
                              <FiHome />
                              <Text fontSize="sm">{issue.room_number || 'Common Area'}</Text>
                            </HStack>
                          </Td>
                          <Td>
                            <Badge colorScheme={getStatusColor(issue.status)}>
                              {issue.status}
                            </Badge>
                          </Td>
                          <Td>
                            <AssigneeCell issue={issue} />
                          </Td>
                          <Td>
                            {issue.due_date ? (
                              <VStack align="start" spacing={0}>
                                <Text 
                                  fontSize="sm"
                                  color={isOverdue(issue.due_date) ? 'red.500' : 'inherit'}
                                >
                                  {new Date(issue.due_date).toLocaleDateString()}
                                </Text>
                                {isOverdue(issue.due_date) && (
                                  <Badge colorScheme="red" fontSize="xs">
                                    OVERDUE
                                  </Badge>
                                )}
                              </VStack>
                            ) : (
                              <Text fontSize="sm" color="gray.500">No due date</Text>
                            )}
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
                                  onClick={() => handleViewIssue(issue)}
                                >
                                  View Details
                                </MenuItem>                                {issue.status === 'open' && (
                                  <MenuItem 
                                    icon={<FiAssignmentIn />}
                                    onClick={() => handleUpdateStatus(issue.issueId || issue.issue_id || issue.id, 'in_progress')}
                                  >
                                    Start Working
                                  </MenuItem>
                                )}
                                {issue.status === 'in_progress' && (
                                  <MenuItem 
                                    icon={<FiCheck />}
                                    color="green.500"
                                    onClick={() => handleUpdateStatus(issue.issueId || issue.issue_id || issue.id, 'resolved')}
                                  >
                                    Mark Resolved
                                  </MenuItem>
                                )}
                                <MenuItem 
                                  icon={<FiMessageSquare />}
                                  onClick={() => handleViewIssue(issue)}
                                >
                                  Add Comment
                                </MenuItem>
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      );
                    })}
                  </Tbody>
                </Table>
              </Box>
            )}
          </CardBody>
        </Card>

        {/* Modals */}
        <IssueDetailModal
          isOpen={isDetailOpen}
          onClose={onDetailClose}
          issue={selectedIssue}
          onIssueUpdated={onIssueUpdated}
        />

        <IssueCreateModal
          isOpen={isCreateOpen}
          onClose={onCreateClose}
          onIssueCreated={onIssueCreated}
        />
      </Box>
    </AdminLayout>
  );
};

export default IssueManagement;
