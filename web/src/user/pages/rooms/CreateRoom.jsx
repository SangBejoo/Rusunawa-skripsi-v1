import React, { useState, useEffect } from 'react';
import { useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  useToast,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Button
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import RoomForm from '../../components/rooms/RoomForm';
import AdminLayout from '../../components/layout/AdminLayout';
import roomService from '../../services/roomService';

const CreateRoom = () => {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [features, setFeatures] = useState([]);
  const [error, setError] = useState(null);
  const navigate = useNavigate();
  const toast = useToast();

  // Fetch available features on mount
  useEffect(() => {
    const fetchFeatures = async () => {
      try {
        const response = await roomService.getRoomFeatures();
        setFeatures(response.features || []);
      } catch (error) {
        console.error('Error fetching room features:', error);
        toast({
          title: 'Error',
          description: 'Failed to load room features.',
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
      }
    };

    fetchFeatures();
  }, [toast]);

  const handleSubmit = async (formData) => {
    setIsSubmitting(true);
    setError(null);
    
    try {
      console.log('Submitting room data:', formData);
      
      // Ensure amenities is properly formatted
      if (Array.isArray(formData.amenities)) {
        // Make sure each feature_id is a number, not a string
        formData.amenities = formData.amenities.map(amenity => ({
          ...amenity,
          feature_id: Number(amenity.feature_id)
        }));
      }

      // Make sure classification_id and rental_type_id are numbers
      formData.classification_id = Number(formData.classification_id);
      formData.rental_type_id = Number(formData.rental_type_id);
      
      // If capacity is null, ensure it's sent as null not as a string
      if (formData.capacity === null || formData.capacity === '') {
        formData.capacity = null;
      } else {
        formData.capacity = Number(formData.capacity);
      }
      
      const response = await roomService.createRoom(formData);
      
      toast({
        title: 'Success',
        description: response.status?.message || 'Room created successfully.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Add a direct navigation without delay
      navigate('/admin/rooms');
    } catch (error) {
      console.error('Error creating room:', error);
      setError(error.message || 'Failed to create room');
      toast({
        title: 'Error',
        description: error.message || 'Failed to create room.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  // Function to handle cancel action
  const handleCancel = () => {
    navigate('/admin/rooms');
  };

  return (
    <AdminLayout>
      <Container maxW="container.lg" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/rooms">Rooms</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Create Room</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading as="h1" size="xl" mb={6}>Create New Room</Heading>

        {error && (
          <Alert status="error" mb={6} rounded="md">
            <AlertIcon />
            <AlertTitle mr={2}>Error!</AlertTitle>
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        
        <RoomForm 
          onSubmit={handleSubmit} 
          isSubmitting={isSubmitting}
          allFeatures={features}
          onCancel={handleCancel} // Add this prop
        />
      </Container>
    </AdminLayout>
  );
};

export default CreateRoom;
