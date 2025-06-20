import React, { useState, useEffect } from 'react';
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
  const [loading, setLoading] = useState(false);  const [formData, setFormData] = useState({
    name: '',
    description: '',
    capacity: 4,
    classification_id: '',
    rental_type_id: '',
    amenities: [],
    images: []
  });

  const [classifications, setClassifications] = useState([]);
  const [rentalTypes, setRentalTypes] = useState([]);
  const [currentRate, setCurrentRate] = useState(null);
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
  // Predefined rate mappings based on classification and rental type
  const rateMappings = {
    '1-2': { rate_id: 1, rate: 350000 }, // perempuan + bulanan
    '1-1': { rate_id: 2, rate: 100000 }, // perempuan + harian
    '2-2': { rate_id: 3, rate: 300000 }, // laki_laki + bulanan
    '2-1': { rate_id: 4, rate: 100000 }, // laki_laki + harian
    '3-2': { rate_id: 5, rate: 500000 }, // luar + bulanan
    '3-1': { rate_id: 6, rate: 150000 }, // luar + harian
    '4-1': { rate_id: 7, rate: 500000 }, // ruang_rapat + harian (no monthly rate)
  };

  useEffect(() => {
    if (isOpen) {
      fetchInitialData();
      resetForm();
    }
  }, [isOpen]);

  useEffect(() => {
    if (formData.classification_id && formData.rental_type_id) {
      updateRate();
    }
  }, [formData.classification_id, formData.rental_type_id]);
  const resetForm = () => {
    setFormData({
      name: '',
      description: '',
      capacity: 4,
      classification_id: '',
      rental_type_id: '',
      amenities: [],
      images: []
    });
    setActiveStep(0);
    setCurrentRate(null);
  };const fetchInitialData = async () => {
    try {
      // Use predefined classifications and rental types based on your rate structure
      const predefinedClassifications = [
        { id: 1, name: 'perempuan', display_name: 'Kamar Mahasiswi' },
        { id: 2, name: 'laki_laki', display_name: 'Kamar Mahasiswa' },
        { id: 3, name: 'luar', display_name: 'Kamar untuk Pihak Luar atau non mahasiswa' },
        { id: 4, name: 'ruang_rapat', display_name: 'Ruang Rapat' }
      ];
      
      const predefinedRentalTypes = [
        { id: 1, name: 'harian', display_name: 'Per Hari' },
        { id: 2, name: 'bulanan', display_name: 'Per Bulan' }
      ];
      
      setClassifications(predefinedClassifications);
      setRentalTypes(predefinedRentalTypes);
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

  const updateRate = () => {
    const key = `${formData.classification_id}-${formData.rental_type_id}`;
    const rateData = rateMappings[key];
    
    if (rateData) {
      setCurrentRate(rateData);
      setFormData(prev => ({
        ...prev,
        rate_id: rateData.rate_id,
        rate: rateData.rate
      }));
    }
  };

  const handleSubmit = async () => {
    if (!formData.name || !formData.classification_id || !formData.rental_type_id) {
      toast({
        title: 'Error',
        description: 'Please fill in all required fields',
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
        return formData.name && formData.classification_id && formData.rental_type_id;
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
            </FormControl>            <FormControl isRequired>
              <FormLabel>Room Classification</FormLabel>
              <Select
                placeholder="Select classification"
                value={formData.classification_id}
                onChange={(e) => updateFormData('classification_id', e.target.value)}
              >
                {classifications.map((classification) => (
                  <option key={classification.id} value={classification.id}>
                    {classification.display_name}
                  </option>
                ))}
              </Select>
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Rental Type</FormLabel>
              <Select
                placeholder="Select rental type"
                value={formData.rental_type_id}
                onChange={(e) => updateFormData('rental_type_id', e.target.value)}
                isDisabled={!formData.classification_id}
              >
                {rentalTypes
                  .filter(rentalType => {
                    // Filter out monthly for meeting rooms (classification_id = 4)
                    if (formData.classification_id === '4' && rentalType.id === 2) {
                      return false;
                    }
                    return true;
                  })
                  .map((rentalType) => (
                    <option key={rentalType.id} value={rentalType.id}>
                      {rentalType.display_name}
                    </option>
                  ))
                }
              </Select>
              {formData.classification_id === '4' && (
                <Text fontSize="sm" color="gray.500" mt={1}>
                  Meeting rooms are only available for daily rental
                </Text>
              )}
            </FormControl>            <FormControl isRequired>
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

            {currentRate && (
              <Card bg="blue.50" w="full">
                <CardBody>
                  <VStack align="start" spacing={2}>
                    <Text fontWeight="semibold" color="blue.700">
                      Pricing Information
                    </Text>
                    <HStack>
                      <Text fontSize="sm">Rate:</Text>
                      <Badge colorScheme="blue">
                        Rp {currentRate.rate.toLocaleString('id-ID')}
                      </Badge>
                    </HStack>
                  </VStack>
                </CardBody>
              </Card>
            )}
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
                <HStack><Text fontWeight="medium">Capacity:</Text><Text>{formData.capacity} person(s)</Text></HStack>
                {formData.description && (
                  <Box>
                    <Text fontWeight="medium">Description:</Text>
                    <Text fontSize="sm" color="gray.600">{formData.description}</Text>
                  </Box>
                )}
                {currentRate && (
                  <HStack><Text fontWeight="medium">Rate:</Text><Badge colorScheme="blue">Rp {currentRate.rate.toLocaleString('id-ID')}</Badge></HStack>
                )}
              </VStack>
            </Box>            <Box>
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
