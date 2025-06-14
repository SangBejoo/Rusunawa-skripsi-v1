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
  Grid,
  Box,
  useToast,
  Spinner,
  Center,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Image,
  FormControl,
  FormLabel,
  Select,
  Textarea,
  Progress
} from '@chakra-ui/react';
import {
  FiUser,
  FiCalendar,
  FiTool,
  FiZap,
  FiDroplet,
  FiWifi,
  FiThermometer,
  FiHome,
  FiAlertCircle,
  FiCheck
} from 'react-icons/fi';
import issueService from '../../services/issueService';

const IssueDetailModal = ({ isOpen, onClose, issue, onIssueUpdated }) => {
  const [loading, setLoading] = useState(false);
  const [issueDetails, setIssueDetails] = useState(null);
  const [issueImage, setIssueImage] = useState(null);
  const [imageLoading, setImageLoading] = useState(false);
  const [status, setStatus] = useState('');
  const [resolution, setResolution] = useState('');
  const [imageBase64, setImageBase64] = useState(null);
  const [imageFileType, setImageFileType] = useState('image/jpeg');
  const toast = useToast();
  useEffect(() => {
    if (isOpen && issue) {
      const issueId = issue.issueId || issue.issue_id;
      if (issueId !== undefined && issueId !== null) {
        fetchIssueDetails();
        fetchIssueImage();
      }
    }
  }, [isOpen, issue]);
  const fetchIssueDetails = async () => {
    const issueId = issue?.issueId || issue?.issue_id;
    if (!issue || issueId === undefined || issueId === null) return;
    try {
      setLoading(true);
      const response = await issueService.getIssueDetails(issueId);
      
      // Handle different response structures
      const issueData = response.issue || response.data || response;
      setIssueDetails(issueData);
      setStatus(issueData.status || issue.status);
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
  const fetchIssueImage = async () => {
    const issueId = issue?.issueId || issue?.issue_id;
    if (!issue || issueId === undefined || issueId === null) return;
    try {
      setImageLoading(true);
      const response = await issueService.getIssueImage(issueId);
      // Debug: log the response
      console.log('Fetched image response:', response);
      const imageContent = response.imageContent || response.image_content || response.data?.image_content;
      const fileType = response.fileType || response.file_type || 'image/jpeg';
      if (imageContent && typeof imageContent === 'string' && imageContent.length > 10) {
        setImageBase64(imageContent);
        setImageFileType(fileType);
      } else {
        setImageBase64(null);
      }
    } catch (error) {
      setImageBase64(null);
      console.error('Failed to fetch issue image:', error);
    } finally {
      setImageLoading(false);
    }
  };
  const handleUpdateStatus = async () => {
    const issueId = issue?.issueId || issue?.issue_id;
    if (!issue || issueId === undefined || issueId === null) return;
    try {
      await issueService.updateIssueStatus(issueId, {
        status
      });
      toast({
        title: 'Success',
        description: 'Issue status updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onIssueUpdated();
      fetchIssueDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to update issue status',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  const handleResolveIssue = async () => {
    const issueId = issue?.issueId || issue?.issue_id;
    if (!issue || issueId === undefined || issueId === null) return;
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
      await issueService.resolveIssue(issueId, {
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

  const getStatusColor = (status) => {
    switch (status) {
      case 'open': return 'orange';
      case 'in_progress': return 'blue';
      case 'resolved': return 'green';
      case 'closed': return 'gray';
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

  const getProgressPercentage = (status) => {
    switch (status) {
      case 'open': return 10;
      case 'in_progress': return 50;
      case 'resolved': return 90;
      case 'closed': return 100;
      default: return 0;
    }
  };

  const formatDateTime = (timestamp) => {
    if (!timestamp) return 'N/A';
    try {
      return new Date(timestamp).toLocaleString();
    } catch (error) {
      return 'N/A';
    }
  };

  if (!issue) return null;

  const currentIssue = issueDetails || issue;
  // Map backend fields to frontend expected fields for display
  const issueId = currentIssue.issueId || currentIssue.issue_id || 'N/A';
  const tenantId = currentIssue.tenantId || currentIssue.tenant_id || 'N/A';
  const description = currentIssue.description || 'N/A';
  const statusValue = currentIssue.status || 'N/A';
  const reportedAt = currentIssue.reportedAt || currentIssue.reported_at || null;
  const resolvedAt = currentIssue.resolvedAt || currentIssue.resolved_at || null;
  const reporter = currentIssue.reporter || {};
  const reporterName = reporter.fullName || reporter.full_name || 'N/A';
  const reporterEmail = reporter.email || 'N/A';
  const reporterRole = (reporter.role && (reporter.role.name || reporter.role_name)) || 'N/A';

  const CategoryIcon = getCategoryIcon(currentIssue.category || 'general');

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <CategoryIcon />
            <Text>Issue #{issueId}</Text>
            <Badge colorScheme={getStatusColor(statusValue)} ml={2}>
              {statusValue}
            </Badge>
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
                    <Text fontSize="xl" fontWeight="bold">
                      {description}
                    </Text>

                    <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
                      <VStack align="start" spacing={1}>
                        <Text fontSize="sm" color="gray.600">Tenant ID</Text>
                        <Text fontWeight="medium">{tenantId}</Text>
                      </VStack>
                      
                      <VStack align="start" spacing={1}>
                        <Text fontSize="sm" color="gray.600">Reported Date</Text>
                        <Text fontWeight="medium">
                          {reportedAt ? formatDateTime(reportedAt) : 'N/A'}
                        </Text>
                      </VStack>
                      
                      <VStack align="start" spacing={1}>
                        <Text fontSize="sm" color="gray.600">Status</Text>
                        <Badge colorScheme={getStatusColor(statusValue)}>
                          {statusValue}
                        </Badge>
                      </VStack>
                      
                      {resolvedAt && (
                        <VStack align="start" spacing={1}>
                          <Text fontSize="sm" color="gray.600">Resolved Date</Text>
                          <Text fontWeight="medium">
                            {formatDateTime(resolvedAt)}
                          </Text>
                        </VStack>
                      )}
                    </Grid>

                    <Box>
                      <Text fontSize="sm" color="gray.600" mb={2}>Progress</Text>
                      <Progress
                        value={getProgressPercentage(currentIssue.status)}
                        colorScheme={getStatusColor(currentIssue.status)}
                        size="lg"
                      />
                    </Box>
                  </VStack>
                </CardBody>
              </Card>

              {/* Reporter Information */}
              <Card>
                <CardHeader>
                  <Heading size="md">Reporter Information</Heading>
                </CardHeader>
                <CardBody>
                  <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
                    <VStack align="start" spacing={1}>
                      <Text fontSize="sm" color="gray.600">Name</Text>
                      <Text fontWeight="medium">{reporterName}</Text>
                    </VStack>
                    
                    <VStack align="start" spacing={1}>
                      <Text fontSize="sm" color="gray.600">Email</Text>
                      <Text fontWeight="medium">{reporterEmail}</Text>
                    </VStack>
                    
                    <VStack align="start" spacing={1}>
                      <Text fontSize="sm" color="gray.600">Role</Text>
                      <Text fontWeight="medium">{reporterRole}</Text>
                    </VStack>
                  </Grid>
                </CardBody>
              </Card>

              {/* Image Attachment */}
              <Card>
                <CardHeader>
                  <Heading size="md">Attachment</Heading>
                </CardHeader>
                <CardBody>
                  {imageLoading ? (
                    <Center py={8}>
                      <Spinner size="lg" />
                      <Text ml={3}>Loading image...</Text>
                    </Center>                  ) : (
                    <Box>
                      {imageBase64 ? (
                        <Image
                          src={`data:${imageFileType};base64,${imageBase64}`}
                          alt="Issue attachment"
                          maxH="400px"
                          maxW="100%"
                          objectFit="contain"
                          borderRadius="md"
                          border="1px solid"
                          borderColor="gray.200"
                          cursor="zoom-in"
                        />
                      ) : (
                        <VStack>
                          <FiAlertCircle size={48} color="gray.400" />
                          <Text color="gray.500">No image available for this issue</Text>
                        </VStack>
                      )}
                    </Box>
                  )}
                </CardBody>
              </Card>

              {/* Status Management */}
              <Card>
                <CardHeader>
                  <Heading size="md">Status Management</Heading>
                </CardHeader>
                <CardBody>
                  <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={4}>
                    <FormControl>
                      <FormLabel>Update Status</FormLabel>
                      <Select
                        value={status}
                        onChange={(e) => setStatus(e.target.value)}
                      >
                        <option value="open">Open</option>
                        <option value="in_progress">In Progress</option>
                        <option value="resolved">Resolved</option>
                        <option value="closed">Closed</option>
                      </Select>
                    </FormControl>
                  </Grid>

                  <HStack justify="flex-end" mt={4}>
                    <Button
                      colorScheme="blue"
                      onClick={handleUpdateStatus}
                      isDisabled={status === currentIssue.status}
                    >
                      Update Status
                    </Button>
                  </HStack>
                </CardBody>
              </Card>

              {/* Resolution Section */}
              {status === 'resolved' && (
                <Card>
                  <CardHeader>
                    <Heading size="md">Resolution</Heading>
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

                      {currentIssue.status !== 'resolved' && (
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
                    </VStack>
                  </CardBody>
                </Card>
              )}
            </VStack>
          )}
        </ModalBody>

        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={onClose}>
            Close
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default IssueDetailModal;
