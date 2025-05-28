import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Input,
  Select,
  Textarea,
  VStack,
  HStack,
  useToast,
  Text,
  Alert,
  AlertIcon,
  Tooltip,
  Icon,
} from '@chakra-ui/react';
import { FiInfo } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import roomService from '../../services/roomService';

const RoomForm = ({ roomId, initialValues }) => {
  const [formData, setFormData] = useState({
    name: '',
    classification: '',
    rental_type: '',
    rate: 0,
    capacity: 4, // Default capacity is always 4
    description: ''
  });
  const [errors, setErrors] = useState({});
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isLoading, setIsLoading] = useState(!!roomId);
  // Rate definitions based on schema
  const [rateInfo] = useState({
    perempuan: { harian: 100000, bulanan: 350000 },
    laki_laki: { harian: 100000, bulanan: 300000 },
    non_mahasiswa: { harian: 150000, bulanan: 500000 },
    ruang_rapat: { harian: 500000, bulanan: null }
  });
  
  const navigate = useNavigate();
  const toast = useToast();
  
  // Load room data if editing
  useEffect(() => {
    if (roomId) {
      fetchRoom();
    } else if (initialValues) {
      // Ensure capacity is always 4
      setFormData({
        ...initialValues,
        capacity: 4
      });
    }
  }, [roomId, initialValues]);
  
  const fetchRoom = async () => {
    try {
      const response = await roomService.getRoom(roomId);
      if (response.room) {
        // Ensure capacity is always 4 even when editing
        setFormData({
          ...response.room,
          capacity: 4
        });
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
    
    // Automatically update the rate when classification or rental_type changes
    if (name === 'classification' || name === 'rental_type') {
      updateRateBasedOnSelections(
        name === 'classification' ? value : formData.classification, 
        name === 'rental_type' ? value : formData.rental_type
      );
      
      // If classification is ruang_rapat, force rental_type to harian
      if (name === 'classification' && value === 'ruang_rapat') {
        setFormData(prev => ({ ...prev, rental_type: 'harian' }));
      }
    }
    
    // Clear error for this field
    if (errors[name]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  };
  
  const updateRateBasedOnSelections = (classification, rentalType) => {
    // Only update rate if both classification and rental_type are selected
    if (classification && rentalType && rateInfo[classification] && rateInfo[classification][rentalType] !== undefined) {
      setFormData(prev => ({
        ...prev,
        rate: rateInfo[classification][rentalType]
      }));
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
    
    // Don't allow monthly rental for meeting rooms
    if (formData.classification === 'ruang_rapat' && formData.rental_type === 'bulanan') {
      newErrors.rental_type = 'Meeting rooms are only available for daily rental';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }
    
    // Ensure capacity is always 4
    const roomData = {
      ...formData,
      capacity: 4
    };
    
    setIsSubmitting(true);
    
    try {
      if (roomId) {
        // Update existing room
        await roomService.updateRoom(roomId, roomData);
        toast({
          title: 'Success',
          description: 'Room updated successfully',
          status: 'success',
          duration: 5000,
          isClosable: true,
        });
      } else {
        // Create new room
        await roomService.createRoom(roomData);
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
  
  // Get the current rate based on selection
  const getCurrentRate = () => {
    const { classification, rental_type } = formData;
    if (classification && rental_type && rateInfo[classification]) {
      return rateInfo[classification][rental_type];
    }
    return 0;
  };
  
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };
  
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
            <option value="perempuan">Female Student Dormitory</option>
            <option value="laki_laki">Male Student Dormitory</option>
            <option value="non_mahasiswa">Non-Student Accommodation</option>
            <option value="ruang_rapat">Meeting Room</option>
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
            isDisabled={formData.classification === 'ruang_rapat'}
          >
            <option value="harian">Daily (Harian)</option>
            {formData.classification !== 'ruang_rapat' && (
              <option value="bulanan">Monthly (Bulanan)</option>
            )}
          </Select>
          {formData.classification === 'ruang_rapat' && (
            <Text fontSize="sm" color="gray.500" mt={1}>
              Meeting rooms are only available for daily rental
            </Text>
          )}
          <FormErrorMessage>{errors.rental_type}</FormErrorMessage>
        </FormControl>
        
        <FormControl>
          <FormLabel>
            Price Rate
            <Tooltip label="Rates are automatically set based on room classification and rental type">
              <span style={{ marginLeft: '5px', display: 'inline-flex', verticalAlign: 'middle' }}>
                <Icon as={FiInfo} />
              </span>
            </Tooltip>
          </FormLabel>
          <Alert status="info" borderRadius="md" py={2}>
            <AlertIcon />
            <Text>
              {formData.classification && formData.rental_type ? 
                `Fixed rate: ${formatCurrency(getCurrentRate())} per ${formData.rental_type === 'harian' ? 'day' : 'month'}` : 
                'Select classification and rental type to see the rate'}
            </Text>
          </Alert>
        </FormControl>
        
        <FormControl>
          <FormLabel htmlFor="capacity">
            Capacity
            <Tooltip label="Room capacity is fixed at 4 persons">
              <span style={{ marginLeft: '5px', display: 'inline-flex', verticalAlign: 'middle' }}>
                <Icon as={FiInfo} />
              </span>
            </Tooltip>
          </FormLabel>
          <Input
            id="capacity"
            value="4"
            isReadOnly
            bg="gray.50"
          />
          <Text fontSize="sm" color="gray.500" mt={1}>
            Room capacity is fixed at 4 persons
          </Text>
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
