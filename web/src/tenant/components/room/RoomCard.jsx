import React, { useEffect, useState } from 'react';
import {
  Box,
  Image,
  Badge,
  Text,
  Stack,
  Heading,
  Flex,
  Button,
  useColorModeValue,
  Icon,
  HStack,
  AspectRatio,
  Tooltip,
  Progress
} from '@chakra-ui/react';
import { FaBed, FaUsers } from 'react-icons/fa';
import { MdLocationOn, MdPerson, MdTimer, MdHome, MdHotel } from 'react-icons/md';
import roomService from '../../services/roomService';
import { getFormattedRoomPrice, getRoomTypeDisplay, getRoomCapacityText } from '../../utils/roomUtils';
import { defaultImages, getDefaultRoomImage } from '../../utils/imageUtils';

/**
 * RoomCard component displays a room in a card format
 * 
 * @param {Object} props - Component props
 * @param {Object} props.room - Room data
 * @returns {JSX.Element} Room card component
 */
const RoomCard = ({ room, onClick }) => {
  // Hooks must be called at the top level
  const cardBg = useColorModeValue('white', 'gray.700');
  const cardBorder = useColorModeValue('gray.200', 'gray.600');
  const textColor = useColorModeValue('gray.600', 'gray.400');
  
  const [occupancyStatus, setOccupancyStatus] = useState(null);
  const [isLoading, setIsLoading] = useState(false);
  
  useEffect(() => {
    const fetchOccupancyStatus = async () => {
      if (room && room.roomId) {
        setIsLoading(true);
        try {
          const response = await roomService.getRoomOccupancyStatus(room.roomId);
          setOccupancyStatus(response.occupancy);
        } catch (error) {
          console.error("Error fetching occupancy status:", error);
          // Set default occupancy data if API fails
          if (room.capacity) {
            setOccupancyStatus({
              capacity: room.capacity,
              occupied_slots: 0,
              available_slots: room.capacity,
              occupancy_percentage: 0,
              is_fully_booked: false
            });
          }
        } finally {
          setIsLoading(false);
        }
      }
    };
    
    fetchOccupancyStatus();
  }, [room]);
  
  // Early return guard for room prop
  if (!room) {
    // Or return a placeholder/skeleton component
    return null; 
  }
  
  const {
    roomId,
    name,
    classification,
    rentalType,
    rate,
    capacity,
    description,
    amenities = []
  } = room;
  
  // Determine room image based on classification
  const roomImage = defaultImages[classification?.name] || defaultImages.perempuan;
  
  // Get room type display info
  const classInfo = getRoomTypeDisplay(classification?.name || '');
  
  // Determine if this is a meeting room
  const isMeetingRoom = classification?.name === 'ruang_rapat';
  
  // Get room features directly from the provided amenities
  const hasAC = amenities.some(a => a.feature?.name === 'AC');
  const hasBathroom = amenities.some(a => a.feature?.name === 'private_bathroom');
  
  // Get occupancy status badge
  const getOccupancyBadge = () => {
    if (!occupancyStatus || classification?.name === 'ruang_rapat') return null;
    
    if (occupancyStatus.is_fully_booked) {
      return <Badge colorScheme="red" ml={2}>Fully Booked</Badge>;
    } else if (occupancyStatus.occupied_slots > 0) {
      return <Badge colorScheme="orange" ml={2}>Partially Booked</Badge>;
    } else {
      return <Badge colorScheme="green" ml={2}>Available</Badge>;
    }
  };
  
  // Fallback image URL
  const imageUrl = room.imageUrl || getDefaultRoomImage(room);
  
  return (
    <Box
      borderWidth="1px"
      borderRadius="lg"
      overflow="hidden"
      bg={cardBg}
      borderColor={cardBorder}
      boxShadow="md"
      transition="all 0.3s"
      _hover={{ boxShadow: 'lg', transform: 'translateY(-5px)' }}
      onClick={() => onClick(room.roomId)} // Ensure onClick is called with roomId
      cursor="pointer"
      display="flex"
      flexDirection="column"
      height="100%"
    >
      {/* Room Image */}
      <AspectRatio ratio={16 / 9}>
        <Image 
          src={imageUrl} 
          alt={name} 
          objectFit="cover"
          fallbackSrc={defaultImages.default}
        />
      </AspectRatio>
      
      <Box p={5} flex="1" display="flex" flexDirection="column">
        {/* Room Type Badge with Occupancy Status */}
        <Flex align="center" mb={2}>
          <Badge 
            colorScheme={classInfo.color} 
            alignSelf="flex-start"
          >
            {classInfo.label}
          </Badge>
          {getOccupancyBadge()}
        </Flex>
        
        {/* Room Name */}
        <Heading as="h3" size="md" mb={2}>
          {name}
        </Heading>
        
        {/* Rate - with formatted price display */}
        <Flex align="center" mb={3}>
          <Text fontWeight="bold" fontSize="xl">
            {getFormattedRoomPrice(room)}
          </Text>
        </Flex>
        
        {/* Description */}
        <Text 
          color="gray.600" 
          fontSize="sm" 
          noOfLines={2} 
          mb={4}
          flex="1"
        >
          {description || 'No description provided for this room.'}
        </Text>
        
        {/* Features */}
        <Stack spacing={2} mt="auto">
          {/* Only show capacity for non-meeting rooms */}
          <HStack>
            {!isMeetingRoom && (
              <Flex align="center">
                <MdPerson />
                <Text ml={1} fontSize="sm">{getRoomCapacityText(room)}</Text>
              </Flex>
            )}
            
            {rentalType && (
              <Flex align="center" ml={3}>
                <MdTimer />
                <Text ml={1} fontSize="sm">
                  {rentalType.name === 'harian' ? 'Harian' : 'Bulanan'}
                </Text>
              </Flex>
            )}
          </HStack>
          
          {/* Occupancy information for dorms */}
          {occupancyStatus && classification?.name !== 'ruang_rapat' && (
            <Tooltip 
              label={`${occupancyStatus.occupied_slots} out of ${occupancyStatus.capacity} beds occupied`} 
              hasArrow
            >
              <Box>
                <Flex align="center" justify="space-between" mt={1}>
                  <Flex align="center">
                    <MdHotel />
                    <Text ml={1} fontSize="sm">Occupancy:</Text>
                  </Flex>
                  <Text fontSize="sm" fontWeight="medium">
                    {occupancyStatus.occupied_slots}/{occupancyStatus.capacity}
                  </Text>
                </Flex>
                <Progress 
                  value={occupancyStatus.occupancy_percentage} 
                  size="xs" 
                  colorScheme={
                    occupancyStatus.occupancy_percentage >= 100 ? "red" :
                    occupancyStatus.occupancy_percentage > 50 ? "orange" : "green"
                  }
                  mt={1}
                  borderRadius="full"
                />
              </Box>
            </Tooltip>
          )}
          
          <HStack>
            {hasAC && (
              <Badge colorScheme="blue" variant="subtle">AC</Badge>
            )}
            {hasBathroom && (
              <Badge colorScheme="green" variant="subtle">Private Bathroom</Badge>
            )}
          </HStack>
          
          <Button 
            mt={4} 
            colorScheme="blue" 
            onClick={onClick} 
            size="sm"
          >
            View Details
          </Button>
        </Stack>
      </Box>
    </Box>
  );
};

export default RoomCard;
