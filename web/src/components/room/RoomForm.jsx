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
  Heading,
  Divider,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  Flex,
  Badge,
  IconButton,
  Stack,
} from '@chakra-ui/react';
import { FiInfo, FiPlus, FiTrash2 } from 'react-icons/fi';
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
  const [amenities, setAmenities] = useState([]);
  const [availableFeatures, setAvailableFeatures] = useState([]);
  const [selectedFeature, setSelectedFeature] = useState('');
  const [selectedQuantity, setSelectedQuantity] = useState(1);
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
  
  // Helper functions to extract string values from objects or strings
  const getClassificationValue = (classification) => {
    if (!classification) return '';
    return typeof classification === 'object' ? classification.name : classification;
  };
  
  const getRentalTypeValue = (rentalType) => {
    if (!rentalType) return '';
    return typeof rentalType === 'object' ? rentalType.name : rentalType;
  };
  
  // Load room data if editing and fetch available features for amenities
  useEffect(() => {
    fetchAvailableFeatures();
    
    if (roomId) {
      fetchRoom();
    } else if (initialValues) {
      setFormData(prev => ({
        ...prev,
        classification: initialValues.classification?.name || '',
        rental_type: initialValues.rental_type?.name || '',
        // Ensure capacity is always 4
        capacity: 4
      }));
    }
  }, [roomId, initialValues]);
  
  const fetchAvailableFeatures = async () => {
    try {
      const response = await roomService.getAvailableFeatures();
      console.log("API Response for features:", response);
      
      if (response && Array.isArray(response.features)) {
        // Ensure we have proper feature objects with IDs as numbers
        const formattedFeatures = response.features.map(feature => ({
          ...feature,
          feature_id: Number(feature.feature_id)
        }));
        
        console.log("Formatted features:", formattedFeatures);
        setAvailableFeatures(formattedFeatures);
      } else {
        throw new Error("Invalid features data received");
      }
    } catch (error) {
      console.error("Error fetching available features:", error);
      // Add mock data as fallback for testing/development
      setAvailableFeatures([
        { feature_id: 1, name: "AC", description: "Air Conditioning" },
        { feature_id: 2, name: "private_bathroom", description: "Private attached bathroom" },
        { feature_id: 3, name: "shared_bathroom", description: "Shared bathroom" },
        { feature_id: 4, name: "single_bed", description: "Single bed" },
        { feature_id: 5, name: "double_bed", description: "Double bed" },
        { feature_id: 6, name: "desk", description: "Study desk" },
        { feature_id: 7, name: "wifi", description: "Wi-Fi access" },
        { feature_id: 8, name: "wardrobe", description: "Clothes wardrobe" }
      ]);
      toast({
        title: "Warning",
        description: "Using default amenities. API connection failed.",
        status: "warning",
        duration: 3000,
      });
    }
  };
  
  const fetchRoom = async () => {
    try {
      const response = await roomService.getRoom(roomId);
      if (response.room) {
        // Process room data from API - extract string values from possible objects
        const roomData = response.room;
        // Ensure capacity is always 4 even when editing
        setFormData({
          ...roomData,
          // Ensure we have string values for classification and rental_type
          classification: getClassificationValue(roomData.classification),
          rental_type: getRentalTypeValue(roomData.rental_type),
          capacity: 4
        });
        
        // Get room amenities if available
        if (roomId) {
          try {
            const amenitiesResponse = await roomService.getRoomAmenities(roomId);
            if (amenitiesResponse.amenities) {
              setAmenities(amenitiesResponse.amenities);
            }
          } catch (error) {
            console.error("Error fetching room amenities:", error);
          }
        }
      }
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to load room data: ' + (error.response?.data?.message || error.message),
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
  
  const handleAddAmenity = () => {
    if (!selectedFeature) {
      toast({
        title: "Error",
        description: "Please select a feature to add",
        status: "error",
        duration: 3000,
      });
      return;
    }

    console.log("Adding amenity with feature:", selectedFeature);
    
    // Convert selectedFeature to a number to ensure consistent type comparison
    const featureId = Number(selectedFeature);
    
    // Find the feature in the available features
    const feature = availableFeatures.find(f => Number(f.feature_id) === featureId);
    
    if (!feature) {
      toast({
        title: "Error",
        description: "The selected feature could not be found. Please try again.",
        status: "error",
        duration: 3000,
      });
      return;
    }

    // Check if this feature already exists in amenities
    const exists = amenities.some(a => Number(a.feature_id) === featureId);
    
    if (exists) {
      toast({
        title: "Warning",
        description: `${feature.name} is already added to this room`,
        status: "warning",
        duration: 3000,
      });
      return;
    }

    // Add the new amenity
    const newAmenity = {
      feature_id: featureId,
      quantity: selectedQuantity,
      feature: feature
    };
    
    setAmenities(prev => [...prev, newAmenity]);
    setSelectedFeature('');
    setSelectedQuantity(1);
    
    toast({
      title: "Success",
      description: `Added ${selectedQuantity}x ${feature.name}`,
      status: "success",
      duration: 2000,
    });
  };

  const handleRemoveAmenity = (featureId) => {
    if (featureId === undefined || featureId === null) {
      console.error("Invalid feature ID for removal");
      return;
    }
    
    setAmenities(amenities.filter(a => {
      if (!a || a.feature_id === undefined || a.feature_id === null) {
        return false;
      }
      return String(a.feature_id) !== String(featureId);
    }));
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }
    
    // Format amenities to ensure they are properly structured for the API
    const formattedAmenities = amenities.map(amenity => {
      return {
        feature_id: Number(amenity.feature_id), // Ensure it's a number
        quantity: Number(amenity.quantity) // Ensure it's a number
        // Don't send the feature object itself to the API
      };
    });
    
    // Prepare room data with string values for API
    const roomData = {
      ...formData,
      capacity: 4,
      classification: getClassificationValue(formData.classification),
      rental_type: getRentalTypeValue(formData.rental_type),
      // Use the formatted amenities
      amenities: formattedAmenities
    };
    
    console.log("Sending room data to API:", roomData);
    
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
        description: error.response?.data?.message || error.message || 'Failed to save room',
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
    // Get plain string values to match with rateInfo keys
    const classification = getClassificationValue(formData.classification);
    const rental_type = getRentalTypeValue(formData.rental_type);
    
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
  
  // Render the Room Amenities section with improved UI
  const renderAmenitiesSection = () => (
    <Box mt={6} bg="gray.50" p={4} borderRadius="md">
      <Heading size="md" mb={4}>Room Amenities</Heading>
      <Divider mb={4} />
      
      <HStack mb={4} alignItems="flex-end" spacing={4}>
        <FormControl flex="3">
          <FormLabel>Feature</FormLabel>
          <Select 
            placeholder="Select feature" 
            value={selectedFeature}
            onChange={(e) => setSelectedFeature(e.target.value)}
            isDisabled={availableFeatures.length === 0}
          >
            {availableFeatures.map((feature) => (
              <option 
                key={feature.feature_id} 
                value={feature.feature_id}
              >
                {feature.name} - {feature.description || 'No description'}
              </option>
            ))}
          </Select>
        </FormControl>
        
        <FormControl flex="1">
          <FormLabel>Quantity</FormLabel>
          <NumberInput 
            min={1} 
            max={20} 
            value={selectedQuantity}
            onChange={(valueString) => setSelectedQuantity(parseInt(valueString))}
          >
            <NumberInputField />
            <NumberInputStepper>
              <NumberIncrementStepper />
              <NumberDecrementStepper />
            </NumberInputStepper>
          </NumberInput>
        </FormControl>
        
        <Button 
          leftIcon={<FiPlus />} 
          colorScheme="green" 
          onClick={handleAddAmenity}
          isDisabled={!selectedFeature || availableFeatures.length === 0}
        >
          Add
        </Button>
      </HStack>
      
      {amenities.length > 0 ? (
        <Box borderWidth="1px" borderRadius="md" p={4} bg="white" shadow="sm">
          <Text fontWeight="bold" mb={3}>Added Amenities:</Text>
          <VStack align="stretch" spacing={2} maxH="300px" overflowY="auto">
            {amenities.map((amenity) => (
              <Flex 
                key={amenity.feature_id} 
                justify="space-between" 
                align="center"
                p={2}
                borderWidth="1px"
                borderRadius="md"
                bg="gray.50"
                _hover={{ bg: 'gray.100' }}
              >
                <HStack>
                  <Badge colorScheme="blue" fontSize="0.8em" p={1}>
                    {amenity.quantity}x
                  </Badge>
                  <Text fontWeight="medium">
                    {amenity.feature?.name || `Feature ID: ${amenity.feature_id}`}
                  </Text>
                  <Text fontSize="sm" color="gray.500">
                    {amenity.feature?.description}
                  </Text>
                </HStack>
                <IconButton
                  icon={<FiTrash2 />}
                  size="sm"
                  colorScheme="red"
                  variant="ghost"
                  onClick={() => handleRemoveAmenity(amenity.feature_id)}
                  aria-label="Remove amenity"
                />
              </Flex>
            ))}
          </VStack>
        </Box>
      ) : (
        <Alert status="info" borderRadius="md">
          <AlertIcon />
          <Text>No amenities added yet. Add some features to this room.</Text>
        </Alert>
      )}
    </Box>
  );
  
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
            value={typeof formData.classification === 'object' ? formData.classification.name : formData.classification}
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
            value={typeof formData.rental_type === 'object' ? formData.rental_type.name : formData.rental_type}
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
                `Fixed rate: ${formatCurrency(getCurrentRate())} per ${
                  typeof formData.rental_type === 'object' ? 
                    formData.rental_type.name === 'harian' ? 'day' : 'month' 
                    : formData.rental_type === 'harian' ? 'day' : 'month'
                }` : 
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
        
        {renderAmenitiesSection()}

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
