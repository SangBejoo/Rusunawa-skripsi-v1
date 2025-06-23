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
  FiDollarSign,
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
  const [genderFilter, setGenderFilter] = useState('');
  const [selectedRoom, setSelectedRoom] = useState(null);
  const [stats, setStats] = useState({
    total: 0,
    available: 0,
    occupied: 0,
    maintenance: 0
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
    // Removed fetchRoomStats
  }, []);

  // Compute stats from rooms (updated logic: occupied = full, available = not full)
  const computeRoomStats = (rooms) => {
    const now = new Date();
    let total = rooms.length;
    let available = 0;
    let occupied = 0;
    let maintenance = 0; // If you have a maintenance flag, update this logic

    rooms.forEach(room => {
      const capacity = room.capacity || 1;
      // Only count approved and currently staying occupants
      const approvedOccupants = (room.occupants || []).filter(occ => occ.status === 'approved' && (!occ.checkOut || new Date(occ.checkOut) > now));
      if (approvedOccupants.length >= capacity) {
        occupied++;
      } else {
        available++;
      }
    });
    return { total, available, occupied, maintenance };
  };

  const fetchRooms = async () => {
    try {
      setLoading(true);
      const response = await roomService.getRooms();
      const roomList = response.rooms || [];
      setRooms(roomList);
      setStats(computeRoomStats(roomList));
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

  const filteredRooms = rooms.filter(room => {
    const matchesSearch = room.name?.toLowerCase().includes(searchTerm.toLowerCase()) ||
                         room.roomId?.toString().includes(searchTerm);
    const matchesType = !typeFilter || room.classification?.name === typeFilter;
    const matchesGender = !genderFilter || room.classification?.name.includes(genderFilter);
    
    return matchesSearch && matchesType && matchesGender;
  });

  const getOccupancyStatus = (room) => {
    const currentOccupants = room.occupants?.length || 0;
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
        <Flex justify="space-between" align="center" mb={6}>
          <VStack align="start" spacing={1}>
            <Text fontSize="2xl" fontWeight="bold">Room Management</Text>
            <Text color="gray.600">Manage rooms, availability, and occupancy</Text>
          </VStack>
          <Button 
            leftIcon={<FiPlus />} 
            colorScheme="blue" 
            onClick={onCreateOpen}
          >
            Add New Room
          </Button>
        </Flex>

        {/* Stats Cards */}
        <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={6} mb={6}>
          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Total Rooms</StatLabel>
                <StatNumber>{stats.total}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiHome />
                    <Text>All rooms in system</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Available</StatLabel>
                <StatNumber color="green.500">{stats.available}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiMapPin />
                    <Text>Ready for booking</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Occupied</StatLabel>
                <StatNumber color="blue.500">{stats.occupied}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiUsers />
                    <Text>Currently rented</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>

          <Card>
            <CardBody>
              <Stat>
                <StatLabel>Maintenance</StatLabel>
                <StatNumber color="orange.500">{stats.maintenance}</StatNumber>
                <StatHelpText>
                  <HStack>
                    <FiEdit />
                    <Text>Under maintenance</Text>
                  </HStack>
                </StatHelpText>
              </Stat>
            </CardBody>
          </Card>
        </Grid>

        {/* Filters */}
        <Card mb={6}>
          <CardBody>
            <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
              <GridItem>
                <InputGroup>
                  <InputLeftElement pointerEvents="none">
                    <FiSearch color="gray.300" />
                  </InputLeftElement>
                  <Input
                    placeholder="Search by room number or floor..."
                    value={searchTerm}
                    onChange={(e) => setSearchTerm(e.target.value)}
                  />
                </InputGroup>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by status"
                  value={statusFilter}
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <option value="available">Available</option>
                  <option value="occupied">Occupied</option>
                  <option value="maintenance">Maintenance</option>
                  <option value="reserved">Reserved</option>
                </Select>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by type"
                  value={typeFilter}
                  onChange={(e) => setTypeFilter(e.target.value)}
                >
                  <option value="single">Single Room</option>
                  <option value="double">Double Room</option>
                  <option value="shared">Shared Room</option>
                  <option value="meeting">Meeting Room</option>
                </Select>
              </GridItem>

              <GridItem>
                <Select
                  placeholder="Filter by gender"
                  value={genderFilter}
                  onChange={(e) => setGenderFilter(e.target.value)}
                >
                  <option value="male">Male</option>
                  <option value="female">Female</option>
                  <option value="mixed">Mixed</option>
                </Select>
              </GridItem>
            </Grid>
          </CardBody>
        </Card>

        {/* Room Table */}
        <Card>
          <CardBody p={0}>
            {filteredRooms.length === 0 ? (
              <Center p={8}>
                <VStack>
                  <FiHome size={48} color="gray.300" />
                  <Text fontSize="lg" color="gray.500">No rooms found</Text>
                  <Text color="gray.400">Try adjusting your search filters</Text>
                </VStack>
              </Center>
            ) : (
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead bg="gray.50">
                    <Tr>
                      <Th>Room Number</Th>
                      <Th>Floor</Th>
                      <Th>Type</Th>
                      <Th>Gender</Th>
                      <Th>Capacity</Th>
                      <Th>Status</Th>
                      <Th>Current Occupants</Th>
                      <Th>Monthly Rate</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredRooms.map((room) => (
                      <Tr key={room.roomId} _hover={{ bg: 'gray.50' }}>
                        <Td fontWeight="medium">Room {room.name}</Td>
                        <Td>{Math.floor(room.roomId / 100) || 1}</Td>
                        <Td>{getRentalTypeLabel(room.rentalType)}</Td>
                        <Td>
                          <Badge
                            colorScheme={room.classification?.name === 'laki_laki' ? 'blue' : 
                                       room.classification?.name === 'perempuan' ? 'pink' : 'purple'}
                          >
                            {getClassificationLabel(room.classification)}
                          </Badge>
                        </Td>
                        <Td>{room.capacity}</Td>
                        <Td>
                          <Badge colorScheme={getOccupancyStatus(room).color}>
                            {getOccupancyStatus(room).status}
                          </Badge>
                        </Td>
                        <Td>
                          <VStack spacing={2}>
                            <HStack>
                              <FiUsers />
                              <Text>{room.occupants?.length || 0}/{room.capacity}</Text>
                            </HStack>
                            <Progress 
                              value={(room.occupants?.length || 0) / room.capacity * 100}
                              colorScheme={getOccupancyStatus(room).color}
                              size="sm"
                              w="100px"
                              hasStripe
                              isAnimated
                              bg="gray.100"
                            />
                          </VStack>
                        </Td>
                        <Td>
                          <HStack>
                            <FiDollarSign />
                            <Text>Rp {room.rate?.toLocaleString() || 'N/A'}</Text>
                          </HStack>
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
                                onClick={() => handleDeleteRoom(room.id)}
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
            )}
          </CardBody>
        </Card>        {/* Modals */}        <ModernRoomDetailModal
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
      </Box>
    </AdminLayout>
  );
};

export default RoomManagement;
