import React, { useState, useEffect } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import {
  Box, 
  Button, 
  Flex, 
  Grid, 
  GridItem, 
  Heading, 
  Text,
  Spinner,
  Alert,
  AlertIcon,
  Image,
  Badge, 
  Stack,
  Divider,
  HStack,
  VStack,
  Tabs, 
  TabList, 
  TabPanels, 
  Tab, 
  TabPanel,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  IconButton,
  useToast,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Card,
  CardBody,
  List,
  ListItem,
  ListIcon,
} from '@chakra-ui/react';
import { 
  FiEdit, 
  FiTrash2, 
  FiArrowLeft, 
  FiUsers, 
  FiCalendar, 
  FiDollarSign, 
  FiHome, 
  FiCheckCircle, 
  FiXCircle,
  FiBed,
  FiWifi,
  FiCoffee,
  FiMonitor
} from 'react-icons/fi';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import roomService from '../../services/roomService';
import bookingService from '../../services/bookingService';
import tenantService from '../../services/tenantService';

// Sample room image (replace with actual image handling)
const roomImage = 'https://images.unsplash.com/photo-1522771739844-6a9f6d5f14af';

const RoomDetail = () => {
  const { roomId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [currentOccupants, setCurrentOccupants] = useState([]);
  const [bookingHistory, setBookingHistory] = useState([]);
  const [amenities, setAmenities] = useState([]);
  const [occupancyStats, setOccupancyStats] = useState({
    totalCapacity: 0,
    occupied: 0,
    available: 0,
    occupancyRate: 0
  });
  
  // Modal state for delete confirmation
  const { isOpen, onOpen, onClose } = useDisclosure();
  const [isDeleting, setIsDeleting] = useState(false);

  // Fetch room data
  useEffect(() => {
    const fetchRoomData = async () => {
      setLoading(true);
      try {
        // Fetch room details
        const roomResponse = await roomService.getRoom(roomId);
        setRoom(roomResponse.room);
        
        // Fetch room amenities
        const amenitiesResponse = await roomService.getRoomAmenities(roomId);
        setAmenities(amenitiesResponse.amenities || []);
        
        // Set occupancy statistics
        const totalCapacity = roomResponse.room.capacity || 0;
        const occupantsResponse = await roomService.getRoomOccupants(roomId);
        const currentOccupants = occupantsResponse.occupants || [];
        setCurrentOccupants(currentOccupants);
        
        const occupied = currentOccupants.length;
        const available = totalCapacity - occupied;
        const occupancyRate = totalCapacity > 0 ? (occupied / totalCapacity) * 100 : 0;
        
        setOccupancyStats({
          totalCapacity,
          occupied,
          available,
          occupancyRate: Math.round(occupancyRate)
        });
        
        // Fetch booking history
        const bookingsResponse = await bookingService.getRoomBookingHistory(roomId);
        setBookingHistory(bookingsResponse.bookings || []);
        
        setLoading(false);
      } catch (error) {
        console.error("Error fetching room data:", error);
        toast({
          title: "Error",
          description: "Failed to load room details",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
        setLoading(false);
      }
    };

    fetchRoomData();
  }, [roomId, toast]);

  // Delete room handler
  const handleDeleteRoom = async () => {
    setIsDeleting(true);
    try {
      await roomService.deleteRoom(roomId);
      toast({
        title: "Room deleted",
        description: "The room has been successfully deleted",
        status: "success",
        duration: 3000,
        isClosable: true,
      });
      navigate('/admin/rooms');
    } catch (error) {
      console.error("Error deleting room:", error);
      toast({
        title: "Error",
        description: "Failed to delete room",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsDeleting(false);
      onClose();
    }
  };

  // Loading state
  if (loading) {
    return (
      <AdminLayout>
        <Flex justify="center" align="center" height="50vh">
          <Spinner size="xl" thickness="4px" color="brand.500" />
        </Flex>
      </AdminLayout>
    );
  }

  // Error state if room not found
  if (!room) {
    return (
      <AdminLayout>
        <Alert status="error" mb={4}>
          <AlertIcon />
          Room not found
        </Alert>
        <Button leftIcon={<FiArrowLeft />} onClick={() => navigate('/admin/rooms')}>
          Back to Rooms
        </Button>
      </AdminLayout>
    );
  }

  // Map feature types to icons
  const getFeatureIcon = (featureName) => {
    const iconMap = {
      'AC': FiWifi,
      'WiFi': FiWifi,
      'private_bathroom': FiHome,
      'shared_bathroom': FiHome,
      'single_bed': FiBed,
      'double_bed': FiBed,
      'desk': FiHome,
      'coffee_maker': FiCoffee,
      'TV': FiMonitor,
      'wardrobe': FiHome
    };
    
    return iconMap[featureName] || FiCheckCircle;
  };

  // Get status badge color
  const getStatusColor = (status) => {
    switch (status.toLowerCase()) {
      case 'approved': return 'green';
      case 'completed': return 'blue';
      case 'pending': return 'yellow';
      case 'cancelled': return 'orange';
      case 'rejected': return 'red';
      default: return 'gray';
    }
  };

  return (
    <AdminLayout>
      <Box>
        {/* Header with navigation and actions */}
        <Flex justify="space-between" align="center" mb={5}>
          <Button 
            leftIcon={<FiArrowLeft />} 
            onClick={() => navigate('/admin/rooms')}
            variant="outline"
          >
            Back to Rooms List
          </Button>
          
          <HStack>
            <Button 
              as={Link}
              to={`/admin/rooms/${roomId}/edit`} 
              leftIcon={<FiEdit />}
              colorScheme="blue"
            >
              Edit Room
            </Button>
            <Button 
              leftIcon={<FiTrash2 />}
              colorScheme="red" 
              onClick={onOpen}
            >
              Delete
            </Button>
          </HStack>
        </Flex>

        {/* Main content */}
        <Grid templateColumns={{ base: "1fr", lg: "2fr 1fr" }} gap={6}>
          {/* Left column - Room details and tabs */}
          <GridItem>
            <Box bg="white" borderRadius="lg" p={6} shadow="md" mb={6}>
              <Flex direction={{ base: "column", md: "row" }} justify="space-between" align={{ md: "center" }}>
                <Box>
                  <Heading as="h2" size="lg" mb={2}>{room.name}</Heading>
                  <HStack spacing={4} mb={2}>
                    <Badge colorScheme="purple" fontSize="sm" px={2} py={0.5}>
                      {room.classification?.name || "Standard"}
                    </Badge>
                    <Badge colorScheme="blue" fontSize="sm" px={2} py={0.5}>
                      {room.rentalType?.name || "Monthly"} Rental
                    </Badge>
                  </HStack>
                  <Text color="gray.600">{room.description || "No description available"}</Text>
                </Box>
                
                <Box mt={{ base: 4, md: 0 }}>
                  <Flex align="center">
                    <FiDollarSign size={20} color="#4A5568" />
                    <Text ml={2} fontWeight="bold" fontSize="xl">
                      Rp {room.rate?.toLocaleString() || '0'}
                      <Text as="span" fontSize="sm" color="gray.500">
                        /{room.rentalType?.name === 'harian' ? 'day' : 'month'}
                      </Text>
                    </Text>
                  </Flex>
                </Box>
              </Flex>
            </Box>

            {/* Room image */}
            <Box bg="white" borderRadius="lg" overflow="hidden" shadow="md" mb={6}>
              <Image 
                src={roomImage} 
                alt={room.name} 
                width="100%" 
                height="300px"
                objectFit="cover"
              />
            </Box>

            {/* Tabs for different sections */}
            <Box bg="white" borderRadius="lg" shadow="md">
              <Tabs colorScheme="brand" p={4}>
                <TabList>
                  <Tab><HStack><FiHome /><Text>Details</Text></HStack></Tab>
                  <Tab><HStack><FiUsers /><Text>Occupants</Text></HStack></Tab>
                  <Tab><HStack><FiCalendar /><Text>Booking History</Text></HStack></Tab>
                </TabList>

                <TabPanels>
                  {/* Room Details Tab */}
                  <TabPanel>
                    <Grid templateColumns={{ base: "1fr", md: "1fr 1fr" }} gap={6}>
                      <Box>
                        <Heading as="h3" size="md" mb={4}>Room Information</Heading>
                        <Stack spacing={3}>
                          <Flex justify="space-between">
                            <Text fontWeight="semibold">Room Type:</Text>
                            <Text>{room.classification?.name || "Standard"}</Text>
                          </Flex>
                          <Flex justify="space-between">
                            <Text fontWeight="semibold">Rental Type:</Text>
                            <Text>{room.rentalType?.name || "Monthly"}</Text>
                          </Flex>
                          <Flex justify="space-between">
                            <Text fontWeight="semibold">Capacity:</Text>
                            <Text>{room.capacity} person(s)</Text>
                          </Flex>
                          <Flex justify="space-between">
                            <Text fontWeight="semibold">Rate:</Text>
                            <Text>Rp {room.rate?.toLocaleString() || '0'}</Text>
                          </Flex>
                        </Stack>
                      </Box>
                      
                      <Box>
                        <Heading as="h3" size="md" mb={4}>Amenities</Heading>
                        {amenities.length > 0 ? (
                          <List spacing={2}>
                            {amenities.map((amenity, index) => (
                              <ListItem key={index} display="flex" alignItems="center">
                                <ListIcon as={getFeatureIcon(amenity.name)} color="brand.500" />
                                <Text>{amenity.name.replace(/_/g, ' ')}</Text>
                              </ListItem>
                            ))}
                          </List>
                        ) : (
                          <Text color="gray.500">No amenities listed</Text>
                        )}
                      </Box>
                    </Grid>
                  </TabPanel>

                  {/* Current Occupants Tab */}
                  <TabPanel>
                    <Heading as="h3" size="md" mb={4}>Current Occupants</Heading>
                    {currentOccupants.length > 0 ? (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>Name</Th>
                            <Th>Check In</Th>
                            <Th>Check Out</Th>
                            <Th>Actions</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {currentOccupants.map((occupant) => (
                            <Tr key={occupant.id}>
                              <Td>
                                <Link to={`/admin/tenants/${occupant.tenantId}`}>
                                  <Text color="blue.500">{occupant.name}</Text>
                                </Link>
                              </Td>
                              <Td>{format(new Date(occupant.checkIn), 'MMM d, yyyy')}</Td>
                              <Td>{format(new Date(occupant.checkOut), 'MMM d, yyyy')}</Td>
                              <Td>
                                <Button 
                                  as={Link}
                                  to={`/admin/bookings/${occupant.bookingId}`}
                                  size="sm"
                                  colorScheme="blue"
                                >
                                  View Booking
                                </Button>
                              </Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    ) : (
                      <Alert status="info">
                        <AlertIcon />
                        No current occupants for this room.
                      </Alert>
                    )}
                  </TabPanel>

                  {/* Booking History Tab */}
                  <TabPanel>
                    <Heading as="h3" size="md" mb={4}>Booking History</Heading>
                    {bookingHistory.length > 0 ? (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>Booking ID</Th>
                            <Th>Tenant</Th>
                            <Th>Period</Th>
                            <Th>Status</Th>
                            <Th>Actions</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {bookingHistory.map((booking) => (
                            <Tr key={booking.id}>
                              <Td>{booking.id}</Td>
                              <Td>
                                <Link to={`/admin/tenants/${booking.tenantId}`}>
                                  <Text color="blue.500">{booking.tenantName}</Text>
                                </Link>
                              </Td>
                              <Td>
                                {format(new Date(booking.checkIn), 'MMM d, yyyy')} - {format(new Date(booking.checkOut), 'MMM d, yyyy')}
                              </Td>
                              <Td>
                                <Badge colorScheme={getStatusColor(booking.status)}>
                                  {booking.status}
                                </Badge>
                              </Td>
                              <Td>
                                <Button 
                                  as={Link}
                                  to={`/admin/bookings/${booking.id}`}
                                  size="sm"
                                  colorScheme="blue"
                                >
                                  Details
                                </Button>
                              </Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    ) : (
                      <Alert status="info">
                        <AlertIcon />
                        No booking history for this room.
                      </Alert>
                    )}
                  </TabPanel>
                </TabPanels>
              </Tabs>
            </Box>
          </GridItem>

          {/* Right column - Stats and quick actions */}
          <GridItem>
            {/* Occupancy statistics */}
            <Card mb={6}>
              <CardBody>
                <Heading as="h3" size="md" mb={4}>Occupancy Status</Heading>
                
                <Box mb={4}>
                  <Flex justify="space-between" align="center" mb={2}>
                    <Text fontWeight="semibold">Total Capacity:</Text>
                    <Text>{occupancyStats.totalCapacity} person(s)</Text>
                  </Flex>
                  <Flex justify="space-between" align="center" mb={2}>
                    <Text fontWeight="semibold">Currently Occupied:</Text>
                    <Text>{occupancyStats.occupied} person(s)</Text>
                  </Flex>
                  <Flex justify="space-between" align="center">
                    <Text fontWeight="semibold">Available Space:</Text>
                    <Text>{occupancyStats.available} person(s)</Text>
                  </Flex>
                </Box>
                
                <Box mb={4}>
                  <Flex justify="space-between" align="center">
                    <Text fontWeight="semibold">Occupancy Rate:</Text>
                    <Badge 
                      colorScheme={
                        occupancyStats.occupancyRate >= 90 ? "red" :
                        occupancyStats.occupancyRate >= 70 ? "orange" :
                        occupancyStats.occupancyRate >= 50 ? "yellow" :
                        "green"
                      }
                      fontSize="md"
                    >
                      {occupancyStats.occupancyRate}%
                    </Badge>
                  </Flex>
                </Box>
                
                {/* Visual representation of occupancy */}
                <Box w="100%" bg="gray.100" borderRadius="md" h="20px" overflow="hidden">
                  <Box 
                    w={`${occupancyStats.occupancyRate}%`} 
                    bg={
                      occupancyStats.occupancyRate >= 90 ? "red.400" :
                      occupancyStats.occupancyRate >= 70 ? "orange.400" :
                      occupancyStats.occupancyRate >= 50 ? "yellow.400" :
                      "green.400"
                    }
                    h="100%"
                  />
                </Box>
              </CardBody>
            </Card>

            {/* Quick actions */}
            <Card mb={6}>
              <CardBody>
                <Heading as="h3" size="md" mb={4}>Quick Actions</Heading>
                <VStack spacing={3}>
                  <Button 
                    as={Link}
                    to={`/admin/rooms/${roomId}/edit`}
                    leftIcon={<FiEdit />}
                    colorScheme="blue"
                    width="100%"
                  >
                    Edit Room Details
                  </Button>
                  <Button 
                    as={Link}
                    to={`/admin/rooms/${roomId}/availability`}
                    leftIcon={<FiCalendar />}
                    colorScheme="teal"
                    width="100%"
                  >
                    Manage Availability
                  </Button>
                  <Button 
                    as={Link}
                    to={`/admin/bookings/new?roomId=${roomId}`}
                    leftIcon={<FiUsers />}
                    colorScheme="green"
                    width="100%"
                  >
                    Create New Booking
                  </Button>
                </VStack>
              </CardBody>
            </Card>

            {/* Last updated info */}
            <Box bg="white" p={4} borderRadius="md" shadow="sm">
              <Text fontSize="sm" color="gray.500">
                Last Updated: {format(new Date(room.updatedAt || room.createdAt), 'MMM d, yyyy h:mm a')}
              </Text>
            </Box>
          </GridItem>
        </Grid>

        {/* Delete confirmation modal */}
        <Modal isOpen={isOpen} onClose={onClose}>
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Delete Room</ModalHeader>
            <ModalCloseButton />
            <ModalBody>
              Are you sure you want to delete this room? This action cannot be undone.
              {currentOccupants.length > 0 && (
                <Alert status="warning" mt={4}>
                  <AlertIcon />
                  This room currently has occupants. Deleting it may cause issues with active bookings.
                </Alert>
              )}
            </ModalBody>
            <ModalFooter>
              <Button mr={3} onClick={onClose}>
                Cancel
              </Button>
              <Button 
                colorScheme="red" 
                onClick={handleDeleteRoom} 
                isLoading={isDeleting}
                loadingText="Deleting"
              >
                Delete
              </Button>
            </ModalFooter>
          </ModalContent>
        </Modal>
      </Box>
    </AdminLayout>
  );
};

export default RoomDetail;
