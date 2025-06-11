import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Card,
  CardBody,
  Heading,
  Text,
  VStack,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Avatar,
  IconButton,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  InputGroup,
  InputLeftElement,
  Input,
  Select,
  Flex,
  Skeleton,
  Alert,
  AlertIcon,
  useDisclosure,
  useToast,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiTrash2,
  FiPlus,
  FiDownload,
  FiMapPin,
  FiUser,
  FiPhone,
  FiMail
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import TenantDetailModal from '../../components/modals/TenantDetailModal';
import tenantService from '../../services/tenantService';

const TenantManagement = () => {
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedTenant, setSelectedTenant] = useState(null);
  const [filters, setFilters] = useState({
    search: '',
    type: '',
    status: '',
    gender: ''
  });
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    total: 0
  });

  const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();

  useEffect(() => {
    fetchTenants();
  }, [filters, pagination.page]);

  const fetchTenants = async () => {
    try {
      setLoading(true);
      const params = {
        page: pagination.page,
        limit: pagination.limit,
        search: filters.search,
        type: filters.type,
        status: filters.status,
        gender: filters.gender
      };
      
      const response = await tenantService.getTenants(params);
      setTenants(response.tenants || []);
      setPagination(prev => ({
        ...prev,
        total: response.total || 0
      }));
      setError(null);
    } catch (err) {
      setError(err.message);
      console.error('Error fetching tenants:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleViewDetails = async (tenantId) => {
    try {
      const tenantDetails = await tenantService.getTenantById(tenantId);
      setSelectedTenant(tenantDetails);
      onOpen();
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  const handleUpdateTenant = async (tenantId, updateData) => {
    try {
      await tenantService.updateTenant(tenantId, updateData);
      toast({
        title: 'Success',
        description: 'Tenant updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchTenants();
      onClose();
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  const handleDeleteTenant = async (tenantId) => {
    if (window.confirm('Are you sure you want to delete this tenant?')) {
      try {
        await tenantService.deleteTenant(tenantId);
        toast({
          title: 'Success',
          description: 'Tenant deleted successfully',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        fetchTenants();
      } catch (err) {
        toast({
          title: 'Error',
          description: err.message,
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
      }
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'active': return 'green';
      case 'inactive': return 'gray';
      case 'pending': return 'yellow';
      case 'suspended': return 'red';
      default: return 'gray';
    }
  };

  const getTypeColor = (type) => {
    switch (type) {
      case 'mahasiswa': return 'blue';
      case 'non_mahasiswa': return 'purple';
      default: return 'gray';
    }
  };

  if (error) {
    return (
      <AdminLayout>
        <Alert status="error" borderRadius="lg">
          <AlertIcon />
          {error}
        </Alert>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <VStack spacing={6} align="stretch">
        {/* Page Header */}
        <Flex justify="space-between" align="center">
          <VStack align="flex-start" spacing={1}>
            <Heading size="lg">Tenant Management</Heading>
            <Text color="gray.600">
              Manage all tenants and their information
            </Text>
          </VStack>
          <HStack spacing={3}>
            <Button leftIcon={<FiDownload />} variant="outline">
              Export
            </Button>
            <Button leftIcon={<FiPlus />} colorScheme="brand">
              Add Tenant
            </Button>
          </HStack>
        </Flex>

        {/* Filters */}
        <Card>
          <CardBody>
            <Grid templateColumns={{ base: '1fr', md: 'repeat(4, 1fr)' }} gap={4}>
              <InputGroup>
                <InputLeftElement pointerEvents="none">
                  <FiSearch color="gray.400" />
                </InputLeftElement>
                <Input
                  placeholder="Search tenants..."
                  value={filters.search}
                  onChange={(e) => setFilters(prev => ({ ...prev, search: e.target.value }))}
                />
              </InputGroup>
              <Select
                placeholder="All Types"
                value={filters.type}
                onChange={(e) => setFilters(prev => ({ ...prev, type: e.target.value }))}
              >
                <option value="mahasiswa">Mahasiswa</option>
                <option value="non_mahasiswa">Non-Mahasiswa</option>
              </Select>
              <Select
                placeholder="All Status"
                value={filters.status}
                onChange={(e) => setFilters(prev => ({ ...prev, status: e.target.value }))}
              >
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
                <option value="pending">Pending</option>
                <option value="suspended">Suspended</option>
              </Select>
              <Select
                placeholder="All Genders"
                value={filters.gender}
                onChange={(e) => setFilters(prev => ({ ...prev, gender: e.target.value }))}
              >
                <option value="male">Male</option>
                <option value="female">Female</option>
              </Select>
            </Grid>
          </CardBody>
        </Card>

        {/* Tenants Table */}
        <Card>
          <CardBody p={0}>
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead bg="gray.50">
                  <Tr>
                    <Th>Tenant</Th>
                    <Th>Type</Th>
                    <Th>Contact</Th>
                    <Th>Room</Th>
                    <Th>Status</Th>
                    <Th>Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {loading ? (
                    Array.from({ length: 5 }).map((_, index) => (
                      <Tr key={index}>
                        <Td><Skeleton height="40px" /></Td>
                        <Td><Skeleton height="20px" /></Td>
                        <Td><Skeleton height="20px" /></Td>
                        <Td><Skeleton height="20px" /></Td>
                        <Td><Skeleton height="20px" /></Td>
                        <Td><Skeleton height="30px" /></Td>
                      </Tr>
                    ))
                  ) : tenants.length === 0 ? (
                    <Tr>
                      <Td colSpan={6} textAlign="center" py={8}>
                        <Text color="gray.500">No tenants found</Text>
                      </Td>
                    </Tr>
                  ) : (
                    tenants.map((tenant) => (
                      <Tr key={tenant.tenant_id}>
                        <Td>
                          <HStack spacing={3}>
                            <Avatar
                              size="sm"
                              name={tenant.name}
                              src={tenant.profile_picture}
                            />
                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">{tenant.name}</Text>
                              <Text fontSize="sm" color="gray.500">
                                ID: {tenant.tenant_id}
                              </Text>
                              {tenant.nim && (
                                <Text fontSize="xs" color="blue.500">
                                  NIM: {tenant.nim}
                                </Text>
                              )}
                            </VStack>
                          </HStack>
                        </Td>
                        <Td>
                          <Badge colorScheme={getTypeColor(tenant.type)}>
                            {tenant.type === 'mahasiswa' ? 'Student' : 'Non-Student'}
                          </Badge>
                        </Td>
                        <Td>
                          <VStack align="flex-start" spacing={1}>
                            <HStack spacing={1}>
                              <FiMail size={12} />
                              <Text fontSize="sm">{tenant.email}</Text>
                            </HStack>
                            <HStack spacing={1}>
                              <FiPhone size={12} />
                              <Text fontSize="sm">{tenant.phone || 'N/A'}</Text>
                            </HStack>
                          </VStack>
                        </Td>
                        <Td>
                          {tenant.current_room ? (
                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">
                                Room {tenant.current_room.number}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {tenant.current_room.type}
                              </Text>
                            </VStack>
                          ) : (
                            <Text color="gray.500">No room assigned</Text>
                          )}
                        </Td>
                        <Td>
                          <Badge colorScheme={getStatusColor(tenant.status)}>
                            {tenant.status}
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
                                onClick={() => handleViewDetails(tenant.tenant_id)}
                              >
                                View Details
                              </MenuItem>
                              <MenuItem icon={<FiEdit />}>
                                Edit Tenant
                              </MenuItem>
                              <MenuItem
                                icon={<FiTrash2 />}
                                color="red.500"
                                onClick={() => handleDeleteTenant(tenant.tenant_id)}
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
            {!loading && tenants.length > 0 && (
              <Flex justify="space-between" align="center" p={4} borderTop="1px" borderColor="gray.200">
                <Text fontSize="sm" color="gray.600">
                  Showing {((pagination.page - 1) * pagination.limit) + 1} to{' '}
                  {Math.min(pagination.page * pagination.limit, pagination.total)} of{' '}
                  {pagination.total} results
                </Text>
                <HStack spacing={2}>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page === 1}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page - 1 }))}
                  >
                    Previous
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page * pagination.limit >= pagination.total}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page + 1 }))}
                  >
                    Next
                  </Button>
                </HStack>
              </Flex>
            )}
          </CardBody>
        </Card>

        {/* Tenant Detail Modal */}
        <TenantDetailModal
          isOpen={isOpen}
          onClose={onClose}
          tenant={selectedTenant}
          onUpdate={handleUpdateTenant}
        />
      </VStack>
    </AdminLayout>
  );
};

export default TenantManagement;
