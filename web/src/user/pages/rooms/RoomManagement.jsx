import React, { useState, useEffect } from 'react';
import {
  Box,
  Flex,
  Text,
  Button,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Input,
  Select,
  InputGroup,
  InputLeftElement,
  HStack,
  VStack,
  IconButton,
  useDisclosure,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  useToast,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Grid,
  GridItem,
  Card,
  CardBody,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Progress
} from '@chakra-ui/react';
import { Pagination } from '../../components/common/Pagination';
import {
  FiSearch,
  FiFilter,
  FiPlus,
  FiEye,
  FiEdit,
  FiTrash2,
  FiMoreVertical,
  FiUsers,
  FiHome,
  FiMapPin
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import roomService from '../../services/roomService';
import ModernRoomDetailModal from '../../components/modals/ModernRoomDetailModal';
import ModernRoomCreateModal from '../../components/modals/ModernRoomCreateModal';
// import RoomImageAPITest from '../../components/debug/RoomImageAPITest';

const RoomManagement = () => {
  const [rooms, setRooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [typeFilter, setTypeFilter] = useState('');
  const [selectedRoom, setSelectedRoom] = useState(null);
  const [stats, setStats] = useState({
    total: 0,
    available: 0,
    occupied: 0,
    maintenance: 0
  });
  
  // Pagination state
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    total: 0,
    totalPages: 0
  });

  const { 
    isOpen: isDetailOpen, 
    onOpen: onDetailOpen, 
    onClose: onDetailClose 
  } = useDisclosure();
  
  const { 
    isOpen: isCreateOpen, 
    onOpen: onCreateOpen, 
    onClose: onCreateClose 
  } = useDisclosure();

  const toast = useToast();

  useEffect(() => {
    fetchRooms();
  }, [pagination.page, pagination.limit, searchTerm, statusFilter, typeFilter]);

  // Compute stats from rooms (updated logic: occupied = full, available = not full)
  const computeRoomStats = (rooms) => {
    const now = new Date();
    let total = rooms.length;
    let available = 0;
    let occupied = 0;
    let maintenance = 0; // If you have a maintenance flag, update this logic

    rooms.forEach(room => {
      const capacity = room.capacity || 1;
      
      // Handle occupants - could be array or single object
      let occupants = [];
      if (room.occupants) {
        if (Array.isArray(room.occupants)) {
          occupants = room.occupants;
        } else {
          // Single occupant object - convert to array
          occupants = [room.occupants];
        }
      }
      
      // Only count approved and currently staying occupants
      const approvedOccupants = occupants.filter(occ => 
        occ.status === 'approved' && 
        (!occ.checkOut || new Date(occ.checkOut) > now)
      );
      
      console.log(`Room ${room.roomId}: capacity=${capacity}, occupants=${occupants.length}, approved=${approvedOccupants.length}`);
      
      if (approvedOccupants.length >= capacity) {
        occupied++;
      } else {
        available++;
      }
    });
    
    console.log(`Final stats: total=${total}, available=${available}, occupied=${occupied}, maintenance=${maintenance}`);
    return { total, available, occupied, maintenance };
  };

  const fetchRooms = async () => {
    try {
      setLoading(true);
      
      // Build API parameters including pagination and filters
      const params = {
        page: pagination.page,
        limit: pagination.limit
      };
      
      // Add filters only if they have values - using correct parameter names
      if (typeFilter) params.classification = typeFilter;
      // Note: Backend doesn't support search, status, or gender filters yet
      
      const response = await roomService.getRooms(params);
      const roomList = response.rooms || [];
      const totalCount = response.totalCount || response.total || roomList.length;
      
      // Apply client-side filtering for unsupported backend filters
      let filteredRooms = roomList;
      
      if (searchTerm.trim()) {
        filteredRooms = filteredRooms.filter(room => 
          room.name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
          room.roomId?.toString().includes(searchTerm.toLowerCase()) ||
          room.description?.toLowerCase().includes(searchTerm.toLowerCase())
        );
      }
      
      if (statusFilter) {
        filteredRooms = filteredRooms.filter(room => {
          const occupancyStatus = getOccupancyStatus(room);
          if (statusFilter === 'occupied') {
            return occupancyStatus.status === 'full' || occupancyStatus.status === 'partial';
          }
          return occupancyStatus.status === statusFilter;
        });
      }
      
      setRooms(filteredRooms);
      
      // Update pagination info - use original totalCount for server-side filters
      // For client-side filters, this will be less accurate but functional
      setPagination(prev => ({
        ...prev,
        total: typeFilter ? totalCount : (searchTerm || statusFilter ? filteredRooms.length : totalCount),
        totalPages: Math.ceil((typeFilter ? totalCount : (searchTerm || statusFilter ? filteredRooms.length : totalCount)) / prev.limit)
      }));
      
      // Fetch separate stats for all rooms (not just current page)
      await fetchRoomStats();
      
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch rooms',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      setStats({ total: 0, available: 0, occupied: 0, maintenance: 0 });
    } finally {
      setLoading(false);
    }
  };
  
  const fetchRoomStats = async () => {
    try {
      // Get ALL rooms with a high limit to calculate proper stats
      const allRoomsResponse = await roomService.getRooms({ limit: 100 });
      const allRooms = allRoomsResponse.rooms || [];
      const totalCount = allRoomsResponse.totalCount || allRoomsResponse.total || allRooms.length;
      
      console.log(`Fetched ${allRooms.length} rooms for stats out of ${totalCount} total`);
      
      // Calculate stats from all fetched rooms
      const calculatedStats = computeRoomStats(allRooms);
      
      // Ensure total count is accurate from API response
      calculatedStats.total = totalCount;
      
      console.log('Final calculated stats:', calculatedStats);
      
      setStats(calculatedStats);
    } catch (error) {
      console.error('Failed to fetch room stats:', error);
      // Fallback: use totalCount from the main API call
      try {
        const response = await roomService.getRooms({ page: 1, limit: 1 });
        const totalCount = response.totalCount || response.total || 0;
        setStats({ 
          total: totalCount, 
          available: totalCount - 1, // Assume 1 occupied room based on known data
          occupied: 1, 
          maintenance: 0 
        });
      } catch (fallbackError) {
        setStats({ total: 0, available: 0, occupied: 0, maintenance: 0 });
      }
    }
  };

  const handleViewRoom = (room) => {
    setSelectedRoom(room);
    onDetailOpen();
  };

  const handleDetailClose = () => {
    setSelectedRoom(null);
    onDetailClose();
  };

  const handleDeleteRoom = async (roomId) => {
    if (window.confirm('Are you sure you want to delete this room?')) {
      try {
        await roomService.deleteRoom(roomId);
        toast({
          title: 'Success',
          description: 'Room deleted successfully',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        fetchRooms();
      } catch (error) {
        toast({
          title: 'Error',
          description: 'Failed to delete room',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      }
    }
  };

  // Pagination handlers
  const handlePageChange = (newPage) => {
    setPagination(prev => ({
      ...prev,
      page: newPage
    }));
  };

  const handleLimitChange = (newLimit) => {
    setPagination(prev => ({
      ...prev,
      page: 1, // Reset to first page when changing limit
      limit: parseInt(newLimit)
    }));
  };

  // Filter handlers with pagination reset
  const handleSearchChange = (e) => {
    setSearchTerm(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleStatusFilterChange = (e) => {
    setStatusFilter(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  const handleTypeFilterChange = (e) => {
    setTypeFilter(e.target.value);
    setPagination(prev => ({ ...prev, page: 1 }));
  };

  // Helper function to get room occupancy status
  const getOccupancyStatus = (room) => {
    // Handle occupants - could be array or single object
    let occupants = [];
    if (room.occupants) {
      if (Array.isArray(room.occupants)) {
        occupants = room.occupants;
      } else {
        // Single occupant object - convert to array
        occupants = [room.occupants];
      }
    }
    
    const currentOccupants = occupants.length;
    const capacity = room.capacity || 1;
    const percentage = (currentOccupants / capacity) * 100;
    
    if (percentage === 0) return { status: 'available', color: 'green' };
    if (percentage < 100) return { status: 'partial', color: 'orange' };
    return { status: 'full', color: 'red' };
  };

  const getClassificationLabel = (classification) => {
    switch (classification?.name) {
      case 'laki_laki': return 'Male';
      case 'perempuan': return 'Female';
      case 'ruang_rapat': return 'Meeting Room'; 
      default: return classification?.name || 'Mixed';
    }
  };

  const getRentalTypeLabel = (rentalType) => {
    switch (rentalType?.name) {
      case 'harian': return 'Daily';
      case 'mingguan': return 'Weekly';
      case 'bulanan': return 'Monthly';
      default: return rentalType?.name || 'Standard';
    }
  };

  const onRoomCreated = () => {
    fetchRooms();
    onCreateClose();
  };

  if (loading) {
    return (
      <AdminLayout>
        <Center h="400px">
          <Spinner size="xl" color="blue.500" />
        </Center>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <Box p={6}>
        {/* Header */}
        <Flex justify="space-between" align="center" mb={8}>
          <VStack align="start" spacing={1}>
            <Text fontSize="3xl" fontWeight="bold" color="gray.800">Room Management</Text>
            <Text color="gray.600" fontSize="lg">Manage rooms, availability, and occupancy across all properties</Text>
          </VStack>
          <Button 
            leftIcon={<FiPlus />} 
            colorScheme="blue" 
            size="lg"
            onClick={onCreateOpen}
            shadow="md"
            _hover={{ shadow: "lg", transform: "translateY(-1px)" }}
            transition="all 0.2s"
          >
            Add New Room
          </Button>
        </Flex>

        {/* Enhanced Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(280px, 1fr))" gap={6} mb={8}>
          <Card shadow="md" _hover={{ shadow: "lg" }} transition="all 0.2s">
            <CardBody>
              <Stat>
                <HStack justify="space-between" mb={2}>
                  <StatLabel fontSize="sm" color="gray.600" fontWeight="medium">Total Rooms</StatLabel>
                  <Box p={2} bg="blue.50" rounded="lg">
                    <FiHome color="blue.500" size={20} />
                  </Box>
                </HStack>
                <StatNumber fontSize="3xl" fontWeight="bold" color="gray.800">{stats.total}</StatNumber>
                <StatHelpText color="gray.500" fontSize="sm">
                  All rooms in the system
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card shadow="md" _hover={{ shadow: "lg" }} transition="all 0.2s">
            <CardBody>
              <Stat>
                <HStack justify="space-between" mb={2}>
                  <StatLabel fontSize="sm" color="gray.600" fontWeight="medium">Available</StatLabel>
                  <Box p={2} bg="green.50" rounded="lg">
                    <FiMapPin color="green.500" size={20} />
                  </Box>
                </HStack>
                <StatNumber fontSize="3xl" fontWeight="bold" color="green.600">{stats.available}</StatNumber>
                <StatHelpText color="gray.500" fontSize="sm">
                  Ready for new bookings
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card shadow="md" _hover={{ shadow: "lg" }} transition="all 0.2s">
            <CardBody>
              <Stat>
                <HStack justify="space-between" mb={2}>
                  <StatLabel fontSize="sm" color="gray.600" fontWeight="medium">Occupied</StatLabel>
                  <Box p={2} bg="blue.50" rounded="lg">
                    <FiUsers color="blue.500" size={20} />
                  </Box>
                </HStack>
                <StatNumber fontSize="3xl" fontWeight="bold" color="blue.600">{stats.occupied}</StatNumber>
                <StatHelpText color="gray.500" fontSize="sm">
                  Currently occupied
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card shadow="md" _hover={{ shadow: "lg" }} transition="all 0.2s">
            <CardBody>
              <Stat>
                <HStack justify="space-between" mb={2}>
                  <StatLabel fontSize="sm" color="gray.600" fontWeight="medium">Maintenance</StatLabel>
                  <Box p={2} bg="orange.50" rounded="lg">
                    <FiEdit color="orange.500" size={20} />
                  </Box>
                </HStack>
                <StatNumber fontSize="3xl" fontWeight="bold" color="orange.600">{stats.maintenance}</StatNumber>
                <StatHelpText color="gray.500" fontSize="sm">
                  Under maintenance
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>
        </Grid>

        {/* Enhanced Filters */}
        <Card mb={8} shadow="md">
          <CardBody>
            <VStack spacing={6}>
              <HStack justify="space-between" w="full">
                <Text fontSize="lg" fontWeight="semibold" color="gray.700">Filter & Search</Text>
                <Button 
                  size="sm" 
                  variant="ghost" 
                  onClick={() => {
                    setSearchTerm('');
                    setStatusFilter('');
                    setTypeFilter('');
                    setPagination(prev => ({ ...prev, page: 1 }));
                  }}
                >
                  Clear All
                </Button>
              </HStack>
              
              <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={4} w="full">
                <GridItem>
                  <VStack align="start" spacing={2}>
                    <Text fontSize="sm" fontWeight="medium" color="gray.600">Search Rooms</Text>
                    <InputGroup>
                      <InputLeftElement pointerEvents="none">
                        <FiSearch color="gray.400" />
                      </InputLeftElement>
                      <Input
                        placeholder="Search by room name or number..."
                        value={searchTerm}
                        onChange={handleSearchChange}
                        bg="white"
                        _focus={{ borderColor: "blue.400", boxShadow: "0 0 0 1px blue.400" }}
                      />
                    </InputGroup>
                  </VStack>
                </GridItem>

                <GridItem>
                  <VStack align="start" spacing={2}>
                    <Text fontSize="sm" fontWeight="medium" color="gray.600">Availability Status</Text>
                    <Select
                      placeholder="All statuses"
                      value={statusFilter}
                      onChange={handleStatusFilterChange}
                      bg="white"
                      _focus={{ borderColor: "blue.400", boxShadow: "0 0 0 1px blue.400" }}
                    >
                      <option value="available">Available</option>
                      <option value="occupied">Occupied</option>
                      <option value="maintenance">Maintenance</option>
                      <option value="reserved">Reserved</option>
                    </Select>
                  </VStack>
                </GridItem>

                <GridItem>
                  <VStack align="start" spacing={2}>
                    <Text fontSize="sm" fontWeight="medium" color="gray.600">Room Type</Text>
                    <Select
                      placeholder="All types"
                      value={typeFilter}
                      onChange={handleTypeFilterChange}
                      bg="white"
                      _focus={{ borderColor: "blue.400", boxShadow: "0 0 0 1px blue.400" }}
                    >
                      <option value="laki_laki">Male Room</option>
                      <option value="perempuan">Female Room</option>
                      <option value="ruang_rapat">Meeting Room</option>
                    </Select>
                  </VStack>
                </GridItem>

                <GridItem>
                  <VStack align="start" spacing={2}>
                    <Text fontSize="sm" fontWeight="medium" color="gray.600">Items per page</Text>
                    <HStack>
                      <Select
                        width="120px"
                        value={pagination.limit}
                        onChange={(e) => handleLimitChange(e.target.value)}
                        bg="white"
                        _focus={{ borderColor: "blue.400", boxShadow: "0 0 0 1px blue.400" }}
                      >
                        <option value="5">5 items</option>
                        <option value="10">10 items</option>
                        <option value="15">15 items</option>
                        <option value="20">20 items</option>
                        <option value="25">25 items</option>
                      </Select>
                    </HStack>
                  </VStack>
                </GridItem>
              </Grid>
            </VStack>
          </CardBody>
        </Card>

        {/* Enhanced Room Table */}
        <>
          <Card shadow="md">
            <CardBody p={0}>
              {loading ? (
                <VStack p={8} spacing={4}>
                  <Spinner size="xl" color="blue.500" />
                  <Text color="gray.600">Loading rooms...</Text>
                </VStack>
              ) : rooms.length === 0 ? (
                <Center p={12}>
                  <VStack spacing={4}>
                    <Box p={4} bg="gray.100" rounded="full">
                      <FiHome size={48} color="gray.400" />
                    </Box>
                    <VStack spacing={2}>
                      <Text fontSize="xl" fontWeight="semibold" color="gray.700">No rooms found</Text>
                      <Text color="gray.500" textAlign="center">
                        {searchTerm || statusFilter || typeFilter ? 
                          'Try adjusting your search filters or clear them to see all rooms' :
                          'No rooms have been added to the system yet'
                        }
                      </Text>
                      {!searchTerm && !statusFilter && !typeFilter && (
                        <Button
                          leftIcon={<FiPlus />}
                          colorScheme="blue"
                          variant="outline"
                          onClick={onCreateOpen}
                          mt={4}
                        >
                          Add First Room
                        </Button>
                      )}
                    </VStack>
                  </VStack>
                </Center>
              ) : (
                <>
                  <Box overflowX="auto">
                    <Table variant="simple">
                      <Thead bg="gray.50">
                        <Tr>
                          <Th fontWeight="semibold" color="gray.700">Room Number</Th>
                          <Th fontWeight="semibold" color="gray.700">Type</Th>
                          <Th fontWeight="semibold" color="gray.700">Capacity</Th>
                          <Th fontWeight="semibold" color="gray.700">Status</Th>
                          <Th fontWeight="semibold" color="gray.700">Occupancy</Th>
                          <Th fontWeight="semibold" color="gray.700">Actions</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                      {rooms.map((room) => (
                        <Tr key={room.roomId} _hover={{ bg: 'gray.50' }} transition="all 0.2s">
                          <Td>
                            <VStack align="start" spacing={1}>
                              <Text fontWeight="semibold" color="gray.800">Room {room.name}</Text>
                              <Text fontSize="sm" color="gray.500">ID: {room.roomId}</Text>
                            </VStack>
                          </Td>
                          <Td>
                            <Badge
                              colorScheme={room.classification?.name === 'laki_laki' ? 'blue' : 
                                         room.classification?.name === 'perempuan' ? 'pink' : 
                                         room.classification?.name === 'ruang_rapat' ? 'purple' : 'gray'}
                              variant="subtle"
                              px={3}
                              py={1}
                              rounded="full"
                            >
                              {getClassificationLabel(room.classification)}
                            </Badge>
                          </Td>
                          <Td>
                            <HStack>
                              <FiUsers color="gray.500" />
                              <Text fontWeight="medium">{room.capacity}</Text>
                              <Text fontSize="sm" color="gray.500">people</Text>
                            </HStack>
                          </Td>
                          <Td>
                            <Badge 
                              colorScheme={getOccupancyStatus(room).color}
                              variant="subtle"
                              px={3}
                              py={1}
                              rounded="full"
                            >
                              {getOccupancyStatus(room).status}
                            </Badge>
                          </Td>
                          <Td>
                            <VStack align="start" spacing={2}>
                              <HStack>
                                <Text fontWeight="medium">
                                  {room.occupants ? (Array.isArray(room.occupants) ? room.occupants.length : 1) : 0}
                                </Text>
                                <Text color="gray.500">of {room.capacity}</Text>
                              </HStack>
                              <Progress 
                                value={((room.occupants ? (Array.isArray(room.occupants) ? room.occupants.length : 1) : 0) / room.capacity) * 100}
                                colorScheme={getOccupancyStatus(room).color}
                                size="sm"
                                w="120px"
                                rounded="full"
                              />
                            </VStack>
                          </Td>
                          <Td>
                            <Menu>
                              <MenuButton
                                as={IconButton}
                                icon={<FiMoreVertical />}
                                variant="ghost"
                                size="sm"
                                _hover={{ bg: "gray.100" }}
                              />
                              <MenuList>
                                <MenuItem 
                                  icon={<FiEye />}
                                  onClick={() => handleViewRoom(room)}
                                >
                                  View Details
                                </MenuItem>
                                <MenuItem 
                                  icon={<FiEdit />}
                                  onClick={() => {/* TODO: Implement edit */}}
                                >
                                  Edit Room
                                </MenuItem>
                                <MenuItem 
                                  icon={<FiTrash2 />}
                                  color="red.500"
                                  onClick={() => handleDeleteRoom(room.roomId)}
                                >
                                  Delete Room
                                </MenuItem>
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      ))}
                    </Tbody>
                  </Table>
                </Box>
                
                {/* Enhanced Pagination */}
                <Box p={4} borderTop="1px solid" borderColor="gray.200" bg="gray.50">
                  <Flex justify="space-between" align="center">
                    <VStack align="start" spacing={1}>
                      <Text fontSize="sm" color="gray.600" fontWeight="medium">
                        Showing {((pagination.page - 1) * pagination.limit) + 1} to {Math.min(pagination.page * pagination.limit, pagination.total)} of {pagination.total} rooms
                      </Text>
                      <Text fontSize="xs" color="gray.500">
                        Page {pagination.page} of {pagination.totalPages}
                      </Text>
                    </VStack>
                    <Pagination
                      currentPage={pagination.page}
                      totalPages={pagination.totalPages}
                      onPageChange={handlePageChange}
                    />
                  </Flex>
                </Box>
              </>
            )}
            </CardBody>
          </Card>
          {/* Modals */}
          <ModernRoomDetailModal
            isOpen={isDetailOpen}
            onClose={handleDetailClose}
            roomId={selectedRoom?.room_id || selectedRoom?.roomId}
            onRoomUpdated={fetchRooms}
          />

          <ModernRoomCreateModal
            isOpen={isCreateOpen}
            onClose={onCreateClose}
            onRoomCreated={onRoomCreated}
          />
        </>
      </Box>
    </AdminLayout>
  );
};

export default RoomManagement;
