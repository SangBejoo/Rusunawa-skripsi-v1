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
  HStack,
  InputGroup,
  InputLeftAddon,
  useToast
} from '@chakra-ui/react';
import { useNavigate } from 'react-router-dom';
import roomService from '../../services/roomService';

const RoomForm = ({ roomId, initialValues }) => {
  const [formData, setFormData] = useState({
    name: '',
    classification: '',
    rental_type: '',
    rate: 0,
    capacity: 1,
    description: ''
  });
  const [errors, setErrors] = useState({});
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isLoading, setIsLoading] = useState(!!roomId);
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Load room data if editing
  useEffect(() => {
    if (roomId) {
      fetchRoom();
    } else if (initialValues) {
      setFormData(initialValues);
    }
  }, [roomId, initialValues]);
  
  const fetchRoom = async () => {
    try {
      const response = await roomService.getRoom(roomId);
      if (response.room) {
        setFormData(response.room);
      }
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to load room data',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsLoading(false);
    }
  };
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear error for this field
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  };
  
  const handleNumberChange = (name, value) => {
    setFormData(prev => ({ ...prev, [name]: value }));
    
    // Clear error for this field
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.name.trim()) {
      newErrors.name = 'Name is required';
    }
    
    if (!formData.classification) {
      newErrors.classification = 'Classification is required';
    }
    
    if (!formData.rental_type) {
      newErrors.rental_type = 'Rental type is required';
    }
    
    if (!formData.rate || formData.rate <= 0) {
      newErrors.rate = 'Rate must be greater than 0';
    }
    
    if (!formData.capacity || formData.capacity <= 0) {
      newErrors.capacity = 'Capacity must be greater than 0';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      if (roomId) {
        // Update existing room
        await roomService.updateRoom(roomId, formData);
        toast({
          title: 'Success',
          description: 'Room updated successfully',
          status: 'success',
          duration: 5000,
          isClosable: true,
        });
      } else {
        // Create new room
        await roomService.createRoom(formData);
        toast({
          title: 'Success',
          description: 'Room created successfully',
          status: 'success',
          duration: 5000,
          isClosable: true,
        });
      }
      
      // Navigate back to rooms list
      navigate('/admin/rooms');
    } catch (error) {
      toast({
        title: 'Error',
        description: error.response?.data?.message || 'Failed to save room',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  if (isLoading) {
    return <Box>Loading room data...</Box>;
  }
  
  return (
    <Box as="form" onSubmit={handleSubmit}>
      <VStack spacing={4} align="stretch">
        <FormControl isRequired isInvalid={!!errors.name}>
          <FormLabel htmlFor="name">Room Name</FormLabel>
          <Input
            id="name"
            name="name"
            value={formData.name}
            onChange={handleChange}
          />
          <FormErrorMessage>{errors.name}</FormErrorMessage>
        </FormControl>
        
        <FormControl isRequired isInvalid={!!errors.classification}>
          <FormLabel htmlFor="classification">Classification</FormLabel>
          <Select
            id="classification"
            name="classification"
            placeholder="Select classification"
            value={formData.classification}
            onChange={handleChange}
          >
            <option value="perempuan">Perempuan</option>
            <option value="laki_laki">Laki-laki</option>
            <option value="VIP">VIP</option>
            <option value="ruang_rapat">Ruang Rapat</option>
          </Select>
          <FormErrorMessage>{errors.classification}</FormErrorMessage>
        </FormControl>
        
        <FormControl isRequired isInvalid={!!errors.rental_type}>
          <FormLabel htmlFor="rental_type">Rental Type</FormLabel>
          <Select
            id="rental_type"
            name="rental_type"
            placeholder="Select rental type"
            value={formData.rental_type}
            onChange={handleChange}
          >
            <option value="harian">Daily (Harian)</option>
            <option value="bulanan">Monthly (Bulanan)</option>
          </Select>
          <FormErrorMessage>{errors.rental_type}</FormErrorMessage>
        </FormControl>
        
        <FormControl isRequired isInvalid={!!errors.rate}>
          <FormLabel htmlFor="rate">Rate</FormLabel>
          <InputGroup>
            <InputLeftAddon>Rp</InputLeftAddon>
            <NumberInput
              id="rate"
              min={0}
              value={formData.rate}
              onChange={(value) => handleNumberChange('rate', Number(value))}
              width="full"
            >
              <NumberInputField borderLeftRadius={0} />
              <NumberInputStepper>
                <NumberIncrementStepper />
                <NumberDecrementStepper />
              </NumberInputStepper>
            </NumberInput>
          </InputGroup>
          <FormErrorMessage>{errors.rate}</FormErrorMessage>
        </FormControl>
        
        <FormControl isRequired isInvalid={!!errors.capacity}>
          <FormLabel htmlFor="capacity">Capacity</FormLabel>
          <NumberInput
            id="capacity"
            min={1}
            value={formData.capacity}
            onChange={(value) => handleNumberChange('capacity', Number(value))}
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
          <FormLabel htmlFor="description">Description</FormLabel>
          <Textarea
            id="description"
            name="description"
            value={formData.description || ''}
            onChange={handleChange}
            rows={4}
          />
        </FormControl>
        
        <HStack spacing={4} pt={4}>
          <Button 
            onClick={() => navigate('/admin/rooms')}
            variant="outline"
          >
            Cancel
          </Button>
          <Button
            type="submit"
            colorScheme="brand"
            isLoading={isSubmitting}
          >
            {roomId ? 'Update Room' : 'Create Room'}
          </Button>
        </HStack>
      </VStack>
    </Box>
  );
};

export default RoomForm;
