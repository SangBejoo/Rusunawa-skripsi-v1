import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Spinner,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Button,
  useToast,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  Flex
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import AdminLayout from '../../components/layout/AdminLayout';
import RoomForm from '../../components/rooms/RoomForm';
import roomService from '../../services/roomService';

const EditRoom = () => {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const [features, setFeatures] = useState([]);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  useEffect(() => {
    // Fetch room data and available features
    const fetchData = async () => {
      try {
        // Fetch room details
        const roomResponse = await roomService.getRoom(roomId);
        setRoom(roomResponse.room);
        
        // Fetch available features
        const featuresResponse = await roomService.getRoomFeatures();
        setFeatures(featuresResponse.features || []);
      } catch (err) {
        console.error('Error fetching data:', err);
        setError(err.message || 'Failed to load room data');
      } finally {
        setIsLoading(false);
      }
    };
    
    fetchData();
  }, [roomId]);
  
  const handleSubmit = async (formData) => {
    setIsSubmitting(true);
    setError(null);
    
    try {
      // Add room ID to the form data
      const dataToSubmit = {
        ...formData,
        room_id: roomId
      };
      
      // Call API to update room
      const response = await roomService.updateRoom(roomId, dataToSubmit);
      
      toast({
        title: 'Success',
        description: 'Room updated successfully',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      // Navigate back to room details
      navigate(`/admin/rooms/${roomId}`);
    } catch (err) {
      console.error('Error updating room:', err);
      setError(err.message || 'Failed to update room');
      
      toast({
        title: 'Error',
        description: err.message || 'Failed to update room',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  // Handle cancel action
  const handleCancel = () => {
    navigate(`/admin/rooms/${roomId}`);
  };
  
  return (
    <AdminLayout>
      <Container maxW="container.lg" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink href="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink href="/admin/rooms">Rooms</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink href={`/admin/rooms/${roomId}`}>{room?.name || 'Room Details'}</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Edit Room</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading as="h1" size="xl" mb={6}>Edit Room</Heading>
        
        {isLoading ? (
          <Flex justify="center" py={10}>
            <Spinner size="xl" thickness="4px" />
          </Flex>
        ) : error ? (
          <Box>
            <Alert status="error" mb={4}>
              <AlertIcon />
              <AlertTitle mr={2}>Error!</AlertTitle>
              <AlertDescription>{error}</AlertDescription>
            </Alert>
            <Button onClick={() => navigate(`/admin/rooms/${roomId}`)}>
              Back to Room Details
            </Button>
          </Box>
        ) : (
          <RoomForm 
            initialData={room} 
            onSubmit={handleSubmit} 
            isSubmitting={isSubmitting}
            allFeatures={features}
            onCancel={handleCancel}
          />
        )}
      </Container>
    </AdminLayout>
  );
};

export default EditRoom;
