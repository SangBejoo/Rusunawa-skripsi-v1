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
  TabPanel,
  Grid,
  Divider,
  Icon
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
  FiMail,
  FiHome,
  FiCalendar,
  FiCreditCard,
  FiFileText
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import TenantDetailModal from '../../components/modals/TenantDetailModal';
import tenantService from '../../services/tenantService';

const TenantManagement = () => {
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedTenant, setSelectedTenant] = useState(null);  const [filters, setFilters] = useState({
    search: '',
    type: '',
    status: '',
    gender: '',
    distanceRange: '',
    sortBy: 'distance_to_campus',
    sortOrder: 'asc'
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
      setLoading(true);      const params = {
        page: pagination.page,
        limit: pagination.limit,
        search: filters.search,
        type: filters.type,
        status: filters.status,
        gender: filters.gender,
        distance_range: filters.distanceRange,
        sort_by: filters.sortBy,
        sort_order: filters.sortOrder
      };      const response = await tenantService.getTenants(params);
      console.log('Tenants API response:', response);
      
      // Handle response structure - extract tenants array properly
      const tenantsList = response?.tenants || response?.data?.tenants || [];
      setTenants(tenantsList);
      console.log('First tenant in list:', tenantsList?.[0]);
      
      setPagination(prev => ({
        ...prev,
        total: response.total || response?.data?.total || 0
      }));
      setError(null);
    } catch (err) {
      setError(err.message);
      console.error('Error fetching tenants:', err);
    } finally {
      setLoading(false);
    }
  };  const handleViewDetails = async (tenantId) => {
    try {
      console.log('Attempting to fetch tenant details for ID:', tenantId);
      const response = await tenantService.getTenantById(tenantId);
      console.log('Received API response:', response);
      
      // Extract tenant data from the response structure
      const tenantDetails = response?.tenant || response;
      console.log('Extracted tenant details:', tenantDetails);
      
      setSelectedTenant(tenantDetails);
      onOpen();
    } catch (err) {
      console.error('Error fetching tenant details:', err);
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

  const getDistanceColor = (distance) => {
    if (!distance) return 'gray';
    const dist = parseFloat(distance);
    if (dist > 20) return 'green';  // Far distances are now high priority (green)
    if (dist > 10) return 'yellow'; // Medium-far distances are medium priority
    if (dist > 5) return 'orange';  // Medium-close distances are lower priority
    return 'red';                  // Closest distances are lowest priority (red)
  };

  const getDistanceCategory = (distance) => {
    if (!distance) return 'Unknown';
    const dist = parseFloat(distance);
    if (dist > 20) return 'Far - High Priority';
    if (dist > 10) return 'Medium Distance - Medium Priority';
    if (dist > 5) return 'Close - Low Priority';
    return 'Very Close - Lowest Priority';
  };

  const formatDistance = (distance) => {
    if (!distance) return 'N/A';
    const dist = parseFloat(distance);
    return `${dist.toFixed(1)} km`;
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
              Manage all tenants and their information - sorted by distance to campus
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
        </Flex>        {/* Filters */}
        <Card>
          <CardBody>
            <VStack spacing={4}>
              {/* Primary Distance Filter */}
              <Box w="full">
                <Text fontWeight="semibold" mb={2} color="blue.600">
                  <Icon as={FiMapPin} mr={2} />
                  Distance to Campus Filter
                </Text>
                <Grid templateColumns={{ base: '1fr', md: 'repeat(3, 1fr)' }} gap={4}>
                  <Select
                    placeholder="All Distances"
                    value={filters.distanceRange}
                    onChange={(e) => setFilters(prev => ({ ...prev, distanceRange: e.target.value }))}
                    borderColor="blue.300"
                    _focus={{ borderColor: "blue.500" }}
                  >
                    <option value="0-5">0-5 km (Very Close)</option>
                    <option value="5-10">5-10 km (Close)</option>
                    <option value="10-20">10-20 km (Moderate)</option>
                    <option value="20-50">20-50 km (Far)</option>
                    <option value="50+">50+ km (Very Far)</option>
                  </Select>
                  <Select
                    value={filters.sortBy}
                    onChange={(e) => setFilters(prev => ({ ...prev, sortBy: e.target.value }))}
                    borderColor="blue.300"
                  >
                    <option value="distance_to_campus">Sort by Distance</option>
                    <option value="name">Sort by Name</option>
                    <option value="created_at">Sort by Join Date</option>
                    <option value="status">Sort by Status</option>
                  </Select>
                  <Select
                    value={filters.sortOrder}
                    onChange={(e) => setFilters(prev => ({ ...prev, sortOrder: e.target.value }))}
                    borderColor="blue.300"
                  >
                    <option value="asc">Ascending</option>
                    <option value="desc">Descending</option>
                  </Select>
                </Grid>
              </Box>
              
              <Divider />
              
              {/* Secondary Filters */}
              <Box w="full">
                <Text fontWeight="semibold" mb={2} color="gray.600">Additional Filters</Text>
                <Grid templateColumns={{ base: '1fr', md: 'repeat(4, 1fr)' }} gap={4}>
                  <InputGroup>
                    <InputLeftElement pointerEvents="none">
                      <FiSearch color="gray.400" />
                    </InputLeftElement>
                    <Input
                      placeholder="Search by name, email, NIM..."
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
              </Box>
            </VStack>
          </CardBody>
        </Card>

        {/* Tenants Table */}
        <Card>
          <CardBody p={0}>
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead bg="gray.50">
                  <Tr>                    <Th>Tenant</Th>
                    <Th>Type</Th>
                    <Th>Contact</Th>
                    <Th cursor="pointer">
                      <HStack spacing={1}>
                        <Icon as={FiMapPin} />
                        <Text>Distance to Campus</Text>
                      </HStack>
                    </Th>
                    <Th>Room</Th>
                    <Th>Status</Th>
                    <Th>Actions</Th>
                  </Tr>
                </Thead>
                {/* Table Body */}
                <Tbody>
                  {tenants.length > 0 ? (
                    tenants.map((tenant) => (
                      <Tr key={tenant.tenant_id || tenant.tenantId}>
                        <Td>
                          <HStack spacing={3}>
                            <Avatar
                              size="sm"
                              name={tenant.name || tenant.user?.fullName}
                              src={tenant.profile_picture}
                            />                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">{String(tenant.name || tenant.user?.fullName || 'N/A')}</Text>
                              <Text fontSize="sm" color="gray.500">
                                ID: {String(tenant.tenant_id || tenant.tenantId || 'N/A')}
                              </Text>
                              {(tenant.nim) && (
                                <Text fontSize="xs" color="blue.500">
                                  NIM: {String(tenant.nim)}
                                </Text>
                              )}
                            </VStack>
                          </HStack>
                        </Td>                        <Td>
                          <Badge colorScheme={getTypeColor(tenant.type || tenant.tenantType?.name)}>
                            {(tenant.type === 'mahasiswa' || tenant.tenantType?.name === 'mahasiswa') ? 'Student' : 'Non-Student'}
                          </Badge>
                        </Td>
                        <Td>                          <VStack align="flex-start" spacing={1}>
                            <HStack spacing={1}>
                              <FiMail size={12} />
                              <Text fontSize="sm">{String(tenant.email || tenant.user?.email || 'N/A')}</Text>
                            </HStack>
                            <HStack spacing={1}>
                              <FiPhone size={12} />
                              <Text fontSize="sm">{String(tenant.phone || 'N/A')}</Text>
                            </HStack>
                          </VStack>
                        </Td>                        <Td>
                          <HStack spacing={2}>
                            <Icon as={FiMapPin} color={`${getDistanceColor(tenant.distanceToCampus)}.500`} />
                            <Badge 
                              colorScheme={getDistanceColor(tenant.distanceToCampus)}
                              variant="subtle"
                              fontSize="xs"
                              px={2}
                            >
                              {formatDistance(tenant.distanceToCampus)}
                            </Badge>
                          </HStack>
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
                        </Td>                        <Td>
                          <Badge colorScheme={getStatusColor(tenant.status)}>
                            {String(tenant.status || 'Unknown')}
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
                            <MenuList>                              <MenuItem
                                icon={<FiEye />}
                                onClick={() => handleViewDetails(tenant.tenant_id || tenant.tenantId)}
                              >
                                View Details
                              </MenuItem>
                              <MenuItem icon={<FiEdit />}>
                                Edit Tenant
                              </MenuItem>
                              <MenuItem
                                icon={<FiTrash2 />}
                                color="red.500"
                                onClick={() => handleDeleteTenant(tenant.tenant_id || tenant.tenantId)}
                              >
                                Delete
                              </MenuItem>
                            </MenuList>
                          </Menu>
                        </Td>
                      </Tr>
                    ))
                  ) : (
                    <Tr>
                      <Td colSpan={7} textAlign="center" py={8}>
                        <Text color="gray.500">No tenants found</Text>
                      </Td>
                    </Tr>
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
