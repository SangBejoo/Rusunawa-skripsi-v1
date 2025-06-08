import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Input,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  Select,
  Textarea,
  VStack,
  Heading,
  HStack,
  Divider,
  useToast,
  IconButton,
} from '@chakra-ui/react';
import { FiArrowLeft, FiSave } from 'react-icons/fi';
import { useNavigate, useParams } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';

// Sample room data for edit mode
const existingRoom = {
  id: 1,
  name: 'Room 101',
  classification_id: 1,
  rental_type_id: 2,
  rate_id: 1,
  rate: 350000,
  capacity: 4,
  description: 'A spacious room for female students with 4 beds.'
};

const RoomForm = () => {
  const { roomId } = useParams();
  const isEditMode = !!roomId;
  const navigate = useNavigate();
  const toast = useToast();
  
  const [formData, setFormData] = useState({
    name: '',
    classification_id: '',
    rental_type_id: '',
    rate: 0,
    capacity: 1,
    description: ''
  });
  
  const [errors, setErrors] = useState({});
  const [isSubmitting, setIsSubmitting] = useState(false);
  
  // If in edit mode, fetch room data
  useEffect(() => {
    if (isEditMode) {
      // In a real app, this would fetch room data from API
      // For now, simulate with sample data
      setFormData({
        name: existingRoom.name,
        classification_id: existingRoom.classification_id.toString(),
        rental_type_id: existingRoom.rental_type_id.toString(),
        rate: existingRoom.rate,
        capacity: existingRoom.capacity,
        description: existingRoom.description
      });
    }
  }, [isEditMode, roomId]);
  
  const validateForm = () => {
    const newErrors = {};
    if (!formData.name) newErrors.name = 'Name is required';
    if (!formData.classification_id) newErrors.classification_id = 'Classification is required';
    if (!formData.rental_type_id) newErrors.rental_type_id = 'Rental type is required';
    if (formData.rate <= 0) newErrors.rate = 'Rate must be greater than 0';
    if (formData.capacity <= 0) newErrors.capacity = 'Capacity must be greater than 0';
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setIsSubmitting(true);
    
    try {
      // In a real app, this would send data to API
      // Simulate API call delay
      await new Promise(resolve => setTimeout(resolve, 1000));
      
      toast({
        title: isEditMode ? 'Room updated' : 'Room created',
        description: `${formData.name} has been ${isEditMode ? 'updated' : 'created'} successfully.`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate('/admin/rooms');
    } catch (error) {
      console.error('Error saving room:', error);
      toast({
        title: 'Error',
        description: `Failed to ${isEditMode ? 'update' : 'create'} room.`,
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: null }));
    }
  };
  
  const handleNumberChange = (name, value) => {
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: null }));
    }
  };
  
  return (
    <AdminLayout>
      <Box>
        <HStack mb={5} spacing={4}>
          <IconButton
            icon={<FiArrowLeft />}
            aria-label="Go back"
            onClick={() => navigate('/admin/rooms')}
          />
          <Heading size="lg">
            {isEditMode ? 'Edit Room' : 'Create Room'}
          </Heading>
        </HStack>
        
        <Box bg="white" p={6} borderRadius="lg" shadow="sm">
          <form onSubmit={handleSubmit}>
            <VStack spacing={4} align="stretch">
              <FormControl isRequired isInvalid={errors.name}>
                <FormLabel>Room Name</FormLabel>
                <Input
                  name="name"
                  value={formData.name}
                  onChange={handleChange}
                  placeholder="Enter room name"
                />
                <FormErrorMessage>{errors.name}</FormErrorMessage>
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.classification_id}>
                <FormLabel>Classification</FormLabel>
                <Select
                  name="classification_id"
                  value={formData.classification_id}
                  onChange={handleChange}
                  placeholder="Select classification"
                >
                  <option value="1">Female (Perempuan)</option>
                  <option value="2">Male (Laki-laki)</option>
                  <option value="4">Meeting Room (Ruang Rapat)</option>
                </Select>
                <FormErrorMessage>{errors.classification_id}</FormErrorMessage>
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.rental_type_id}>
                <FormLabel>Rental Type</FormLabel>
                <Select
                  name="rental_type_id"
                  value={formData.rental_type_id}
                  onChange={handleChange}
                  placeholder="Select rental type"
                >
                  <option value="1">Daily (Harian)</option>
                  <option value="2">Monthly (Bulanan)</option>
                </Select>
                <FormErrorMessage>{errors.rental_type_id}</FormErrorMessage>
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.rate}>
                <FormLabel>Rate (Rp)</FormLabel>
                <NumberInput
                  min={0}
                  value={formData.rate}
                  onChange={(value) => handleNumberChange('rate', parseFloat(value))}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
                <FormErrorMessage>{errors.rate}</FormErrorMessage>
              </FormControl>
              
              <FormControl isRequired isInvalid={errors.capacity}>
                <FormLabel>Capacity</FormLabel>
                <NumberInput
                  min={1}
                  value={formData.capacity}
                  onChange={(value) => handleNumberChange('capacity', parseInt(value))}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
                <FormErrorMessage>{errors.capacity}</FormErrorMessage>
              </FormControl>
              
              <FormControl>
                <FormLabel>Description</FormLabel>
                <Textarea
                  name="description"
                  value={formData.description}
                  onChange={handleChange}
                  placeholder="Enter room description"
                  rows={4}
                />
              </FormControl>
              
              <Divider my={4} />
              
              <HStack justifyContent="flex-end" spacing={4}>
                <Button 
                  variant="outline" 
                  onClick={() => navigate('/admin/rooms')}
                >
                  Cancel
                </Button>
                <Button
                  leftIcon={<FiSave />}
                  colorScheme="brand"
                  type="submit"
                  isLoading={isSubmitting}
                >
                  {isEditMode ? 'Update' : 'Create'} Room
                </Button>
              </HStack>
            </VStack>
          </form>
        </Box>
      </Box>
    </AdminLayout>
  );
};

export default RoomForm;
