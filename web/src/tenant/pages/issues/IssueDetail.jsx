import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box, Container, Heading, Text, VStack, HStack, Badge, 
  Button, Flex, Image, Spinner, Alert, AlertIcon, Divider,
  useColorModeValue, Icon, Avatar, useToast
} from '@chakra-ui/react';
import { 
  FaArrowLeft, FaCheckCircle, FaTimesCircle, FaClock, FaTools,
  FaComment, FaHome, FaCalendarAlt, FaUser, FaImage
} from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import issueService from '../../services/issueService';
import { formatDate, formatDateTime } from '../../utils/dateUtils';

const IssueDetail = () => {
  const { issueId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [issue, setIssue] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const detailsBgColor = useColorModeValue('gray.50', 'gray.700');
  
  useEffect(() => {
    fetchIssueDetails();
  }, [issueId]);
  
  const fetchIssueDetails = async () => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await issueService.getIssue(issueId);
      setIssue(response.issue);
    } catch (err) {
      console.error('Failed to fetch issue details:', err);
      setError(err.message || 'Failed to load issue details');
    } finally {
      setLoading(false);
    }
  };
  
  // Get status badge properties
  const getStatusInfo = () => {
    if (!issue) return { colorScheme: 'gray', icon: FaClock, text: 'Unknown' };
    
    switch(issue.status) {
      case 'resolved':
        return { colorScheme: 'green', icon: FaCheckCircle, text: 'Resolved' };
      case 'in_progress':
        return { colorScheme: 'blue', icon: FaTools, text: 'In Progress' };
      case 'open':
      default:
        return { colorScheme: 'yellow', icon: FaClock, text: 'Open' };
    }
  };
  
  const statusInfo = getStatusInfo();
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.md" py={8}>
          <VStack spacing={8} align="center">
            <Spinner size="xl" thickness="4px" color="brand.500" />
            <Text>Loading issue details...</Text>
          </VStack>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Button
          leftIcon={<FaArrowLeft />}
          variant="outline"
          mb={6}
          onClick={() => navigate('/tenant/issues')}
        >
          Back to Issues
        </Button>
        
        {error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : (
          <VStack spacing={6} align="stretch">
            <Box bg={bgColor} p={6} borderRadius="lg" borderWidth="1px" borderColor={borderColor}>
              <Flex 
                direction={{ base: 'column', md: 'row' }}
                justify="space-between"
                align={{ base: 'flex-start', md: 'center' }}
                mb={4}
              >
                <Heading size="lg">
                  Issue #{issue.issue_id}
                </Heading>
                
                <Badge 
                  colorScheme={statusInfo.colorScheme} 
                  fontSize="md" 
                  px={3} 
                  py={1} 
                  borderRadius="md"
                  mt={{ base: 2, md: 0 }}
                >
                  <Flex align="center">
                    <Icon as={statusInfo.icon} mr={2} />
                    {statusInfo.text}
                  </Flex>
                </Badge>
              </Flex>
              
              <Divider mb={4} />
              
              <VStack spacing={4} align="stretch">
                <HStack align="flex-start">
                  <Icon as={FaHome} mt={1} color="brand.500" />
                  <Box>
                    <Text fontWeight="bold">Room</Text>
                    <Text>{issue.booking?.room?.name || `Room #${issue.booking?.room_id || 'Unknown'}`}</Text>
                  </Box>
                </HStack>
                
                <HStack align="flex-start">
                  <Icon as={FaCalendarAlt} mt={1} color="brand.500" />
                  <Box>
                    <Text fontWeight="bold">Reported on</Text>
                    <Text>{formatDateTime(issue.reported_at)}</Text>
                  </Box>
                </HStack>
                
                {issue.status === 'resolved' && issue.resolved_at && (
                  <HStack align="flex-start">
                    <Icon as={FaCheckCircle} mt={1} color="green.500" />
                    <Box>
                      <Text fontWeight="bold">Resolved on</Text>
                      <Text>{formatDateTime(issue.resolved_at)}</Text>
                    </Box>
                  </HStack>
                )}
                
                <Divider />
                
                <Box>
                  <Text fontWeight="bold" mb={2}>Description</Text>
                  <Box p={4} bg={detailsBgColor} borderRadius="md">
                    {issue.description}
                  </Box>
                </Box>
                
                {issue.has_image_attachment && (
                  <Box>
                    <Text fontWeight="bold" mb={2}>Attached Image</Text>
                    <Image 
                      src={issue.image_file_url} 
                      alt="Issue image"
                      maxH="400px"
                      borderRadius="md"
                      mx="auto"
                    />
                  </Box>
                )}
                
                {/* Status timeline and updates could go here */}
                <Box mt={4}>
                  <Text fontWeight="bold" mb={3}>Status Updates</Text>
                  
                  <VStack spacing={4} align="stretch">
                    {/* Reported status - always present */}
                    <Flex>
                      <Box borderRadius="full" bg="yellow.500" p={2} mr={4}>
                        <Icon as={FaClock} color="white" />
                      </Box>
                      <Box flex="1">
                        <HStack>
                          <Text fontWeight="bold">Issue Reported</Text>
                          <Badge colorScheme="yellow">Open</Badge>
                        </HStack>
                        <Text fontSize="sm" color="gray.500">
                          {formatDateTime(issue.reported_at)}
                        </Text>
                      </Box>
                    </Flex>
                    
                    {/* In progress status - if applicable */}
                    {issue.status === 'in_progress' && (
                      <Flex>
                        <Box borderRadius="full" bg="blue.500" p={2} mr={4}>
                          <Icon as={FaTools} color="white" />
                        </Box>
                        <Box flex="1">
                          <HStack>
                            <Text fontWeight="bold">Maintenance In Progress</Text>
                            <Badge colorScheme="blue">In Progress</Badge>
                          </HStack>
                          <Text fontSize="sm" color="gray.500">
                            {/* This would need to be stored in the issue object */}
                            {formatDateTime(issue.updated_at || new Date())}
                          </Text>
                        </Box>
                      </Flex>
                    )}
                    
                    {/* Resolved status - if applicable */}
                    {issue.status === 'resolved' && (
                      <Flex>
                        <Box borderRadius="full" bg="green.500" p={2} mr={4}>
                          <Icon as={FaCheckCircle} color="white" />
                        </Box>
                        <Box flex="1">
                          <HStack>
                            <Text fontWeight="bold">Issue Resolved</Text>
                            <Badge colorScheme="green">Resolved</Badge>
                          </HStack>
                          <Text fontSize="sm" color="gray.500">
                            {formatDateTime(issue.resolved_at)}
                          </Text>
                        </Box>
                      </Flex>
                    )}
                  </VStack>
                </Box>
              </VStack>
            </Box>
          </VStack>
        )}
      </Container>
    </TenantLayout>
  );
};

export default IssueDetail;
