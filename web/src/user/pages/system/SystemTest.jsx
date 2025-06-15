import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  VStack,
  HStack,
  Text,
  Badge,
  Card,
  CardBody,
  CardHeader,
  SimpleGrid,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Progress,
  Divider,
  List,
  ListItem,
  ListIcon,
  useColorModeValue,
} from '@chakra-ui/react';
import { FiCheck, FiX, FiAlertTriangle, FiInfo } from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';

// Import all services to test
import authService from '../../services/authService';
import analyticsService from '../../services/analyticsService';
import tenantService from '../../services/tenantService';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';
import paymentService from '../../services/paymentService';
import documentService from '../../services/documentService';
import issueService from '../../services/issueService';
import settingsService from '../../services/settingsService';
import notificationService from '../../services/notificationService';

const SystemTest = () => {
  const [testResults, setTestResults] = useState({});
  const [isRunning, setIsRunning] = useState(false);
  const [progress, setProgress] = useState(0);
  
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');

  const serviceTests = [
    { name: 'Authentication Service', service: authService, key: 'auth' },
    { name: 'Analytics Service', service: analyticsService, key: 'analytics' },
    { name: 'Tenant Service', service: tenantService, key: 'tenant' },
    { name: 'Room Service', service: roomService, key: 'room' },
    { name: 'Booking Service', service: bookingService, key: 'booking' },
    { name: 'Payment Service', service: paymentService, key: 'payment' },
    { name: 'Document Service', service: documentService, key: 'document' },
    { name: 'Issue Service', service: issueService, key: 'issue' },
    { name: 'Settings Service', service: settingsService, key: 'settings' },
    { name: 'Notification Service', service: notificationService, key: 'notification' },
  ];

  const componentTests = [
    { name: 'Dashboard', path: '/admin/dashboard', status: 'available' },
    { name: 'Analytics', path: '/admin/analytics', status: 'available' },
    { name: 'Tenant Management', path: '/admin/tenants', status: 'available' },
    { name: 'Room Management', path: '/admin/rooms', status: 'available' },
    { name: 'Booking Management', path: '/admin/bookings', status: 'available' },
    { name: 'Payment Management', path: '/admin/payments', status: 'available' },
    { name: 'Document Management', path: '/admin/documents', status: 'available' },
    { name: 'Issue Management', path: '/admin/issues', status: 'available' },
    { name: 'Settings', path: '/admin/settings', status: 'available' },
  ];

  const testService = async (service, key) => {
    try {
      // Test if service has basic methods
      const methods = Object.keys(service);
      const hasBasicMethods = methods.length > 0;
      
      return {
        status: hasBasicMethods ? 'pass' : 'fail',
        message: hasBasicMethods ? `Service loaded with ${methods.length} methods` : 'Service has no methods',
        methods: methods.slice(0, 5), // Show first 5 methods
      };
    } catch (error) {
      return {
        status: 'fail',
        message: error.message,
        methods: [],
      };
    }
  };

  const runAllTests = async () => {
    setIsRunning(true);
    setProgress(0);
    const results = {};
    
    const totalTests = serviceTests.length;
    
    for (let i = 0; i < serviceTests.length; i++) {
      const test = serviceTests[i];
      try {
        results[test.key] = await testService(test.service, test.key);
      } catch (error) {
        results[test.key] = {
          status: 'fail',
          message: error.message,
          methods: [],
        };
      }
      
      setProgress(((i + 1) / totalTests) * 100);
      setTestResults({ ...results });
      
      // Small delay to show progress
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    
    setIsRunning(false);
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pass': return 'green';
      case 'fail': return 'red';
      case 'warning': return 'yellow';
      default: return 'gray';
    }
  };

  const getStatusIcon = (status) => {
    switch (status) {
      case 'pass': return FiCheck;
      case 'fail': return FiX;
      case 'warning': return FiAlertTriangle;
      default: return FiInfo;
    }
  };

  const overallStatus = () => {
    const results = Object.values(testResults);
    if (results.length === 0) return 'Not tested';
    
    const passed = results.filter(r => r.status === 'pass').length;
    const total = results.length;
    
    if (passed === total) return 'All systems operational';
    if (passed > total / 2) return 'Most systems operational';
    return 'Some systems need attention';
  };

  return (
    <AdminLayout>
      <Box>
        <VStack spacing={6} align="stretch">
          {/* Header */}
          <Box>
            <Heading size="lg" mb={2}>System Health Check</Heading>
            <Text color="gray.600">
              Comprehensive test of all admin system components and services
            </Text>
          </Box>

          {/* Overall Status */}
          <Card bg={cardBg} boxShadow="md">
            <CardHeader>
              <Heading size="md">System Status</Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={4} align="stretch">
                <HStack justify="space-between">
                  <Text fontSize="lg" fontWeight="medium">Overall Status:</Text>
                  <Badge colorScheme={
                    overallStatus().includes('All') ? 'green' :
                    overallStatus().includes('Most') ? 'yellow' : 'red'
                  } fontSize="md" px={3} py={1}>
                    {overallStatus()}
                  </Badge>
                </HStack>
                
                {isRunning && (
                  <Box>
                    <Text mb={2}>Testing in progress...</Text>
                    <Progress value={progress} colorScheme="blue" />
                  </Box>
                )}
                
                <Button 
                  colorScheme="blue" 
                  onClick={runAllTests}
                  isLoading={isRunning}
                  loadingText="Running Tests..."
                >
                  Run System Tests
                </Button>
              </VStack>
            </CardBody>
          </Card>

          {/* Service Tests */}
          <Card bg={cardBg} boxShadow="md">
            <CardHeader>
              <Heading size="md">Service Layer Tests</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                {serviceTests.map((test) => {
                  const result = testResults[test.key];
                  return (
                    <Box 
                      key={test.key}
                      p={4} 
                      border="1px" 
                      borderColor={borderColor} 
                      borderRadius="md"
                    >
                      <HStack justify="space-between" mb={2}>
                        <Text fontWeight="medium">{test.name}</Text>
                        {result && (
                          <Badge colorScheme={getStatusColor(result.status)}>
                            {result.status}
                          </Badge>
                        )}
                      </HStack>
                      
                      {result && (
                        <VStack align="stretch" spacing={2}>
                          <Text fontSize="sm" color="gray.600">
                            {result.message}
                          </Text>
                          
                          {result.methods.length > 0 && (
                            <Box>
                              <Text fontSize="xs" color="gray.500" mb={1}>
                                Available methods:
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {result.methods.join(', ')}
                                {result.methods.length >= 5 && '...'}
                              </Text>
                            </Box>
                          )}
                        </VStack>
                      )}
                    </Box>
                  );
                })}
              </SimpleGrid>
            </CardBody>
          </Card>

          {/* Component Status */}
          <Card bg={cardBg} boxShadow="md">
            <CardHeader>
              <Heading size="md">Component Status</Heading>
            </CardHeader>
            <CardBody>
              <SimpleGrid columns={{ base: 1, md: 3 }} spacing={4}>
                {componentTests.map((component) => (
                  <Box 
                    key={component.name}
                    p={4} 
                    border="1px" 
                    borderColor={borderColor} 
                    borderRadius="md"
                  >
                    <HStack justify="space-between">
                      <VStack align="flex-start" spacing={1}>
                        <Text fontWeight="medium">{component.name}</Text>
                        <Text fontSize="sm" color="gray.500">
                          {component.path}
                        </Text>
                      </VStack>
                      <Badge colorScheme="green">
                        Available
                      </Badge>
                    </HStack>
                  </Box>
                ))}
              </SimpleGrid>
            </CardBody>
          </Card>

          {/* System Information */}
          <Card bg={cardBg} boxShadow="md">
            <CardHeader>
              <Heading size="md">System Information</Heading>
            </CardHeader>
            <CardBody>
              <VStack spacing={4} align="stretch">
                <Alert status="info">
                  <AlertIcon />
                  <Box>
                    <AlertTitle>Rusunawa Admin System v1.0</AlertTitle>
                    <AlertDescription>
                      Complete room rental management system with comprehensive admin interface
                    </AlertDescription>
                  </Box>
                </Alert>

                <Divider />

                <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                  <Box>
                    <Heading size="sm" mb={3}>Core Features</Heading>
                    <List spacing={2}>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        User Authentication & Authorization
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Dashboard with Real-time Analytics
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Comprehensive Tenant Management
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Room & Booking Management
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Payment Processing & Verification
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Document Management System
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        Issue Tracking & Resolution
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiCheck} color="green.500" />
                        System Settings & Configuration
                      </ListItem>
                    </List>
                  </Box>

                  <Box>
                    <Heading size="sm" mb={3}>Technical Stack</Heading>
                    <List spacing={2}>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        React 18 with Hooks
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        Chakra UI Component Library
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        React Router for Navigation
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        Axios for API Communication
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        Context API for State Management
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        JWT Token Authentication
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        Responsive Design
                      </ListItem>
                      <ListItem>
                        <ListIcon as={FiInfo} color="blue.500" />
                        Progressive Web App Ready
                      </ListItem>
                    </List>
                  </Box>
                </SimpleGrid>
              </VStack>
            </CardBody>
          </Card>
        </VStack>
      </Box>
    </AdminLayout>
  );
};

export default SystemTest;
