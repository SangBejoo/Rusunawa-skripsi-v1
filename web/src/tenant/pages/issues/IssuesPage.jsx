import React, { useState, useEffect } from 'react';
import {
  Box, Container, Heading, Text, SimpleGrid, VStack, HStack, 
  Button, Badge, Divider, Tabs, TabList, Tab, TabPanels, TabPanel,
  useColorModeValue, Spinner, Alert, AlertIcon, useToast
} from '@chakra-ui/react';
import { FaPlus, FaCheckCircle, FaTimesCircle, FaClock, FaTools } from 'react-icons/fa';
import { useNavigate } from 'react-router-dom';
import TenantLayout from '../../components/layout/TenantLayout';
import issueService from '../../services/issueService';
import { useTenantAuth } from '../../context/tenantAuthContext';
import IssueCard from '../../components/issue/IssueCard';

const IssuesPage = () => {
  const { tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [issues, setIssues] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  
  // Colors for UI
  const bgColor = useColorModeValue('white', 'gray.800');
  
  useEffect(() => {
    fetchIssues();
  }, [tenant?.id]);
  
  const fetchIssues = async () => {
    if (!tenant?.id) return;
    
    setLoading(true);
    setError(null);
    
    try {
      const response = await issueService.getTenantIssues(tenant.id);
      setIssues(response.issues || []);
    } catch (err) {
      console.error('Failed to fetch issues:', err);
      setError(err.message || 'Failed to load issues. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  // Get issues filtered by status
  const getFilteredIssues = (status) => {
    if (!status) return issues;
    return issues.filter(issue => issue.status === status);
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <VStack spacing={8} align="center">
            <Spinner size="xl" thickness="4px" color="brand.500" />
            <Text>Loading issues...</Text>
          </VStack>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <VStack spacing={8} align="stretch">
          <Box>
            <HStack justify="space-between">
              <Heading size="xl">Maintenance Issues</Heading>
              <Button
                leftIcon={<FaPlus />}
                colorScheme="brand"
                onClick={() => navigate('/tenant/issues/report')}
              >
                Report New Issue
              </Button>
            </HStack>
            <Text mt={2} color="gray.600">
              Report maintenance issues or problems with your accommodation
            </Text>
          </Box>
          
          {error && (
            <Alert status="error" borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
          )}
          
          <Box bg={bgColor} p={6} borderRadius="lg" boxShadow="sm">
            <Tabs index={tabIndex} onChange={setTabIndex} colorScheme="brand" variant="enclosed">
              <TabList>
                <Tab>All Issues</Tab>
                <Tab>Open</Tab>
                <Tab>In Progress</Tab>
                <Tab>Resolved</Tab>
              </TabList>
              
              <TabPanels>
                <TabPanel p={0} pt={4}>
                  <IssuesList issues={issues} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <IssuesList issues={getFilteredIssues('open')} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <IssuesList issues={getFilteredIssues('in_progress')} />
                </TabPanel>
                <TabPanel p={0} pt={4}>
                  <IssuesList issues={getFilteredIssues('resolved')} />
                </TabPanel>
              </TabPanels>
            </Tabs>
          </Box>
        </VStack>
      </Container>
    </TenantLayout>
  );
};

// Helper component to display issues list
const IssuesList = ({ issues }) => {
  if (!issues || issues.length === 0) {
    return (
      <Alert status="info" borderRadius="md">
        <AlertIcon />
        No issues found
      </Alert>
    );
  }
  
  return (
    <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={4}>
      {issues.map(issue => (
        <IssueCard key={issue.issue_id} issue={issue} />
      ))}
    </SimpleGrid>
  );
};

export default IssuesPage;
