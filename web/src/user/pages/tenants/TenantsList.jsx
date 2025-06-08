import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Button,
  Input,
  InputGroup,
  InputLeftElement,
  HStack,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  Text,
  useColorModeValue,
  Flex,
  Select,
  useToast
} from '@chakra-ui/react';
import { 
  SearchIcon, 
  ChevronDownIcon, 
  AddIcon 
} from '@chakra-ui/icons';
import { FiMoreVertical, FiEye, FiEdit, FiTrash2 } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import { Pagination } from '../../components/common/Pagination';

// Mock data - replace with API call in production
const mockTenants = [
  {
    id: 1,
    name: 'John Doe',
    email: 'john.doe@example.com',
    phone: '+62 812-3456-7890',
    type: 'mahasiswa',
    gender: 'L',
    verificationStatus: 'verified',
    joinDate: '2023-04-15',
  },
  {
    id: 2,
    name: 'Jane Smith',
    email: 'jane.smith@example.com',
    phone: '+62 823-4567-8901',
    type: 'mahasiswa',
    gender: 'P',
    verificationStatus: 'verified',
    joinDate: '2023-05-20',
  },
  {
    id: 3,
    name: 'Robert Johnson',
    email: 'robert@example.com',
    phone: '+62 834-5678-9012',
    type: 'non_mahasiswa',
    gender: 'L',
    verificationStatus: 'pending',
    joinDate: '2023-06-05',
  },
  {
    id: 4,
    name: 'Emily Davis',
    email: 'emily@example.com',
    phone: '+62 845-6789-0123',
    type: 'mahasiswa',
    gender: 'P',
    verificationStatus: 'verified',
    joinDate: '2023-03-10',
  },
  {
    id: 5,
    name: 'Michael Wilson',
    email: 'michael@example.com',
    phone: '+62 856-7890-1234',
    type: 'non_mahasiswa',
    gender: 'L',
    verificationStatus: 'verified',
    joinDate: '2023-02-28',
  },
];

const TenantsList = () => {
  const [tenants, setTenants] = useState([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState('all');
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const toast = useToast();

  // Fetch tenants (simulation)
  useEffect(() => {
    const fetchTenants = async () => {
      setLoading(true);
      try {
        // In a real app, this would be an API call with pagination
        // const response = await axios.get('/api/tenants', { 
        //   params: { page: currentPage, type: typeFilter, search: searchQuery } 
        // });
        // setTenants(response.data.tenants);
        // setTotalPages(response.data.totalPages);
        
        // Simulating API response with mock data
        setTimeout(() => {
          let filteredTenants = [...mockTenants];
          
          if (searchQuery) {
            filteredTenants = filteredTenants.filter(tenant => 
              tenant.name.toLowerCase().includes(searchQuery.toLowerCase()) || 
              tenant.email.toLowerCase().includes(searchQuery.toLowerCase())
            );
          }
          
          if (typeFilter !== 'all') {
            filteredTenants = filteredTenants.filter(tenant => 
              tenant.type === typeFilter
            );
          }
          
          setTenants(filteredTenants);
          setTotalPages(Math.ceil(filteredTenants.length / 10));
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error("Failed to fetch tenants:", error);
        toast({
          title: "Error",
          description: "Failed to load tenants",
          status: "error",
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };

    fetchTenants();
  }, [searchQuery, typeFilter, currentPage, toast]);

  const handleViewTenant = (id) => {
    navigate(`/admin/tenants/${id}`);
  };
  
  const handleEditTenant = (id) => {
    navigate(`/admin/tenants/${id}/edit`);
  };
  
  const handleDeleteTenant = (id) => {
    // Implement delete confirmation modal here
    if (window.confirm("Are you sure you want to delete this tenant?")) {
      // Delete tenant API call would go here
      toast({
        title: "Tenant deleted",
        description: `Tenant ID ${id} has been deleted`,
        status: "success",
        duration: 3000,
        isClosable: true,
      });
      
      // Filter out the deleted tenant locally
      setTenants(tenants.filter(tenant => tenant.id !== id));
    }
  };

  return (
    <AdminLayout>
      <Box>
        <Flex justify="space-between" align="center" mb={5}>
          <Heading size="lg">Tenants Management</Heading>
          <Button
            leftIcon={<AddIcon />}
            colorScheme="brand"
            onClick={() => navigate('/admin/tenants/new')}
          >
            Add Tenant
          </Button>
        </Flex>
        
        {/* Filters */}
        <Flex 
          direction={{ base: "column", md: "row" }} 
          mb={6} 
          gap={4} 
          justify="space-between"
        >
          <InputGroup maxW={{ md: "320px" }}>
            <InputLeftElement pointerEvents="none">
              <SearchIcon color="gray.300" />
            </InputLeftElement>
            <Input
              placeholder="Search by name or email"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              bg="white"
            />
          </InputGroup>
          
          <HStack spacing={4}>
            <Select
              bg="white"
              value={typeFilter}
              onChange={(e) => setTypeFilter(e.target.value)}
              maxW="200px"
            >
              <option value="all">All Types</option>
              <option value="mahasiswa">Students</option>
              <option value="non_mahasiswa">Non-Students</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Tenants Table */}
        <Box
          bg="white"
          shadow="sm"
          borderRadius="lg"
          overflowX="auto"
        >
          <Table variant="simple">
            <Thead bg="gray.50">
              <Tr>
                <Th>Name</Th>
                <Th>Email</Th>
                <Th>Phone</Th>
                <Th>Type</Th>
                <Th>Status</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={6} textAlign="center" py={4}>
                    Loading...
                  </Td>
                </Tr>
              ) : tenants.length === 0 ? (
                <Tr>
                  <Td colSpan={6} textAlign="center" py={4}>
                    No tenants found
                  </Td>
                </Tr>
              ) : (
                tenants.map((tenant) => (
                  <Tr key={tenant.id}>
                    <Td>
                      <Text fontWeight="medium">{tenant.name}</Text>
                      <Text fontSize="sm" color="gray.600">
                        {tenant.gender === 'L' ? 'Male' : 'Female'}
                      </Text>
                    </Td>
                    <Td>{tenant.email}</Td>
                    <Td>{tenant.phone}</Td>
                    <Td>
                      <Badge
                        colorScheme={tenant.type === 'mahasiswa' ? 'blue' : 'purple'}
                        borderRadius="full"
                        px={2}
                      >
                        {tenant.type === 'mahasiswa' ? 'Student' : 'Non-Student'}
                      </Badge>
                    </Td>
                    <Td>
                      <Badge
                        colorScheme={tenant.verificationStatus === 'verified' ? 'green' : 'orange'}
                        borderRadius="full"
                        px={2}
                      >
                        {tenant.verificationStatus}
                      </Badge>
                    </Td>
                    <Td>
                      <Menu>
                        <MenuButton
                          as={IconButton}
                          icon={<FiMoreVertical />}
                          variant="ghost"
                          size="sm"
                          aria-label="Actions"
                        />
                        <MenuList>
                          <MenuItem 
                            icon={<FiEye />} 
                            onClick={() => handleViewTenant(tenant.id)}
                          >
                            View Profile
                          </MenuItem>
                          <MenuItem 
                            icon={<FiEdit />}
                            onClick={() => handleEditTenant(tenant.id)}
                          >
                            Edit
                          </MenuItem>
                          <MenuItem 
                            icon={<FiTrash2 />}
                            color="red.500"
                            onClick={() => handleDeleteTenant(tenant.id)}
                          >
                            Delete
                          </MenuItem>
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        <Flex justify="flex-end" mt={4}>
          <Pagination
            currentPage={currentPage}
            totalPages={totalPages}
            onPageChange={setCurrentPage}
          />
        </Flex>
      </Box>
    </AdminLayout>
  );
};

export default TenantsList;
