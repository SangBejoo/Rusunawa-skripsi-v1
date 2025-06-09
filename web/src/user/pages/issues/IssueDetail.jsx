import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Divider,
  Flex,
  FormControl,
  FormLabel,
  Heading,
  HStack,
  IconButton,
  Image,
  Input,
  Select,
  Text,
  Textarea,
  VStack,
  Badge,
  Card,
  CardBody,
  Avatar,
  useColorModeValue,
  useToast,
  Spinner,
  Alert,
  AlertIcon
} from '@chakra-ui/react';
import { FiArrowLeft, FiMessageSquare, FiSend, FiCheck, FiX, FiImage } from 'react-icons/fi';
import { useNavigate, useParams } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import issueService from '../../services/issueService';
import { sendIssueStatusNotification } from '../../utils/notificationHelper';

const IssueDetail = () => {
  const { issueId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [issue, setIssue] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [comment, setComment] = useState('');
  const [updating, setUpdating] = useState(false);
  const [status, setStatus] = useState('');
  const [selectedImage, setSelectedImage] = useState(null);
  
  // Fetch issue data
  useEffect(() => {
    const fetchIssue = async () => {
      setLoading(true);
      try {
        const response = await issueService.getIssueById(issueId);
        setIssue(response.data);
        setStatus(response.data.status);
        setError(null);
      } catch (error) {
        console.error(`Error fetching issue ${issueId}:`, error);
        setError(error.message || 'Failed to fetch issue details');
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
    
    fetchIssue();
  }, [issueId, toast]);
  
  const handleAddComment = async () => {
    if (!comment.trim()) return;
    
    try {
      const response = await issueService.addComment(issueId, comment);
      
      // Update the issue with the new comment
      setIssue(prev => ({
        ...prev,
        comments: [...(prev.comments || []), response.data]
      }));
      
      setComment('');
      
      toast({
        title: 'Comment added',
        description: 'Your comment has been added successfully',
        status: 'success',
        duration: 2000,
        isClosable: true
      });
    } catch (error) {
      console.error('Error adding comment:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to add comment',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
    }
  };
  
  const handleStatusUpdate = async () => {
    if (status === issue.status) return;
    
    setUpdating(true);
    
    try {
      const response = await issueService.updateIssueStatus(issueId, status);
      
      setIssue(prev => ({
        ...prev,
        status: status
      }));
      
      // Send notification to tenant
      if (issue.tenant?.id) {
        await sendIssueStatusNotification(issueId, issue.tenant.id, status);
      }
      
      toast({
        title: 'Status updated',
        description: `Issue status changed to ${status.replace('_', ' ')}`,
        status: 'success',
        duration: 3000,
        isClosable: true
      });
    } catch (error) {
      console.error('Error updating issue status:', error);
      setStatus(issue.status); // Reset to original status
      toast({
        title: 'Error',
        description: error.message || 'Failed to update issue status',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
    } finally {
      setUpdating(false);
    }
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
  
  if (loading) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          <Spinner size="xl" color="blue.500" />
          <Text mt={4}>Loading issue details...</Text>
        </Box>
      </AdminLayout>
    );
  }
  
  if (error) {
    return (
      <AdminLayout>
        <Alert status="error" borderRadius="md" mb={5}>
          <AlertIcon />
          {error}
        </Alert>
        <Button 
          leftIcon={<FiArrowLeft />}
          onClick={() => navigate('/admin/issues')}
          colorScheme="blue"
        >
          Back to Issues
        </Button>
      </AdminLayout>
    );
  }
  
  if (!issue) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          <Alert status="error">
            <AlertIcon />
            Issue not found
          </Alert>
          <Button
            mt={4}
            leftIcon={<FiArrowLeft />}
            onClick={() => navigate('/admin/issues')}
            colorScheme="blue"
          >
            Back to Issues
          </Button>
        </Box>
      </AdminLayout>
    );
  }
  
  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <HStack>
            <IconButton
              icon={<FiArrowLeft />}
              variant="ghost"
              onClick={() => navigate('/admin/issues')}
              aria-label="Back to issues list"
            />
            <Heading size="lg">Issue #{issue.id}</Heading>
          </HStack>
        </Flex>
        
        <Box 
          bg="white" 
          p={6} 
          shadow="sm" 
          borderRadius="lg" 
          mb={5}
        >
          <Flex 
            direction={{ base: 'column', md: 'row' }} 
            justify="space-between" 
            mb={6}
          >
            <Box mb={{ base: 4, md: 0 }}>
              <Text fontSize="sm" fontWeight="bold" color="gray.500">Status</Text>
              <HStack>
                <Select
                  value={status}
                  onChange={(e) => setStatus(e.target.value)}
                  w="200px"
                  variant="filled"
                >
                  <option value="open">Open</option>
                  <option value="in_progress">In Progress</option>
                  <option value="resolved">Resolved</option>
                  <option value="closed">Closed</option>
                </Select>
                
                <Button
                  colorScheme="brand"
                  size="sm"
                  onClick={handleStatusUpdate}
                  isLoading={updating}
                  isDisabled={status === issue.status}
                >
                  Update
                </Button>
              </HStack>
              
              <Box mt={3}>
                <Text fontSize="sm" fontWeight="bold" color="gray.500">
                  Current Status
                </Text>
                <Badge 
                  colorScheme={getStatusColor(issue.status)} 
                  variant="solid"
                  px={2}
                  py={1}
                  mt={1}
                >
                  {issue.status?.replace('_', ' ').charAt(0).toUpperCase() + 
                   issue.status?.replace('_', ' ').slice(1) || 'Unknown'}
                </Badge>
              </Box>
            </Box>
            
            <Box>
              <Text fontSize="sm" fontWeight="bold" color="gray.500">Created On</Text>
              <Text>
                {issue.createdAt ? format(new Date(issue.createdAt), 'PPpp') : 'Unknown date'}
              </Text>
              
              <Text fontSize="sm" fontWeight="bold" color="gray.500" mt={3}>Priority</Text>
              <Badge 
                colorScheme={getPriorityColor(issue.priority)} 
                variant="subtle"
                px={2}
                py={1}
                mt={1}
              >
                {issue.priority?.charAt(0).toUpperCase() + issue.priority?.slice(1) || 'Unknown'}
              </Badge>
            </Box>
          </Flex>
          
          <Divider my={4} />
          
          <Box mb={5}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500">Issue Description</Text>
            <Text mt={2}>{issue.description || 'No description provided'}</Text>
          </Box>
          
          <Divider my={4} />
          
          <Box mb={5}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500" mb={3}>Issue Images</Text>
            {issue.images && issue.images.length > 0 ? (
              <Flex wrap="wrap" gap={4}>
                {issue.images.map((image, index) => (
                  <Box 
                    key={index} 
                    cursor="pointer"
                    onClick={() => setSelectedImage(image)}
                  >
                    <Image 
                      src={image.url} 
                      alt={`Issue image ${index + 1}`} 
                      boxSize="100px"
                      objectFit="cover"
                      borderRadius="md"
                    />
                  </Box>
                ))}
              </Flex>
            ) : (
              <Text color="gray.500">No images attached</Text>
            )}
          </Box>
          
          <Box>
            <Text fontSize="sm" fontWeight="bold" color="gray.500" mb={2}>Tenant Information</Text>
            <Box p={4} bg="gray.50" borderRadius="md">
              <Text fontWeight="medium">{issue.tenant?.name || 'Unknown tenant'}</Text>
              <Text>{issue.tenant?.email || 'No email provided'}</Text>
              <Text>{issue.tenant?.phone || 'No phone provided'}</Text>
            </Box>
          </Box>
          
          <Box mt={4}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500" mb={2}>Room Information</Text>
            <Box p={4} bg="gray.50" borderRadius="md">
              <Text fontWeight="medium">{issue.room?.name || 'Unknown room'}</Text>
              <Text>{issue.room?.building || 'No building information'}</Text>
            </Box>
          </Box>
        </Box>
        
        <Box 
          bg="white" 
          p={6} 
          shadow="sm" 
          borderRadius="lg"
        >
          <Heading size="md" mb={4}>Comments</Heading>
          
          <VStack spacing={4} align="stretch">
            {issue.comments && issue.comments.length > 0 ? (
              issue.comments.map(comment => (
                <Card key={comment.id} variant="outline">
                  <CardBody>
                    <Flex mb={3}>
                      <Avatar 
                        size="sm" 
                        name={comment.userName || comment.user?.name || 'User'}
                        bg={comment.userRole === 'admin' || comment.user?.role?.name === 'admin' ? 'blue.500' : 'green.500'}
                      />
                      <Box ml={3}>
                        <Text fontWeight="bold">{comment.userName || comment.user?.name || 'Unknown user'}</Text>
                        <Text fontSize="xs" color="gray.500">
                          {comment.createdAt ? format(new Date(comment.createdAt), 'PPp') : 'Unknown date'}
                        </Text>
                      </Box>
                      <Badge 
                        ml="auto" 
                        colorScheme={
                          comment.userRole === 'admin' || comment.user?.role?.name === 'admin' ? 'blue' : 'green'
                        }
                      >
                        {comment.userRole || comment.user?.role?.name || 'user'}
                      </Badge>
                    </Flex>
                    <Text>{comment.content || comment.text || 'No content'}</Text>
                  </CardBody>
                </Card>
              ))
            ) : (
              <Text color="gray.500" textAlign="center" py={4}>
                No comments yet
              </Text>
            )}
          </VStack>
          
          <Box mt={6}>
            <Text fontSize="md" fontWeight="medium" mb={2}>Add Comment</Text>
            <Textarea
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="Type your comment here..."
              resize="vertical"
              mb={3}
            />
            <Button
              leftIcon={<FiSend />}
              colorScheme="brand"
              onClick={handleAddComment}
              isDisabled={!comment.trim()}
            >
              Post Comment
            </Button>
          </Box>
        </Box>
      </Box>
    </AdminLayout>
  );
};

export default IssueDetail;
