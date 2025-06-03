import React from 'react';
import {
  Box,
  Image,
  Badge,
  Text,
  Stack,
  Flex,
  Button,
  useColorModeValue,
  Tooltip
} from '@chakra-ui/react';
import { FaBed, FaUsers, FaMoneyBillWave } from 'react-icons/fa';
import { Link as RouterLink } from 'react-router-dom';
import { getStringValue, getClassificationString, getRentalTypeString } from '../../../utils/stringUtils';

const RoomCard = ({ room }) => {  
  // Get classification name and rental type using utility functions
  const classificationName = getClassificationString(room.classification);
  const rentalTypeName = getRentalTypeString(room.rental_type);
  
  // Default image if none provided
  const roomImage = getRoomImage(classificationName);
  
  // Format currency
  const formatter = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0
  });

  // Get badge color based on classification
  const getBadgeColor = (classification) => {
    switch(classification) {
      case 'perempuan': return 'pink';
      case 'laki_laki': return 'blue';
      case 'ruang_rapat': return 'orange';
      default: return 'gray';
    }
  };

  // Get human-readable classification
  const getClassificationLabel = (classification) => {
    switch(classification) {
      case 'perempuan': return 'Female Students';
      case 'laki_laki': return 'Male Students';
      case 'ruang_rapat': return 'Meeting Room';
      default: return classification;
    }
  };

  // Get rental period label
  const getRentalTypeLabel = (rentalType) => {
    switch(rentalType) {
      case 'harian': return 'per day';
      case 'bulanan': return 'per month';
      default: return rentalType;
    }
  };

  return (
    <Box
      maxW="sm"
      borderWidth="1px"
      borderRadius="lg"
      overflow="hidden"
      bg={useColorModeValue('white', 'gray.800')}
      transition="all 0.3s"
      _hover={{ transform: 'translateY(-5px)', shadow: 'md' }}
    >
      <Image 
        src={roomImage} 
        alt={room.name}
        height="200px"
        width="100%"
        objectFit="cover"
      />

      <Box p="6">
        <Box display="flex" alignItems="baseline">          <Badge 
            borderRadius="full" 
            px="2" 
            colorScheme={getBadgeColor(classificationName)}
          >
            {getClassificationLabel(classificationName)}
          </Badge>
          <Box
            color="gray.500"
            fontWeight="semibold"
            letterSpacing="wide"
            fontSize="xs"
            textTransform="uppercase"
            ml="2"
          >
            {room.capacity} max occupancy
          </Box>
        </Box>

        <Text
          mt="1"
          fontWeight="bold"
          as="h4"
          lineHeight="tight"
          noOfLines={1}
          fontSize="lg"
        >
          {room.name}
        </Text>

        <Stack mt={2} spacing={1}>
          <Flex align="center">
            <FaMoneyBillWave color="#38A169" />
            <Text ml={2} fontSize="md" fontWeight="bold" color="green.500">
              {formatter.format(room.rate)} <Box as="span" fontSize="sm" fontWeight="normal" color="gray.500">{getRentalTypeLabel(rentalTypeName)}</Box>
            </Text>
          </Flex>
          
          <Flex align="center">
            <FaUsers color="#4A5568" />
            <Text ml={2} fontSize="sm">
              Capacity: {room.capacity} {room.capacity > 1 ? 'persons' : 'person'}
            </Text>
          </Flex>
        </Stack>

        <Flex mt={4} justify="space-between" align="center">
          <Tooltip label={room.description || 'No description available'}>
            <Text noOfLines={1} fontSize="sm" color="gray.500">
              {room.description || 'No description available'}
            </Text>
          </Tooltip>
          
          <Button
            as={RouterLink}
            to={`/tenant/rooms/${room.room_id}`}
            colorScheme="brand"
            size="sm"
          >
            View Details
          </Button>
        </Flex>
      </Box>
    </Box>
  );
};

// Helper function to get room image based on classification
function getRoomImage(classification) {
  const classType = getStringValue(classification);
    
  switch(classType.toLowerCase()) {
    case 'perempuan':
      return 'https://images.unsplash.com/photo-1555854877-bab0e564b8d5?ixlib=rb-4.0.3';
    case 'laki_laki':
      return 'https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?ixlib=rb-4.0.3';
    case 'vip':
      return 'https://images.unsplash.com/photo-1631049307264-da0ec9d70304?ixlib=rb-4.0.3';
    case 'ruang_rapat':
      return 'https://images.unsplash.com/photo-1517502884422-41eaead166d4?ixlib=rb-4.0.3';
    default:
      return 'https://images.unsplash.com/photo-1522771739844-6a9f6d5f14af?ixlib=rb-4.0.3';
  }
}

export default RoomCard;
