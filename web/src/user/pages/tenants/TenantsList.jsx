import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Input,
  InputGroup,
  InputLeftElement,
  Select,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  IconButton,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  HStack,
  Text,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { 
  FiSearch, 
  FiPlus, 
  FiMoreVertical, 
  FiEye, 
  FiEdit, 
  FiTrash2,
  FiCheckCircle,
  FiFilter
} from 'react-icons/fi';
import { Link, useNavigate } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import tenantService from '../../services/tenantService';
import { Pagination } from '../../components/common/Pagination';

const TenantsList = () => {
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [filters, setFilters] = useState({
    tenantType: '',
    gender: '',
    status: ''
  });
  const [pagination, setPagination] = useState({
    currentPage: 1,
    totalPages: 1,
    totalItems: 0
  });
  
  const navigate = useNavigate();
  const toast = useToast();
  
  useEffect(() => {
    fetchTenants();
  }, [pagination.currentPage, filters]);
  
  const fetchTenants = async () => {
    setLoading(true);
    try {
      const params = {
        page: pagination.currentPage,
        limit: 10,
        ...filters
      };
      
      if (searchTerm) {
        params.search = searchTerm;
      }
      
      const response = await tenantService.getTenants(params);
      setTenants(response.data || []);
      setPagination({
        currentPage: response.metadata?.current_page || 1,
        totalPages: response.metadata?.total_pages || 1,
        totalItems: response.metadata?.total_items || 0
      });
      
      setError(null);
    } catch (err) {
      console.error('Error fetching tenants:', err);
      setError(err.message || 'Failed to fetch tenants');
      toast({
        title: 'Error',
        description: err.message || 'Failed to fetch tenants',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };
  
  const handleSearch = (e) => {
    e.preventDefault();
    fetchTenants();
  };
  
  const handleFilterChange = (e) => {
    const { name, value } = e.target;
    setFilters(prev => ({
      ...prev,
      [name]: value
    }));
    
    // Reset to first page when filters change
    setPagination(prev => ({
      ...prev,
      currentPage: 1
    }));
  };
  
  const handlePageChange = (page) => {
    setPagination(prev => ({
      ...prev,
      currentPage: page
    }));
  };
  
  const handleVerifyTenant = async (tenantId) => {
    try {
      await tenantService.verifyTenant(tenantId);
      
      // Update the tenant in the local state
      setTenants(prev => 
        prev.map(tenant => 
          tenant.id === tenantId ? { ...tenant, isVerified: true } : tenant
        )
      );
      
      toast({
        title: 'Tenant Verified',
        description: 'Tenant has been successfully verified',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (err) {
      console.error('Error verifying tenant:', err);
      toast({
        title: 'Error',
        description: err.message || 'Failed to verify tenant',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };
  
  const handleViewTenant = (tenantId) => {
    navigate(`/admin/tenants/${tenantId}`);
  };
  
  const handleEditTenant = (tenantId) => {
    navigate(`/admin/tenants/${tenantId}/edit`);
  };
  
  return (
    <AdminLayout>
      <Container maxW="container.xl" py={8}>
        <Flex justify="space-between" align="center" mb={6}>
          <Heading size="lg">Tenant Management</Heading>
          <Button 
            as={Link} 
            to="/admin/tenants/new" 
            colorScheme="blue"
            leftIcon={<FiPlus />}
          >
            Add Tenant
          </Button>
        </Flex>
        
        {/* Search and Filters */}
        <Flex 
          direction={{ base: "column", md: "row" }} 
          mb={6} 
          gap={4} 
          align="end"
        >
          <Box flex="1">
            <form onSubmit={handleSearch}>
              <InputGroup>
                <InputLeftElement pointerEvents="none">
                  <FiSearch color="gray.300" />
                </InputLeftElement>
                <Input
                  placeholder="Search tenants by name or nim..."
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  bg="white"
                />
              </InputGroup>
            </form>
          </Box>
          
          <HStack spacing={4}>
            <Select
              placeholder="Tenant Type"
              name="tenantType"
              value={filters.tenantType}
              onChange={handleFilterChange}
              bg="white"
              w={{ base: "full", md: "auto" }}
            >
              <option value="mahasiswa">Student (Mahasiswa)</option>
              <option value="non_mahasiswa">Non-Student</option>
            </Select>
            
            <Select
              placeholder="Gender"
              name="gender"
              value={filters.gender}
              onChange={handleFilterChange}
              bg="white"
              w={{ base: "full", md: "auto" }}
            >
              <option value="L">Male (Laki-laki)</option>
              <option value="P">Female (Perempuan)</option>
            </Select>
            
            <Select
              placeholder="Status"
              name="status"
              value={filters.status}
              onChange={handleFilterChange}
              bg="white"
              w={{ base: "full", md: "auto" }}
            >
              <option value="verified">Verified</option>
              <option value="unverified">Unverified</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Error Alert */}
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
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
                <Th>Contact</Th>
                <Th>Type</Th>
                <Th>Gender</Th>
                <Th>Status</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={6} textAlign="center" py={10}>
                    <Spinner size="lg" color="blue.500" />
                    <Text mt={2}>Loading tenants...</Text>
                  </Td>
                </Tr>
              ) : tenants.length > 0 ? (
                tenants.map(tenant => (
                  <Tr key={tenant.id}>
                    <Td>
                      <Box>
                        <Text fontWeight="medium">{tenant.name}</Text>
                        {tenant.nim && (
                          <Text fontSize="sm" color="gray.500">
                            NIM: {tenant.nim}
                          </Text>
                        )}
                      </Box>
                    </Td>
                    <Td>
                      <Text>{tenant.email}</Text>
                      <Text fontSize="sm" color="gray.500">
                        {tenant.phone}
                      </Text>
                    </Td>
                    <Td>
                      <Badge colorScheme={tenant.tenantType === 'mahasiswa' ? 'green' : 'purple'}>
                        {tenant.tenantType === 'mahasiswa' ? 'Student' : 'Non-Student'}
                      </Badge>
                    </Td>
                    <Td>
                      <Badge colorScheme={tenant.gender === 'L' ? 'blue' : 'pink'}>
                        {tenant.gender === 'L' ? 'Male' : 'Female'}
                      </Badge>
                    </Td>
                    <Td>
                      <Badge 
                        colorScheme={tenant.isVerified ? 'green' : 'orange'}
                        variant={tenant.isVerified ? 'solid' : 'outline'}
                      >
                        {tenant.isVerified ? 'Verified' : 'Unverified'}
                      </Badge>
                    </Td>
                    <Td>
                      <Menu>
                        <MenuButton
                          as={IconButton}
                          icon={<FiMoreVertical />}
                          variant="ghost"
                          size="sm"
                        />
                        <MenuList>
                          <MenuItem 
                            icon={<FiEye />} 
                            onClick={() => handleViewTenant(tenant.id)}
                          >
                            View Details
                          </MenuItem>
                          <MenuItem 
                            icon={<FiEdit />} 
                            onClick={() => handleEditTenant(tenant.id)}
                          >
                            Edit
                          </MenuItem>
                          {!tenant.isVerified && (
                            <MenuItem 
                              icon={<FiCheckCircle />} 
                              color="green.500"
                              onClick={() => handleVerifyTenant(tenant.id)}
                            >
                              Verify Tenant
                            </MenuItem>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              ) : (
                <Tr>
                  <Td colSpan={6} textAlign="center" py={10}>
                    <Text>No tenants found</Text>
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        {pagination.totalPages > 1 && (
          <Flex justify="center" mt={6}>
            <Pagination
              currentPage={pagination.currentPage}
              totalPages={pagination.totalPages}
              onPageChange={handlePageChange}
            />
          </Flex>
        )}
      </Container>
    </AdminLayout>
  );
};

export default TenantsList;
