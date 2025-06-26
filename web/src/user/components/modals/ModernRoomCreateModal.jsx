import React, { useState, useEffect } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalCloseButton,
  ModalBody,
  Button,
  VStack,
  HStack,
  Text,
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
  Box,
  useToast,
  Spinner,
  Step,
  StepDescription,
  StepIcon,
  StepIndicator,
  StepNumber,
  StepSeparator,
  StepStatus,
  StepTitle,
  Stepper,
  useSteps,
  Card,
  CardBody,
  Heading,
  Divider,
  Badge,
  Flex,
  Alert,
  AlertIcon
} from '@chakra-ui/react';
import {
  FiHome,
  FiUsers,
  FiCamera,
  FiCheck,
  FiChevronLeft,
  FiChevronRight
} from 'react-icons/fi';
import roomService from '../../services/roomService';
import ImageUploadPreview from '../common/ImageUploadPreview';
import AmenityManager from '../common/AmenityManager';

const ModernRoomCreateModal = ({ isOpen, onClose, onRoomCreated }) => {
  const [loading, setLoading] = useState(false);  
  
  const [formData, setFormData] = useState({
    name: '',
    description: '',
    capacity: 4,
    classification_id: '', // Gender-based: 1=perempuan, 2=laki_laki, 3=VIP, 4=ruang_rapat
    amenities: [],
    images: []
  });

  const [classifications, setClassifications] = useState([]);
  const toast = useToast();

  const steps = [
    { title: 'Basic Info', description: 'Room details', icon: FiHome },
    { title: 'Amenities', description: 'Room features', icon: FiUsers },
    { title: 'Images', description: 'Photo gallery', icon: FiCamera },
    { title: 'Review', description: 'Final check', icon: FiCheck }
  ];

  const { activeStep, setActiveStep } = useSteps({
    index: 0,
    count: steps.length,
  });

  useEffect(() => {
    if (isOpen) {
      fetchInitialData();
      resetForm();
    }
  }, [isOpen]);

  const resetForm = () => {
    setFormData({
      name: '',
      description: '',
      capacity: 4,
      classification_id: '',
      amenities: [],
      images: []
    });
    setActiveStep(0);
  };

  const fetchInitialData = async () => {
    try {
      // Dynamic rate system - only gender-based room classifications
      const predefinedClassifications = [
        { id: 1, name: 'perempuan', display_name: 'Female Room', description: 'Room for female tenants' },
        { id: 2, name: 'laki_laki', display_name: 'Male Room', description: 'Room for male tenants' },
        { id: 3, name: 'VIP', display_name: 'VIP Room', description: 'Premium room for any gender' },
        { id: 4, name: 'ruang_rapat', display_name: 'Meeting Room', description: 'Conference/meeting room' }
      ];
      
      setClassifications(predefinedClassifications);
    } catch (error) {
      console.error('Error setting predefined data:', error);
      toast({
        title: 'Error',
        description: 'Failed to load form data',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleSubmit = async () => {
    if (!formData.name || !formData.classification_id) {
      toast({
        title: 'Validation Error',
        description: 'Please fill in all required fields (Name and Room Type)',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    setLoading(true);
    try {
      const response = await roomService.createRoom(formData);
      toast({
        title: 'Success',
        description: 'Room created successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onRoomCreated(response.room);
      onClose();
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to create room',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const nextStep = () => {
    if (activeStep < steps.length - 1) {
      setActiveStep(activeStep + 1);
    }
  };

  const prevStep = () => {
    if (activeStep > 0) {
      setActiveStep(activeStep - 1);
    }
  };

  const canProceedToNextStep = () => {
    switch (activeStep) {
      case 0: // Basic Info
        return formData.name && formData.classification_id;
      case 1: // Amenities
        return true; // Amenities are optional
      case 2: // Images
        return true; // Images are optional
      default:
        return true;
    }
  };

  const updateFormData = (field, value) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
  };

  const handleAmenitiesChange = (newAmenities) => {
    updateFormData('amenities', newAmenities);
  };

  const handleImagesChange = (newImages) => {
    updateFormData('images', newImages);
  };

  const renderBasicInfo = () => (
    <VStack spacing={6}>
      <Card w="full">
        <CardBody>
          <VStack spacing={4}>
            <FormControl isRequired>
              <FormLabel>Room Name</FormLabel>
              <Input
                placeholder="e.g., Room A-101"
                value={formData.name}
                onChange={(e) => updateFormData('name', e.target.value)}
              />
            </FormControl>

            <FormControl>
              <FormLabel>Description</FormLabel>
              <Textarea
                placeholder="Brief description of the room"
                value={formData.description}
                onChange={(e) => updateFormData('description', e.target.value)}
                rows={3}
              />
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Room Type</FormLabel>
              <Select
                placeholder="Select room type"
                value={formData.classification_id}
                onChange={(e) => updateFormData('classification_id', e.target.value)}
              >
                {classifications.map((classification) => (
                  <option key={classification.id} value={classification.id}>
                    {classification.display_name}
                  </option>
                ))}
              </Select>
              <Text fontSize="sm" color="gray.500" mt={1}>
                Choose the room type. Rates will be calculated dynamically at booking time.
              </Text>
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Capacity</FormLabel>
              <NumberInput
                value={formData.capacity}
                onChange={(value) => updateFormData('capacity', parseInt(value) || 4)}
                min={1}
                max={4}
              >
                <NumberInputField />
                <NumberInputStepper>
                  <NumberIncrementStepper />
                  <NumberDecrementStepper />
                </NumberInputStepper>
              </NumberInput>
              <Text fontSize="sm" color="gray.500" mt={1}>
                Maximum 4 people per room
              </Text>
            </FormControl>

            <Alert status="info">
              <AlertIcon />
              <Text fontSize="sm">
                Room rates are calculated dynamically based on tenant type and room classification at booking time.
              </Text>
            </Alert>
          </VStack>
        </CardBody>
      </Card>
    </VStack>
  );

  const renderAmenities = () => (
    <VStack spacing={6}>
      <AmenityManager
        amenities={formData.amenities}
        onAmenitiesChange={handleAmenitiesChange}
        readOnly={false}
        showStandardOptions={true}
      />
    </VStack>
  );

  const renderImages = () => (
    <VStack spacing={6}>
      <ImageUploadPreview
        images={formData.images}
        onImagesChange={handleImagesChange}
        maxImages={10}
        maxFileSize={5 * 1024 * 1024} // 5MB
        acceptedTypes={['image/jpeg', 'image/png', 'image/webp']}
        showPrimaryToggle={true}
        readOnly={false}
      />
    </VStack>
  );

  const renderReview = () => (
    <VStack spacing={6}>
      <Card w="full">
        <CardBody>
          <VStack align="stretch" spacing={4}>
            <Heading size="md">Review Room Details</Heading>
            
            <Box>
              <Text fontWeight="semibold" mb={2}>Basic Information</Text>
              <VStack align="start" spacing={1} bg="gray.50" p={3} rounded="md">
                <HStack><Text fontWeight="medium">Name:</Text><Text>{formData.name}</Text></HStack>
                <HStack><Text fontWeight="medium">Type:</Text><Text>{classifications.find(c => c.id === parseInt(formData.classification_id))?.display_name}</Text></HStack>
                <HStack><Text fontWeight="medium">Capacity:</Text><Text>{formData.capacity} person(s)</Text></HStack>
                {formData.description && (
                  <Box>
                    <Text fontWeight="medium">Description:</Text>
                    <Text fontSize="sm" color="gray.600">{formData.description}</Text>
                  </Box>
                )}
                <Box mt={2}>
                  <Alert status="info" size="sm">
                    <AlertIcon />
                    <Text fontSize="sm">
                      Rates will be calculated dynamically based on tenant type at booking time.
                    </Text>
                  </Alert>
                </Box>
              </VStack>
            </Box>

            <Box>
              <Text fontWeight="semibold" mb={2}>Amenities ({formData.amenities.length})</Text>
              {formData.amenities.length > 0 ? (
                <Flex wrap="wrap" gap={2}>
                  {formData.amenities.map((amenity, index) => (
                    <Badge 
                      key={index} 
                      colorScheme={amenity.custom_feature_name ? "purple" : "green"}
                      variant={amenity.custom_feature_name ? "solid" : "subtle"}
                    >
                      {amenity.custom_feature_name || amenity.name} (x{amenity.quantity})
                      {amenity.custom_feature_name && " ✨"}
                    </Badge>
                  ))}
                </Flex>
              ) : (
                <Text fontSize="sm" color="gray.500">No amenities added</Text>
              )}
            </Box>

            <Box>
              <Text fontWeight="semibold" mb={2}>Images ({formData.images.length})</Text>
              {formData.images.length > 0 ? (
                <Text fontSize="sm" color="green.600">
                  {formData.images.length} image(s) ready for upload
                </Text>
              ) : (
                <Text fontSize="sm" color="gray.500">No images added</Text>
              )}
            </Box>
          </VStack>
        </CardBody>
      </Card>
    </VStack>
  );

  const renderStepContent = () => {
    switch (activeStep) {
      case 0:
        return renderBasicInfo();
      case 1:
        return renderAmenities();
      case 2:
        return renderImages();
      case 3:
        return renderReview();
      default:
        return null;
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="4xl" closeOnOverlayClick={false}>
      <ModalOverlay />
      <ModalContent maxH="90vh">
        <ModalHeader>
          <VStack align="stretch" spacing={4}>
            <Text>Create New Room</Text>
            
            {/* Step Indicator */}
            <Box>
              <Stepper index={activeStep} size="sm">
                {steps.map((step, index) => (
                  <Step key={index}>
                    <StepIndicator>
                      <StepStatus
                        complete={<StepIcon />}
                        incomplete={<StepNumber />}
                        active={<StepNumber />}
                      />
                    </StepIndicator>

                    <Box flexShrink="0">
                      <StepTitle>{step.title}</StepTitle>
                      <StepDescription>{step.description}</StepDescription>
                    </Box>

                    <StepSeparator />
                  </Step>
                ))}
              </Stepper>
            </Box>
          </VStack>
        </ModalHeader>
        
        <ModalCloseButton />

        <ModalBody overflowY="auto">
          {renderStepContent()}
        </ModalBody>

        <ModalFooter>
          <HStack spacing={3} w="full" justify="space-between">
            <Button
              leftIcon={<FiChevronLeft />}
              onClick={prevStep}
              isDisabled={activeStep === 0}
              variant="outline"
            >
              Previous
            </Button>

            <HStack spacing={3}>
              <Button variant="outline" onClick={onClose}>
                Cancel
              </Button>
              
              {activeStep === steps.length - 1 ? (
                <Button
                  colorScheme="blue"
                  onClick={handleSubmit}
                  isLoading={loading}
                  loadingText="Creating..."
                >
                  Create Room
                </Button>
              ) : (
                <Button
                  rightIcon={<FiChevronRight />}
                  colorScheme="blue"
                  onClick={nextStep}
                  isDisabled={!canProceedToNextStep()}
                >
                  Next
                </Button>
              )}
            </HStack>
          </HStack>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default ModernRoomCreateModal;
