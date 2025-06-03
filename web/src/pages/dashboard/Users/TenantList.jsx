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
  const [showAll, setShowAll] = useState(false);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  const toast = useToast();

  useEffect(() => {
    fetchTenants();
  }, []);

  const fetchTenants = async () => {
    setLoading(true);
    try {
      console.log("Fetching tenant data...");
      const response = await api.get('/v1/tenants');
      
      console.log("API Response:", response);
      console.log("API Response data:", response.data);
      
      if (response.data.tenants && Array.isArray(response.data.tenants)) {
        console.log("API Response for tenants:", response.data.tenants);
        
        // Debug each tenant's detailed structure
        response.data.tenants.forEach((tenant, index) => {
          console.log(`Tenant details (${index}):`, {
            tenantId: tenant.tenantId,
            name: tenant.user?.fullName,
            email: tenant.user?.email,
            nim: tenant.nim,
            typeId: tenant.typeId,
            tenantTypeName: tenant.tenantType?.name,
            gender: tenant.gender,
            rawTenant: tenant // Log the whole tenant object for debugging
          });
        });
      }
      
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
      const tenantId = tenantToDelete.tenantId;
      await api.delete(`/v1/tenants/${tenantId}`);
      
      setTenants(tenants.filter(t => t.tenantId !== tenantId));
      
      toast({
        title: 'Tenant deleted',
        description: `Tenant has been successfully removed.`,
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

  const handleShowAllToggle = () => {
    setShowAll(!showAll);
  };

  // Replace filteredTenants assignment
  const filteredTenants = showAll
    ? tenants
    : tenants.filter(tenant => {
    if (!tenant) return false;
    
    // Extract tenant properties safely
    const name = tenant.user?.fullName || '';
    const email = tenant.user?.email || '';
    const nim = tenant.nim || '';
    
    // **FIXED**: Get tenant type using correct path
    // First check if tenantType object exists and has a name
    let tenantTypeName = '';
    if (tenant.tenantType && tenant.tenantType.name) {
      tenantTypeName = tenant.tenantType.name;
      console.log(`Found tenant type in tenantType.name: ${tenantTypeName}`);
    } else if (tenant.typeId) {
      // If no tenantType object but typeId exists, map it
      tenantTypeName = tenant.typeId === 1 ? 'mahasiswa' : 'non_mahasiswa';
      console.log(`Determined tenant type from typeId ${tenant.typeId}: ${tenantTypeName}`);
    }
    
    console.log(`Processing tenant: ${name}, Email: ${email}, NIM: ${nim}, Type: ${tenantTypeName}`);
    
    // Handle the search query - match against name, email, or NIM (if it exists)
    const matchesSearch = !searchQuery || 
      name.toLowerCase().includes(searchQuery.toLowerCase()) || 
      email.toLowerCase().includes(searchQuery.toLowerCase()) || 
      (nim && nim.toLowerCase().includes(searchQuery.toLowerCase()));
    
    // **FIXED**: Improve tenant type matching logic
    const matchesType = !tenantTypeFilter || tenantTypeFilter === tenantTypeName;
    
    // Final decision with detailed reason
    const includeInList = matchesSearch && matchesType;
    console.log(`Include ${name} (${tenantTypeName}) in list: ${includeInList} (search: ${matchesSearch}, type match: ${matchesType})`);
    
    return includeInList;
  });
  
  // Create finalTenants array that bypasses filtering if showAll is true
  const finalTenants = showAll
    ? tenants
    : filteredTenants;

  // Add more detailed debug info
  console.log(`Filtered ${tenants.length} tenants to ${filteredTenants.length} results`);
  console.log("Tenant types in filtered results:", filteredTenants.map(t => 
    ({ name: t.name, type: t.tenantType?.name || (t.typeId === 1 ? 'mahasiswa' : 'non_mahasiswa') })
  ));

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
        <Text fontSize="xl" fontWeight="medium">
          Tenant Accounts ({tenants.length} total)
        </Text>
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
          <option value="mahasiswa">Mahasiswa</option>
          <option value="non_mahasiswa">Non Mahasiswa</option>
        </Select>

        <Button onClick={handleShowAllToggle} variant="outline" colorScheme="brand">
          {showAll ? "Hide All" : "Show All"}
        </Button>
      </Flex>

      {finalTenants.length === 0 ? (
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
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {finalTenants.map(tenant => (
                <Tr key={tenant.tenantId}>
                  <Td fontWeight="medium">{tenant.user?.fullName || "Unknown"}</Td>
                  <Td>{tenant.user?.email || "N/A"}</Td>
                  <Td>{tenant.nim || '-'}</Td>
                  <Td>
                    <Badge colorScheme={
                      tenant.tenantType?.name === 'non_mahasiswa' || tenant.typeId === 2 ? 'purple' : 'blue'
                    }>
                      {tenant.tenantType?.name === 'non_mahasiswa' || tenant.typeId === 2 ? 'Non-Mahasiswa' : 'Mahasiswa'}
                    </Badge>
                  </Td>
                  <Td>
                    <Badge colorScheme={tenant.gender === 'P' ? 'pink' : 'blue'}>
                      {tenant.gender === 'P' ? 'Perempuan' : 'Laki-laki'}
                    </Badge>
                  </Td>
                  <Td>
                    <Menu>
                      <MenuButton as={Button} rightIcon={<ChevronDownIcon />} size="sm">
                        Actions
                      </MenuButton>
                      <MenuList>
                        <MenuItem 
                          icon={<ViewIcon />} 
                          as={Link} 
                          to={`/admin/tenants/view/${tenant.tenantId}`}
                        >
                          View Details
                        </MenuItem>
                        <MenuItem 
                          icon={<EditIcon />} 
                          as={Link} 
                          to={`/admin/tenants/edit/${tenant.tenantId}`}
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
              Are you sure you want to delete this tenant? This action cannot be undone and will remove all associated data.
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
