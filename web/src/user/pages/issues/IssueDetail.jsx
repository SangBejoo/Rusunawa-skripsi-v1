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
  useToast
} from '@chakra-ui/react';
import { FiArrowLeft, FiMessageSquare, FiSend, FiCheck, FiX, FiImage } from 'react-icons/fi';
import { useNavigate, useParams } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';

// Mock data for a specific issue
const mockIssue = {
  id: 1,
  tenant: {
    id: 101,
    name: 'John Doe',
    email: 'john.doe@example.com',
    phone: '+62 812-3456-7890'
  },
  room: {
    id: 201,
    name: 'Room 101',
    building: 'Building A'
  },
  category: 'maintenance',
  description: 'Water leak in bathroom. The faucet is dripping continuously and there appears to be water accumulating on the floor. This has been ongoing for the past 2 days.',
  status: 'open',
  priority: 'high',
  createdAt: '2023-07-12T14:30:00Z',
  images: [
    'https://via.placeholder.com/500?text=Water+Leak+1',
    'https://via.placeholder.com/500?text=Water+Leak+2'
  ],
  comments: [
    {
      id: 1,
      userId: 102,
      userName: 'Admin User',
      userRole: 'admin',
      content: 'Maintenance team has been notified. Someone will check by tomorrow.',
      createdAt: '2023-07-12T16:45:00Z'
    },
    {
      id: 2,
      userId: 101,
      userName: 'John Doe',
      userRole: 'tenant',
      content: 'Thank you. Please let me know when they will arrive.',
      createdAt: '2023-07-12T17:20:00Z'
    }
  ]
};

const IssueDetail = () => {
  const { issueId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [issue, setIssue] = useState(null);
  const [loading, setLoading] = useState(true);
  const [comment, setComment] = useState('');
  const [updating, setUpdating] = useState(false);
  const [status, setStatus] = useState('');
  const [selectedImage, setSelectedImage] = useState(null);
  
  // Fetch issue data (simulated)
  useEffect(() => {
    const fetchIssue = async () => {
      setLoading(true);
      try {
        // This would be an API call in a real application
        setTimeout(() => {
          setIssue(mockIssue);
          setStatus(mockIssue.status);
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error(`Error fetching issue ${issueId}:`, error);
        toast({
          title: 'Error',
          description: 'Failed to fetch issue details',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };
    
    fetchIssue();
  }, [issueId, toast]);
  
  const handleAddComment = () => {
    if (!comment.trim()) return;
    
    // In a real app, this would make an API call
    const newComment = {
      id: Date.now(),
      userId: 102,
      userName: 'Admin User',
      userRole: 'admin',
      content: comment,
      createdAt: new Date().toISOString()
    };
    
    setIssue(prev => ({
      ...prev,
      comments: [...prev.comments, newComment]
    }));
    
    setComment('');
    
    toast({
      title: 'Comment added',
      description: 'Your comment has been added',
      status: 'success',
      duration: 2000,
      isClosable: true
    });
  };
  
  const handleStatusUpdate = () => {
    setUpdating(true);
    
    // In a real app, this would make an API call
    setTimeout(() => {
      setIssue(prev => ({
        ...prev,
        status: status
      }));
      
      setUpdating(false);
      
      toast({
        title: 'Status updated',
        description: `Issue status changed to ${status.replace('_', ' ')}`,
        status: 'success',
        duration: 3000,
        isClosable: true
      });
    }, 500);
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
          Loading issue details...
        </Box>
      </AdminLayout>
    );
  }
  
  if (!issue) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          Issue not found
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
                  {issue.status.replace('_', ' ').charAt(0).toUpperCase() + 
                   issue.status.replace('_', ' ').slice(1)}
                </Badge>
              </Box>
            </Box>
            
            <Box>
              <Text fontSize="sm" fontWeight="bold" color="gray.500">Created On</Text>
              <Text>{format(new Date(issue.createdAt), 'PPpp')}</Text>
              
              <Text fontSize="sm" fontWeight="bold" color="gray.500" mt={3}>Priority</Text>
              <Badge 
                colorScheme={getPriorityColor(issue.priority)} 
                variant="subtle"
                px={2}
                py={1}
                mt={1}
              >
                {issue.priority.charAt(0).toUpperCase() + issue.priority.slice(1)}
              </Badge>
            </Box>
          </Flex>
          
          <Divider my={4} />
          
          <Box mb={5}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500">Issue Description</Text>
            <Text mt={2}>{issue.description}</Text>
          </Box>
          
          <Divider my={4} />
          
          <Box mb={5}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500" mb={3}>Issue Images</Text>
            {issue.images.length > 0 ? (
              <Flex wrap="wrap" gap={4}>
                {issue.images.map((image, index) => (
                  <Box 
                    key={index} 
                    cursor="pointer"
                    onClick={() => setSelectedImage(image)}
                  >
                    <Image 
                      src={image} 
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
              <Text fontWeight="medium">{issue.tenant.name}</Text>
              <Text>{issue.tenant.email}</Text>
              <Text>{issue.tenant.phone}</Text>
            </Box>
          </Box>
          
          <Box mt={4}>
            <Text fontSize="sm" fontWeight="bold" color="gray.500" mb={2}>Room Information</Text>
            <Box p={4} bg="gray.50" borderRadius="md">
              <Text fontWeight="medium">{issue.room.name}</Text>
              <Text>{issue.room.building}</Text>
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
            {issue.comments.map(comment => (
              <Card key={comment.id} variant="outline">
                <CardBody>
                  <Flex mb={3}>
                    <Avatar 
                      size="sm" 
                      name={comment.userName}
                      bg={comment.userRole === 'admin' ? 'blue.500' : 'green.500'}
                    />
                    <Box ml={3}>
                      <Text fontWeight="bold">{comment.userName}</Text>
                      <Text fontSize="xs" color="gray.500">
                        {format(new Date(comment.createdAt), 'PPp')}
                      </Text>
                    </Box>
                    <Badge 
                      ml="auto" 
                      colorScheme={comment.userRole === 'admin' ? 'blue' : 'green'}
                    >
                      {comment.userRole}
                    </Badge>
                  </Flex>
                  <Text>{comment.content}</Text>
                </CardBody>
              </Card>
            ))}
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
