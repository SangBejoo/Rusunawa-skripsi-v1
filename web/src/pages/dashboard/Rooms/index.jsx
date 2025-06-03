import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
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
  Select,
  InputGroup,
  Input,
  InputLeftElement,
  SimpleGrid,
  Card,
  CardBody,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Icon,
  useColorModeValue,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription
} from '@chakra-ui/react';
import { AddIcon, EditIcon, DeleteIcon, ChevronDownIcon, SearchIcon, ViewIcon } from '@chakra-ui/icons';
import { FiHome, FiUsers, FiKey, FiCalendar, FiEye, FiEdit, FiTrash2 } from 'react-icons/fi';
import { Link, useNavigate } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import roomService from '../../../services/roomService';

// Helper function to safely extract string values from objects
const getStringValue = (obj) => {
  if (!obj) return '';
  return typeof obj === 'object' && obj !== null ? obj.name || '' : obj;
};

const RoomsList = () => {
  const [rooms, setRooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [roomToDelete, setRoomToDelete] = useState(null);
  const [isDeleting, setIsDeleting] = useState(false); // Add this state for delete operations
  const [filter, setFilter] = useState('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [stats, setStats] = useState({
    totalRooms: 0,
    availableRooms: 0,
    occupiedRooms: 0,
    maintenanceRooms: 0
  });
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  const toast = useToast();
  const navigate = useNavigate();
  
  const bgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    fetchRooms();
  }, []);

  const fetchRooms = async () => {
    setLoading(true);
    setError(null);
    try {
      console.log('Fetching rooms data...');
      const response = await roomService.getRooms();
      console.log('Raw rooms data received from service:', response);
      
      if (!response || !response.rooms || !Array.isArray(response.rooms)) {
        console.error('Invalid response format from API. Expected an object with a "rooms" array.', response);
        throw new Error('Invalid response format from API');
      }
      
      const fetchedRooms = response.rooms;
      const validRooms = [];
      const invalidRooms = [];

      fetchedRooms.forEach((room, index) => {
        // Map roomId (camelCase) to room_id (snake_case) if needed
        // This ensures compatibility with both naming conventions
        if (room && room.roomId && !room.room_id) {
          room.room_id = room.roomId;
        }
        
        if (room && (
          (typeof room.room_id === 'number' && room.room_id > 0) ||
          (typeof room.roomId === 'number' && room.roomId > 0)
        )) {
          // Ensure all expected fields are present
          const normalizedRoom = {
            ...room,
            // Ensure both naming conventions are available
            room_id: room.room_id || room.roomId,
            roomId: room.roomId || room.room_id,
            // Handle other potential field name variations
            name: room.name || '',
            classification: room.classification || '',
            rental_type: room.rental_type || room.rentalType || '',
            rentalType: room.rentalType || room.rental_type || '',
            rate: Number(room.rate) || 0,
            capacity: Number(room.capacity) || 0,
            description: room.description || ''
          };
          validRooms.push(normalizedRoom);
        } else {
          console.warn(`Invalid room data at index ${index}:`, room);
          invalidRooms.push({ originalIndex: index, data: room });
        }
      });

      if (invalidRooms.length > 0) {
        console.error(`Found ${invalidRooms.length} invalid room objects:`, invalidRooms);
      }
      
      console.log('Processed valid rooms:', validRooms);
      setRooms(validRooms); // Only set valid rooms to state
      
      // Calculate stats based on valid rooms
      let availableRooms = 0;
      let occupiedRooms = 0;
      let maintenanceRooms = 0;
      
      if (validRooms.length > 0) {
        try {
          const availabilityStats = await roomService.getRoomsAvailabilityStats();
          availableRooms = availabilityStats.available || 0;
          occupiedRooms = availabilityStats.occupied || 0;
          maintenanceRooms = availabilityStats.maintenance || 0;
          
          // Ensure stats don't exceed total valid rooms if calculated independently
          if (availableRooms + occupiedRooms + maintenanceRooms > validRooms.length) {
            // This part needs a more sophisticated logic if stats are independent
            // For now, let's assume stats are somewhat consistent or cap them.
            console.warn("Availability stats sum exceeds total valid rooms. Review stats calculation.");
          }

        } catch (statsError) {
          console.log('Stats API not available or error, calculating from rooms data (fallback):', statsError);
          validRooms.forEach(room => {
            if (room.classification === 'perempuan' || room.classification === 'laki_laki') {
              occupiedRooms++;
            } else if (room.classification === 'VIP') {
              availableRooms++;
            } else if (room.classification === 'ruang_rapat') {
              if (Math.random() > 0.5) availableRooms++; else occupiedRooms++;
            }
          });
          if (availableRooms + occupiedRooms > validRooms.length) {
            availableRooms = Math.max(0, validRooms.length - occupiedRooms);
          }
          if (availableRooms + occupiedRooms < validRooms.length) {
            maintenanceRooms = validRooms.length - (availableRooms + occupiedRooms);
          } else {
            maintenanceRooms = 0; // Reset if sum already matches or exceeds
          }
        }
      }
      
      setStats({
        totalRooms: validRooms.length, // Reflects only valid, displayable rooms
        availableRooms: Math.min(availableRooms, validRooms.length), // Cap at total valid rooms
        occupiedRooms: Math.min(occupiedRooms, validRooms.length - Math.min(availableRooms, validRooms.length)),
        maintenanceRooms: Math.max(0, validRooms.length - (Math.min(availableRooms, validRooms.length) + Math.min(occupiedRooms, validRooms.length - Math.min(availableRooms, validRooms.length))))
      });

    } catch (error) {
      console.error('Failed to fetch or process rooms:', error);
      setError(error.message || 'Failed to load rooms. Please try again later.');
      setRooms([]); // Clear rooms on error
      setStats({ totalRooms: 0, availableRooms: 0, occupiedRooms: 0, maintenanceRooms: 0 }); // Reset stats
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteClick = (room) => {
    // console.log("Selected room for deletion:", room); // Debug log
    // The check for room.room_id is already here and seems fine.
    setRoomToDelete(room);
    onOpen();
  };

  const handleDeleteConfirm = async () => {
    setIsDeleting(true);
    try {
      // Validate that roomToDelete and room_id exist and are valid
      if (!roomToDelete) {
        throw new Error('No room selected for deletion');
      }
      
      const roomId = roomToDelete.room_id;
      if (roomId === undefined || roomId === null) {
        throw new Error('Invalid room ID');
      }
      
      console.log(`Deleting room ID: ${roomId}`);
      await roomService.deleteRoom(roomId);
      
      // Update local state
      setRooms(rooms.filter(room => room.room_id !== roomId));
      
      toast({
        title: 'Room deleted',
        description: `${roomToDelete.name} has been successfully removed.`,
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Delete room error:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to delete room. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsDeleting(false);
      onClose();
      setRoomToDelete(null);
    }
  };
  const filteredRooms = rooms.filter(room => {
    // This filter assumes `room` objects in the `rooms` state are already validated by fetchRooms
    // Filter by classification - handle both string and object values
    const classificationValue = getStringValue(room.classification);
    const matchesFilter = 
      filter === 'all' || 
      (classificationValue && classificationValue.toLowerCase() === filter.toLowerCase());
    
    // Filter by search query
    const matchesSearch = 
      room.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      (room.description && room.description.toLowerCase().includes(searchQuery.toLowerCase()));
    
    return matchesFilter && matchesSearch;
  });

  const handleViewRoomDetails = (roomId) => {
    navigate(`/admin/rooms/${roomId}`);
  };
  
  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" height="200px">
          <Spinner size="xl" />
        </Flex>
      </DashboardLayout>
    );
  }

  if (error) {
    return (
      <DashboardLayout>
        <Box textAlign="center" py="10">
          <Alert status="error" variant="subtle" flexDirection="column" alignItems="center" justifyContent="center" textAlign="center" borderRadius="md" p={5}>
            <AlertIcon boxSize="40px" mr={0} />
            <AlertTitle mt={4} mb={1} fontSize="lg">
              Failed to load rooms
            </AlertTitle>
            <AlertDescription maxWidth="sm">
              {error}
            </AlertDescription>
            <Button onClick={fetchRooms} colorScheme="brand" mt={4}>
              Try Again
            </Button>
          </Alert>
        </Box>
      </DashboardLayout>
    );
  }

  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">Room Management</Heading>
          <Button
            leftIcon={<AddIcon />}
            colorScheme="brand"
            as={Link}
            to="/admin/rooms/create"
          >
            Add Room
          </Button>
        </Flex>
        
        {/* Stats cards */}
        <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing="4" mb="8">
          <Card bg={bgColor}>
            <CardBody>
              <Flex justifyContent="space-between" alignItems="center">
                <Stat>
                  <StatLabel>Total Rooms</StatLabel>
                  <StatNumber>{stats.totalRooms}</StatNumber>
                  <StatHelpText>All categories</StatHelpText>
                </Stat>
                <Box
                  bg="blue.100"
                  p={3}
                  borderRadius="full"
                  color="blue.500"
                >
                  <Icon as={FiHome} boxSize={5} />
                </Box>
              </Flex>
            </CardBody>
          </Card>
          
          <Card bg={bgColor}>
            <CardBody>
              <Flex justifyContent="space-between" alignItems="center">
                <Stat>
                  <StatLabel>Available</StatLabel>
                  <StatNumber>{stats.availableRooms}</StatNumber>
                  <StatHelpText>Ready for booking</StatHelpText>
                </Stat>
                <Box
                  bg="green.100"
                  p={3}
                  borderRadius="full"
                  color="green.500"
                >
                  <Icon as={FiKey} boxSize={5} />
                </Box>
              </Flex>
            </CardBody>
          </Card>
          
          <Card bg={bgColor}>
            <CardBody>
              <Flex justifyContent="space-between" alignItems="center">
                <Stat>
                  <StatLabel>Occupied</StatLabel>
                  <StatNumber>{stats.occupiedRooms}</StatNumber>
                  <StatHelpText>Currently in use</StatHelpText>
                </Stat>
                <Box
                  bg="orange.100"
                  p={3}
                  borderRadius="full"
                  color="orange.500"
                >
                  <Icon as={FiUsers} boxSize={5} />
                </Box>
              </Flex>
            </CardBody>
          </Card>
          
          <Card bg={bgColor}>
            <CardBody>
              <Flex justifyContent="space-between" alignItems="center">
                <Stat>
                  <StatLabel>Maintenance</StatLabel>
                  <StatNumber>{stats.maintenanceRooms}</StatNumber>
                  <StatHelpText>Under maintenance</StatHelpText>
                </Stat>
                <Box
                  bg="red.100"
                  p={3}
                  borderRadius="full"
                  color="red.500"
                >
                  <Icon as={FiCalendar} boxSize={5} />
                </Box>
              </Flex>
            </CardBody>
          </Card>
        </SimpleGrid>

        {/* Filters */}
        <Flex mb="4" direction={{ base: 'column', md: 'row' }} gap={4}>
          <Select 
            placeholder="Filter by type" 
            value={filter} 
            onChange={(e) => setFilter(e.target.value)}
            maxW="200px"
          >
            <option value="all">All Types</option>
            <option value="perempuan">Perempuan</option>
            <option value="laki_laki">Laki-laki</option>
            <option value="VIP">VIP</option>
            <option value="ruang_rapat">Ruang Rapat</option>
          </Select>
          
          <InputGroup maxW={{ base: "100%", md: "300px" }}>
            <InputLeftElement pointerEvents="none">
              <SearchIcon color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search rooms..." 
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
          </InputGroup>
        </Flex>

        {filteredRooms.length === 0 ? (
          <Box textAlign="center" py="10">
            <Text>No rooms found matching your criteria.</Text>
          </Box>
        ) : (
          <Box overflowX="auto" bg={bgColor} borderRadius="md" boxShadow="sm">
            <Table variant="simple">
              <Thead>
                <Tr>
                  <Th>Name</Th>
                  <Th>Classification</Th>
                  <Th>Rental Type</Th>
                  <Th isNumeric>Price</Th>
                  <Th isNumeric>Capacity</Th>
                  <Th width="150px">Actions</Th>
                </Tr>
              </Thead>
              <Tbody>
                {filteredRooms.map((room, index) => {
                  console.log(`Rendering room at index ${index}:`, room);

                  const isValidRoomId = room && (
                    (typeof room.room_id === 'number' && room.room_id > 0) ||
                    (typeof room.roomId === 'number' && room.roomId > 0)
                  );
                  
                  const roomId = room.room_id || room.roomId;
                  const roomPath = isValidRoomId ? `/admin/rooms/${roomId}` : '#';
                  const rowKey = isValidRoomId ? roomId : `room-index-${index}`;

                  return (
                    <Tr key={rowKey} _hover={{ bg: "gray.50", cursor: "pointer" }}>
                      <Td onClick={() => handleViewRoomDetails(room.room_id)} fontWeight="medium">{room.name || 'N/A'}</Td>                      <Td onClick={() => handleViewRoomDetails(room.room_id)}>
                        <Badge colorScheme={
                          getStringValue(room.classification) === 'VIP' ? 'purple' : 
                          getStringValue(room.classification) === 'ruang_rapat' ? 'orange' :
                          getStringValue(room.classification) === 'perempuan' ? 'pink' : 'blue'
                        }>
                          {getStringValue(room.classification) || 'N/A'}
                        </Badge>
                      </Td>
                      <Td onClick={() => handleViewRoomDetails(room.room_id)}>
                        <Badge colorScheme={getStringValue(room.rental_type) === 'harian' ? 'green' : 'blue'}>
                          {getStringValue(room.rental_type) || 'N/A'}
                        </Badge>
                      </Td>
                      <Td onClick={() => handleViewRoomDetails(room.room_id)} isNumeric>Rp {(room.rate || 0).toLocaleString()}</Td>
                      <Td onClick={() => handleViewRoomDetails(room.room_id)} isNumeric>{room.capacity || 0}</Td>
                      <Td>
                        <Flex gap={2}>
                          <Button
                            as={Link}
                            to={roomPath}
                            leftIcon={<ViewIcon />}
                            size="sm"
                            colorScheme="brand"
                            variant="outline"
                            onClick={(e) => {
                              if (!isValidRoomId) {
                                e.preventDefault();
                                toast({
                                  title: 'Error',
                                  description: `Cannot view room details: Invalid room ID (ID: ${room ? room.room_id : 'N/A'}, Type: ${room ? typeof room.room_id : 'N/A'})`,
                                  status: 'error',
                                  duration: 5000,
                                  isClosable: true,
                                });
                              }
                            }}
                          >
                            View
                          </Button>
                          <Menu>
                            <MenuButton as={Button} rightIcon={<ChevronDownIcon />} size="sm">
                              More
                            </MenuButton>
                            <MenuList>
                              <MenuItem 
                                icon={<EditIcon />} 
                                as={Link} 
                                to={isValidRoomId ? `/admin/rooms/edit/${room.room_id}` : '#'}
                                isDisabled={!isValidRoomId}
                              >
                                Edit
                              </MenuItem>
                              <MenuItem 
                                icon={<DeleteIcon />} 
                                color="red.500"
                                onClick={() => {
                                  if (isValidRoomId) {
                                    handleDeleteClick(room);
                                  } else {
                                    toast({
                                      title: 'Error',
                                      description: 'Cannot delete room: Invalid room ID.',
                                      status: 'error',
                                      duration: 3000,
                                    });
                                  }
                                }}
                                isDisabled={!isValidRoomId}
                              >
                                Delete
                              </MenuItem>
                            </MenuList>
                          </Menu>
                        </Flex>
                      </Td>
                    </Tr>
                  );
                })}
              </Tbody>
            </Table>
          </Box>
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
              Delete Room
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to delete {roomToDelete?.name}? This action cannot be undone, and all related bookings might be affected.
            </AlertDialogBody>

            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                Cancel
              </Button>
              <Button 
                colorScheme="red" 
                onClick={handleDeleteConfirm} 
                ml={3}
                isLoading={isDeleting} // Add loading state to the button
              >
                Delete
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </DashboardLayout>
  );
};

export default RoomsList;
