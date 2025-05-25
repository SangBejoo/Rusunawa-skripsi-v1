import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  HStack,
  IconButton,
  useDisclosure,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay,
  useToast,
  Text,
  Flex,
  Spinner,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Input,
  InputGroup,
  InputLeftElement,
  Select
} from '@chakra-ui/react';
import { AddIcon, EditIcon, DeleteIcon, ChevronDownIcon, SearchIcon, ViewIcon } from '@chakra-ui/icons';
import { Link } from 'react-router-dom';
import api from '../../../utils/api';

const TenantList = () => {
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tenantToDelete, setTenantToDelete] = useState(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [tenantTypeFilter, setTenantTypeFilter] = useState('');
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  const toast = useToast();

  useEffect(() => {
    fetchTenants();
  }, []);

  const fetchTenants = async () => {
    setLoading(true);
    try {
      const response = await api.get('/v1/tenants');
      setTenants(response.data.tenants || []);
    } catch (error) {
      console.error('Failed to fetch tenants:', error);
      setError('Failed to load tenants. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteClick = (tenant) => {
    setTenantToDelete(tenant);
    onOpen();
  };

  const handleDeleteConfirm = async () => {
    try {
      await api.delete(`/v1/tenants/${tenantToDelete.id}`);
      
      setTenants(tenants.filter(tenant => tenant.id !== tenantToDelete.id));
      
      toast({
        title: 'Tenant deleted',
        description: `${tenantToDelete.name} has been successfully removed.`,
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to delete tenant. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      onClose();
      setTenantToDelete(null);
    }
  };

  // Filter tenants based on search query and type filter
  const filteredTenants = tenants.filter(tenant => {
    const matchesSearch = 
      tenant.name?.toLowerCase().includes(searchQuery.toLowerCase()) || 
      tenant.email?.toLowerCase().includes(searchQuery.toLowerCase()) ||
      tenant.nim?.toLowerCase().includes(searchQuery.toLowerCase());
      
    const matchesType = tenantTypeFilter ? tenant.tenant_type === tenantTypeFilter : true;
    
    return matchesSearch && matchesType;
  });

  if (loading) {
    return (
      <Flex justify="center" align="center" height="200px">
        <Spinner size="xl" />
      </Flex>
    );
  }

  if (error) {
    return (
      <Box textAlign="center" py="10">
        <Text color="red.500" mb="4">{error}</Text>
        <Button onClick={fetchTenants} colorScheme="brand">
          Try Again
        </Button>
      </Box>
    );
  }

  return (
    <Box>
      <Flex justifyContent="space-between" alignItems="center" mb="6" flexWrap="wrap" gap={2}>
        <Text fontSize="xl" fontWeight="medium">Tenant Accounts</Text>
        <Button
          leftIcon={<AddIcon />}
          colorScheme="brand"
          as={Link}
          to="/admin/users/create-tenant"
        >
          Add Tenant
        </Button>
      </Flex>

      {/* Filters */}
      <Flex mb="4" gap={4} flexWrap="wrap">
        <InputGroup maxW="300px">
          <InputLeftElement pointerEvents="none">
            <SearchIcon color="gray.300" />
          </InputLeftElement>
          <Input 
            placeholder="Search by name, email, or NIM" 
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
          />
        </InputGroup>
        
        <Select 
          placeholder="Filter by tenant type"
          value={tenantTypeFilter}
          onChange={(e) => setTenantTypeFilter(e.target.value)}
          maxW="250px"
        >
          <option value="">All types</option>
          <option value="mahasiswa_putri">Mahasiswa Putri</option>
          <option value="mahasiswa_putra">Mahasiswa Putra</option>
          <option value="non_mahasiswa">Non Mahasiswa</option>
        </Select>
      </Flex>

      {filteredTenants.length === 0 ? (
        <Box textAlign="center" py="10">
          <Text>No tenants found matching your criteria.</Text>
        </Box>
      ) : (
        <Box overflowX="auto">
          <Table variant="simple">
            <Thead>
              <Tr>
                <Th>Name</Th>
                <Th>Email</Th>
                <Th>NIM</Th>
                <Th>Type</Th>
                <Th>Gender</Th>
                {/* Add this column in <Th> and <Td> if you want to show created_at */}
                {/* <Th>Created</Th> */}
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {filteredTenants.map(tenant => (
                <Tr key={tenant.id}>
                  <Td fontWeight="medium">{tenant.name}</Td>
                  <Td>{tenant.email}</Td>
                  <Td>{tenant.nim || '-'}</Td>
                  <Td>
                    <Badge colorScheme={
                      tenant.tenant_type === 'mahasiswa_putri' ? 'pink' : 
                      tenant.tenant_type === 'mahasiswa_putra' ? 'blue' : 'purple'
                    }>
                      {tenant.tenant_type === 'mahasiswa_putri' ? 'Mahasiswa Putri' : 
                       tenant.tenant_type === 'mahasiswa_putra' ? 'Mahasiswa Putra' : 'Non-Mahasiswa'}
                    </Badge>
                  </Td>
                  <Td>
                    <Badge colorScheme={tenant.gender === 'P' ? 'pink' : 'blue'}>
                      {tenant.gender === 'P' ? 'Perempuan' : 'Laki-laki'}
                    </Badge>
                  </Td>
                  {/* <Td>
                    {tenant.created_at
                      ? new Date(tenant.created_at.seconds * 1000).toLocaleDateString()
                      : '-'}
                  </Td> */}
                  <Td>
                    <Menu>
                      <MenuButton as={Button} rightIcon={<ChevronDownIcon />} size="sm">
                        Actions
                      </MenuButton>
                      <MenuList>
                        <MenuItem 
                          icon={<ViewIcon />} 
                          as={Link} 
                          to={`/admin/tenants/view/${tenant.id}`}
                        >
                          View Details
                        </MenuItem>
                        <MenuItem 
                          icon={<EditIcon />} 
                          as={Link} 
                          to={`/admin/tenants/edit/${tenant.id}`}
                        >
                          Edit
                        </MenuItem>
                        <MenuItem 
                          icon={<DeleteIcon />} 
                          color="red.500"
                          onClick={() => handleDeleteClick(tenant)}
                        >
                          Delete
                        </MenuItem>
                      </MenuList>
                    </Menu>
                  </Td>
                </Tr>
              ))}
            </Tbody>
          </Table>
        </Box>
      )}

      {/* Delete Confirmation Dialog */}
      <AlertDialog
        isOpen={isOpen}
        leastDestructiveRef={cancelRef}
        onClose={onClose}
      >
        <AlertDialogOverlay>
          <AlertDialogContent>
            <AlertDialogHeader fontSize="lg" fontWeight="bold">
              Delete Tenant
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to delete {tenantToDelete?.name}? This action cannot be undone and will remove all associated data including bookings and documents.
            </AlertDialogBody>

            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                Cancel
              </Button>
              <Button colorScheme="red" onClick={handleDeleteConfirm} ml={3}>
                Delete
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </Box>
  );
};

export default TenantList;
