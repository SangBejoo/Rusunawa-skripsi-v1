import React, { useState, useEffect } from 'react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Flex,
  Heading,
  Text,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  useToast,
  useDisclosure,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay,
  Input,
  Select,
  HStack,
  Spinner,
  Container,
  useColorModeValue,
  TableContainer,
  InputGroup,
  InputLeftElement
} from '@chakra-ui/react';
import { 
  AddIcon, 
  ChevronDownIcon, 
  DeleteIcon, 
  EditIcon, 
  InfoIcon,
  ChevronRightIcon,
  SearchIcon,
  SettingsIcon
} from '@chakra-ui/icons';
import AdminLayout from '../../components/layout/AdminLayout';
import roomService from '../../services/roomService';

const RoomList = () => {
  const [rooms, setRooms] = useState([]);
  const [filteredRooms, setFilteredRooms] = useState([]);
  const [totalCount, setTotalCount] = useState(0);
  const [isLoading, setIsLoading] = useState(true);
  const [currentPage, setCurrentPage] = useState(1);
  const [limit] = useState(10);
  const [searchTerm, setSearchTerm] = useState('');
  const [filterClassification, setFilterClassification] = useState('');
  const [filterRentalType, setFilterRentalType] = useState('');
  const [selectedRoom, setSelectedRoom] = useState(null);

  const toast = useToast();
  const navigate = useNavigate();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();

  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');

  useEffect(() => {
    fetchRooms();
  }, [currentPage]);

  useEffect(() => {
    filterRooms();
  }, [rooms, searchTerm, filterClassification, filterRentalType]);

  const fetchRooms = async () => {
    setIsLoading(true);
    try {
      const response = await roomService.getRooms({
        page: currentPage,
        limit
      });
      
      setRooms(response.rooms || []);
      setTotalCount(response.totalCount || 0);
    } catch (error) {
      console.error('Error fetching rooms:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to fetch rooms',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsLoading(false);
    }
  };

  const filterRooms = () => {
    let filtered = [...rooms];
    
    // Apply search filter
    if (searchTerm) {
      filtered = filtered.filter(
        room => room.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
               room.description?.toLowerCase().includes(searchTerm.toLowerCase())
      );
    }
    
    // Apply classification filter
    if (filterClassification) {
      filtered = filtered.filter(
        room => room.classification.name === filterClassification
      );
    }
    
    // Apply rental type filter
    if (filterRentalType) {
      filtered = filtered.filter(
        room => room.rentalType.name === filterRentalType
      );
    }
    
    setFilteredRooms(filtered);
  };

  const handleDelete = (room) => {
    setSelectedRoom(room);
    onOpen();
  };

  const confirmDelete = async () => {
    try {
      await roomService.deleteRoom(selectedRoom.roomId);
      
      toast({
        title: 'Room deleted',
        description: `${selectedRoom.name} has been deleted successfully`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      fetchRooms(); // Refresh the list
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
    
    return (
      <Badge colorScheme={colorScheme}>
        {classification === 'perempuan' ? 'Female' : 
         classification === 'laki_laki' ? 'Male' : 
         classification === 'ruang_rapat' ? 'Meeting Room' : 
         classification}
      </Badge>
    );
  };

  const renderRentalTypeBadge = (rentalType) => {
    const colorScheme = rentalType === 'harian' ? 'orange' : 'teal';
    
    return (
      <Badge colorScheme={colorScheme}>
        {rentalType === 'harian' ? 'Daily' : 'Monthly'}
      </Badge>
    );
  };

  return (
    <AdminLayout>
      <Container maxW="container.xl" py={6}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Rooms</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Box 
          bg={bgColor} 
          borderRadius="lg"
          boxShadow="sm"
          p={6}
        >
          <Flex justify="space-between" align="center" mb={6}>
            <Heading as="h1" size="xl">Rooms</Heading>
            <Button 
              leftIcon={<AddIcon />} 
              colorScheme="brand"
              as={RouterLink}
              to="/admin/rooms/create"
            >
              Add New Room
            </Button>
          </Flex>
          
          {/* Filters */}
          <Flex 
            direction={{ base: 'column', md: 'row' }} 
            gap={4} 
            mb={6}
            p={4}
            bg={useColorModeValue('gray.50', 'gray.700')}
            borderRadius="md"
            align={{ base: 'stretch', md: 'center' }}
            wrap="wrap"
          >
            <Box flex="1" minW={{ base: '100%', md: '200px' }}>
              <InputGroup>
                <InputLeftElement pointerEvents="none">
                  <SearchIcon color="gray.300" />
                </InputLeftElement>
                <Input
                  placeholder="Search rooms..."
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                />
              </InputGroup>
            </Box>
            
            <Box flex="1" minW={{ base: '100%', md: '200px' }}>
              <Select
                placeholder="All classifications"
                value={filterClassification}
                onChange={(e) => setFilterClassification(e.target.value)}
              >
                <option value="perempuan">Female Dorm</option>
                <option value="laki_laki">Male Dorm</option>
                <option value="VIP">VIP</option>
                <option value="ruang_rapat">Meeting Room</option>
              </Select>
            </Box>
            
            <Box flex="1" minW={{ base: '100%', md: '200px' }}>
              <Select
                placeholder="All rental types"
                value={filterRentalType}
                onChange={(e) => setFilterRentalType(e.target.value)}
              >
                <option value="harian">Daily</option>
                <option value="bulanan">Monthly</option>
              </Select>
            </Box>
            
            <Button 
              onClick={() => {
                setSearchTerm('');
                setFilterClassification('');
                setFilterRentalType('');
              }}
              variant="outline"
              minW="100px"
            >
              Clear
            </Button>
          </Flex>
          
          {/* Loading state */}
          {isLoading ? (
            <Flex justify="center" align="center" py={10}>
              <Spinner size="xl" thickness="4px" color="brand.500" />
            </Flex>
          ) : (
            <>
              {/* Table */}
              <TableContainer>
                <Table variant="simple">
                  <Thead>
                    <Tr>
                      <Th>Name</Th>
                      <Th>Classification</Th>
                      <Th>Rental Type</Th>
                      <Th isNumeric>Rate</Th>
                      <Th isNumeric>Capacity</Th>
                      <Th>Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {filteredRooms.length > 0 ? (
                      filteredRooms.map((room) => (
                        <Tr key={room.roomId}>
                          <Td fontWeight="medium">{room.name}</Td>
                          <Td>{renderClassificationBadge(room.classification.name)}</Td>
                          <Td>{renderRentalTypeBadge(room.rentalType.name)}</Td>
                          <Td isNumeric>Rp {room.rate.toLocaleString()}</Td>
                          <Td isNumeric>{room.capacity || '-'}</Td>
                          <Td>
                            <Menu>
                              <MenuButton
                                as={IconButton}
                                aria-label="Options"
                                icon={<SettingsIcon />}
                                variant="ghost"
                                size="sm"
                              />
                              <MenuList>
                                <MenuItem 
                                  icon={<InfoIcon />}
                                  onClick={() => navigate(`/admin/rooms/${room.roomId}`)}
                                >
                                  View Details
                                </MenuItem>
                                <MenuItem 
                                  icon={<EditIcon />}
                                  onClick={() => navigate(`/admin/rooms/${room.roomId}/edit`)}
                                >
                                  Edit
                                </MenuItem>
                                <MenuItem 
                                  icon={<DeleteIcon />}
                                  onClick={() => handleDelete(room)}
                                  color="red.500"
                                >
                                  Delete
                                </MenuItem>
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      ))
                    ) : (
                      <Tr>
                        <Td colSpan={6} textAlign="center" py={6}>
                          <Text color="gray.500">No rooms found</Text>
                        </Td>
                      </Tr>
                    )}
                  </Tbody>
                </Table>
              </TableContainer>
              
              {/* Pagination */}
              <Flex justify="space-between" align="center" mt={6}>
                <Text color="gray.600">
                  Showing {filteredRooms.length} of {totalCount} rooms
                </Text>
                
                <HStack>
                  <Button
                    onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
                    disabled={currentPage === 1}
                    size="sm"
                  >
                    Previous
                  </Button>
                  <Text>{currentPage}</Text>
                  <Button
                    onClick={() => setCurrentPage(prev => prev + 1)}
                    disabled={rooms.length < limit || filteredRooms.length === 0}
                    size="sm"
                  >
                    Next
                  </Button>
                </HStack>
              </Flex>
            </>
          )}
        </Box>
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
              Are you sure you want to delete <strong>{selectedRoom?.name}</strong>? This action cannot be undone.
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

export default RoomList;
