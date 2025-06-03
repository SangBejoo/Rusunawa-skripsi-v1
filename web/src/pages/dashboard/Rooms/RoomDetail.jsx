import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  Text,
  Button,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Flex,
  Badge,
  Divider,
  Card,
  CardHeader,
  CardBody,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Avatar,
  HStack,
  VStack,
  Icon,
  Spinner,
  Alert,
  AlertIcon,
  useColorModeValue,
  Stack,
  Progress,
  Tab,
  Tabs,
  TabList,
  TabPanel,
  TabPanels,
  UnorderedList,
  ListItem,
} from '@chakra-ui/react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import {
  FiArrowLeft,
  FiEdit,
  FiHome,
  FiUser,
  FiUsers,
  FiCalendar,
  FiDollarSign,
  FiBriefcase,
  FiClock,
  FiCheckCircle,
  FiXCircle,
} from 'react-icons/fi';
import roomService from '../../../services/roomService';
import bookingService from '../../../services/bookingService';

// Add helper function to safely extract string values from objects
const getStringValue = (obj, property = 'name') => {
  if (!obj) return '';
  return typeof obj === 'object' ? obj[property] || '' : obj;
};

const RoomDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [room, setRoom] = useState(null);
  const [currentOccupants, setCurrentOccupants] = useState([]);
  const [bookingHistory, setBookingHistory] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [occupancyStats, setOccupancyStats] = useState({
    occupancyRate: 0,
    daysOccupied: 0,
    totalBookings: 0,
    averageStay: 0,
  });
  
  // Move all useColorModeValue hooks to the top level
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const tabHeaderBg = useColorModeValue('gray.50', 'gray.700');
  const iconColor = useColorModeValue('brand.500', 'brand.200');

  useEffect(() => {
    fetchRoomDetails();
  }, [id]);

  const fetchRoomDetails = async () => {
    setLoading(true);
    try {
      // 1. Fetch room details
      const roomResponse = await roomService.getRoom(id);
      console.log('Room data from API:', roomResponse);
      
      // Extract the room data from the nested structure (roomResponse.room)
      const roomData = roomResponse.room;
      
      if (!roomData || !roomData.roomId) {
        // Try alternative ways to access room data if it's still nested or has different field names
        if (roomResponse.room && (roomResponse.room.roomId || roomResponse.room.room_id)) {
          // If we have room data but it's using a different field name
          const extractedRoom = roomResponse.room;
          extractedRoom.roomId = extractedRoom.roomId || extractedRoom.room_id;
          setRoom(extractedRoom);
        } else {
          console.error('Invalid room data structure:', roomResponse);
          throw new Error('Invalid room data structure');
        }
      } else {
        // Set the room data directly
        setRoom(roomData);
      }
      
      // 2. Get related booking data to extract more information
      try {
        // Find bookings for this room to extract occupants and history
        const bookingsResponse = await bookingService.getBookings(1, 100, { room_id: id });
        console.log('Bookings for room:', bookingsResponse);
        
        if (bookingsResponse && Array.isArray(bookingsResponse.bookings)) {
          // Find current/active bookings to determine occupants
          const activeBookings = bookingsResponse.bookings.filter(
            b => b.status === 'approved' || b.status === 'pending'
          );
          
          // Extract tenant data from active bookings as occupants
          const extractedOccupants = activeBookings.map(booking => ({
            id: booking.tenant?.tenantId || booking.tenant?.id,
            tenant_id: booking.tenant?.tenantId || booking.tenant?.id,
            name: booking.tenant?.user?.fullName || booking.tenant?.name || 'Unknown',
            email: booking.tenant?.user?.email || booking.tenant?.email || '',
            tenant_type: booking.tenant?.tenantType?.name || booking.tenant?.type || 'Unknown type',
            check_in: booking.startDate || booking.start_date,
            check_out: booking.endDate || booking.end_date
          }));
          
          setCurrentOccupants(extractedOccupants);
          
          // Use all bookings for history
          const processedHistory = bookingsResponse.bookings.map(booking => ({
            booking_id: booking.bookingId || booking.id,
            tenant: {
              name: booking.tenant?.user?.fullName || booking.tenant?.name || 'Unknown',
              email: booking.tenant?.user?.email || booking.tenant?.email || ''
            },
            check_in: booking.startDate || booking.start_date,
            check_out: booking.endDate || booking.end_date,
            status: booking.status || 'unknown',
            created_at: booking.createdAt,
            updated_at: booking.updatedAt
          }));
          
          setBookingHistory(processedHistory);
          
          // Calculate simple occupancy statistics from booking data
          const now = new Date();
          const totalBookings = bookingsResponse.bookings.length;
          
          // Calculate days occupied from booking durations
          let totalDaysBooked = 0;
          bookingsResponse.bookings.forEach(booking => {
            const startDate = new Date(booking.startDate || booking.start_date);
            const endDate = new Date(booking.endDate || booking.end_date);
            const days = Math.max(0, Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24)));
            totalDaysBooked += days;
          });
          
          // Calculate average stay
          const avgStay = totalBookings > 0 ? Math.round(totalDaysBooked / totalBookings) : 0;
          
          // Calculate rough occupancy rate (as percentage of days occupied in last 365 days)
          const occupancyRate = Math.min(100, Math.round((totalDaysBooked / 365) * 100));
          
          setOccupancyStats({
            occupancyRate,
            daysOccupied: totalDaysBooked,
            totalBookings,
            averageStay: avgStay
          });
          
          // Also ensure room has amenities list if it's in the booking data
          if (bookingsResponse.bookings.length > 0 && 
              bookingsResponse.bookings[0].room && 
              bookingsResponse.bookings[0].room.amenities) {
            
            const roomWithAmenities = {
              ...roomData,
              amenities: bookingsResponse.bookings[0].room.amenities
            };
            
            // Update room data with amenities
            setRoom(roomWithAmenities);
          }
        }
      } catch (bookingError) {
        console.warn('Could not fetch booking data for room:', bookingError);
        // Don't fail completely - continue with what we have
      }
      
    } catch (err) {
      console.error('Failed to fetch room details:', err);
      setError(err.message || 'Failed to load room details');
    } finally {
      setLoading(false);
    }
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'N/A';
    return new Date(dateString).toLocaleDateString('en-US', { 
      year: 'numeric', 
      month: 'long', 
      day: 'numeric' 
    });
  };
  
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'occupied': return 'orange';
      case 'available': return 'green';
      case 'maintenance': return 'red';
      case 'reserved': return 'blue';
      case 'completed': return 'gray';
      case 'pending': return 'yellow';
      case 'approved': return 'teal';
      case 'cancelled': return 'red';
      case 'rejected': return 'red';
      default: return 'gray';
    }
  };
  
  const getRoomTypeLabel = (classification) => {
    // Extract the string value from classification (which might be an object)
    const classValue = getStringValue(classification);
    
    switch (classValue) {
      case 'perempuan': return 'Female Student Dormitory';
      case 'laki_laki': return 'Male Student Dormitory';
      case 'non_mahasiswa': return 'Non-Student Accommodation';
      case 'ruang_rapat': return 'Meeting Room';
      default: return classValue;
    }
  };

  // Helper function to get pricing details based on classification and rental type
  const getPricingDetails = () => {
    if (!room) return { rate: 0, perWhat: 'day' };
    
    const rateValue = room.rate || 0;
    const rentalType = room.rental_type === 'bulanan' ? 'month' : 'day';
    
    return { rate: rateValue, perWhat: rentalType };
  };

  const renderAmenities = () => {
    if (!room || !room.amenities || room.amenities.length === 0) {
      return (
        <Text color="gray.500" fontStyle="italic">No amenities available for this room.</Text>
      );
    }

    return (
      <VStack align="stretch" spacing={2}>
        {room.amenities.map((amenity) => (
          <HStack 
            key={amenity.feature_id || amenity.featureId} 
            p={2} 
            borderWidth="1px" 
            borderRadius="md"
            justify="space-between"
            bg="gray.50"
          >
            <HStack>
              <Badge colorScheme="blue" p={1}>
                {amenity.quantity}x
              </Badge>
              <Text fontWeight="medium">
                {amenity.feature?.name || "Unknown Feature"}
              </Text>
            </HStack>
            <Text color="gray.600" fontSize="sm">
              {amenity.feature?.description || "No description"}
            </Text>
          </HStack>
        ))}
      </VStack>
    );
  };

  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" height="500px">
          <Spinner size="xl" color="brand.500" />
        </Flex>
      </DashboardLayout>
    );
  }

  if (error || !room) {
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
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error || 'Failed to load room details'}
          </Alert>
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
        
        <Flex 
          justifyContent="space-between" 
          alignItems="center" 
          mb={6}
          flexWrap={{ base: 'wrap', md: 'nowrap' }}
          gap={4}
        >
          <Box>
            <Heading as="h1" size="lg">{room.name}</Heading>
            <HStack mt={1}>
              <Badge colorScheme="purple" fontSize="sm">
                {getRoomTypeLabel(room.classification)}
              </Badge>
              <Badge colorScheme="blue" fontSize="sm">
                {getStringValue(room.rental_type) === 'harian' ? 'Daily Rental' : 'Monthly Rental'}
              </Badge>
            </HStack>
          </Box>

          <HStack>
            <Button 
              as={Link}
              to={`/admin/rooms/${id}/edit`}
              leftIcon={<FiEdit />}
              colorScheme="brand"
              variant="outline"
            >
              Edit Room
            </Button>
          </HStack>
        </Flex>

        <SimpleGrid columns={{ base: 1, lg: 3 }} spacing={5} mb={8}>
          <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
            <CardBody p={5}>
              <Flex align="center" mb={4}>
                <Icon as={FiHome} boxSize={6} color="brand.500" mr={2} />
                <Heading size="md">Room Information</Heading>
              </Flex>
              <Divider mb={4} />
              
              <SimpleGrid columns={2} spacing={4}>
                <Stat>
                  <StatLabel fontSize="sm">Room Rate</StatLabel>
                  <StatNumber fontSize="xl">{formatCurrency(room.rate)}</StatNumber>
                  <StatHelpText>Per {getStringValue(room.rental_type) === 'bulanan' ? 'month' : 'day'}</StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel fontSize="sm">Capacity</StatLabel>
                  <StatNumber fontSize="xl">{room.capacity || 4}</StatNumber>
                  <StatHelpText>Max occupants</StatHelpText>
                </Stat>
                
                <Box>
                  <Text fontWeight="semibold" mb={1}>Room Type</Text>
                  <Text>{getRoomTypeLabel(room.classification)}</Text>
                </Box>
                
                <Box>
                  <Text fontWeight="semibold" mb={1}>Current Status</Text>
                  <Badge colorScheme={getStatusColor(currentOccupants.length > 0 ? 'occupied' : 'available')}>
                    {currentOccupants.length > 0 ? 'Occupied' : 'Available'}
                  </Badge>
                </Box>
              </SimpleGrid>
              
              <Box mt={4}>
                <Text fontWeight="semibold" mb={1}>Description</Text>
                <Text>{room.description || 'No description provided.'}</Text>
              </Box>
            </CardBody>
          </Card>
          
          <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
            <CardBody p={5}>
              <Flex align="center" mb={4}>
                <Icon as={FiUsers} boxSize={6} color="brand.500" mr={2} />
                <Heading size="md">Current Occupancy</Heading>
              </Flex>
              <Divider mb={4} />
              
              {currentOccupants.length > 0 ? (
                <VStack align="stretch" spacing={3}>
                  {currentOccupants.map((occupant, index) => (
                    <Flex 
                      key={occupant.id || index} 
                      p={3} 
                      borderWidth="1px" 
                      borderRadius="md" 
                      alignItems="center"
                      borderColor={borderColor}
                    >
                      <Avatar name={occupant.name} size="md" mr={3} />
                      <Box>
                        <Text fontWeight="bold">{occupant.name}</Text>
                        <Text fontSize="sm">{occupant.email}</Text>
                        <HStack fontSize="sm" color="gray.500" mt={1}>
                          <Text>{occupant.tenant_type}</Text>
                          <Text>•</Text>
                          <Text>
                            {formatDate(occupant.check_in)} - {formatDate(occupant.check_out)}
                          </Text>
                        </HStack>
                      </Box>
                      
                      <Button 
                        as={Link}
                        to={`/admin/tenants/view/${occupant.id}`}
                        size="sm"
                        ml="auto"
                        variant="ghost"
                      >
                        View
                      </Button>
                    </Flex>
                  ))}
                </VStack>
              ) : (
                <Flex
                  direction="column"
                  align="center"
                  justify="center"
                  p={6}
                  borderWidth="1px"
                  borderRadius="md"
                  borderColor={borderColor}
                  borderStyle="dashed"
                >
                  <Icon as={FiUsers} boxSize={8} color="gray.400" mb={2} />
                  <Text align="center">
                    No current occupants in this room.
                  </Text>
                </Flex>
              )}
              
              <Flex align="center" justify="space-between" mt={4}>
                <Text>Occupancy Rate:</Text>
                <HStack width="60%">
                  <Progress 
                    value={(currentOccupants.length / room.capacity) * 100} 
                    width="full" 
                    colorScheme="brand" 
                    borderRadius="full" 
                    size="sm" 
                  />
                  <Text fontWeight="bold" minWidth="45px" textAlign="right">
                    {Math.round((currentOccupants.length / room.capacity) * 100)}%
                  </Text>
                </HStack>
              </Flex>
            </CardBody>
          </Card>
          
          <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
            <CardBody p={5}>
              <Flex align="center" mb={4}>
                <Icon as={FiCalendar} boxSize={6} color="brand.500" mr={2} />
                <Heading size="md">Occupancy Stats</Heading>
              </Flex>
              <Divider mb={4} />
              
              <SimpleGrid columns={1} spacing={4}>
                <Stat>
                  <StatLabel fontSize="sm">Historical Occupancy Rate</StatLabel>
                  <StatNumber fontSize="xl">{Math.round(occupancyStats.occupancyRate)}%</StatNumber>
                  <StatHelpText>
                    <HStack spacing={0}>
                      <Icon as={FiCheckCircle} color="green.500" mr={1} />
                      <Text>Days occupied: {occupancyStats.daysOccupied}</Text>
                    </HStack>
                  </StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel fontSize="sm">Total Bookings</StatLabel>
                  <StatNumber fontSize="xl">{occupancyStats.totalBookings}</StatNumber>
                  <StatHelpText>
                    <HStack spacing={0}>
                      <Icon as={FiClock} color="brand.500" mr={1} />
                      <Text>Avg. stay: {occupancyStats.averageStay} days</Text>
                    </HStack>
                  </StatHelpText>
                </Stat>
                
                <Stat>
                  <StatLabel fontSize="sm">Revenue Generated</StatLabel>
                  <StatNumber fontSize="xl">{formatCurrency(room.rate * occupancyStats.daysOccupied)}</StatNumber>
                  <StatHelpText>Based on current rate</StatHelpText>
                </Stat>
              </SimpleGrid>
            </CardBody>
          </Card>
        </SimpleGrid>
        
        <Tabs colorScheme="brand" mb={8}>
          <TabList>
            <Tab>Room Details</Tab>
            <Tab>Booking History</Tab>
          </TabList>
          
          <TabPanels>
            <TabPanel px={0}>
              <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
                <CardHeader bg={tabHeaderBg} py={4}>
                  <Heading size="md">Detailed Room Information</Heading>
                </CardHeader>
                <CardBody>
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                    <Box>
                      <Flex 
                        direction="column"
                        justifyContent="center" 
                        alignItems="center"
                        bg={tabHeaderBg}
                        borderRadius="md"
                        height="300px"
                        width="100%"
                        mb={4}
                      >
                        <Icon 
                          as={FiHome} 
                          boxSize="80px" 
                          color={iconColor} 
                          opacity={0.8} 
                          p={4}
                        />
                        <Text fontWeight="bold" mt={2}>{room.name}</Text>
                        <Text color="gray.500">{getRoomTypeLabel(room.classification)}</Text>
                      </Flex>
                      
                      <VStack align="start" spacing={3}>
                        <Box>
                          <Text fontWeight="bold">Room ID</Text>
                          <Text>{room.room_id || room.roomId}</Text>
                        </Box>
                        
                        <Box>
                          <Text fontWeight="bold">Room Created On</Text>
                          <Text>{formatDate(room.created_at || room.createdAt)}</Text>
                        </Box>
                      </VStack>
                    </Box>
                    
                    <Box>
                      <Heading size="sm" mb={4}>Features & Amenities</Heading>
                      
                      <VStack align="start" spacing={4}>
                        <Box>
                          <Heading size="xs" mb={2}>Room Specifications</Heading>
                          <SimpleGrid columns={2} spacing={3}>
                            <HStack>
                              <Icon as={FiHome} color="brand.500" />
                              <Text>Room Type: {getRoomTypeLabel(room.classification)}</Text>
                            </HStack>
                            
                            <HStack>
                              <Icon as={FiUsers} color="brand.500" />
                              <Text>Capacity: {room.capacity || 4} persons</Text>
                            </HStack>
                            
                            <HStack>
                              <Box as="span" fontWeight="bold" mr={1}>Rp</Box>
                              <Text>Rate: {formatCurrency(room.rate)}/{getStringValue(room.rental_type) === 'bulanan' ? 'month' : 'day'}</Text>
                            </HStack>
                            
                            <HStack>
                              <Icon as={FiBriefcase} color="brand.500" />
                              <Text>Rental Type: {getStringValue(room.rental_type) === 'bulanan' ? 'Monthly' : 'Daily'}</Text>
                            </HStack>
                          </SimpleGrid>
                        </Box>
                        
                        <Divider />
                        
                        <Box width="100%">
                          <Heading size="xs" mb={2}>Description</Heading>
                          <Text whiteSpace="pre-wrap">{room.description || 'No detailed description available for this room.'}</Text>
                        </Box>
                        
                        <Divider />
                        
                        {/* Room Amenities Section */}
                        <Box width="100%">
                          <Heading size="xs" mb={2}>Room Amenities</Heading>
                          {room.amenities && room.amenities.length > 0 ? (
                            <SimpleGrid columns={2} spacing={3}>
                              {room.amenities.map((amenity) => (
                                <HStack key={amenity.featureId || amenity.feature_id}>
                                  <Badge colorScheme="blue" mr={2}>
                                    {amenity.quantity}×
                                  </Badge>
                                  <Text>
                                    {amenity.feature?.name || `Feature #${amenity.featureId || amenity.feature_id}`}
                                  </Text>
                                </HStack>
                              ))}
                            </SimpleGrid>
                          ) : (
                            <Text color="gray.500">No amenities listed for this room</Text>
                          )}
                        </Box>
                        
                        <Divider />
                        
                        <Box width="100%">
                          <Heading size="xs" mb={2}>Rules & Policies</Heading>
                          <UnorderedList spacing={2}>
                            <ListItem>Check-in time: 2:00 PM</ListItem>
                            <ListItem>Check-out time: 12:00 PM</ListItem>
                            <ListItem>No smoking allowed</ListItem>
                            <ListItem>Quiet hours: 10:00 PM - 6:00 AM</ListItem>
                            <ListItem>Visitors must register at front desk</ListItem>
                          </UnorderedList>
                        </Box>
                      </VStack>
                    </Box>
                  </SimpleGrid>
                </CardBody>
              </Card>
            </TabPanel>
            
            <TabPanel px={0}>
              <Card bg={bgColor} boxShadow="sm" borderWidth="1px" borderColor={borderColor}>
                <CardHeader bg={tabHeaderBg} py={4}>
                  <Heading size="md">Booking History</Heading>
                </CardHeader>
                <CardBody overflowX="auto">
                  {bookingHistory.length > 0 ? (
                    <Table variant="simple" size="sm">
                      <Thead>
                        <Tr>
                          <Th>Tenant</Th>
                          <Th>Check-in</Th>
                          <Th>Check-out</Th>
                          <Th>Duration</Th>
                          <Th>Status</Th>
                          <Th>Booking ID</Th>
                          <Th>Actions</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                        {bookingHistory.map((booking) => {
                          const startDate = new Date(booking.check_in || booking.start_date || booking.checkIn);
                          const endDate = new Date(booking.check_out || booking.end_date || booking.checkOut);
                          const duration = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
                          const bookingId = booking.booking_id || booking.id || booking.bookingId;
                          
                          return (
                            <Tr key={bookingId}>
                              <Td>
                                <HStack>
                                  <Avatar size="sm" name={booking.tenant?.name} src="" />
                                  <Box>
                                    <Text fontWeight="medium">{booking.tenant?.name || 'Unknown Tenant'}</Text>
                                    <Text fontSize="xs" color="gray.500">{booking.tenant?.email || ''}</Text>
                                  </Box>
                                </HStack>
                              </Td>
                              <Td whiteSpace="nowrap">
                                {formatDate(booking.check_in || booking.start_date || booking.checkIn)}
                              </Td>
                              <Td whiteSpace="nowrap">
                                {formatDate(booking.check_out || booking.end_date || booking.checkOut)}
                              </Td>
                              <Td>{duration} {duration === 1 ? 'day' : 'days'}</Td>
                              <Td>
                                <Badge colorScheme={getStatusColor(booking.status)}>
                                  {booking.status}
                                </Badge>
                              </Td>
                              <Td>#{bookingId}</Td>
                              <Td>
                                <Button 
                                  as={Link} 
                                  to={`/admin/bookings/${bookingId}`}
                                  size="sm"
                                  variant="ghost"
                                >
                                  View
                                </Button>
                              </Td>
                            </Tr>
                          );
                        })}
                      </Tbody>
                    </Table>
                  ) : (
                    <Flex
                      direction="column"
                      align="center"
                      justify="center"
                      p={6}
                    >
                      <Icon as={FiCalendar} boxSize={8} color="gray.400" mb={2} />
                      <Text align="center">
                        No booking history found for this room.
                      </Text>
                    </Flex>
                  )}
                </CardBody>
              </Card>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>
    </DashboardLayout>
  );
};

export default RoomDetail;
