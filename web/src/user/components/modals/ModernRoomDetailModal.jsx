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
  AspectRatio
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

// Image Gallery Component
const ImageGallery = ({ images, roomName, onImagesUpdate }) => {
  const [selectedImageIndex, setSelectedImageIndex] = useState(0);
  const [fullScreenImage, setFullScreenImage] = useState(null);
  const { isOpen: isFullScreen, onOpen: openFullScreen, onClose: closeFullScreen } = useDisclosure();
  const cardBg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.600');

  if (!images || images.length === 0) {
    return (
      <Card bg={cardBg} borderColor={borderColor}>
        <CardBody>
          <VStack spacing={4} py={8}>
            <FiImage size={48} color="gray" />
            <Text color="gray.500">No images available</Text>
          </VStack>
        </CardBody>
      </Card>
    );
  }

  const mainImage = images[selectedImageIndex] || images[0];

  const viewFullScreen = (imageIndex) => {
    setFullScreenImage(images[imageIndex]);
    openFullScreen();
  };

  return (
    <>
      <Card bg={cardBg} borderColor={borderColor}>
        <CardBody p={0}>
          {/* Main Image */}
          <Box position="relative">
            <AspectRatio ratio={16/9}>
              <Image
                src={roomService.getRoomImageUrl(mainImage.image_id)}
                alt={`${roomName} - Main`}
                objectFit="cover"
                borderTopRadius="md"
                fallback={
                  <Center bg="gray.100">
                    <Spinner />
                  </Center>
                }
              />
            </AspectRatio>
            
            {/* Primary badge */}
            {mainImage.is_primary && (
              <Badge
                position="absolute"
                top={3}
                left={3}
                colorScheme="yellow"
                leftIcon={<FiStar />}
              >
                Primary
              </Badge>
            )}

            {/* Expand button */}
            <IconButton
              position="absolute"
              top={3}
              right={3}
              icon={<FiMaximize2 />}
              size="sm"
              colorScheme="whiteAlpha"
              onClick={() => viewFullScreen(selectedImageIndex)}
              title="View full size"
            />

            {/* Image counter */}
            <Badge
              position="absolute"
              bottom={3}
              right={3}
              colorScheme="blackAlpha"
            >
              {selectedImageIndex + 1} of {images.length}
            </Badge>
          </Box>

          {/* Thumbnail strip */}
          {images.length > 1 && (
            <Box p={3}>
              <HStack spacing={2} overflowX="auto">
                {images.map((image, index) => (
                  <Box
                    key={image.image_id}
                    cursor="pointer"
                    onClick={() => setSelectedImageIndex(index)}
                    position="relative"
                    flexShrink={0}
                  >
                    <Image
                      src={roomService.getRoomImageUrl(image.image_id)}
                      alt={`${roomName} - Thumbnail ${index + 1}`}
                      w="60px"
                      h="40px"
                      objectFit="cover"
                      borderRadius="md"
                      border={selectedImageIndex === index ? "2px solid" : "1px solid"}
                      borderColor={selectedImageIndex === index ? "blue.500" : "gray.200"}
                      _hover={{ borderColor: "blue.300" }}
                      fallback={
                        <Center w="60px" h="40px" bg="gray.100" borderRadius="md">
                          <Spinner size="xs" />
                        </Center>
                      }
                    />
                    {image.is_primary && (
                      <Box
                        position="absolute"
                        top="-2px"
                        right="-2px"
                        w="4"
                        h="4"
                        bg="yellow.400"
                        rounded="full"
                        display="flex"
                        alignItems="center"
                        justifyContent="center"
                      >
                        <FiStar size="8px" color="white" />
                      </Box>
                    )}
                  </Box>
                ))}
              </HStack>
            </Box>
          )}
        </CardBody>
      </Card>

      {/* Full Screen Modal */}
      <Modal isOpen={isFullScreen} onClose={closeFullScreen} size="full">
        <ModalOverlay bg="blackAlpha.900" />
        <ModalContent bg="transparent" boxShadow="none">
          <ModalCloseButton color="white" size="lg" />
          <ModalBody display="flex" alignItems="center" justifyContent="center" p={0}>
            {fullScreenImage && (
              <Image
                src={roomService.getRoomImageUrl(fullScreenImage.image_id)}
                alt={`${roomName} - Full Size`}
                maxH="100vh"
                maxW="100vw"
                objectFit="contain"
              />
            )}
          </ModalBody>
        </ModalContent>
      </Modal>
    </>
  );
};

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
  }, [isOpen, roomId]);

  const fetchRoomDetails = async () => {
    setLoading(true);
    try {
      const response = await roomService.getRoomById(roomId);
      setRoom(response.room);
      setEditFormData({
        name: response.room.name,
        description: response.room.description,
        capacity: response.room.capacity,
        amenities: response.room.amenities || [],
        images: response.room.images || []
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch room details',
        status: 'error',
        duration: 3000,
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

            <TabPanels>
              {/* Overview Tab */}
              <TabPanel>
                <VStack spacing={6}>
                  {/* Basic Information */}
                  <Card w="full">
                    <CardBody>
                      <VStack align="stretch" spacing={4}>
                        <Heading size="md">Room Information</Heading>
                        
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
                      </VStack>
                    </CardBody>
                  </Card>

                  {/* Current Occupants */}
                  {room.occupants && room.occupants.length > 0 && (
                    <Card w="full">
                      <CardBody>
                        <VStack align="stretch" spacing={4}>
                          <Heading size="md">Current Occupants</Heading>
                          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                            {room.occupants.map((occupant, index) => (
                              <HStack key={index} p={3} bg="gray.50" borderRadius="md">
                                <Avatar size="sm" name={occupant.name} />
                                <VStack align="start" spacing={0}>
                                  <Text fontWeight="medium">{occupant.name}</Text>
                                  <Text fontSize="sm" color="gray.600">
                                    {occupant.tenant_id}
                                  </Text>
                                </VStack>
                              </HStack>
                            ))}
                          </SimpleGrid>
                        </VStack>
                      </CardBody>
                    </Card>
                  )}
                </VStack>
              </TabPanel>

              {/* Images Tab */}
              <TabPanel>
                {isEditing ? (
                  <ImageUploadPreview
                    images={editFormData.images}
                    onImagesChange={handleImagesChange}
                    maxImages={10}
                    readOnly={false}
                  />
                ) : (
                  <ImageGallery 
                    images={room.images} 
                    roomName={room.name}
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
