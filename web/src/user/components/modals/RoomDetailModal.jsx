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
  Divider,
  Grid,
  GridItem,
  Box,
  Avatar,
  Progress,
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
  Alert,
  AlertIcon,
  Spinner,
  Center,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Image,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  useDisclosure
} from '@chakra-ui/react';
import {
  FiUsers,
  FiHome,
  FiDollarSign,
  FiCalendar,
  FiMapPin,
  FiPhone,
  FiMail,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiUserMinus,
  FiSettings,
  FiCheckCircle,
  FiAlertCircle,
  FiClock,
  FiWifi,
  FiTv,
  FiWind,
  FiZap
} from 'react-icons/fi';
import roomService from '../../services/roomService';
import { tenantService } from '../../services/tenantService';

const RoomDetailModal = ({ isOpen, onClose, room, onRoomUpdated }) => {
  const [loading, setLoading] = useState(false);
  const [occupants, setOccupants] = useState([]);
  const [roomHistory, setRoomHistory] = useState([]);
  const [maintenanceRecords, setMaintenanceRecords] = useState([]);
  const [activeTab, setActiveTab] = useState(0);
  const toast = useToast();

  useEffect(() => {
    if (isOpen && room) {
      fetchRoomDetails();
    }
  }, [isOpen, room]);

  const fetchRoomDetails = async () => {
    try {
      setLoading(true);
      const [occupantsRes, historyRes, maintenanceRes] = await Promise.all([
        roomService.getRoomOccupants(room.id),
        roomService.getRoomHistory(room.id),
        roomService.getRoomMaintenance(room.id)
      ]);

      setOccupants(occupantsRes.data || []);
      setRoomHistory(historyRes.data || []);
      setMaintenanceRecords(maintenanceRes.data || []);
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

  const handleUpdateRoomStatus = async (newStatus) => {
    try {
      await roomService.updateRoomStatus(room.id, newStatus);
      toast({
        title: 'Success',
        description: 'Room status updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onRoomUpdated();
      fetchRoomDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to update room status',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRemoveOccupant = async (tenantId) => {
    if (window.confirm('Are you sure you want to remove this occupant?')) {
      try {
        await roomService.removeOccupant(room.id, tenantId);
        toast({
          title: 'Success',
          description: 'Occupant removed successfully',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        fetchRoomDetails();
        onRoomUpdated();
      } catch (error) {
        toast({
          title: 'Error',
          description: 'Failed to remove occupant',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      }
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'available': return 'green';
      case 'occupied': return 'blue';
      case 'maintenance': return 'orange';
      case 'reserved': return 'purple';
      default: return 'gray';
    }
  };

  const getOccupancyPercentage = () => {
    if (!room || !room.capacity) return 0;
    return (occupants.length / room.capacity) * 100;
  };

  const facilities = [
    { icon: FiWifi, name: 'WiFi', available: room?.facilities?.wifi },
    { icon: FiTv, name: 'TV', available: room?.facilities?.tv },
    { icon: FiWind, name: 'AC', available: room?.facilities?.ac },
    { icon: FiZap, name: 'Power Outlets', available: room?.facilities?.power_outlets }
  ];

  if (!room) return null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <FiHome />
            <Text>Room {room.number} Details</Text>
            <Badge colorScheme={getStatusColor(room.status)} ml={2}>
              {room.status}
            </Badge>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          {loading ? (
            <Center py={8}>
              <Spinner size="xl" />
            </Center>
          ) : (
            <VStack spacing={6} align="stretch">
              {/* Room Overview */}
              <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={6}>
                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Room Information</StatLabel>
                      <StatNumber>Floor {room.floor}</StatNumber>
                      <StatHelpText>
                        {room.type} • {room.gender_type} • {room.capacity} capacity
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Monthly Rate</StatLabel>
                      <StatNumber>${room.monthly_rate?.toLocaleString()}</StatNumber>
                      <StatHelpText>Per person</StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Occupancy</StatLabel>
                      <StatNumber>{occupants.length}/{room.capacity}</StatNumber>
                      <StatHelpText>
                        <Progress 
                          value={getOccupancyPercentage()} 
                          colorScheme={getOccupancyPercentage() > 80 ? 'red' : 'blue'}
                          mt={2}
                        />
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <VStack align="start" spacing={2}>
                      <Text fontWeight="bold">Quick Actions</Text>
                      <Menu>
                        <MenuButton as={Button} rightIcon={<FiSettings />} size="sm">
                          Update Status
                        </MenuButton>
                        <MenuList>
                          <MenuItem 
                            onClick={() => handleUpdateRoomStatus('available')}
                            icon={<FiCheckCircle />}
                          >
                            Set Available
                          </MenuItem>
                          <MenuItem 
                            onClick={() => handleUpdateRoomStatus('maintenance')}
                            icon={<FiAlertCircle />}
                          >
                            Set Maintenance
                          </MenuItem>
                          <MenuItem 
                            onClick={() => handleUpdateRoomStatus('occupied')}
                            icon={<FiUsers />}
                          >
                            Set Occupied
                          </MenuItem>
                        </MenuList>
                      </Menu>
                    </VStack>
                  </CardBody>
                </Card>
              </Grid>

              {/* Facilities */}
              <Card>
                <CardHeader>
                  <Heading size="md">Room Facilities</Heading>
                </CardHeader>
                <CardBody>
                  <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4}>
                    {facilities.map((facility, index) => (
                      <HStack key={index} spacing={3}>
                        <Box
                          p={2}
                          rounded="md"
                          bg={facility.available ? 'green.100' : 'gray.100'}
                          color={facility.available ? 'green.600' : 'gray.400'}
                        >
                          <facility.icon />
                        </Box>
                        <VStack align="start" spacing={0}>
                          <Text fontSize="sm" fontWeight="medium">
                            {facility.name}
                          </Text>
                          <Text fontSize="xs" color="gray.500">
                            {facility.available ? 'Available' : 'Not Available'}
                          </Text>
                        </VStack>
                      </HStack>
                    ))}
                  </SimpleGrid>
                </CardBody>
              </Card>

              {/* Detailed Information Tabs */}
              <Tabs index={activeTab} onChange={setActiveTab}>
                <TabList>
                  <Tab>Current Occupants ({occupants.length})</Tab>
                  <Tab>Room History</Tab>
                  <Tab>Maintenance Records</Tab>
                  <Tab>Photos & Documents</Tab>
                </TabList>

                <TabPanels>
                  {/* Current Occupants */}
                  <TabPanel px={0}>
                    {occupants.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiUsers size={48} color="gray.300" />
                          <Text color="gray.500">No current occupants</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {occupants.map((occupant) => (
                          <Card key={occupant.id}>
                            <CardBody>
                              <Flex justify="space-between" align="start">
                                <HStack spacing={4}>
                                  <Avatar 
                                    size="md" 
                                    name={occupant.full_name}
                                    src={occupant.profile_photo}
                                  />
                                  <VStack align="start" spacing={1}>
                                    <Text fontWeight="bold">{occupant.full_name}</Text>
                                    <HStack spacing={4}>
                                      <HStack spacing={1}>
                                        <FiMail size={14} />
                                        <Text fontSize="sm" color="gray.600">
                                          {occupant.email}
                                        </Text>
                                      </HStack>
                                      <HStack spacing={1}>
                                        <FiPhone size={14} />
                                        <Text fontSize="sm" color="gray.600">
                                          {occupant.phone}
                                        </Text>
                                      </HStack>
                                    </HStack>
                                    <HStack spacing={4}>
                                      <Badge colorScheme="blue">
                                        {occupant.gender}
                                      </Badge>
                                      <HStack spacing={1}>
                                        <FiCalendar size={14} />
                                        <Text fontSize="sm" color="gray.600">
                                          Since {new Date(occupant.move_in_date).toLocaleDateString()}
                                        </Text>
                                      </HStack>
                                    </HStack>
                                  </VStack>
                                </HStack>
                                <Menu>
                                  <MenuButton
                                    as={IconButton}
                                    icon={<FiMoreVertical />}
                                    variant="ghost"
                                    size="sm"
                                  />
                                  <MenuList>
                                    <MenuItem icon={<FiEye />}>
                                      View Profile
                                    </MenuItem>
                                    <MenuItem 
                                      icon={<FiUserMinus />}
                                      color="red.500"
                                      onClick={() => handleRemoveOccupant(occupant.id)}
                                    >
                                      Remove from Room
                                    </MenuItem>
                                  </MenuList>
                                </Menu>
                              </Flex>
                            </CardBody>
                          </Card>
                        ))}
                      </VStack>
                    )}
                  </TabPanel>

                  {/* Room History */}
                  <TabPanel px={0}>
                    {roomHistory.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiClock size={48} color="gray.300" />
                          <Text color="gray.500">No history records</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>Date</Th>
                            <Th>Event</Th>
                            <Th>Tenant</Th>
                            <Th>Duration</Th>
                            <Th>Status</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {roomHistory.map((record) => (
                            <Tr key={record.id}>
                              <Td>{new Date(record.date).toLocaleDateString()}</Td>
                              <Td>{record.event_type}</Td>
                              <Td>{record.tenant_name}</Td>
                              <Td>{record.duration}</Td>
                              <Td>
                                <Badge colorScheme={record.status === 'completed' ? 'green' : 'orange'}>
                                  {record.status}
                                </Badge>
                              </Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    )}
                  </TabPanel>

                  {/* Maintenance Records */}
                  <TabPanel px={0}>
                    {maintenanceRecords.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiSettings size={48} color="gray.300" />
                          <Text color="gray.500">No maintenance records</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {maintenanceRecords.map((record) => (
                          <Card key={record.id}>
                            <CardBody>
                              <Flex justify="space-between" align="start">
                                <VStack align="start" spacing={2}>
                                  <Text fontWeight="bold">{record.title}</Text>
                                  <Text color="gray.600">{record.description}</Text>
                                  <HStack spacing={4}>
                                    <HStack spacing={1}>
                                      <FiCalendar size={14} />
                                      <Text fontSize="sm" color="gray.500">
                                        {new Date(record.date).toLocaleDateString()}
                                      </Text>
                                    </HStack>
                                    <Badge colorScheme={record.status === 'completed' ? 'green' : 'orange'}>
                                      {record.status}
                                    </Badge>
                                  </HStack>
                                </VStack>
                                <Text fontWeight="bold" color="red.500">
                                  ${record.cost}
                                </Text>
                              </Flex>
                            </CardBody>
                          </Card>
                        ))}
                      </VStack>
                    )}
                  </TabPanel>

                  {/* Photos & Documents */}
                  <TabPanel px={0}>
                    <VStack spacing={4} align="stretch">
                      <Text fontWeight="bold">Room Photos</Text>
                      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={4}>
                        {room.photos?.map((photo, index) => (
                          <Box key={index} rounded="md" overflow="hidden">
                            <Image 
                              src={photo.url} 
                              alt={`Room ${room.number} photo ${index + 1}`}
                              w="100%"
                              h="200px"
                              objectFit="cover"
                            />
                          </Box>
                        )) || (
                          <Text color="gray.500">No photos available</Text>
                        )}
                      </SimpleGrid>
                    </VStack>
                  </TabPanel>
                </TabPanels>
              </Tabs>
            </VStack>
          )}
        </ModalBody>

        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={onClose}>
            Close
          </Button>
          <Button colorScheme="blue" onClick={() => {/* TODO: Edit room */}}>
            Edit Room
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default RoomDetailModal;
