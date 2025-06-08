import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  FormErrorMessage,
  FormHelperText,
  Input,
  Select,
  Textarea,
  Stack,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  VStack,
  HStack,
  Badge,
  Text,
  Divider,
  useToast,
  Heading,
  Checkbox,
  CheckboxGroup,
  SimpleGrid,
  IconButton,
  Flex,
  useColorModeValue,
  AlertDialog,
  AlertDialogOverlay,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogBody,
  AlertDialogFooter,
  useDisclosure
} from '@chakra-ui/react';
import { AddIcon, MinusIcon } from '@chakra-ui/icons';

/**
 * RoomForm component for creating/editing room details
 * @param {Object} props Component props
 * @param {Object} props.initialData Initial room data for editing
 * @param {Function} props.onSubmit Function to call on form submission
 * @param {boolean} props.isSubmitting Loading state for submission
 */
const RoomForm = ({ initialData = {}, onSubmit, isSubmitting = false, allFeatures = [], onCancel }) => {
  // Room classification and rental type mappings
  const classifications = [
    { id: 1, name: 'perempuan', label: "Female Dorm (Kamar Mahasiswi)" },
    { id: 2, name: 'laki_laki', label: "Male Dorm (Kamar Mahasiswa)" },
    { id: 3, name: 'VIP', label: "VIP Room (Kamar Non-Mahasiswa)" },
    { id: 4, name: 'ruang_rapat', label: "Meeting Room (Ruang Rapat)" }
  ];

  const rentalTypes = [
    { id: 1, name: 'harian', label: "Daily (Harian)" },
    { id: 2, name: 'bulanan', label: "Monthly (Bulanan)" }
  ];

  // Rate information based on room type and rental period
  const rateInfo = {
    1: { // perempuan
      1: 100000, // harian
      2: 350000  // bulanan
    },
    2: { // laki_laki
      1: 100000, // harian
      2: 300000  // bulanan
    },
    3: { // VIP
      1: 150000, // harian
      2: 500000  // bulanan
    },
    4: { // ruang_rapat
      1: 500000  // harian only
    }
  };

  // Default features based on the provided list
  const defaultFeatures = allFeatures.length > 0 ? allFeatures : [
    { featureId: 1, name: 'AC', description: 'Air Conditioning' },
    { featureId: 2, name: 'private_bathroom', description: 'Private attached bathroom' },
    { featureId: 3, name: 'shared_bathroom', description: 'Shared bathroom' },
    { featureId: 4, name: 'single_bed', description: 'Single bed' },
    { featureId: 5, name: 'double_bed', description: 'Double bed' },
    { featureId: 6, name: 'desk', description: 'Study desk' },
    { featureId: 7, name: 'wifi', description: 'Wi-Fi access' },
    { featureId: 8, name: 'wardrobe', description: 'Clothes wardrobe' }
  ];

  // Form state
  const [formData, setFormData] = useState({
    name: initialData.name || '',
    classification_id: initialData.classificationId || 1,
    rental_type_id: initialData.rentalTypeId || 2,
    capacity: initialData.capacity || 4,
    description: initialData.description || '',
    rate: 0,
    amenities: initialData.amenities || []
  });

  // For tracking selected amenities with quantities
  const [selectedAmenities, setSelectedAmenities] = useState(
    initialData.amenities 
      ? initialData.amenities.reduce((acc, item) => {
          acc[item.featureId] = { selected: true, quantity: item.quantity };
          return acc;
        }, {})
      : {}
  );

  // Form validation errors
  const [errors, setErrors] = useState({});
  const toast = useToast();
  
  // Card and border colors
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');

  // Update rate when classification or rental type changes
  useEffect(() => {
    updateRateBasedOnType(formData.classification_id, formData.rental_type_id);
  }, [formData.classification_id, formData.rental_type_id]);

  // Get classification and check if it's a meeting room
  const selectedClassification = formData.classification_id;
  const isMeetingRoom = selectedClassification === 4; // Assuming '4' is the ID for 'ruang_rapat'
  
  // Set a default capacity of 4 for non-meeting rooms
  useEffect(() => {
    if (selectedClassification && selectedClassification !== 4) {
      setFormData(prev => ({...prev, capacity: 4}));
    } else if (selectedClassification === 4) {
      setFormData(prev => ({...prev, capacity: null}));
    }
  }, [selectedClassification]);

  // Function to update rate based on selected classification and rental type
  const updateRateBasedOnType = (classId, rentalTypeId) => {
    // Get the appropriate rate from our mapping
    let newRate = 0;
    
    try {
      newRate = rateInfo[classId][rentalTypeId] || 0;
    } catch (e) {
      console.error("Error calculating rate:", e);
    }
    
    // Special case for meeting rooms - only daily rental
    if (classId === 4 && rentalTypeId !== 1) {
      setFormData(prev => ({
        ...prev,
        rental_type_id: 1,  // Set to daily
        rate: rateInfo[4][1]
      }));
      return;
    }
    
    setFormData(prev => ({...prev, rate: newRate}));
  };

  // Handle text/select input changes
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({...prev, [name]: value}));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors(prev => ({...prev, [name]: null}));
    }
  };

  // Handle capacity changes with validation
  const handleCapacityChange = (value) => {
    // Maximum capacity is 4 for all room types except meeting rooms
    const maxCapacity = 4;
    let newValue = parseInt(value, 10);
    
    // Ensure capacity is not above maximum or below 1
    if (!isNaN(newValue)) {
      if (newValue > maxCapacity) newValue = maxCapacity;
      if (newValue < 1) newValue = 1;
    }

    setFormData(prev => ({...prev, capacity: newValue}));
    
    // Clear error
    if (errors.capacity) {
      setErrors(prev => ({...prev, capacity: null}));
    }
  };

  // Handle amenity selection
  const handleAmenityChange = (featureId, isChecked) => {
    setSelectedAmenities(prev => ({
      ...prev,
      [featureId]: {
        selected: isChecked,
        quantity: isChecked ? (prev[featureId]?.quantity || 1) : 0
      }
    }));
  };

  // Handle amenity quantity change
  const handleQuantityChange = (featureId, newQuantity) => {
    if (newQuantity < 1) newQuantity = 1;
    setSelectedAmenities(prev => ({
      ...prev,
      [featureId]: {
        ...prev[featureId],
        quantity: newQuantity
      }
    }));
  };

  // Form validation
  const validateForm = () => {
    const newErrors = {};

    if (!formData.name.trim()) {
      newErrors.name = "Room name is required";
    }

    if (!formData.classification_id) {
      newErrors.classification_id = "Room classification is required";
    }

    if (!formData.rental_type_id) {
      newErrors.rental_type_id = "Rental type is required";
    }

    if (formData.classification_id !== 4 && (!formData.capacity || formData.capacity < 1)) {
      newErrors.capacity = "Capacity must be at least 1";
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  // Handle form submission
  const handleSubmit = (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      toast({
        title: "Form error",
        description: "Please check the form for errors.",
        status: "error",
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    // Format amenities for API submission
    const amenities = Object.entries(selectedAmenities)
      .filter(([_, value]) => value.selected)
      .map(([featureId, value]) => ({
        feature_id: parseInt(featureId, 10),
        quantity: value.quantity
      }));
    
    // Prepare final data for API
    const finalData = {
      ...formData,
      classification_id: parseInt(formData.classification_id, 10),
      rental_type_id: parseInt(formData.rental_type_id, 10),
      capacity: formData.classification_id === 4 ? null : parseInt(formData.capacity, 10),
      amenities
    };
    
    // Submit to parent component
    onSubmit(finalData);
  };

  // Chakra UI dialog states
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();

  // Use the provided onCancel handler instead of window.history.back()
  const handleCancel = (e) => {
    e.preventDefault();
    if (onCancel) {
      onCancel();
    }
  };
  
  return (
    <Box
      as="form"
      onSubmit={handleSubmit}
      bg={cardBg}
      borderRadius="md"
      borderWidth="1px"
      borderColor={borderColor}
      p={6}
      shadow="md"
      w="100%"
    >
      <VStack spacing={6} align="stretch">
        <Heading size="md">Room Information</Heading>
        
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

        {/* Classification */}
        <FormControl isRequired mb={4}>
          <FormLabel>Room Classification</FormLabel>
          <Select
            placeholder="Select classification"
            name="classification_id"
            value={formData.classification_id}
            onChange={handleChange}
          >
            {classifications.map(classification => (
              <option key={classification.id} value={classification.id}>
                {classification.label}
              </option>
            ))}
          </Select>
          <FormErrorMessage>{errors.classification_id}</FormErrorMessage>
          <FormHelperText>
            Select the type of room to determine applicable rates
          </FormHelperText>
        </FormControl>

        {/* Rental Type */}
        <FormControl isRequired mb={4}>
          <FormLabel>Rental Type</FormLabel>
          <Select
            placeholder="Select rental type"
            name="rental_type_id"
            value={formData.rental_type_id}
            onChange={handleChange}
            isDisabled={isMeetingRoom} // Disable for meeting rooms and auto-select daily
          >
            {rentalTypes.map(type => (
              <option key={type.id} value={type.id}>
                {type.label}
              </option>
            ))}
          </Select>
          <FormErrorMessage>{errors.rental_type_id}</FormErrorMessage>
          {isMeetingRoom && (
            <FormHelperText>
              Meeting rooms are only available for daily rental
            </FormHelperText>
          )}
        </FormControl>

        {/* Rate */}
        <FormControl isRequired mb={4}>
          <FormLabel>Rate (Rp)</FormLabel>
          <Input
            type="number"
            placeholder="Rate in Rupiah"
            name="rate"
            value={formData.rate}
            readOnly // Make rate readonly to enforce fixed rates
          />
          <FormHelperText>
            Rate is fixed based on room classification and rental type
          </FormHelperText>
        </FormControl>
        
        {/* Capacity */}
        <FormControl mb={4} isDisabled={isMeetingRoom}>
          <FormLabel>Capacity</FormLabel>
          <Input
            type="number"
            placeholder="Maximum number of occupants"
            name="capacity"
            value={formData.capacity || ''}
            readOnly // Make capacity readonly to enforce fixed capacity
          />
          <FormHelperText>
            {isMeetingRoom 
              ? 'Meeting rooms do not have a defined capacity' 
              : 'Standard capacity is 4 persons per room'}
          </FormHelperText>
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

        <Divider my={2} />
        
        <Box>
          <Heading size="md" mb={4}>Room Amenities</Heading>
          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
            {defaultFeatures.map(feature => (
              <Box 
                key={feature.featureId} 
                p={3} 
                borderWidth="1px" 
                borderRadius="md" 
                borderColor={borderColor}
              >
                <Flex justify="space-between" align="center">
                  <Checkbox 
                    isChecked={selectedAmenities[feature.featureId]?.selected || false}
                    onChange={(e) => handleAmenityChange(feature.featureId, e.target.checked)}
                  >
                    <Text fontWeight="medium">{feature.name}</Text>
                    <Text fontSize="sm" color="gray.500">{feature.description}</Text>
                  </Checkbox>
                  
                  {selectedAmenities[feature.featureId]?.selected && (
                    <HStack>
                      <IconButton
                        size="xs"
                        icon={<MinusIcon />}
                        aria-label="Decrease quantity"
                        onClick={() => handleQuantityChange(
                          feature.featureId, 
                          (selectedAmenities[feature.featureId]?.quantity || 1) - 1
                        )}
                        isDisabled={(selectedAmenities[feature.featureId]?.quantity || 1) <= 1}
                      />
                      <Text fontWeight="medium" minWidth="1.5rem" textAlign="center">
                        {selectedAmenities[feature.featureId]?.quantity || 1}
                      </Text>
                      <IconButton
                        size="xs"
                        icon={<AddIcon />}
                        aria-label="Increase quantity"
                        onClick={() => handleQuantityChange(
                          feature.featureId, 
                          (selectedAmenities[feature.featureId]?.quantity || 1) + 1
                        )}
                      />
                    </HStack>
                  )}
                </Flex>
              </Box>
            ))}
          </SimpleGrid>
        </Box>

        <Divider my={2} />

        <Box>
          <Text fontWeight="bold" mb={2}>Rate Information:</Text>
          <VStack align="start" spacing={1} mb={4}>
            <Text>• Female Dorm: Rp. 350,000/month or Rp. 100,000/day per person</Text>
            <Text>• Male Dorm: Rp. 300,000/month or Rp. 100,000/day per person</Text>
            <Text>• VIP Room (Non-Student): Rp. 500,000/month or Rp. 150,000/day per person</Text>
            <Text>• Meeting Room: Rp. 500,000/day (daily rental only)</Text>
          </VStack>
        </Box>

        {/* Update the Cancel button to use handleCancel */}
        <HStack spacing={4} justify="flex-end">
          <Button 
            variant="outline" 
            onClick={handleCancel}
          >
            Cancel
          </Button>
          <Button
            colorScheme="blue"
            type="submit"
            isLoading={isSubmitting}
            loadingText="Saving..."
          >
            {initialData.roomId ? 'Update Room' : 'Create Room'}
          </Button>
        </HStack>
      </VStack>

      {/* Cancel Confirmation Dialog */}
      <AlertDialog
        isOpen={isOpen}
        onClose={onClose}
        leastDestructiveRef={cancelRef}
      >
        <AlertDialogOverlay>
          <AlertDialogContent>
            <AlertDialogHeader fontSize="lg" fontWeight="bold">
              Discard Changes?
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to cancel? All changes will be lost.
            </AlertDialogBody>

            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                No, Continue Editing
              </Button>
              <Button 
                colorScheme="red" 
                onClick={() => {
                  onClose();
                  window.location.href = '/admin/rooms'; // Use window.location for a full redirect
                }} 
                ml={3}
              >
                Yes, Cancel
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </Box>
  );
};

export default RoomForm;
