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
  
  useEffect(() => {
    // Validate ID before making the API call
    if (!id || isNaN(parseInt(id))) {
      setError('Invalid tenant ID');
      setLoading(false);
      return;
    }
    
    fetchTenant();
  }, [id]);
  
  const fetchTenant = async () => {
    try {
      setLoading(true);
      // Convert string ID to integer before passing to service
      const tenantId = parseInt(id);
      const response = await tenantService.getTenant(tenantId);
      
      if (!response || !response.tenant) {
        setError('Tenant not found');
        return;
      }
      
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
                  <TenantCurrentRoomPanel tenantId={tenant.id} />
                </GridItem>
              </Grid>
            </TabPanel>
            
            {/* Documents Tab */}
            <TabPanel px={0}>
              <TenantDocumentsPanel tenantId={tenant.id} />
            </TabPanel>
            
            {/* Bookings Tab */}
            <TabPanel px={0}>
              <TenantBookingsPanel tenantId={tenant.id} />
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>
    </DashboardLayout>
  );
};

export default TenantDetail;
