import React, { useState, useEffect } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  Button,
  VStack,
  HStack,
  Text,
  Badge,
  SimpleGrid,
  Box,
  Card,
  CardBody,
  Heading,
  Divider,
  IconButton,
  useDisclosure,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  useToast,
  Grid,
  GridItem,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Flex,
  Avatar,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Tooltip,
  useColorModeValue,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Image,
  AspectRatio,
  FormControl,
  FormLabel,
  Input,
  Textarea,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper
} from '@chakra-ui/react';
import {
  FiHome,
  FiUsers,
  FiDollarSign,
  FiEye,
  FiEdit,
  FiTrash2,
  FiMoreVertical,
  FiStar,
  FiCalendar,
  FiMapPin,
  FiClock,
  FiCheck,
  FiX,
  FiImage,
  FiMaximize2,
  FiCamera,
  FiUpload,
  FiRefreshCw
} from 'react-icons/fi';
import roomService from '../../services/roomService';
import ImageUploadPreview from '../common/ImageUploadPreview';
import AmenityManager from '../common/AmenityManager';
import RoomImageGallery from '../room/RoomImageGallery';

// Image Gallery Component
// Main Room Detail Modal Component
const ModernRoomDetailModal = ({ isOpen, onClose, roomId, onRoomUpdated }) => {
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(false);
  const [isEditing, setIsEditing] = useState(false);
  const [editFormData, setEditFormData] = useState({});
  const toast = useToast();

  useEffect(() => {
    if (isOpen && roomId) {
      fetchRoomDetails();
    }
  }, [isOpen, roomId]);  const fetchRoomDetails = async () => {
    setLoading(true);
    try {
      console.log(`Fetching room details for roomId: ${roomId}`);
      const response = await roomService.getRoomById(roomId);
      console.log('Room API Response:', response);
      
      // Check if response has the expected structure
      if (!response || !response.room) {
        throw new Error('Invalid response structure: missing room data');
      }
      
      // Transform the API response to match component expectations
      const transformedRoom = {
        room_id: response.room.roomId,
        name: response.room.name,
        classification_id: response.room.classificationId,
        rental_type_id: response.room.rentalTypeId,
        rate_id: response.room.rateId,
        rate: response.room.rate,
        capacity: response.room.capacity,
        description: response.room.description,
        created_at: response.room.createdAt,
        updated_at: response.room.updatedAt,
        classification: response.room.classification?.name || 'Unknown',
        rental_type: response.room.rentalType?.name || 'Unknown',
        amenities: response.room.amenities?.map(amenity => ({
          id: `${amenity.roomId}_${amenity.name}`,
          room_id: amenity.roomId,
          name: amenity.name,
          custom_feature_name: amenity.customFeatureName,
          description: amenity.description,
          quantity: amenity.quantity,
          isCustom: amenity.isCustom
        })) || [],
        occupants: response.room.occupants?.map(occupant => ({
          booking_id: occupant.bookingId,
          tenant_id: occupant.tenantId,
          name: occupant.name,
          email: occupant.email,
          gender: occupant.gender,
          check_in: occupant.checkIn,
          check_out: occupant.checkOut,
          status: occupant.status,
          payment_status: occupant.paymentStatus
        })) || [],
        images: response.room.images?.map(img => ({
          image_id: img.imageId || img.image_id,
          room_id: img.roomId || img.room_id,
          image_name: img.imageName || img.image_name,
          content_type: img.contentType || img.content_type,
          file_size: img.fileSize || img.file_size,
          is_primary: img.isPrimary || img.is_primary,
          uploaded_at: img.uploadedAt || img.uploaded_at
        })) || []
      };
        console.log('Transformed room data:', transformedRoom);
      console.log('Room ID for images:', transformedRoom.room_id);
      setRoom(transformedRoom);
      setEditFormData({
        name: transformedRoom.name,
        description: transformedRoom.description,
        capacity: transformedRoom.capacity,
        amenities: transformedRoom.amenities,
        images: transformedRoom.images
      });
    } catch (error) {
      console.error('Error fetching room details:', error);
      toast({
        title: 'Error',
        description: `Failed to fetch room details: ${error.message}`,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleSaveChanges = async () => {
    setLoading(true);
    try {
      const response = await roomService.updateRoom(roomId, editFormData);
      setRoom(response.room);
      setIsEditing(false);
      
      toast({
        title: 'Success',
        description: 'Room updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      if (onRoomUpdated) {
        onRoomUpdated(response.room);
      }
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to update room',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleCancelEdit = () => {
    setIsEditing(false);
    setEditFormData({
      name: room.name,
      description: room.description,
      capacity: room.capacity,
      amenities: room.amenities || [],
      images: room.images || []
    });
  };

  const handleAmenitiesChange = (newAmenities) => {
    setEditFormData(prev => ({
      ...prev,
      amenities: newAmenities
    }));
  };

  const handleImagesChange = (newImages) => {
    setEditFormData(prev => ({
      ...prev,
      images: newImages
    }));
  };

  if (loading && !room) {
    return (
      <Modal isOpen={isOpen} onClose={onClose} size="4xl">
        <ModalOverlay />
        <ModalContent>
          <ModalBody>
            <Center py={20}>
              <VStack spacing={4}>
                <Spinner size="xl" />
                <Text>Loading room details...</Text>
              </VStack>
            </Center>
          </ModalBody>
        </ModalContent>
      </Modal>
    );
  }

  if (!room) {
    return (
      <Modal isOpen={isOpen} onClose={onClose} size="4xl">
        <ModalOverlay />
        <ModalContent>
          <ModalBody>
            <Center py={20}>
              <Alert status="error">
                <AlertIcon />
                Failed to load room details
              </Alert>
            </Center>
          </ModalBody>
        </ModalContent>
      </Modal>
    );
  }

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl" scrollBehavior="inside">
      <ModalOverlay />
      <ModalContent maxH="90vh">
        <ModalHeader>
          <HStack justify="space-between">
            <VStack align="start" spacing={1}>
              <Text fontSize="xl" fontWeight="bold">
                {room.name}
              </Text>
              <HStack>
                <Badge colorScheme="blue">{room.classification}</Badge>
                <Badge colorScheme="green">{room.rental_type}</Badge>
                <Badge colorScheme="purple">ID: {room.room_id}</Badge>
              </HStack>
            </VStack>
            
            <HStack>
              <IconButton
                icon={<FiRefreshCw />}
                variant="outline"
                onClick={fetchRoomDetails}
                isLoading={loading}
                title="Refresh data"
              />
              <Button
                leftIcon={isEditing ? <FiCheck /> : <FiEdit />}
                colorScheme={isEditing ? "green" : "blue"}
                onClick={isEditing ? handleSaveChanges : () => setIsEditing(true)}
                isLoading={loading}
              >
                {isEditing ? 'Save Changes' : 'Edit Room'}
              </Button>
              {isEditing && (
                <Button
                  leftIcon={<FiX />}
                  variant="outline"
                  onClick={handleCancelEdit}
                >
                  Cancel
                </Button>
              )}
            </HStack>
          </HStack>
        </ModalHeader>
        
        <ModalCloseButton />

        <ModalBody>
          <Tabs variant="enclosed" colorScheme="blue">
            <TabList>
              <Tab>Overview</Tab>
              <Tab>Images ({(room.images || []).length})</Tab>
              <Tab>Amenities ({(room.amenities || []).length})</Tab>
              <Tab>Statistics</Tab>
            </TabList>

            <TabPanels>              {/* Overview Tab */}
              <TabPanel>
                <VStack spacing={6}>
                  {/* Basic Information */}
                  <Card w="full">
                    <CardBody>
                      <VStack align="stretch" spacing={4}>
                        <Heading size="md">Room Information</Heading>
                        
                        {isEditing ? (
                          <VStack spacing={4}>
                            <HStack w="full" spacing={4}>
                              <FormControl flex="2">
                                <FormLabel>Room Name</FormLabel>
                                <Input
                                  value={editFormData.name}
                                  onChange={(e) => setEditFormData(prev => ({
                                    ...prev,
                                    name: e.target.value
                                  }))}
                                />
                              </FormControl>                              <FormControl flex="1">
                                <FormLabel>Capacity</FormLabel>
                                <NumberInput
                                  value={editFormData.capacity}
                                  onChange={(value) => setEditFormData(prev => ({
                                    ...prev,
                                    capacity: parseInt(value) || 4
                                  }))}
                                  min={1}
                                  max={4}
                                >
                                  <NumberInputField />
                                  <NumberInputStepper>
                                    <NumberIncrementStepper />
                                    <NumberDecrementStepper />
                                  </NumberInputStepper>
                                </NumberInput>
                                <Text fontSize="sm" color="gray.500" mt={1}>
                                  Max 4 people
                                </Text>
                              </FormControl>
                            </HStack>
                            
                            <FormControl>
                              <FormLabel>Description</FormLabel>
                              <Textarea
                                value={editFormData.description}
                                onChange={(e) => setEditFormData(prev => ({
                                  ...prev,
                                  description: e.target.value
                                }))}
                                rows={3}
                              />
                            </FormControl>
                          </VStack>
                        ) : (
                          <>
                            <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                              <Stat>
                                <StatLabel>Capacity</StatLabel>
                                <StatNumber>{room.capacity} person(s)</StatNumber>
                              </Stat>
                              
                              <Stat>
                                <StatLabel>Rate</StatLabel>
                                <StatNumber>Rp {room.rate?.toLocaleString('id-ID') || 'N/A'}</StatNumber>
                                <StatHelpText>Per {room.rental_type?.toLowerCase()}</StatHelpText>
                              </Stat>
                            </SimpleGrid>

                            {room.description && (
                              <Box>
                                <Text fontWeight="semibold" mb={2}>Description</Text>
                                <Text color="gray.600">{room.description}</Text>
                              </Box>
                            )}

                            <SimpleGrid columns={{ base: 1, md: 3 }} spacing={4}>
                              <Box>
                                <Text fontWeight="semibold" mb={1}>Classification</Text>
                                <Badge colorScheme="blue" p={2}>
                                  {room.classification}
                                </Badge>
                              </Box>
                              
                              <Box>
                                <Text fontWeight="semibold" mb={1}>Rental Type</Text>
                                <Badge colorScheme="green" p={2}>
                                  {room.rental_type}
                                </Badge>
                              </Box>
                              
                              <Box>
                                <Text fontWeight="semibold" mb={1}>Status</Text>
                                <Badge 
                                  colorScheme={room.status === 'available' ? 'green' : 'red'} 
                                  p={2}
                                >
                                  {room.status || 'Available'}
                                </Badge>
                              </Box>
                            </SimpleGrid>
                          </>
                        )}
                      </VStack>
                    </CardBody>
                  </Card>                  {/* Current Occupants */}
                  <Card w="full">
                    <CardBody>
                      <VStack align="stretch" spacing={4}>
                        <HStack justify="space-between">
                          <Heading size="md">Current Occupants</Heading>
                          <HStack spacing={2}>
                            <Badge colorScheme="blue" size="sm">
                              {room.occupants?.length || 0}/{room.capacity}
                            </Badge>
                            <Badge 
                              colorScheme={room.occupants?.length === room.capacity ? "red" : "green"}
                              size="sm"
                            >
                              {room.occupants?.length === room.capacity ? "Full" : "Available"}
                            </Badge>
                          </HStack>
                        </HStack>
                        
                        {room.occupants && room.occupants.length > 0 ? (
                          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                            {room.occupants.map((occupant, index) => (
                              <Card key={occupant.booking_id || index} size="sm">
                                <CardBody>
                                  <HStack spacing={3}>
                                    <Avatar 
                                      size="md" 
                                      name={occupant.name}
                                      bg={occupant.gender === 'male' ? 'blue.500' : 'pink.500'}
                                    />
                                    <VStack align="start" spacing={1} flex="1">
                                      <Text fontWeight="bold" fontSize="sm">
                                        {occupant.name}
                                      </Text>
                                      <Text fontSize="xs" color="gray.600">
                                        ID: {occupant.tenant_id}
                                      </Text>
                                      {occupant.email && (
                                        <Text fontSize="xs" color="gray.600">
                                          {occupant.email}
                                        </Text>
                                      )}
                                      {occupant.check_in && (
                                        <HStack spacing={1}>
                                          <FiCalendar size="12px" />
                                          <Text fontSize="xs" color="gray.500">
                                            Check-in: {new Date(occupant.check_in).toLocaleDateString()}
                                          </Text>
                                        </HStack>
                                      )}
                                      {occupant.check_out && (
                                        <HStack spacing={1}>
                                          <FiCalendar size="12px" />
                                          <Text fontSize="xs" color="gray.500">
                                            Check-out: {new Date(occupant.check_out).toLocaleDateString()}
                                          </Text>
                                        </HStack>
                                      )}
                                      <HStack spacing={2}>
                                        {occupant.status && (
                                          <Badge 
                                            size="xs" 
                                            colorScheme={
                                              occupant.status === 'active' ? 'green' :
                                              occupant.status === 'inactive' ? 'red' : 'gray'
                                            }
                                          >
                                            {occupant.status}
                                          </Badge>
                                        )}
                                        {occupant.payment_status && (
                                          <Badge 
                                            size="xs" 
                                            colorScheme={
                                              occupant.payment_status === 'paid' ? 'green' :
                                              occupant.payment_status === 'pending' ? 'yellow' : 'red'
                                            }
                                          >
                                            {occupant.payment_status}
                                          </Badge>
                                        )}
                                      </HStack>
                                    </VStack>
                                  </HStack>
                                </CardBody>
                              </Card>
                            ))}
                          </SimpleGrid>
                        ) : (
                          <Center py={8}>
                            <VStack spacing={3}>
                              <FiUsers size={48} color="gray.400" />
                              <Text color="gray.500" textAlign="center">
                                No current occupants
                              </Text>
                              <Text fontSize="sm" color="gray.400" textAlign="center">
                                This room is available for new bookings
                              </Text>
                            </VStack>
                          </Center>
                        )}
                      </VStack>
                    </CardBody>
                  </Card>
                </VStack>
              </TabPanel>              {/* Images Tab */}
              <TabPanel>                {isEditing ? (
                  <RoomImageGallery 
                    roomId={room.room_id}
                    isEditable={true}
                    onImagesChange={(images) => {
                      // Update both the edit form data and the main room state
                      setEditFormData(prev => ({ ...prev, images }));
                      setRoom(prev => ({ ...prev, images }));
                    }}
                  />
                ) : (
                  <RoomImageGallery 
                    roomId={room.room_id}
                    isEditable={false}
                    onImagesChange={(images) => {
                      // Update the main room state to reflect image count in tab
                      setRoom(prev => ({ ...prev, images }));
                    }}
                  />
                )}
              </TabPanel>

              {/* Amenities Tab */}
              <TabPanel>
                <AmenityManager
                  amenities={isEditing ? editFormData.amenities : room.amenities}
                  onAmenitiesChange={handleAmenitiesChange}
                  readOnly={!isEditing}
                  showStandardOptions={isEditing}
                />
              </TabPanel>

              {/* Statistics Tab */}
              <TabPanel>
                <VStack spacing={6}>
                  <Card w="full">
                    <CardBody>
                      <VStack align="stretch" spacing={4}>
                        <Heading size="md">Room Statistics</Heading>
                        
                        <SimpleGrid columns={{ base: 2, md: 4 }} spacing={6}>
                          <Stat>
                            <StatLabel>Total Bookings</StatLabel>
                            <StatNumber>{room.total_bookings || 0}</StatNumber>
                          </Stat>
                          
                          <Stat>
                            <StatLabel>Occupancy Rate</StatLabel>
                            <StatNumber>{room.occupancy_rate || 0}%</StatNumber>
                          </Stat>
                          
                          <Stat>
                            <StatLabel>Revenue</StatLabel>
                            <StatNumber>Rp {(room.total_revenue || 0).toLocaleString('id-ID')}</StatNumber>
                          </Stat>
                          
                          <Stat>
                            <StatLabel>Last Updated</StatLabel>
                            <StatNumber fontSize="sm">
                              {room.updated_at ? new Date(room.updated_at).toLocaleDateString() : 'N/A'}
                            </StatNumber>
                          </Stat>
                        </SimpleGrid>
                      </VStack>
                    </CardBody>
                  </Card>

                  <Alert status="info">
                    <AlertIcon />
                    Statistics are updated daily and may not reflect real-time data.
                  </Alert>
                </VStack>
              </TabPanel>
            </TabPanels>
          </Tabs>
        </ModalBody>

        <ModalFooter>
          <Button onClick={onClose}>Close</Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default ModernRoomDetailModal;
