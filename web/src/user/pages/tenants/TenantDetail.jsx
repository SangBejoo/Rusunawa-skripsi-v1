import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Flex,
  Heading,
  Tab,
  TabList,
  TabPanel,
  TabPanels,
  Tabs,
  Text,
  Avatar,
  Badge,
  Grid,
  GridItem,
  HStack,
  Stack,
  useToast,
  IconButton,
} from '@chakra-ui/react';
import { FiEdit, FiArrowLeft } from 'react-icons/fi';
import { useParams, useNavigate } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import TenantInfo from '../../components/tenants/TenantInfo';
import TenantDocuments from '../../components/tenants/TenantDocuments';
import TenantBookings from '../../components/tenants/TenantBookings';

// Mock tenant data - replace with API call in production
const mockTenant = {
  id: 1,
  name: 'John Doe',
  email: 'john.doe@example.com',
  phone: '+62 812-3456-7890',
  type: 'mahasiswa',
  gender: 'L',
  verificationStatus: 'verified',
  joinDate: '2023-04-15',
  address: 'Jl. Raya Bogor No. 10, Jakarta Timur',
  nim: '1234567890',
  homeLatitude: -6.175110,
  homeLongitude: 106.865036,
  distanceToCampus: 5.2,
};

// Mock documents
const mockDocuments = [
  {
    id: 1,
    type: 'ktp',
    status: 'approved',
    uploadedAt: '2023-04-12T10:30:00Z',
    approvedAt: '2023-04-13T14:20:00Z',
    thumbnailUrl: 'https://via.placeholder.com/150'
  },
  {
    id: 2,
    type: 'surat_perjanjian',
    status: 'approved',
    uploadedAt: '2023-04-12T10:35:00Z',
    approvedAt: '2023-04-13T14:20:00Z',
    thumbnailUrl: 'https://via.placeholder.com/150'
  }
];

// Mock bookings
const mockBookings = [
  {
    id: 1,
    roomName: 'Room 101',
    checkIn: '2023-05-01',
    checkOut: '2023-05-31',
    status: 'completed',
    totalAmount: 350000
  },
  {
    id: 2,
    roomName: 'Room 203',
    checkIn: '2023-06-01',
    checkOut: '2023-06-30',
    status: 'active',
    totalAmount: 350000
  },
  {
    id: 3,
    roomName: 'Room 105',
    checkIn: '2023-07-01',
    checkOut: '2023-07-31',
    status: 'upcoming',
    totalAmount: 350000
  }
];

const TenantDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  const [documents, setDocuments] = useState([]);
  const [bookings, setBookings] = useState([]);

  useEffect(() => {
    const fetchTenantData = async () => {
      setLoading(true);
      try {
        // In a real app, these would be API calls
        // const tenantResponse = await axios.get(`/api/tenants/${id}`);
        // const documentsResponse = await axios.get(`/api/tenants/${id}/documents`);
        // const bookingsResponse = await axios.get(`/api/tenants/${id}/bookings`);
        
        // Simulate API response with mock data
        setTimeout(() => {
          setTenant(mockTenant);
          setDocuments(mockDocuments);
          setBookings(mockBookings);
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error("Failed to fetch tenant data:", error);
        toast({
          title: "Error",
          description: "Failed to load tenant data",
          status: "error",
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };

    fetchTenantData();
  }, [id, toast]);

  if (loading) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          Loading tenant data...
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
              onClick={() => navigate('/admin/tenants')}
              aria-label="Back to tenants list"
            />
            <Heading size="lg">Tenant Profile</Heading>
          </HStack>
          <Button
            leftIcon={<FiEdit />}
            colorScheme="brand"
            onClick={() => navigate(`/admin/tenants/${id}/edit`)}
          >
            Edit Profile
          </Button>
        </Flex>
        
        {/* Tenant Header */}
        <Box
          bg="white"
          shadow="sm"
          borderRadius="lg"
          p={6}
          mb={5}
        >
          <Flex
            direction={{ base: 'column', md: 'row' }}
            align={{ base: 'center', md: 'stretch' }}
            gap={6}
          >
            <Avatar 
              size="xl"
              name={tenant?.name}
              bg="brand.500"
              color="white"
            />
            <Box flex="1">
              <Stack spacing={1}>
                <Heading size="md">{tenant?.name}</Heading>
                <Text color="gray.600">{tenant?.email}</Text>
                <HStack spacing={2} mt={1}>
                  <Badge
                    colorScheme={tenant?.type === 'mahasiswa' ? 'blue' : 'purple'}
                    borderRadius="full"
                    px={2}
                  >
                    {tenant?.type === 'mahasiswa' ? 'Student' : 'Non-Student'}
                  </Badge>
                  <Badge
                    colorScheme={tenant?.verificationStatus === 'verified' ? 'green' : 'orange'}
                    borderRadius="full"
                    px={2}
                  >
                    {tenant?.verificationStatus}
                  </Badge>
                </HStack>
              </Stack>
              <Grid 
                templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)' }}
                gap={4}
                mt={4}
              >
                <GridItem>
                  <Text fontSize="sm" fontWeight="bold" color="gray.500">Phone</Text>
                  <Text>{tenant?.phone}</Text>
                </GridItem>
                <GridItem>
                  <Text fontSize="sm" fontWeight="bold" color="gray.500">Gender</Text>
                  <Text>{tenant?.gender === 'L' ? 'Male' : 'Female'}</Text>
                </GridItem>
                {tenant?.type === 'mahasiswa' && (
                  <GridItem>
                    <Text fontSize="sm" fontWeight="bold" color="gray.500">Student ID</Text>
                    <Text>{tenant?.nim}</Text>
                  </GridItem>
                )}
                <GridItem>
                  <Text fontSize="sm" fontWeight="bold" color="gray.500">Registered On</Text>
                  <Text>{new Date(tenant?.joinDate).toLocaleDateString()}</Text>
                </GridItem>
              </Grid>
            </Box>
          </Flex>
        </Box>
        
        {/* Tenant Tabs */}
        <Box
          bg="white"
          shadow="sm"
          borderRadius="lg"
          p={0}
          overflow="hidden"
        >
          <Tabs isFitted colorScheme="brand">
            <TabList>
              <Tab>Personal Information</Tab>
              <Tab>Documents</Tab>
              <Tab>Bookings</Tab>
            </TabList>
            
            <TabPanels>
              <TabPanel>
                <TenantInfo tenant={tenant} />
              </TabPanel>
              
              <TabPanel>
                <TenantDocuments 
                  documents={documents} 
                  tenantId={tenant.id} 
                />
              </TabPanel>
              
              <TabPanel>
                <TenantBookings 
                  bookings={bookings} 
                  tenantId={tenant.id} 
                />
              </TabPanel>
            </TabPanels>
          </Tabs>
        </Box>
      </Box>
    </AdminLayout>
  );
};

export default TenantDetail;
