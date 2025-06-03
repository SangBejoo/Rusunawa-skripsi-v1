import React, { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  InputGroup,
  Input,
  InputLeftElement,
  Select,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  useDisclosure,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay,
  ButtonGroup,
  Tooltip,
} from '@chakra-ui/react';
import { ViewIcon, EditIcon, DeleteIcon, ChevronDownIcon, SearchIcon, ChevronLeftIcon, ChevronRightIcon } from '@chakra-ui/icons';
import { Link, useNavigate } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import tenantService from '../../../services/tenantService';
import { getTenantTypeString } from '../../../utils/stringUtils';

const TenantsList = () => {
  const [tenants, setTenants] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [tenantTypeFilter, setTenantTypeFilter] = useState('');
  const [tenantToDelete, setTenantToDelete] = useState(null);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [totalCount, setTotalCount] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [showAll, setShowAll] = useState(false); // Add showAll state
  
  const toast = useToast();
  const navigate = useNavigate();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  
  // Define fetchTenants using useCallback BEFORE the useEffect that depends on it
  const fetchTenants = useCallback(async () => {
    setLoading(true);
    try {
      const response = await tenantService.getTenants(page, limit, searchQuery, tenantTypeFilter);
      console.log("API Response for tenants:", response.tenants);
      
      // Log each tenant with their full data to debug
      response.tenants.forEach(tenant => {
        console.log("Tenant details:", {
          id: tenant.id || tenant.tenantId,
          name: tenant.name || (tenant.user && tenant.user.fullName),
          typeId: tenant.typeId,
          tenantType: tenant.tenantType,
          tenantTypeName: tenant.tenantType?.name
        });
      });
      
      // Store the tenants from the response
      setTenants(response.tenants || []);
      setTotalCount(response.total_count || response.tenants?.length || 0);
      setTotalPages(Math.ceil((response.total_count || response.tenants?.length || 0) / limit));
      setError(null);
    } catch (error) {
      console.error('Failed to fetch tenants:', error);
      setError('Failed to load tenants. Please try again later.');
    } finally {
      setLoading(false);
    }
  }, [page, limit, searchQuery, tenantTypeFilter]); // Include dependencies here
    
  // Now use the fetchTenants function in useEffect
  useEffect(() => {
    fetchTenants();
  }, [fetchTenants]); // Only depend on the memoized fetchTenants function
    
  const handleSearch = () => {
    setPage(1); // Reset to first page when searching
    fetchTenants();
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };

  const handleLimitChange = (newLimit) => {
    setLimit(newLimit);
    setPage(1); // Reset to first page when changing items per page
  };
  
  const handleDeleteClick = (tenant) => {
    setTenantToDelete(tenant);
    onOpen();
  };
  
  const handleDeleteConfirm = async () => {
    try {
      await tenantService.deleteTenant(tenantToDelete.id);
      
      setTenants(tenants.filter(tenant => tenant.id !== tenantToDelete.id));
      
      toast({
        title: 'Tenant deleted',
        description: `${tenantToDelete.name} has been successfully removed.`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to delete tenant',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      onClose();
      setTenantToDelete(null);
    }
  };    // Filter tenants based on search query and type filter
  // Add function to toggle showAll mode
  const toggleShowAll = () => {
    setShowAll(!showAll);
    // When enabling showAll, log all tenants for debugging
    if (!showAll) {
      console.log("SHOWING ALL TENANTS:", tenants);
      tenants.forEach(tenant => {
        console.log(`Tenant ID:${tenant.id || tenant.tenantId}, Type:${tenant.tenantType?.name || 'unknown'}, TypeID:${tenant.typeId || 'unknown'}`);
      });
    }
  };
  
  // Update the filteredTenants logic to use showAll mode
  const filteredTenants = showAll 
    ? tenants // When showAll is true, return all tenants without filtering
    : tenants.filter(tenant => {
        // Debug each tenant's data
        console.log("Processing tenant:", 
          tenant.name || (tenant.user?.fullName || "unnamed"), 
          "NIM:", tenant.nim, 
          "TypeID:", tenant.typeId, 
          "TenantType:", tenant.tenantType?.name);
                
        const matchesSearch = 
          (tenant.name || tenant.user?.fullName || "")?.toLowerCase().includes(searchQuery.toLowerCase()) || 
          (tenant.email || tenant.user?.email || "")?.toLowerCase().includes(searchQuery.toLowerCase()) ||
          // Fix the null NIM issue by checking if NIM exists before using toLowerCase()
          (tenant.nim ? tenant.nim.toLowerCase().includes(searchQuery.toLowerCase()) : false);
          
        // Fix tenant type matching using proper properties from API
        // More comprehensive tenant type detection
        let tenantTypeString = '';
        if (tenant.tenantType && tenant.tenantType.name) {
          tenantTypeString = tenant.tenantType.name;
        } else if (tenant.typeId === 1) {
          tenantTypeString = 'mahasiswa';
        } else if (tenant.typeId === 2) {
          tenantTypeString = 'non_mahasiswa';
        } else {
          // Fallback to the utility function
          tenantTypeString = getTenantTypeString(tenant.typeId);
        }
        console.log("Tenant type string calculated:", tenantTypeString);
        
        const matchesType = !tenantTypeFilter || tenantTypeString === tenantTypeFilter;
        
        // Log the result of the filtering
        const includeInList = matchesSearch && matchesType;
        console.log(`Include ${tenant.name || tenant.user?.fullName || "unnamed"} in list: ${includeInList}`);
        
        return includeInList;
      });

  // Log the final filtered tenants list
  console.log("Final filtered tenants:", filteredTenants.length, "out of", tenants.length);
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">Tenant Management</Heading>
          <Button
            leftIcon={<ViewIcon />}
            colorScheme="brand"
            as={Link}
            to="/admin/users/create-tenant"
          >
            Add New Tenant
          </Button>
        </Flex>
        
        {/* Filters */}
        <Flex mb={4} gap={4} flexWrap="wrap">
          <InputGroup maxW="300px">
            <InputLeftElement pointerEvents="none">
              <SearchIcon color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search by name, email, or NIM" 
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleSearch()}
            />
          </InputGroup>
          
          <Select 
            placeholder="Filter by tenant type"
            value={tenantTypeFilter}
            onChange={(e) => {
              setTenantTypeFilter(e.target.value);
              setPage(1); // Reset to first page on filter change
            }}
            maxW="250px"
          >
            <option value="">All types</option>
            <option value="mahasiswa">Mahasiswa</option>
            <option value="non_mahasiswa">Non Mahasiswa</option>
          </Select>
          
          {/* Add Show All button */}
          <Button 
            colorScheme={showAll ? "green" : "gray"} 
            onClick={toggleShowAll}
          >
            {showAll ? "Showing All" : "Show All Tenants"}
          </Button>
          
          {/* Only show these buttons if not in "Show All" mode */}
          {!showAll && (
            <>
              <Button colorScheme="brand" onClick={handleSearch}>
                Apply Filters
              </Button>
              
              {(searchQuery || tenantTypeFilter) && (
                <Button 
                  variant="outline" 
                  onClick={() => {
                    setSearchQuery('');
                    setTenantTypeFilter('');
                    setPage(1);
                    fetchTenants();
                  }}
                >
                  Clear Filters
                </Button>
              )}
            </>
          )}
        </Flex>
        
     
        
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : filteredTenants.length === 0 ? (
          <Box textAlign="center" p={10} borderRadius="md" borderWidth="1px">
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
                  {filteredTenants.map(tenant => {
                    // Get the correct ID for the tenant
                    const tenantId = tenant.id || tenant.tenantId;
                    
                    return (
                      <Tr key={tenantId}>
                        <Td fontWeight="medium">{tenant.name || (tenant.user && tenant.user.fullName)}</Td>
                        <Td>{tenant.email || (tenant.user && tenant.user.email)}</Td>
                        <Td>{tenant.nim || '-'}</Td>
                        <Td>
                          <Badge colorScheme={
                            tenant.tenantType?.name === 'non_mahasiswa' || 
                            (tenant.typeId === 2) ? 'purple' : 'blue'
                          }>
                            {tenant.tenantType?.name === 'non_mahasiswa' || 
                             (tenant.typeId === 2) ? 'Non-Mahasiswa' : 'Mahasiswa'}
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
                                onClick={() => navigate(`/admin/tenants/view/${tenantId}`)}
                              >
                                View Details
                              </MenuItem>
                              <MenuItem 
                                icon={<EditIcon />} 
                                onClick={() => navigate(`/admin/tenants/edit/${tenantId}`)}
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
                    );
                  })}
                </Tbody>
              </Table>
          </Box>
        )}
        
        {/* Pagination */}
        {!loading && !error && filteredTenants.length > 0 && (
          <Flex justifyContent="space-between" alignItems="center" mt={6} flexWrap="wrap" gap={4}>
            <HStack>
              <Text fontSize="sm">
                Showing {Math.min(limit, filteredTenants.length)} of {totalCount} tenants
              </Text>
              <Box ml={4}>
                <Select 
                  size="sm" 
                  value={limit} 
                  onChange={(e) => handleLimitChange(Number(e.target.value))}
                  w="70px"
                >
                  <option value={5}>5</option>
                  <option value={10}>10</option>
                  <option value={20}>20</option>
                  <option value={50}>50</option>
                </Select>
              </Box>
            </HStack>
            
            <ButtonGroup variant="outline" spacing="2">
              <Tooltip label="Previous Page">
                <IconButton
                  icon={<ChevronLeftIcon h={6} w={6} />}
                  onClick={() => handlePageChange(page - 1)}
                  isDisabled={page <= 1}
                  aria-label="Previous Page"
                />
              </Tooltip>
              
              {[...Array(totalPages)].map((_, i) => {
                // Only show 5 page buttons at a time
                if (
                  i === 0 || // First page
                  i === totalPages - 1 || // Last page
                  (i >= page - 2 && i <= page) || // 2 pages before current
                  (i >= page && i <= page + 1) // 1 page after current
                ) {
                  return (
                    <Button
                      key={i}
                      onClick={() => handlePageChange(i + 1)}
                      colorScheme={page === i + 1 ? 'brand' : undefined}
                      variant={page === i + 1 ? 'solid' : 'outline'}
                    >
                      {i + 1}
                    </Button>
                  );
                } else if (
                  (i === 1 && page > 3) || // Show ellipsis after first page
                  (i === totalPages - 2 && page < totalPages - 2) // Show ellipsis before last page
                ) {
                  return <Text key={i}>...</Text>;
                }
                return null;
              })}
              
              <Tooltip label="Next Page">
                <IconButton
                  icon={<ChevronRightIcon h={6} w={6} />}
                  onClick={() => handlePageChange(page + 1)}
                  isDisabled={page >= totalPages}
                  aria-label="Next Page"
                />
              </Tooltip>
            </ButtonGroup>
          </Flex>
        )}
      </Box>
      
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
    </DashboardLayout>
  );
};

export default TenantsList;
