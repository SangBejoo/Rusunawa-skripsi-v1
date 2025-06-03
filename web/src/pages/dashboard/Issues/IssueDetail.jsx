import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  Badge,
  HStack,
  VStack,
  Card,
  CardHeader,
  CardBody,
  SimpleGrid,
  Divider,
  Spinner,
  Alert,
  AlertIcon,
  Textarea,
  useToast,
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
  useColorModeValue,
  Avatar
} from '@chakra-ui/react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FiArrowLeft, FiCheck, FiRefreshCw, FiArchive, FiMessageCircle } from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import issueService from '../../../services/issueService';

const IssueDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [issue, setIssue] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [processing, setProcessing] = useState(false);
  const [comment, setComment] = useState('');
  const [actionType, setActionType] = useState('');
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  useEffect(() => {
    fetchIssueDetails();
  }, [id]);
  
  const fetchIssueDetails = async () => {
    setLoading(true);
    try {
      const response = await issueService.getIssue(id);
      setIssue(response.issue);
      setError(null);
    } catch (error) {
      console.error('Failed to fetch issue details:', error);
      setError('Failed to load issue details. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleActionClick = (type) => {
    setActionType(type);
    setComment('');
    onOpen();
  };
  
  const handleActionSubmit = async () => {
    setProcessing(true);
    try {
      let status = '';
      let message = '';
      
      switch(actionType) {
        case 'start':
          status = 'in_progress';
          message = 'Issue marked as in progress';
          break;
        case 'resolve':
          status = 'resolved';
          message = 'Issue marked as resolved';
          break;
        case 'close':
          status = 'closed';
          message = 'Issue closed successfully';
          break;
        case 'reopen':
          status = 'open';
          message = 'Issue reopened successfully';
          break;
        case 'comment':
          await issueService.addIssueComment(id, comment);
          toast({
            title: 'Comment added',
            status: 'success',
            duration: 3000,
            isClosable: true,
          });
          onClose();
          setProcessing(false);
          fetchIssueDetails();
          return;
      }
      
      if (status) {
        await issueService.updateIssueStatus(id, status, comment);
        
        toast({
          title: 'Success',
          description: message,
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        
        fetchIssueDetails();
      }
      
      onClose();
    } catch (error) {
      toast({
        title: 'Action failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessing(false);
    }
  };
  
  // Format date
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    try {
      const date = new Date(timestamp);
      
      return date.toLocaleDateString('id-ID', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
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
  
  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" minH="400px">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </DashboardLayout>
    );
  }
  
  if (error || !issue) {
    return (
      <DashboardLayout>
        <Box p={4}>
          <Button 
            leftIcon={<FiArrowLeft />} 
            onClick={() => navigate('/admin/issues')} 
            mb={4}
          >
            Back to Issues
          </Button>
          
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Issue not found'}
          </Alert>
        </Box>
      </DashboardLayout>
    );
  }
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Button 
          leftIcon={<FiArrowLeft />} 
          onClick={() => navigate('/admin/issues')} 
          mb={4}
          variant="outline"
        >
          Back to Issues
        </Button>
        
        <Flex 
          justifyContent="space-between" 
          alignItems={{ base: 'start', md: 'center' }}
          flexDirection={{ base: 'column', md: 'row' }}
          mb={6}
          gap={2}
        >
          <Box>
            <Heading as="h1" size="lg">Issue #{issue.issueId}</Heading>
            <Text color="gray.500">Reported on {formatDate(issue.reportedAt)}</Text>
          </Box>
          
          <HStack>
            <Badge 
              colorScheme={getStatusColor(issue.status)} 
              fontSize="md" 
              px={3} 
              py={1} 
              borderRadius="md"
            >
              {getStatusDisplay(issue.status)}
            </Badge>
            
            {issue.status === 'open' && (
              <Button 
                colorScheme="orange" 
                leftIcon={<FiRefreshCw />}
                onClick={() => handleActionClick('start')}
              >
                Start Working
              </Button>
            )}
            
            {(issue.status === 'open' || issue.status === 'in_progress') && (
              <Button 
                colorScheme="green" 
                leftIcon={<FiCheck />}
                onClick={() => handleActionClick('resolve')}
              >
                Mark Resolved
              </Button>
            )}
            
            {issue.status === 'resolved' && (
              <Button 
                colorScheme="gray" 
                leftIcon={<FiArchive />}
                onClick={() => handleActionClick('close')}
              >
                Close Issue
              </Button>
            )}
            
            {issue.status === 'closed' && (
              <Button 
                colorScheme="blue" 
                leftIcon={<FiRefreshCw />}
                onClick={() => handleActionClick('reopen')}
              >
                Reopen Issue
              </Button>
            )}
          </HStack>
        </Flex>
        
        <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
          {/* Issue Details */}
          <Box>
            <Card bg={bgColor}>
              <CardHeader pb={0}>
                <Heading size="md">Issue Details</Heading>
              </CardHeader>
              <CardBody>
                <Box mb={4} pb={4} borderBottomWidth={1} borderColor={borderColor}>
                  <Text fontWeight="bold" mb={2}>Description</Text>
                  <Text>{issue.description}</Text>
                </Box>
                
                <SimpleGrid columns={2} spacing={4}>
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Reported By</Text>
                    <Flex align="center">
                      <Avatar size="sm" name={issue.reporter?.fullName} mr={2} />
                      <Text>{issue.reporter?.fullName || 'N/A'}</Text>
                    </Flex>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Email</Text>
                    <Text>{issue.reporter?.email || 'N/A'}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Booking ID</Text>
                    <Text as={Link} to={`/admin/bookings/${issue.bookingId}`} color="brand.500">
                      #{issue.bookingId}
                    </Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Status</Text>
                    <Badge colorScheme={getStatusColor(issue.status)}>
                      {getStatusDisplay(issue.status)}
                    </Badge>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Reported Date</Text>
                    <Text>{formatDate(issue.reportedAt)}</Text>
                  </Box>
                  
                  {issue.resolvedAt && (
                    <Box>
                      <Text fontWeight="bold" fontSize="sm" color="gray.500">Resolved Date</Text>
                      <Text>{formatDate(issue.resolvedAt)}</Text>
                    </Box>
                  )}
                </SimpleGrid>
                
                <Button 
                  mt={6} 
                  leftIcon={<FiMessageCircle />} 
                  colorScheme="brand"
                  onClick={() => handleActionClick('comment')}
                >
                  Add Comment
                </Button>
              </CardBody>
            </Card>
            
            {/* History / Comments */}
            <Card bg={bgColor} mt={4}>
              <CardHeader pb={0}>
                <Heading size="md">Issue History</Heading>
              </CardHeader>
              <CardBody>
                {issue.history && issue.history.length > 0 ? (
                  <VStack spacing={4} align="stretch">
                    {issue.history.map((event, index) => (
                      <Card key={index} variant="outline">
                        <CardBody>
                          <Flex justifyContent="space-between" mb={2}>
                            <HStack>
                              <Avatar size="sm" name={event.user?.name} />
                              <Text fontWeight="bold">{event.user?.name || 'System'}</Text>
                            </HStack>
                            <Text fontSize="sm" color="gray.500">
                              {formatDate(event.timestamp)}
                            </Text>
                          </Flex>
                          <Text>{event.action}</Text>
                          {event.comment && (
                            <Box mt={2} bg="gray.50" p={2} borderRadius="md">
                              <Text fontStyle="italic">"{event.comment}"</Text>
                            </Box>
                          )}
                        </CardBody>
                      </Card>
                    ))}
                  </VStack>
                ) : (
                  <Text color="gray.500">No history available for this issue.</Text>
                )}
              </CardBody>
            </Card>
          </Box>
          
          {/* Booking Information */}
          <VStack spacing={4} align="stretch">
            {/* Booking Details */}
            <Card bg={bgColor}>
              <CardHeader pb={0}>
                <Heading size="md">Booking Information</Heading>
              </CardHeader>
              <CardBody>
                {issue.booking ? (
                  <>
                    <SimpleGrid columns={2} spacing={4}>
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Booking ID</Text>
                        <Text>#{issue.bookingId}</Text>
                      </Box>
                      
                      <Box>
                        <Text fontWeight="bold" fontSize="sm" color="gray.500">Status</Text>
                        <Badge>
                          {issue.booking.status || 'Unknown'}
                        </Badge>
                      </Box>
                      
                      {issue.booking.room && (
                        <>
                          <Box>
                            <Text fontWeight="bold" fontSize="sm" color="gray.500">Room</Text>
                            <Text>{issue.booking.room.name || 'N/A'}</Text>
                          </Box>
                          
                          <Box>
                            <Text fontWeight="bold" fontSize="sm" color="gray.500">Room Type</Text>
                            <Text>{issue.booking.room.classification || 'N/A'}</Text>
                          </Box>
                        </>
                      )}
                      
                      {issue.booking.tenant && (
                        <>
                          <Box>
                            <Text fontWeight="bold" fontSize="sm" color="gray.500">Tenant</Text>
                            <Text>{issue.booking.tenant.name || 'N/A'}</Text>
                          </Box>
                          
                          <Box>
                            <Text fontWeight="bold" fontSize="sm" color="gray.500">Tenant Email</Text>
                            <Text>{issue.booking.tenant.email || 'N/A'}</Text>
                          </Box>
                        </>
                      )}
                    </SimpleGrid>
                    
                    <Button 
                      mt={4}
                      size="sm"
                      as={Link}
                      to={`/admin/bookings/${issue.bookingId}`}
                    >
                      View Booking Details
                    </Button>
                  </>
                ) : (
                  <Text>Booking information not available</Text>
                )}
              </CardBody>
            </Card>
          </VStack>
        </SimpleGrid>
      </Box>
      
      {/* Action Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {actionType === 'start' && 'Start Working on Issue'}
            {actionType === 'resolve' && 'Mark Issue as Resolved'}
            {actionType === 'close' && 'Close Issue'}
            {actionType === 'reopen' && 'Reopen Issue'}
            {actionType === 'comment' && 'Add Comment'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {actionType !== 'comment' && (
              <Text mb={4}>
                {actionType === 'start' && 'This will mark the issue as being worked on.'}
                {actionType === 'resolve' && 'This will mark the issue as resolved.'}
                {actionType === 'close' && 'This will close the issue permanently.'}
                {actionType === 'reopen' && 'This will reopen the issue for further action.'}
              </Text>
            )}
            
            <FormControl>
              <FormLabel>{actionType === 'comment' ? 'Comment' : 'Comment (optional)'}</FormLabel>
              <Textarea
                value={comment}
                onChange={(e) => setComment(e.target.value)}
                placeholder={actionType === 'comment' ? 'Add your comment here...' : 'Add any relevant notes...'}
                isRequired={actionType === 'comment'}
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
              isDisabled={actionType === 'comment' && !comment.trim()}
            >
              {actionType === 'comment' ? 'Add Comment' : 'Confirm'}
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </DashboardLayout>
  );
};

export default IssueDetail;
