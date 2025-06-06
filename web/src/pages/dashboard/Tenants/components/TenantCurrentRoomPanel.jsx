import React, { useState, useEffect } from 'react';
import {
  Box,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Text,
  Button,
  Badge,
  VStack,
  HStack,
  Image,
  Flex,
  Spinner,
  Alert,
  AlertIcon,
  useColorModeValue,
  Divider
} from '@chakra-ui/react';
import { ViewIcon } from '@chakra-ui/icons';
import { useNavigate } from 'react-router-dom';
import api from '../../../../utils/api';
import { formatDate, formatCurrency } from '../../../../utils/formatters';

const TenantCurrentRoomPanel = ({ tenantId }) => {
  const [currentRoom, setCurrentRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  
  const navigate = useNavigate();
  
  const cardBg = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    // Check if tenantId is valid before making API call
    if (!tenantId) {
      console.error('TenantCurrentRoomPanel: Invalid tenant ID', tenantId);
      setLoading(false);
      // We'll just set currentRoom to null which will show "not currently occupying" message
      setCurrentRoom(null);
      return;
    }
    fetchCurrentRoom();
  }, [tenantId]);
  
  const fetchCurrentRoom = async () => {
    try {
      setLoading(true);
      console.log('Fetching current room for tenant ID:', tenantId);
      const response = await api.get(`/v1/tenants/${tenantId}/current-room`);
      setCurrentRoom(response.data.room);
      setError(null);
    } catch (error) {
      console.error('Failed to fetch current room:', error);
      // Don't show error, just set to null
      setCurrentRoom(null);
    } finally {
      setLoading(false);
    }
  };
  
  const handleViewRoom = () => {
    if (currentRoom && currentRoom.id) {
      navigate(`/admin/rooms/${currentRoom.id}`);
    }
  };
  
  // If we're still loading, show a spinner
  if (loading) {
    return (
      <Card variant="outline" bg={cardBg} boxShadow="sm" mb={4}>
        <CardHeader pb={0}>
          <Heading size="md">Current Room</Heading>
        </CardHeader>
        <CardBody>
          <Flex justify="center" py={4}>
            <Spinner />
          </Flex>
        </CardBody>
      </Card>
    );
  }
  
  // If there's no current room, show this message
  if (!currentRoom) {
    return (
      <Card variant="outline" bg={cardBg} boxShadow="sm" mb={4}>
        <CardHeader pb={0}>
          <Heading size="md">Current Room</Heading>
        </CardHeader>
        <CardBody>
          <Alert status="info" borderRadius="md">
            <AlertIcon />
            Tenant is not currently occupying any room.
          </Alert>
        </CardBody>
      </Card>
    );
  }
  
  return (
    <Card variant="outline" bg={cardBg} boxShadow="sm" mb={4}>
      <CardHeader pb={0}>
        <Heading size="md">Current Room</Heading>
      </CardHeader>
      
      <CardBody>
        <VStack spacing={4} align="start">
          {currentRoom.images && currentRoom.images.length > 0 ? (
            <Image 
              src={currentRoom.images[0]} 
              alt={currentRoom.name}
              borderRadius="md"
              width="100%"
              height="200px"
              objectFit="cover"
            />
          ) : (
            <Image 
              src="https://images.unsplash.com/photo-1522771739844-6a9f6d5f14af"
              alt="Default room image"
              borderRadius="md"
              width="100%"
              height="200px"
              objectFit="cover"
            />
          )}
          
          <Box width="100%">
            <Heading size="md" mb={2}>{currentRoom.name}</Heading>
            
            <Badge colorScheme="blue" mb={3}>
              {currentRoom.classification || 'Standard Room'}
            </Badge>
            
            <Divider my={3} />
            
            <VStack spacing={3} align="start">
              <HStack justifyContent="space-between" width="100%">
                <Text fontWeight="medium">Check-in Date:</Text>
                <Text>{formatDate(currentRoom.check_in)}</Text>
              </HStack>
              
              <HStack justifyContent="space-between" width="100%">
                <Text fontWeight="medium">Check-out Date:</Text>
                <Text>{formatDate(currentRoom.check_out)}</Text>
              </HStack>
              
              <HStack justifyContent="space-between" width="100%">
                <Text fontWeight="medium">Rate:</Text>
                <Text>{formatCurrency(currentRoom.rate)} / {currentRoom.rental_type || 'month'}</Text>
              </HStack>
              
              <Button 
                leftIcon={<ViewIcon />}
                colorScheme="brand"
                size="sm"
                onClick={handleViewRoom}
                mt={2}
                alignSelf="flex-end"
              >
                View Room Details
              </Button>
            </VStack>
          </Box>
        </VStack>
      </CardBody>
    </Card>
  );
};

export default TenantCurrentRoomPanel;
