import React, { useState } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  Button,
  VStack,
  HStack,
  FormControl,
  FormLabel,
  Input,
  Select,
  Textarea,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  Checkbox,
  CheckboxGroup,
  SimpleGrid,
  Text,
  useToast,
  Alert,
  AlertIcon,
  Divider,
  Box,
  Image,
  IconButton,
  Badge,
  Stack
} from '@chakra-ui/react';
import {
  FiUpload,
  FiX,
  FiHome,
  FiWifi,
  FiTv,
  FiWind,
  FiZap
} from 'react-icons/fi';
import { MdBathtub, MdSingleBed } from 'react-icons/md';
import roomService from '../../services/roomService';

const RoomCreateModal = ({ isOpen, onClose, onRoomCreated }) => {
  const [formData, setFormData] = useState({
    number: '',
    floor: '',
    type: '',
    gender_type: '',
    capacity: 1,
    monthly_rate: '',
    description: '',
    status: 'available',
    facilities: {
      wifi: false,
      tv: false,
      ac: false,
      power_outlets: false,
      private_bathroom: false,
      shared_bathroom: false,
      wardrobe: false,
      desk: false
    }
  });
  
  const [photos, setPhotos] = useState([]);
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});
  const toast = useToast();

  const handleInputChange = (field, value) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
    
    // Clear error when user starts typing
    if (errors[field]) {
      setErrors(prev => ({
        ...prev,
        [field]: null
      }));
    }
  };

  const handleFacilityChange = (facility, checked) => {
    setFormData(prev => ({
      ...prev,
      facilities: {
        ...prev.facilities,
        [facility]: checked
      }
    }));
  };

  const handlePhotoUpload = (event) => {
    const files = Array.from(event.target.files);
    const newPhotos = files.map(file => ({
      file,
      preview: URL.createObjectURL(file),
      name: file.name
    }));
    setPhotos(prev => [...prev, ...newPhotos]);
  };

  const removePhoto = (index) => {
    setPhotos(prev => {
      const updated = [...prev];
      URL.revokeObjectURL(updated[index].preview);
      updated.splice(index, 1);
      return updated;
    });
  };

  const validateForm = () => {
    const newErrors = {};

    if (!formData.number.trim()) {
      newErrors.number = 'Room number is required';
    }

    if (!formData.floor) {
      newErrors.floor = 'Floor is required';
    }

    if (!formData.type) {
      newErrors.type = 'Room type is required';
    }

    if (!formData.gender_type) {
      newErrors.gender_type = 'Gender type is required';
    }

    if (!formData.capacity || formData.capacity < 1) {
      newErrors.capacity = 'Capacity must be at least 1';
    }

    if (!formData.monthly_rate || formData.monthly_rate < 0) {
      newErrors.monthly_rate = 'Monthly rate is required';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async () => {
    if (!validateForm()) {
      return;
    }

    try {
      setLoading(true);

      // Create FormData for file upload
      const submitData = new FormData();
      
      // Append form fields
      Object.keys(formData).forEach(key => {
        if (key === 'facilities') {
          submitData.append('facilities', JSON.stringify(formData.facilities));
        } else {
          submitData.append(key, formData[key]);
        }
      });

      // Append photos
      photos.forEach((photo, index) => {
        submitData.append(`photos`, photo.file);
      });

      await roomService.createRoom(submitData);
      
      toast({
        title: 'Success',
        description: 'Room created successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });

      onRoomCreated();
      handleClose();
    } catch (error) {
      toast({
        title: 'Error',
        description: error.response?.data?.message || 'Failed to create room',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    // Clean up photo previews
    photos.forEach(photo => {
      URL.revokeObjectURL(photo.preview);
    });
    
    // Reset form
    setFormData({
      number: '',
      floor: '',
      type: '',
      gender_type: '',
      capacity: 1,
      monthly_rate: '',
      description: '',
      status: 'available',
      facilities: {
        wifi: false,
        tv: false,
        ac: false,
        power_outlets: false,
        private_bathroom: false,
        shared_bathroom: false,
        wardrobe: false,
        desk: false
      }
    });
    setPhotos([]);
    setErrors({});
    onClose();
  };
  const facilityOptions = [
    { key: 'wifi', label: 'WiFi', icon: FiWifi },
    { key: 'tv', label: 'Television', icon: FiTv },
    { key: 'ac', label: 'Air Conditioning', icon: FiWind },
    { key: 'power_outlets', label: 'Power Outlets', icon: FiZap },
    { key: 'private_bathroom', label: 'Private Bathroom', icon: MdBathtub },
    { key: 'shared_bathroom', label: 'Shared Bathroom', icon: MdBathtub },
    { key: 'wardrobe', label: 'Wardrobe', icon: FiHome },
    { key: 'desk', label: 'Study Desk', icon: MdSingleBed }
  ];

  return (
    <Modal isOpen={isOpen} onClose={handleClose} size="4xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <FiHome />
            <Text>Add New Room</Text>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          <VStack spacing={6} align="stretch">
            {/* Basic Information */}
            <Box>
              <Text fontSize="lg" fontWeight="bold" mb={4}>Basic Information</Text>
              <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                <FormControl isInvalid={errors.number}>
                  <FormLabel>Room Number</FormLabel>
                  <Input
                    placeholder="e.g., A101, B205"
                    value={formData.number}
                    onChange={(e) => handleInputChange('number', e.target.value)}
                  />
                  {errors.number && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.number}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.floor}>
                  <FormLabel>Floor</FormLabel>
                  <NumberInput
                    min={1}
                    max={50}
                    value={formData.floor}
                    onChange={(value) => handleInputChange('floor', value)}
                  >
                    <NumberInputField placeholder="Floor number" />
                    <NumberInputStepper>
                      <NumberIncrementStepper />
                      <NumberDecrementStepper />
                    </NumberInputStepper>
                  </NumberInput>
                  {errors.floor && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.floor}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.type}>
                  <FormLabel>Room Type</FormLabel>
                  <Select
                    placeholder="Select room type"
                    value={formData.type}
                    onChange={(e) => handleInputChange('type', e.target.value)}
                  >
                    <option value="single">Single Room</option>
                    <option value="double">Double Room</option>
                    <option value="shared">Shared Room</option>
                    <option value="meeting">Meeting Room</option>
                  </Select>
                  {errors.type && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.type}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.gender_type}>
                  <FormLabel>Gender Type</FormLabel>
                  <Select
                    placeholder="Select gender type"
                    value={formData.gender_type}
                    onChange={(e) => handleInputChange('gender_type', e.target.value)}
                  >
                    <option value="male">Male</option>
                    <option value="female">Female</option>
                    <option value="mixed">Mixed</option>
                  </Select>
                  {errors.gender_type && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.gender_type}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.capacity}>
                  <FormLabel>Capacity</FormLabel>
                  <NumberInput
                    min={1}
                    max={10}
                    value={formData.capacity}
                    onChange={(value) => handleInputChange('capacity', parseInt(value) || 1)}
                  >
                    <NumberInputField placeholder="Maximum occupants" />
                    <NumberInputStepper>
                      <NumberIncrementStepper />
                      <NumberDecrementStepper />
                    </NumberInputStepper>
                  </NumberInput>
                  {errors.capacity && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.capacity}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.monthly_rate}>
                  <FormLabel>Monthly Rate ($)</FormLabel>
                  <NumberInput
                    min={0}
                    precision={2}
                    value={formData.monthly_rate}
                    onChange={(value) => handleInputChange('monthly_rate', parseFloat(value) || 0)}
                  >
                    <NumberInputField placeholder="Monthly rental rate" />
                    <NumberInputStepper>
                      <NumberIncrementStepper />
                      <NumberDecrementStepper />
                    </NumberInputStepper>
                  </NumberInput>
                  {errors.monthly_rate && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.monthly_rate}
                    </Text>
                  )}
                </FormControl>
              </SimpleGrid>

              <FormControl mt={4}>
                <FormLabel>Description</FormLabel>
                <Textarea
                  placeholder="Room description and details..."
                  value={formData.description}
                  onChange={(e) => handleInputChange('description', e.target.value)}
                  rows={3}
                />
              </FormControl>
            </Box>

            <Divider />

            {/* Facilities */}
            <Box>
              <Text fontSize="lg" fontWeight="bold" mb={4}>Room Facilities</Text>
              <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4}>
                {facilityOptions.map((facility) => (
                  <Checkbox
                    key={facility.key}
                    isChecked={formData.facilities[facility.key]}
                    onChange={(e) => handleFacilityChange(facility.key, e.target.checked)}
                  >
                    <HStack spacing={2}>
                      <facility.icon />
                      <Text>{facility.label}</Text>
                    </HStack>
                  </Checkbox>
                ))}
              </SimpleGrid>
            </Box>

            <Divider />

            {/* Photo Upload */}
            <Box>
              <Text fontSize="lg" fontWeight="bold" mb={4}>Room Photos</Text>
              
              <VStack spacing={4} align="stretch">
                <Box
                  border="2px dashed"
                  borderColor="gray.300"
                  borderRadius="md"
                  p={6}
                  textAlign="center"
                  _hover={{ borderColor: 'blue.400' }}
                  cursor="pointer"
                  position="relative"
                >
                  <Input
                    type="file"
                    multiple
                    accept="image/*"
                    onChange={handlePhotoUpload}
                    position="absolute"
                    top={0}
                    left={0}
                    w="100%"
                    h="100%"
                    opacity={0}
                    cursor="pointer"
                  />
                  <VStack spacing={2}>
                    <FiUpload size={24} color="gray.400" />
                    <Text color="gray.500">
                      Click to upload room photos or drag and drop
                    </Text>
                    <Text fontSize="sm" color="gray.400">
                      PNG, JPG up to 10MB each
                    </Text>
                  </VStack>
                </Box>

                {photos.length > 0 && (
                  <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4}>
                    {photos.map((photo, index) => (
                      <Box key={index} position="relative">
                        <Image
                          src={photo.preview}
                          alt={`Room photo ${index + 1}`}
                          w="100%"
                          h="120px"
                          objectFit="cover"
                          borderRadius="md"
                        />
                        <IconButton
                          icon={<FiX />}
                          size="sm"
                          colorScheme="red"
                          position="absolute"
                          top={1}
                          right={1}
                          onClick={() => removePhoto(index)}
                        />
                        <Badge
                          position="absolute"
                          bottom={1}
                          left={1}
                          fontSize="xs"
                          colorScheme="blue"
                        >
                          {photo.name.length > 10 
                            ? photo.name.substring(0, 10) + '...' 
                            : photo.name}
                        </Badge>
                      </Box>
                    ))}
                  </SimpleGrid>
                )}
              </VStack>
            </Box>
          </VStack>
        </ModalBody>

        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={handleClose}>
            Cancel
          </Button>
          <Button 
            colorScheme="blue" 
            onClick={handleSubmit}
            isLoading={loading}
            loadingText="Creating..."
          >
            Create Room
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default RoomCreateModal;
