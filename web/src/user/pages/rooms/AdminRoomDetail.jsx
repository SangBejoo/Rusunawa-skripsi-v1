import React, { useState, useEffect } from 'react';
import { useParams, Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Divider,
  Flex,
  Heading,
  Text,
  Badge,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  SimpleGrid,
  Stack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  useToast,
  useDisclosure,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  Spinner,
  useColorModeValue,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
} from '@chakra-ui/react';
import { 
  EditIcon, 
  DeleteIcon, 
  ChevronRightIcon,
  AddIcon,
  ArrowBackIcon
} from '@chakra-ui/icons';
import AdminLayout from '../../components/layout/AdminLayout';
import roomService from '../../services/roomService';
import { formatDate } from '../../utils/dateFormatter';

const AdminRoomDetail = () => {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [amenities, setAmenities] = useState([]);
  const [bookings, setBookings] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  
  const toast = useToast();
  const navigate = useNavigate();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  
  useEffect(() => {
    fetchRoomDetails();
  }, [roomId]);
  
  const fetchRoomDetails = async () => {
    setIsLoading(true);
    try {
      const response = await roomService.getRoom(roomId);
      setRoom(response.room);
      setAmenities(response.room.amenities || []);
      
      // In a real app, you might want to fetch bookings for this room
      // This would likely be a separate API call
      // setBookings(await bookingService.getRoomBookings(roomId));
      
    } catch (error) {
      console.error(`Error fetching room details for room ${roomId}:`, error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to load room details',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsLoading(false);
    }
  };
  
  const handleDelete = () => {
    onOpen();
  };
  
  const confirmDelete = async () => {
    try {
      await roomService.deleteRoom(roomId);
      
      toast({
        title: 'Room deleted',
        description: `${room.name} has been deleted successfully`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate('/admin/rooms');
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to delete room',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      onClose();
    }
  };

  const renderClassificationBadge = (classification) => {
    const colorScheme = 
      classification === 'perempuan' ? 'pink' : 
      classification === 'laki_laki' ? 'blue' : 
      classification === 'ruang_rapat' ? 'purple' : 
      'green';
    
    const label = 
      classification === 'perempuan' ? 'Female Dorm' : 
      classification === 'laki_laki' ? 'Male Dorm' : 
      classification === 'ruang_rapat' ? 'Meeting Room' : 
      classification;
    
    return <Badge colorScheme={colorScheme}>{label}</Badge>;
  };

  const renderRentalTypeBadge = (rentalType) => {
    const colorScheme = rentalType === 'harian' ? 'orange' : 'teal';
    const label = rentalType === 'harian' ? 'Daily' : 'Monthly';
    
    return <Badge colorScheme={colorScheme}>{label}</Badge>;
  };
  
  const boxBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  if (isLoading) {
    return (
      <AdminLayout>
        <Container maxW="container.xl" py={6}>
          <Flex justify="center" align="center" py={20}>
            <Spinner size="xl" thickness="4px" color="brand.500" />
          </Flex>
        </Container>
      </AdminLayout>
    );
  }
  
  if (!room) {
    return (
      <AdminLayout>
        <Container maxW="container.xl" py={6}>
          <Box 
            bg={boxBg} 
            p={6} 
            borderRadius="lg" 
            boxShadow="sm" 
            textAlign="center"
          >
            <Heading size="md" mb={4}>Room not found</Heading>
            <Button as={RouterLink} to="/admin/rooms" colorScheme="brand">
              Back to Rooms
            </Button>
          </Box>
        </Container>
      </AdminLayout>
    );
  }
  
  // Add a back button handler that uses React Router navigation
  const handleBack = () => {
    navigate('/admin/rooms');
  };
  
  return (
    <AdminLayout>
      <Container maxW="container.xl" py={6}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/rooms">Rooms</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>{room.name}</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Button 
          leftIcon={<ArrowBackIcon />} 
          mb={4} 
          onClick={handleBack}
          variant="outline"
        >
          Back to Rooms
        </Button>
        
        <Box 
          bg={boxBg}
          borderRadius="lg" 
          boxShadow="sm"
          p={6}
          mb={6}
        >
          <Flex 
            justify="space-between" 
            align={{ base: 'flex-start', md: 'center' }}
            direction={{ base: 'column', md: 'row' }}
            mb={6}
            gap={4}
          >
            <Heading as="h1" size="xl">{room.name}</Heading>
            
            <Flex gap={3}>
              <Button
                leftIcon={<EditIcon />}
                colorScheme="blue"
                onClick={() => navigate(`/admin/rooms/${roomId}/edit`)}
              >
                Edit Room
              </Button>
              <Button
                leftIcon={<DeleteIcon />}
                colorScheme="red"
                variant="outline"
                onClick={handleDelete}
              >
                Delete
              </Button>
            </Flex>
          </Flex>
          
          <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6} mb={8}>
            <Stat>
              <StatLabel>Classification</StatLabel>
              <StatNumber>
                {renderClassificationBadge(room.classification.name)}
              </StatNumber>
              <StatHelpText>Room type</StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Rental Type</StatLabel>
              <StatNumber>
                {renderRentalTypeBadge(room.rentalType.name)}
              </StatNumber>
              <StatHelpText>Payment period</StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Rate</StatLabel>
              <StatNumber>Rp {room.rate.toLocaleString()}</StatNumber>
              <StatHelpText>
                {room.rentalType.name === 'harian' ? 'Per day' : 'Per month'}
                {room.classification.name !== 'ruang_rapat' && ' / person'}
              </StatHelpText>
            </Stat>
            
            {room.classification.name !== 'ruang_rapat' && (
              <Stat>
                <StatLabel>Capacity</StatLabel>
                <StatNumber>{room.capacity || 0} people</StatNumber>
                <StatHelpText>Maximum occupancy</StatHelpText>
              </Stat>
            )}
            
            <Stat>
              <StatLabel>Created</StatLabel>
              <StatNumber>{formatDate(room.createdAt)}</StatNumber>
              <StatHelpText>Date added</StatHelpText>
            </Stat>
            
            <Stat>
              <StatLabel>Updated</StatLabel>
              <StatNumber>{formatDate(room.updatedAt)}</StatNumber>
              <StatHelpText>Last modified</StatHelpText>
            </Stat>
          </SimpleGrid>
          
          <Box mb={6}>
            <Heading as="h3" size="md" mb={2}>Description</Heading>
            <Text>{room.description || 'No description provided.'}</Text>
          </Box>
        </Box>
        
        <Tabs colorScheme="brand" variant="enclosed" bg={boxBg} borderRadius="lg" boxShadow="sm">
          <TabList px={6} pt={4}>
            <Tab>Amenities</Tab>
            <Tab>Bookings</Tab>
            <Tab>Availability</Tab>
          </TabList>
          
          <TabPanels>
            {/* Amenities Tab */}
            <TabPanel>
              <Box>
                <Flex justify="space-between" align="center" mb={4}>
                  <Heading as="h3" size="md">Room Amenities</Heading>
                  <Button
                    leftIcon={<AddIcon />}
                    size="sm"
                    colorScheme="brand"
                    onClick={() => navigate(`/admin/rooms/${roomId}/amenities/add`)}
                  >
                    Add Amenity
                  </Button>
                </Flex>
                
                {amenities.length > 0 ? (
                  <Table variant="simple">
                    <Thead>
                      <Tr>
                        <Th>Feature</Th>
                        <Th>Description</Th>
                        <Th isNumeric>Quantity</Th>
                        <Th>Actions</Th>
                      </Tr>
                    </Thead>
                    <Tbody>
                      {amenities.map((amenity) => (
                        <Tr key={amenity.featureId}>
                          <Td fontWeight="medium">{amenity.feature.name}</Td>
                          <Td>{amenity.feature.description}</Td>
                          <Td isNumeric>{amenity.quantity}</Td>
                          <Td>
                            <Button
                              size="sm"
                              variant="ghost"
                              colorScheme="blue"
                              onClick={() => navigate(`/admin/rooms/${roomId}/amenities/${amenity.featureId}/edit`)}
                            >
                              Edit
                            </Button>
                          </Td>
                        </Tr>
                      ))}
                    </Tbody>
                  </Table>
                ) : (
                  <Box 
                    p={6} 
                    textAlign="center" 
                    borderWidth="1px" 
                    borderStyle="dashed" 
                    borderRadius="md"
                    borderColor={borderColor}
                  >
                    <Text mb={4}>No amenities added to this room yet.</Text>
                    <Button
                      leftIcon={<AddIcon />}
                      colorScheme="brand"
                      onClick={() => navigate(`/admin/rooms/${roomId}/amenities/add`)}
                    >
                      Add First Amenity
                    </Button>
                  </Box>
                )}
              </Box>
            </TabPanel>
            
            {/* Bookings Tab */}
            <TabPanel>
              <Box>
                <Heading as="h3" size="md" mb={4}>Room Bookings</Heading>
                
                {bookings.length > 0 ? (
                  <Table variant="simple">
                    <Thead>
                      <Tr>
                        <Th>Booking ID</Th>
                        <Th>Tenant</Th>
                        <Th>Check-in</Th>
                        <Th>Check-out</Th>
                        <Th>Status</Th>
                        <Th>Actions</Th>
                      </Tr>
                    </Thead>
                    <Tbody>
                      {bookings.map((booking) => (
                        <Tr key={booking.bookingId}>
                          <Td>#{booking.bookingId}</Td>
                          <Td>{booking.tenantName}</Td>
                          <Td>{formatDate(booking.checkIn)}</Td>
                          <Td>{formatDate(booking.checkOut)}</Td>
                          <Td>
                            <Badge colorScheme={
                              booking.status === 'approved' ? 'green' :
                              booking.status === 'pending' ? 'yellow' :
                              booking.status === 'cancelled' ? 'red' :
                              'gray'
                            }>
                              {booking.status}
                            </Badge>
                          </Td>
                          <Td>
                            <Button
                              size="sm"
                              variant="ghost"
                              colorScheme="blue"
                              as={RouterLink}
                              to={`/admin/bookings/${booking.bookingId}`}
                            >
                              View
                            </Button>
                          </Td>
                        </Tr>
                      ))}
                    </Tbody>
                  </Table>
                ) : (
                  <Box 
                    p={6} 
                    textAlign="center" 
                    borderWidth="1px" 
                    borderStyle="dashed" 
                    borderRadius="md"
                    borderColor={borderColor}
                  >
                    <Text>No bookings for this room yet.</Text>
                  </Box>
                )}
              </Box>
            </TabPanel>
            
            {/* Availability Tab */}
            <TabPanel>
              <Box>
                <Heading as="h3" size="md" mb={4}>Room Availability</Heading>
                <Text mb={4}>
                  You can manage the room's availability schedule here. This allows you to block specific dates
                  when the room should not be available for booking.
                </Text>
                
                <Button
                  colorScheme="brand"
                  onClick={() => navigate(`/admin/rooms/${roomId}/availability`)}
                >
                  Manage Availability
                </Button>
              </Box>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Container>
      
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
              Are you sure you want to delete <strong>{room.name}</strong>? This action cannot be undone.
            </AlertDialogBody>
            
            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                Cancel
              </Button>
              <Button colorScheme="red" onClick={confirmDelete} ml={3}>
                Delete
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </AdminLayout>
  );
};

export default AdminRoomDetail;
