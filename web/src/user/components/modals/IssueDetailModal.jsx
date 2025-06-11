import React, { useState, useEffect } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  Button,
  VStack,
  HStack,
  Text,
  Badge,
  Divider,
  Grid,
  GridItem,
  Box,
  Avatar,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  IconButton,
  useToast,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Image,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  useDisclosure,
  Textarea,
  FormControl,
  FormLabel,
  Input,
  Select,
  Progress
} from '@chakra-ui/react';
import {
  FiUser,
  FiHome,
  FiCalendar,
  FiClock,
  FiPhone,
  FiMail,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiCheck,
  FiX,
  FiTool,
  FiZap,
  FiDroplet,
  FiWifi,
  FiThermometer,
  FiAlertCircle,
  FiCheckCircle,
  FiFileText,
  FiSend,
  FiMessageSquare,
  FiUpload,
  FiDownload,
  FiAssignmentIn,
  FiPlay,
  FiPause
} from 'react-icons/fi';
import issueService from '../../services/issueService';

const IssueDetailModal = ({ isOpen, onClose, issue, onIssueUpdated }) => {
  const [loading, setLoading] = useState(false);
  const [issueDetails, setIssueDetails] = useState(null);
  const [comments, setComments] = useState([]);
  const [attachments, setAttachments] = useState([]);
  const [activityLog, setActivityLog] = useState([]);
  const [newComment, setNewComment] = useState('');
  const [assigneeId, setAssigneeId] = useState('');
  const [status, setStatus] = useState('');
  const [priority, setPriority] = useState('');
  const [dueDate, setDueDate] = useState('');
  const [resolution, setResolution] = useState('');
  const [activeTab, setActiveTab] = useState(0);
  const [availableAssignees, setAvailableAssignees] = useState([]);
  const toast = useToast();

  useEffect(() => {
    if (isOpen && issue) {
      fetchIssueDetails();
      fetchAvailableAssignees();
    }
  }, [isOpen, issue]);

  const fetchIssueDetails = async () => {
    try {
      setLoading(true);
      const [detailsRes, commentsRes, attachmentsRes, activityRes] = await Promise.all([
        issueService.getIssueDetails(issue.id),
        issueService.getIssueComments(issue.id),
        issueService.getIssueAttachments(issue.id),
        issueService.getIssueActivity(issue.id)
      ]);

      setIssueDetails(detailsRes.data);
      setComments(commentsRes.data || []);
      setAttachments(attachmentsRes.data || []);
      setActivityLog(activityRes.data || []);
      
      // Set current values
      setStatus(detailsRes.data.status);
      setPriority(detailsRes.data.priority);
      setAssigneeId(detailsRes.data.assignee_id || '');
      setDueDate(detailsRes.data.due_date || '');
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch issue details',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const fetchAvailableAssignees = async () => {
    try {
      const response = await issueService.getAvailableAssignees();
      setAvailableAssignees(response.data || []);
    } catch (error) {
      console.error('Failed to fetch assignees:', error);
    }
  };

  const handleUpdateIssue = async () => {
    try {
      const updateData = {
        status,
        priority,
        assignee_id: assigneeId || null,
        due_date: dueDate || null
      };

      await issueService.updateIssue(issue.id, updateData);
      toast({
        title: 'Success',
        description: 'Issue updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onIssueUpdated();
      fetchIssueDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to update issue',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleResolveIssue = async () => {
    if (!resolution.trim()) {
      toast({
        title: 'Error',
        description: 'Please provide resolution details',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      await issueService.resolveIssue(issue.id, {
        resolution: resolution,
        status: 'resolved'
      });
      toast({
        title: 'Success',
        description: 'Issue resolved successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onIssueUpdated();
      fetchIssueDetails();
      setResolution('');
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to resolve issue',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleAddComment = async () => {
    if (!newComment.trim()) return;

    try {
      await issueService.addIssueComment(issue.id, {
        comment: newComment,
        type: 'admin_comment'
      });
      toast({
        title: 'Success',
        description: 'Comment added successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      setNewComment('');
      fetchIssueDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to add comment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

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

  const getProgressPercentage = (status) => {
    switch (status) {
      case 'open': return 10;
      case 'in_progress': return 50;
      case 'resolved': return 90;
      case 'closed': return 100;
      default: return 0;
    }
  };

  const isOverdue = (dueDate) => {
    if (!dueDate) return false;
    const today = new Date();
    const due = new Date(dueDate);
    return due < today;
  };

  if (!issue) return null;

  const CategoryIcon = getCategoryIcon(issue.category);

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <CategoryIcon />
            <Text>Issue #{issue.issue_number}</Text>
            <Badge colorScheme={getStatusColor(issue.status)} ml={2}>
              {issue.status}
            </Badge>
            <Badge colorScheme={getPriorityColor(issue.priority)} ml={1}>
              {issue.priority}
            </Badge>
            {isOverdue(issue.due_date) && (
              <Badge colorScheme="red" ml={1}>
                OVERDUE
              </Badge>
            )}
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          {loading ? (
            <Center py={8}>
              <Spinner size="xl" />
            </Center>
          ) : (
            <VStack spacing={6} align="stretch">
              {/* Issue Overview */}
              <Card>
                <CardBody>
                  <VStack spacing={4} align="stretch">
                    <Text fontSize="xl" fontWeight="bold">{issue.title}</Text>
                    <Text color="gray.600">{issue.description}</Text>
                    
                    <HStack spacing={6}>
                      <Badge 
                        colorScheme={getCategoryColor(issue.category)}
                        leftIcon={<CategoryIcon />}
                      >
                        {issue.category}
                      </Badge>
                      <HStack spacing={1}>
                        <FiCalendar />
                        <Text fontSize="sm" color="gray.600">
                          Reported: {new Date(issue.created_at).toLocaleDateString()}
                        </Text>
                      </HStack>
                      <HStack spacing={1}>
                        <FiHome />
                        <Text fontSize="sm" color="gray.600">
                          {issue.room_number || 'Common Area'}
                        </Text>
                      </HStack>
                    </HStack>

                    <Box>
                      <Text fontSize="sm" color="gray.600" mb={2}>Progress</Text>
                      <Progress
                        value={getProgressPercentage(issue.status)}
                        colorScheme={getStatusColor(issue.status)}
                        size="lg"
                      />
                    </Box>
                  </VStack>
                </CardBody>
              </Card>

              {/* Quick Stats */}
              <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Reporter</StatLabel>
                      <StatNumber fontSize="md">{issue.reporter_name}</StatNumber>
                      <StatHelpText>{issue.reporter_type}</StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Assignee</StatLabel>
                      <StatNumber fontSize="md">
                        {issue.assignee_name || 'Unassigned'}
                      </StatNumber>
                      <StatHelpText>
                        {issue.assignee_name && 'Maintenance Staff'}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Due Date</StatLabel>
                      <StatNumber 
                        fontSize="md"
                        color={isOverdue(issue.due_date) ? 'red.500' : 'inherit'}
                      >
                        {issue.due_date 
                          ? new Date(issue.due_date).toLocaleDateString()
                          : 'No due date'
                        }
                      </StatNumber>
                      <StatHelpText>
                        {issue.due_date && (
                          <Text color={isOverdue(issue.due_date) ? 'red.500' : 'green.500'}>
                            {isOverdue(issue.due_date) ? 'Overdue' : 'On Track'}
                          </Text>
                        )}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Last Updated</StatLabel>
                      <StatNumber fontSize="md">
                        {new Date(issue.updated_at).toLocaleDateString()}
                      </StatNumber>
                      <StatHelpText>
                        {new Date(issue.updated_at).toLocaleTimeString()}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>
              </Grid>

              {/* Issue Management */}
              <Card>
                <CardHeader>
                  <Heading size="md">Issue Management</Heading>
                </CardHeader>
                <CardBody>
                  <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
                    <FormControl>
                      <FormLabel>Status</FormLabel>
                      <Select
                        value={status}
                        onChange={(e) => setStatus(e.target.value)}
                      >
                        <option value="open">Open</option>
                        <option value="in_progress">In Progress</option>
                        <option value="resolved">Resolved</option>
                        <option value="closed">Closed</option>
                        <option value="on_hold">On Hold</option>
                      </Select>
                    </FormControl>

                    <FormControl>
                      <FormLabel>Priority</FormLabel>
                      <Select
                        value={priority}
                        onChange={(e) => setPriority(e.target.value)}
                      >
                        <option value="low">Low</option>
                        <option value="medium">Medium</option>
                        <option value="high">High</option>
                        <option value="urgent">Urgent</option>
                      </Select>
                    </FormControl>

                    <FormControl>
                      <FormLabel>Assignee</FormLabel>
                      <Select
                        value={assigneeId}
                        onChange={(e) => setAssigneeId(e.target.value)}
                      >
                        <option value="">Unassigned</option>
                        {availableAssignees.map((assignee) => (
                          <option key={assignee.id} value={assignee.id}>
                            {assignee.name}
                          </option>
                        ))}
                      </Select>
                    </FormControl>

                    <FormControl>
                      <FormLabel>Due Date</FormLabel>
                      <Input
                        type="date"
                        value={dueDate}
                        onChange={(e) => setDueDate(e.target.value)}
                      />
                    </FormControl>
                  </Grid>

                  <HStack justify="flex-end" mt={4}>
                    <Button
                      colorScheme="blue"
                      onClick={handleUpdateIssue}
                    >
                      Update Issue
                    </Button>
                  </HStack>
                </CardBody>
              </Card>

              {/* Resolution Section */}
              {(issue.status === 'in_progress' || issue.status === 'resolved') && (
                <Card>
                  <CardHeader>
                    <Heading size="md">Issue Resolution</Heading>
                  </CardHeader>
                  <CardBody>
                    <VStack spacing={4} align="stretch">
                      <FormControl>
                        <FormLabel>Resolution Details</FormLabel>
                        <Textarea
                          placeholder="Describe how the issue was resolved..."
                          value={resolution}
                          onChange={(e) => setResolution(e.target.value)}
                          rows={4}
                        />
                      </FormControl>

                      {issue.status !== 'resolved' && (
                        <HStack justify="flex-end">
                          <Button
                            leftIcon={<FiCheck />}
                            colorScheme="green"
                            onClick={handleResolveIssue}
                            isDisabled={!resolution.trim()}
                          >
                            Mark as Resolved
                          </Button>
                        </HStack>
                      )}

                      {issueDetails?.resolution && (
                        <Box p={4} bg="green.50" borderRadius="md">
                          <Text fontWeight="bold" color="green.700" mb={2}>
                            Resolution:
                          </Text>
                          <Text color="green.600">{issueDetails.resolution}</Text>
                        </Box>
                      )}
                    </VStack>
                  </CardBody>
                </Card>
              )}

              {/* Detailed Information Tabs */}
              <Tabs index={activeTab} onChange={setActiveTab}>
                <TabList>
                  <Tab>Comments ({comments.length})</Tab>
                  <Tab>Attachments ({attachments.length})</Tab>
                  <Tab>Activity Log</Tab>
                  <Tab>Reporter Details</Tab>
                </TabList>

                <TabPanels>
                  {/* Comments */}
                  <TabPanel px={0}>
                    <VStack spacing={4} align="stretch">
                      <Card>
                        <CardHeader>
                          <Heading size="md">Add Comment</Heading>
                        </CardHeader>
                        <CardBody>
                          <VStack spacing={3} align="stretch">
                            <Textarea
                              placeholder="Add a comment about this issue..."
                              value={newComment}
                              onChange={(e) => setNewComment(e.target.value)}
                              rows={3}
                            />
                            <HStack justify="flex-end">
                              <Button
                                leftIcon={<FiSend />}
                                colorScheme="blue"
                                size="sm"
                                onClick={handleAddComment}
                                isDisabled={!newComment.trim()}
                              >
                                Add Comment
                              </Button>
                            </HStack>
                          </VStack>
                        </CardBody>
                      </Card>

                      {comments.length === 0 ? (
                        <Center py={8}>
                          <VStack>
                            <FiMessageSquare size={48} color="gray.300" />
                            <Text color="gray.500">No comments yet</Text>
                          </VStack>
                        </Center>
                      ) : (
                        <VStack spacing={4} align="stretch">
                          {comments.map((comment) => (
                            <Card key={comment.id}>
                              <CardBody>
                                <VStack align="start" spacing={2}>
                                  <HStack justify="space-between" w="100%">
                                    <HStack>
                                      <Avatar size="sm" name={comment.author_name} />
                                      <VStack align="start" spacing={0}>
                                        <Text fontWeight="bold" fontSize="sm">
                                          {comment.author_name}
                                        </Text>
                                        <Text fontSize="xs" color="gray.500">
                                          {new Date(comment.created_at).toLocaleString()}
                                        </Text>
                                      </VStack>
                                    </HStack>
                                    <Badge colorScheme={comment.type === 'admin_comment' ? 'blue' : 'gray'}>
                                      {comment.type}
                                    </Badge>
                                  </HStack>
                                  <Text>{comment.comment}</Text>
                                </VStack>
                              </CardBody>
                            </Card>
                          ))}
                        </VStack>
                      )}
                    </VStack>
                  </TabPanel>

                  {/* Attachments */}
                  <TabPanel px={0}>
                    {attachments.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiFileText size={48} color="gray.300" />
                          <Text color="gray.500">No attachments</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                        {attachments.map((attachment) => (
                          <Card key={attachment.id}>
                            <CardBody>
                              <VStack spacing={3}>
                                {attachment.file_type?.startsWith('image/') ? (
                                  <Image
                                    src={attachment.file_url}
                                    alt={attachment.filename}
                                    maxH="200px"
                                    objectFit="cover"
                                    borderRadius="md"
                                  />
                                ) : (
                                  <Center h="100px">
                                    <FiFileText size={48} color="gray.400" />
                                  </Center>
                                )}
                                <VStack spacing={1}>
                                  <Text fontWeight="medium" fontSize="sm" textAlign="center">
                                    {attachment.filename}
                                  </Text>
                                  <Text fontSize="xs" color="gray.500">
                                    {(attachment.file_size / 1024 / 1024).toFixed(2)} MB
                                  </Text>
                                </VStack>
                                <Button
                                  size="sm"
                                  leftIcon={<FiDownload />}
                                  onClick={() => window.open(attachment.file_url, '_blank')}
                                >
                                  Download
                                </Button>
                              </VStack>
                            </CardBody>
                          </Card>
                        ))}
                      </SimpleGrid>
                    )}
                  </TabPanel>

                  {/* Activity Log */}
                  <TabPanel px={0}>
                    {activityLog.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiClock size={48} color="gray.300" />
                          <Text color="gray.500">No activity logged</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {activityLog.map((activity) => (
                          <Card key={activity.id}>
                            <CardBody>
                              <HStack justify="space-between">
                                <VStack align="start" spacing={1}>
                                  <Text fontWeight="medium">{activity.action}</Text>
                                  <Text fontSize="sm" color="gray.600">
                                    {activity.description}
                                  </Text>
                                  <Text fontSize="xs" color="gray.500">
                                    by {activity.user_name}
                                  </Text>
                                </VStack>
                                <Text fontSize="sm" color="gray.500">
                                  {new Date(activity.created_at).toLocaleString()}
                                </Text>
                              </HStack>
                            </CardBody>
                          </Card>
                        ))}
                      </VStack>
                    )}
                  </TabPanel>

                  {/* Reporter Details */}
                  <TabPanel px={0}>
                    <Card>
                      <CardBody>
                        <VStack spacing={6} align="stretch">
                          <HStack spacing={4}>
                            <Avatar 
                              size="xl" 
                              name={issue.reporter_name}
                              src={issueDetails?.reporter_photo}
                            />
                            <VStack align="start" spacing={2}>
                              <Text fontSize="xl" fontWeight="bold">
                                {issue.reporter_name}
                              </Text>
                              <Badge colorScheme="blue">
                                {issue.reporter_type}
                              </Badge>
                            </VStack>
                          </HStack>

                          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                            <VStack align="start" spacing={3}>
                              <Text fontWeight="bold">Contact Information</Text>
                              <HStack>
                                <FiMail />
                                <Text>{issueDetails?.reporter_email}</Text>
                              </HStack>
                              <HStack>
                                <FiPhone />
                                <Text>{issueDetails?.reporter_phone}</Text>
                              </HStack>
                            </VStack>

                            <VStack align="start" spacing={3}>
                              <Text fontWeight="bold">Room Information</Text>
                              <HStack>
                                <FiHome />
                                <Text>{issue.room_number || 'No room assigned'}</Text>
                              </HStack>
                              <Text fontSize="sm" color="gray.600">
                                Reports filed: {issueDetails?.total_reports || 0}
                              </Text>
                            </VStack>
                          </SimpleGrid>
                        </VStack>
                      </CardBody>
                    </Card>
                  </TabPanel>
                </TabPanels>
              </Tabs>
            </VStack>
          )}
        </ModalBody>

        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={onClose}>
            Close
          </Button>
          <Button colorScheme="blue" onClick={() => {/* TODO: Export issue details */}}>
            Export Details
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default IssueDetailModal;
