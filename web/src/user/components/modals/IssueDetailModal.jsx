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
      <ModalContent maxH="90vh" overflowY="auto" maxW="1200px">
        <ModalHeader>
          <HStack>
            <CategoryIcon />
            <Text>Issue #{issueId}</Text>
            <Badge colorScheme={getStatusColor(statusValue)} ml={2}>
              {statusValue}
            </Badge>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />        <ModalBody>
          {loading ? (
            <Center py={8}>
              <Spinner size="xl" />
            </Center>
          ) : (
            <Grid templateColumns={{ base: '1fr', lg: '1fr 400px' }} gap={6}>
              {/* Left Column - Issue Information */}
              <VStack spacing={4} align="stretch">
                {/* Issue Overview */}
                <Card>
                  <CardBody p={4}>
                    <VStack spacing={3} align="stretch">
                      <Text fontSize="lg" fontWeight="bold" lineHeight="1.2">
                        {description}
                      </Text>

                      <Grid templateColumns="repeat(2, 1fr)" gap={3}>
                        <VStack align="start" spacing={0}>
                          <Text fontSize="xs" color="gray.600">Tenant ID</Text>
                          <Text fontWeight="medium" fontSize="sm">{tenantId}</Text>
                        </VStack>
                        
                        <VStack align="start" spacing={0}>
                          <Text fontSize="xs" color="gray.600">Reported Date</Text>
                          <Text fontWeight="medium" fontSize="sm">
                            {reportedAt ? formatDateTime(reportedAt) : 'N/A'}
                          </Text>
                        </VStack>
                        
                        <VStack align="start" spacing={0}>
                          <Text fontSize="xs" color="gray.600">Status</Text>
                          <Badge colorScheme={getStatusColor(statusValue)} size="sm">
                            {statusValue}
                          </Badge>
                        </VStack>
                        
                        {resolvedAt && (
                          <VStack align="start" spacing={0}>
                            <Text fontSize="xs" color="gray.600">Resolved Date</Text>
                            <Text fontWeight="medium" fontSize="sm">
                              {formatDateTime(resolvedAt)}
                            </Text>
                          </VStack>
                        )}
                      </Grid>

                      <Box>
                        <Text fontSize="xs" color="gray.600" mb={1}>Progress</Text>
                        <Progress
                          value={getProgressPercentage(currentIssue.status)}
                          colorScheme={getStatusColor(currentIssue.status)}
                          size="md"
                          borderRadius="full"
                        />
                      </Box>
                    </VStack>
                  </CardBody>
                </Card>

                {/* Reporter Information */}
                <Card>
                  <CardBody p={4}>
                    <Heading size="sm" mb={3}>Reporter Information</Heading>
                    <Grid templateColumns="repeat(3, 1fr)" gap={3}>
                      <VStack align="start" spacing={0}>
                        <Text fontSize="xs" color="gray.600">Name</Text>
                        <Text fontWeight="medium" fontSize="sm">{reporterName}</Text>
                      </VStack>
                      
                      <VStack align="start" spacing={0}>
                        <Text fontSize="xs" color="gray.600">Email</Text>
                        <Text fontWeight="medium" fontSize="sm">{reporterEmail}</Text>
                      </VStack>
                      
                      <VStack align="start" spacing={0}>
                        <Text fontSize="xs" color="gray.600">Role</Text>
                        <Text fontWeight="medium" fontSize="sm">{reporterRole}</Text>
                      </VStack>
                    </Grid>
                  </CardBody>
                </Card>

                {/* Status Management */}
                <Card>
                  <CardBody p={4}>
                    <Heading size="sm" mb={3}>Status Management</Heading>
                    <VStack spacing={3} align="stretch">
                      <HStack>
                        <FormControl flex={1}>
                          <FormLabel fontSize="sm">Update Status</FormLabel>
                          <Select
                            value={status}
                            onChange={(e) => setStatus(e.target.value)}
                            size="sm"
                          >
                            <option value="open">Open</option>
                            <option value="in_progress">In Progress</option>
                            <option value="resolved">Resolved</option>
                            <option value="closed">Closed</option>
                          </Select>
                        </FormControl>
                        <Button
                          colorScheme="blue"
                          onClick={handleUpdateStatus}
                          isDisabled={status === currentIssue.status}
                          size="sm"
                          mt={6}
                        >
                          Update
                        </Button>
                      </HStack>
                    </VStack>
                  </CardBody>
                </Card>

                {/* Resolution Section */}
                {status === 'resolved' && (
                  <Card>
                    <CardBody p={4}>
                      <Heading size="sm" mb={3}>Resolution</Heading>
                      <VStack spacing={3} align="stretch">
                        <FormControl>
                          <FormLabel fontSize="sm">Resolution Details</FormLabel>
                          <Textarea
                            placeholder="Describe how the issue was resolved..."
                            value={resolution}
                            onChange={(e) => setResolution(e.target.value)}
                            rows={3}
                            size="sm"
                          />
                        </FormControl>

                        {currentIssue.status !== 'resolved' && (
                          <HStack justify="flex-end">
                            <Button
                              leftIcon={<FiCheck />}
                              colorScheme="green"
                              onClick={handleResolveIssue}
                              isDisabled={!resolution.trim()}
                              size="sm"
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

              {/* Right Column - Large Image Attachment */}
              <Box>
                <Card h="fit-content" position="sticky" top={0}>
                  <CardBody p={4}>
                    <Heading size="sm" mb={3}>Issue attachment</Heading>
                    {imageLoading ? (
                      <Center py={8}>
                        <VStack>
                          <Spinner size="lg" />
                          <Text fontSize="sm" color="gray.600">Loading image...</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <Box>
                        {imageBase64 ? (
                          <Image
                            src={`data:${imageFileType};base64,${imageBase64}`}
                            alt="Issue attachment"
                            w="100%"
                            maxH="600px"
                            objectFit="contain"
                            borderRadius="md"
                            border="2px solid"
                            borderColor="gray.200"
                            cursor="zoom-in"
                            _hover={{
                              borderColor: "gray.300",
                              shadow: "lg"
                            }}
                            onClick={() => {
                              // Optional: Add zoom functionality here
                              window.open(`data:${imageFileType};base64,${imageBase64}`, '_blank');
                            }}
                          />
                        ) : (
                          <VStack py={8} spacing={3}>
                            <FiAlertCircle size={48} color="gray.400" />
                            <Text color="gray.500" fontSize="sm" textAlign="center">
                              No image available for this issue
                            </Text>
                          </VStack>
                        )}
                      </Box>
                    )}
                  </CardBody>
                </Card>              </Box>
            </Grid>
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
