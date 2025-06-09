import React, { useState, useEffect } from 'react';
import { useParams, Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Flex,
  Grid,
  GridItem,
  Heading,
  Text,
  Image,
  Badge,
  IconButton,
  Divider,
  VStack,
  HStack,
  useColorModeValue,
  Skeleton,
  useToast,
  Icon,
  Stack,
  List,
  ListItem,
  ListIcon,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Input,
  InputGroup,
  InputLeftElement,
  Tooltip,
  Alert,
  AlertIcon,
  Spinner,
  Tabs, TabList, Tab, TabPanels, TabPanel,
  Modal, ModalOverlay, ModalContent, ModalHeader, ModalCloseButton, ModalBody, ModalFooter,
  useDisclosure,
} from '@chakra-ui/react';
// Import MdArrowBack, MdPerson, MdAttachMoney from react-icons/md
import { FaCalendar, FaCheck, FaMapMarkerAlt, FaUsers, FaWifi, FaRupeeSign, FaBed, FaShower } from 'react-icons/fa';
import { MdAir, MdOutlineCheckCircle, MdArrowBack, MdPerson, MdAttachMoney } from 'react-icons/md'; // Added MdArrowBack, MdPerson, MdAttachMoney
import { TbAirConditioning } from 'react-icons/tb';
import TenantLayout from '../../components/layout/TenantLayout';
import roomService from '../../services/roomService';
// Corrected import path assuming imageUtils.js is in src/tenant/utils/
import { defaultImages, getDefaultRoomImage } from '../../utils/imageUtils'; 
import { useTenantAuth } from '../../context/tenantAuthContext';
import { isRoomAvailable } from '../../utils/roomUtils';

// Import helper functions from formatters.js (assuming it's in src/utils/)
import { 
  formatCurrency, 
  calculateTotalPrice, 
  getClassificationDisplay,
  getRoomCapacityText,
  getFormattedRoomPrice
} from '../../../utils/formatters'; // Adjusted path to src/utils/formatters.js

const RoomDetail = () => {
  const { roomId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  const { isAuthenticated, tenant } = useTenantAuth();
  const { isOpen, onOpen, onClose } = useDisclosure(); // For Modal control

  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [isAvailable, setIsAvailable] = useState(true);
  const [checkingAvailability, setCheckingAvailability] = useState(false);
  const [availability, setAvailability] = useState({ is_available: true, unavailable_dates: [] });
  const [bookingDates, setBookingDates] = useState({ startDate: '', endDate: ''});
  const [dateErrors, setDateErrors] = useState({});
  const [canBookRoom, setCanBookRoom] = useState(false);
  const [roomAvailability, setRoomAvailability] = useState([]);
  const [isCheckingAvailability, setIsCheckingAvailability] = useState(false);
  
  const bgColor = useColorModeValue('white', 'gray.800'); 
  const cardBg = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.600', 'gray.400');
  const headingColor = useColorModeValue('gray.800', 'white');

  const handleDateChange = (dates) => { 
    setBookingDates(dates);
  };
  const handleBookNow = () => { onOpen(); };
  const proceedToBooking = async () => { 
    onClose(); 
    
    // First check if room is available
    const isAvailable = await checkRoomAvailability(
      new Date(bookingDates.startDate), 
      new Date(bookingDates.endDate)
    );
    
    if (isAvailable) {
      navigate(`/tenant/rooms/${roomId}/book?startDate=${bookingDates.startDate}&endDate=${bookingDates.endDate}`);
    }
  };
  
  const renderRoomFeatures = () => <Text>Room features go here...</Text>;
  const renderRoomLocation = () => <Text>Room location details go here...</Text>;
  const renderRoomPolicies = () => <Text>Room policies go here...</Text>;
  const isMeetingRoom = () => room?.classification?.name === 'ruang_rapat'; // Example

  useEffect(() => {
    const fetchRoomDetails = async () => {
      setLoading(true);
      setError(null);
      try {
        const data = await roomService.getRoom(roomId);
        setRoom(data.room);
      } catch (err) {
        setError(err.message || 'Failed to fetch room details.');
        toast({
          title: 'Error',
          description: err.message || 'Failed to fetch room details.',
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
      } finally {
        setLoading(false);
      }
    };

    fetchRoomDetails();
  }, [roomId, toast]);

  const handleStartDateChange = (e) => {
    setStartDate(e.target.value);
    setIsAvailable(true);
    setError(null);
  };

  const handleEndDateChange = (e) => {
    setEndDate(e.target.value);
    setIsAvailable(true);
    setError(null);
  };

  // Check room availability directly instead of booking availability
  const checkRoomAvailability = async (startDate, endDate) => {
    if (!roomId || !startDate || !endDate) return;
    
    setIsCheckingAvailability(true);
    
    try {
      const response = await roomService.getRoomAvailability(
        roomId, 
        startDate.toISOString(), 
        endDate.toISOString()
      );
      
      setRoomAvailability(response.availability || []);
      
      // Use the utility function to check if room is available
      const isAvailable = isRoomAvailable(room, startDate, endDate, response.availability);
      
      if (!isAvailable) {
        toast({
          title: 'Room not available',
          description: 'This room is not available for the selected dates.',
          status: 'error',
          duration: 3000,
          isClosable: true
        });
      }
      
      return isAvailable;
    } catch (error) {
      console.error('Error checking room availability:', error);
      toast({
        title: 'Error',
        description: 'Failed to check room availability.',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
      return false;
    } finally {
      setIsCheckingAvailability(false);
    }
  };

  const handleBookRoom = () => {
    if (!startDate || !endDate) {
      setError('Please select both check-in and check-out dates to book.');
      return;
    }
    if (!isAvailable) {
      setError('This room is not available for the selected dates.');
      return;
    }
    navigate(`/tenant/rooms/${roomId}/book?startDate=${startDate}&endDate=${endDate}`);
  };

  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.xl" py={8} textAlign="center">
          {/* Back button */}
          <Button leftIcon={<MdArrowBack />} onClick={() => navigate(-1)} variant="ghost" mb={4} alignSelf="flex-start">
            Back to Rooms
          </Button>
          <Spinner size="xl" />
          <Text mt={4}>Loading room details...</Text>
        </Container>
      </TenantLayout>
    );
  }

  if (error && !room) {
    return (
      <TenantLayout>
        <Container maxW="container.xl" py={8}>
          <Alert status="error">
            <AlertIcon />
            <Box fontWeight="bold" mr={2}>Room not found</Box>
          </Alert>
          <Button leftIcon={<MdArrowBack />} mt={4} onClick={() => navigate('/tenant/rooms')}>
            Back to Rooms
          </Button>
        </Container>
      </TenantLayout>
    );
  }
  
  const roomImage = room?.imageUrl || getDefaultRoomImage(room);

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Grid templateColumns={{ base: '1fr', md: '2fr 1fr' }} gap={8}>
          <GridItem>
            <Box bg={cardBg} p={6} borderRadius="lg" boxShadow="lg">
              <Image
                src={roomImage}
                alt={room.name}
                borderRadius="md"
                mb={6}
                objectFit="cover"
                w="100%"
                h={{ base: '250px', md: '400px' }}
                fallbackSrc={defaultImages.default}
              />
              <Heading size="lg" color={headingColor} mb={2}>{room.name}</Heading>
              <Text color={textColor} fontSize="md" mb={4}>
                Classification: {getClassificationDisplay(room.classification)}
              </Text>
              <HStack spacing={4} mb={2}>
                <Icon as={MdPerson} w={5} h={5} color="brand.500" />
                <Text>{getRoomCapacityText(room.capacity)}</Text>
              </HStack>
              <HStack spacing={4} mb={4}>
                <Icon as={MdAttachMoney} w={5} h={5} color="brand.500" />
                <Text fontWeight="bold" color="brand.600">{getFormattedRoomPrice(room)}</Text>
              </HStack>

              {/* Tabs Section - Example Structure */}
              
              <Divider my={4} />
              
              <Box mb={6}>
                <Heading as="h3" size="md" mb={3}>
                  Description
                </Heading>
                <Text color="gray.600">
                  {room.description || 'No description provided for this room.'}
                </Text>
              </Box>
            </Box>
            
            <Tabs variant="soft-rounded" colorScheme="brand" mt={6} bg={bgColor}>
              <TabList>
                <Tab>Features</Tab>
                <Tab>Location</Tab>
                <Tab>Policies</Tab>
                {!isMeetingRoom() && <Tab>Occupancy</Tab>}
              </TabList>
              <TabPanels>
                <TabPanel>{renderRoomFeatures()}</TabPanel>
                <TabPanel>{renderRoomLocation()}</TabPanel>
                <TabPanel>{renderRoomPolicies()}</TabPanel>
                {!isMeetingRoom() && (
                  <TabPanel>
                    <Text>Occupancy details here...</Text>
                  </TabPanel>
                )}
              </TabPanels>
            </Tabs>
          </GridItem>

          <GridItem>
            <Box bg={cardBg} p={6} borderRadius="lg" boxShadow="lg" position="sticky" top="80px">
              <Heading size="md" color={headingColor} mb={4}>Book This Room</Heading>
              <FormControl isInvalid={!!error && (!startDate || !endDate)}>
                <FormLabel htmlFor="start-date">Check-in Date</FormLabel>
                <Input
                  id="start-date"
                  type="date"
                  value={startDate}
                  onChange={handleStartDateChange}
                  min={new Date().toISOString().split('T')[0]}
                />
              </FormControl>
              <FormControl mt={4} isInvalid={!!error && (!startDate || !endDate)}>
                <FormLabel htmlFor="end-date">Check-out Date</FormLabel>
                <Input
                  id="end-date"
                  type="date"
                  value={endDate}
                  onChange={handleEndDateChange}
                  min={startDate || new Date().toISOString().split('T')[0]}
                />
              </FormControl>

              {checkingAvailability && <Spinner size="sm" />}
              {!checkingAvailability && startDate && endDate && (
                <Text mt={2} color={isAvailable ? 'green.500' : 'red.500'}>
                  {isAvailable ? 'Room is available for these dates.' : 'Room is not available.'}
                </Text>
              )}
              
              {error && (
                <Alert status="error" mt={4} borderRadius="md">
                  <AlertIcon />
                  {error}
                </Alert>
              )}

              <Button
                colorScheme="brand"
                mt={6}
                w="full"
                onClick={handleBookNow}
                isDisabled={!isAvailable || !startDate || !endDate}
              >
                {isAuthenticated ? 'Book Now' : 'Login to Book'}
              </Button>
              {!isAuthenticated && (
                <Text mt={2} textAlign="center" fontSize="sm">
                  <RouterLink to="/tenant/login">Login</RouterLink> or <RouterLink to="/tenant/register">Register</RouterLink> to book.
                </Text>
              )}
            </Box>
          </GridItem>
        </Grid>
      </Container>

      <Modal isOpen={isOpen} onClose={onClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Confirm Your Booking Dates</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <Text mb={4}>Room: {room?.name}</Text>
            <Text>Selected Check-in: {bookingDates.startDate || startDate}</Text>
            <Text>Selected Check-out: {bookingDates.endDate || endDate}</Text>

            {bookingDates.startDate && bookingDates.endDate && room?.rate && (
              <Box mt={4}>
                <Text fontWeight="bold">
                  Total Price: {formatCurrency(calculateTotalPrice(bookingDates.startDate, bookingDates.endDate, room.rate))}
                </Text>
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button
              colorScheme="brand"
              onClick={proceedToBooking}
              isDisabled={!isAvailable || !startDate || !endDate}
            >
              Proceed to Payment
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </TenantLayout>
  );
};

export default RoomDetail;
