import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  Text,
  Grid,
  GridItem,
  Badge,
  Button,
  Flex,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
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
  Avatar,
  HStack,
  Card,
  CardHeader,
  CardBody,
  useColorModeValue,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  Divider
} from '@chakra-ui/react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { FiArrowLeft, FiCalendar, FiEdit } from 'react-icons/fi';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import roomService from '../../../services/roomService';
import AvailabilityCalendar from '../../../components/room/AvailabilityCalendar';
import RoomAnalytics from '../../../components/room/RoomAnalytics';
import RoomOccupancyChart from '../../../components/room/RoomOccupancyChart';
import RoomOccupancyHistory from '../../../components/room/RoomOccupancyHistory';

const RoomDetail = () => {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [bookings, setBookings] = useState([]);
  const [availability, setAvailability] = useState([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const navigate = useNavigate();
  const toast = useToast();
  
  const bgColor = useColorModeValue('white', 'gray.700');

  useEffect(() => {
    fetchRoomData();
  }, [roomId]);

  const fetchRoomData = async () => {
    setIsLoading(true);
    setError(null);
    try {
      // Fetch room details
      const roomResponse = await roomService.getRoom(roomId);
      setRoom(roomResponse.room);
      
      // Get current date and end of next month for availability window
      const startDate = new Date();
      const endDate = new Date();
      endDate.setMonth(endDate.getMonth() + 2); // Show 2 months of availability
      
      // Fetch room availability
      const availabilityResponse = await roomService.getRoomAvailability(
        roomId, 
        startDate, 
        endDate
      );
      setAvailability(availabilityResponse.availability || []);
      
      // Fetch current bookings for this room
      const bookingsResponse = await roomService.getRoomBookings(roomId);
      setBookings(bookingsResponse.bookings || []);
    } catch (err) {
      console.error('Failed to fetch room data:', err);
      setError('Failed to load room details. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };

  if (isLoading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" height="400px">
          <Spinner size="xl" />
        </Flex>
      </DashboardLayout>
    );
  }

  if (error || !room) {
    return (
      <DashboardLayout>
        <Box textAlign="center" py={10}>
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error || 'Room not found'}
          </Alert>
          <Button onClick={() => navigate('/admin/rooms')}>
            Back to Rooms List
          </Button>
        </Box>
      </DashboardLayout>
    );
  }

  return (
    <DashboardLayout>
      <Box p={4}>
        <Button
          leftIcon={<FiArrowLeft />}
          variant="ghost"
          mb={4}
          onClick={() => navigate('/admin/rooms')}
        >
          Back to Rooms
        </Button>
        
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">
            Room Details: {room.name}
          </Heading>
          <Button
            as={Link}
            to={`/admin/rooms/edit/${roomId}`}
            colorScheme="brand"
            leftIcon={<FiEdit />}
          >
            Edit Room
          </Button>
        </Flex>
        
        <Grid templateColumns={{ base: '1fr', lg: '3fr 2fr' }} gap={6}>
          {/* Room Information Card */}
          <Card bg={bgColor}>
            <CardHeader pb={0}>
              <Heading size="md">Room Information</Heading>
            </CardHeader>
            <CardBody>
              <Grid templateColumns={{ base: '1fr', sm: 'repeat(2, 1fr)' }} gap={4}>
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Room Name
                  </Text>
                  <Text fontSize="md">{room.name}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Classification
                  </Text>
                  <Badge colorScheme={
                    room.classification === 'VIP' ? 'purple' : 
                    room.classification === 'ruang_rapat' ? 'orange' :
                    room.classification === 'perempuan' ? 'pink' : 'blue'
                  }>
                    {room.classification}
                  </Badge>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Rental Type
                  </Text>
                  <Badge colorScheme={room.rental_type === 'harian' ? 'green' : 'blue'}>
                    {room.rental_type}
                  </Badge>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Capacity
                  </Text>
                  <Text>{room.capacity} {room.capacity > 1 ? 'persons' : 'person'}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Price Rate
                  </Text>
                  <Text fontWeight="bold" fontSize="lg" color="brand.500">
                    Rp {room.rate?.toLocaleString()}
                    <Box as="span" fontSize="sm" fontWeight="normal" color="gray.500">
                      /{room.rental_type === 'harian' ? 'day' : 'month'}
                    </Box>
                  </Text>
                </Box>
                
                <Box gridColumn={{ sm: 'span 2' }}>
                  <Text fontWeight="bold" fontSize="sm" color="gray.500">
                    Description
                  </Text>
                  <Text>{room.description || 'No description provided'}</Text>
                </Box>
              </Grid>
            </CardBody>
          </Card>
          
          {/* Room Stats Card */}
          <Card bg={bgColor}>
            <CardHeader pb={0}>
              <Heading size="md">Room Statistics</Heading>
            </CardHeader>
            <CardBody>
              <Grid templateColumns="repeat(2, 1fr)" gap={4}>
                <Stat>
                  <StatLabel>Occupancy Rate</StatLabel>
                  <StatNumber>
                    {bookings.filter(b => 
                      b.status === 'approved' || b.status === 'completed'
                    ).length > 0 ? '100%' : '0%'}
                  </StatNumber>
                  <StatHelpText>Current period</StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel>Total Bookings</StatLabel>
                  <StatNumber>{bookings.length}</StatNumber>
                  <StatHelpText>All time</StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel>Available Days</StatLabel>
                  <StatNumber>
                    {availability.filter(a => a.is_available).length}
                  </StatNumber>
                  <StatHelpText>Next 60 days</StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel>Reserved Days</StatLabel>
                  <StatNumber>
                    {availability.filter(a => !a.is_available).length}
                  </StatNumber>
                  <StatHelpText>Next 60 days</StatHelpText>
                </Stat>
              </Grid>
            </CardBody>
          </Card>
        </Grid>
        
        {/* Add analytics section */}
        <Box mt={8}>
          <RoomAnalytics 
            room={room}
            bookings={bookings}
            availability={availability}
          />
        </Box>
        
        {/* Tabs for Availability and Occupants */}
        <Box mt={8}>
          <Tabs colorScheme="brand" variant="enclosed">
            <TabList>
              <Tab>Availability Calendar</Tab>
              <Tab>Current Occupants</Tab>
              <Tab>Occupancy Chart</Tab>
              <Tab>Booking History</Tab>
            </TabList>
            
            <TabPanels>
              {/* Availability Calendar Tab */}
              <TabPanel>
                <Box bg={bgColor} p={4} borderRadius="md" mt={2}>
                  <Heading size="md" mb={4}>Room Availability</Heading>
                  <AvailabilityCalendar 
                    availability={availability}
                    onUpdate={async (date, isAvailable) => {
                      try {
                        await roomService.updateRoomAvailability(roomId, date, isAvailable);
                        toast({
                          title: 'Availability updated',
                          status: 'success',
                          duration: 3000,
                        });
                        // Refresh data
                        fetchRoomData();
                      } catch (err) {
                        toast({
                          title: 'Failed to update availability',
                          status: 'error',
                          duration: 3000,
                        });
                      }
                    }}
                  />
                </Box>
              </TabPanel>
              
              {/* Current Occupants Tab */}
              <TabPanel>
                <Box bg={bgColor} p={4} borderRadius="md" mt={2}>
                  <Heading size="md" mb={4}>Current Occupants</Heading>
                  
                  {bookings.filter(booking => 
                    booking.status === 'approved' || booking.status === 'completed'
                  ).length === 0 ? (
                    <Text>No current occupants for this room.</Text>
                  ) : (
                    <Table variant="simple">
                      <Thead>
                        <Tr>
                          <Th>Tenant</Th>
                          <Th>Check-in</Th>
                          <Th>Check-out</Th>
                          <Th>Status</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                        {bookings
                          .filter(booking => 
                            booking.status === 'approved' || booking.status === 'completed'
                          )
                          .map(booking => (
                            <Tr key={booking.booking_id}>
                              <Td>
                                <HStack>
                                  <Avatar size="sm" name={booking.tenant?.name || 'Unknown'} />
                                  <Box>
                                    <Text fontWeight="bold">{booking.tenant?.name || 'Unknown'}</Text>
                                    <Text fontSize="sm">{booking.tenant?.email || 'No email'}</Text>
                                  </Box>
                                </HStack>
                              </Td>
                              <Td>{new Date(booking.start_date).toLocaleDateString()}</Td>
                              <Td>{new Date(booking.end_date).toLocaleDateString()}</Td>
                              <Td>
                                <Badge colorScheme={booking.status === 'approved' ? 'green' : 'blue'}>
                                  {booking.status}
                                </Badge>
                              </Td>
                            </Tr>
                          ))}
                      </Tbody>
                    </Table>
                  )}
                </Box>
              </TabPanel>
              
              {/* Occupancy Chart Tab (NEW) */}
              <TabPanel>
                <Box bg={bgColor} p={4} borderRadius="md" mt={2}>
                  <RoomOccupancyChart availability={availability} />
                </Box>
              </TabPanel>
              
              {/* Booking History Tab - Update with new component */}
              <TabPanel>
                <Box bg={bgColor} p={4} borderRadius="md" mt={2}>
                  <Heading size="md" mb={4}>Booking History</Heading>
                  <RoomOccupancyHistory bookings={bookings} />
                </Box>
              </TabPanel>
            </TabPanels>
          </Tabs>
        </Box>
      </Box>
    </DashboardLayout>
  );
};

export default RoomDetail;
