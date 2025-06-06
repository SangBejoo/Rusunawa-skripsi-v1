import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  Grid,
  GridItem,
  Badge,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  HStack,
  VStack,
  Divider,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  Card,
  CardHeader,
  CardBody,
  Image,
  Stack,
  useColorModeValue,
  SimpleGrid,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  useDisclosure,
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { ArrowBackIcon, EditIcon } from '@chakra-ui/icons';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import tenantService from '../../../services/tenantService';
import documentService from '../../../services/documentService';
import { formatDate, formatCurrency } from '../../../utils/formatters';
import TenantDocumentsPanel from './components/TenantDocumentsPanel';
import TenantBookingsPanel from './components/TenantBookingsPanel';
import TenantCurrentRoomPanel from './components/TenantCurrentRoomPanel';
import TenantDetailsPanel from './components/TenantDetailsPanel';

const TenantDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tenantId, setTenantId] = useState(null); // New state to store parsed tenant ID
  
  useEffect(() => {
    // Validate ID before making the API call
    if (!id || isNaN(parseInt(id))) {
      setError('Invalid tenant ID');
      setLoading(false);
      return;
    }
    
    // Store the parsed ID
    setTenantId(parseInt(id));
    fetchTenant();
  }, [id]);
  
  const fetchTenant = async () => {
    try {
      setLoading(true);
      // Convert string ID to integer before passing to service
      const parsedId = parseInt(id);
      console.log('Fetching tenant with ID:', parsedId);
      
      const response = await tenantService.getTenant(parsedId);
      
      if (!response || !response.tenant) {
        setError('Tenant not found');
        return;
      }
      
      console.log('Tenant data received:', response.tenant);
      setTenant(response.tenant);
      setError(null);
    } catch (error) {
      console.error('Failed to fetch tenant:', error);
      setError('Failed to load tenant information. Please try again.');
    } finally {
      setLoading(false);
    }
  };
  
  if (loading) {
    return (
      <DashboardLayout>
        <Box p={4} textAlign="center">
          <Spinner size="xl" />
        </Box>
      </DashboardLayout>
    );
  }
  
  if (error || !tenant) {
    return (
      <DashboardLayout>
        <Box p={4}>
          <Alert status="error" mb={4}>
            <AlertIcon />
            {error || 'Tenant not found'}
          </Alert>
          <Button onClick={() => navigate('/admin/tenants')} leftIcon={<ArrowBackIcon />}>
            Back to Tenants
          </Button>
        </Box>
      </DashboardLayout>
    );
  }
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Button 
          leftIcon={<ArrowBackIcon />} 
          onClick={() => navigate('/admin/tenants')} 
          mb={4}
          variant="outline"
        >
          Back to Tenants
        </Button>
        
        <Flex 
          justifyContent="space-between" 
          alignItems={{ base: 'start', md: 'center' }}
          flexDirection={{ base: 'column', md: 'row' }}
          mb={6}
          gap={2}
        >
          <Box>
            <Heading as="h1" size="lg">Tenant Details</Heading>
            <Text color="gray.600">ID: {tenant.id}</Text>
          </Box>
          
          <Button
            leftIcon={<EditIcon />}
            colorScheme="brand"
            onClick={() => navigate(`/admin/tenants/edit/${tenant.id}`)}
          >
            Edit Tenant
          </Button>
        </Flex>
        
        <Tabs colorScheme="brand" variant="enclosed">
          <TabList>
            <Tab>Overview</Tab>
            <Tab>Documents</Tab>
            <Tab>Bookings</Tab>
          </TabList>
          
          <TabPanels>
            {/* Overview Tab */}
            <TabPanel px={0}>
              <Grid 
                templateColumns={{ base: '1fr', lg: '1fr 1fr' }} 
                gap={6}
              >
                <GridItem>
                  <TenantDetailsPanel tenant={tenant} />
                </GridItem>
                
                <GridItem>
                  {/* Use tenantId state which is guaranteed to be a valid number */}
                  <TenantCurrentRoomPanel tenantId={tenantId} />
                </GridItem>
              </Grid>
            </TabPanel>
            
            {/* Documents Tab */}
            <TabPanel px={0}>
              {/* Use tenantId state which is guaranteed to be a valid number */}
              <TenantDocumentsPanel tenantId={tenantId} />
            </TabPanel>
            
            {/* Bookings Tab */}
            <TabPanel px={0}>
              {/* Use tenantId state which is guaranteed to be a valid number */}
              <TenantBookingsPanel tenantId={tenantId} />
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>
    </DashboardLayout>
  );
};

export default TenantDetail;
