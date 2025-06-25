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
  const [loading, setLoading] = useState(false);  
  // Add type_id for room type selection
  const [formData, setFormData] = useState({
    type_id: '', // 1: mahasiswa, 2: non_mahasiswa, 3: ruang_rapat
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
  // For Non Mahasiswa (type_id: 2), both gender options (classification_id 1 & 2) should use Non Mahasiswa price
  const rateMappings = {
    '1-2': { rate_id: 1, rate: 350000 }, // Mahasiswi (perempuan) + bulanan
    '1-1': { rate_id: 2, rate: 100000 }, // Mahasiswi (perempuan) + harian
    '2-2': { rate_id: 3, rate: 300000 }, // Mahasiswa (laki_laki) + bulanan
    '2-1': { rate_id: 4, rate: 100000 }, // Mahasiswa (laki_laki) + harian
    // Non Mahasiswa (type_id: 2) - both genders, always 500k/150k
    '2-2-2': { rate_id: 5, rate: 500000 }, // Non Mahasiswa (laki_laki) + bulanan
    '2-2-1': { rate_id: 6, rate: 150000 }, // Non Mahasiswa (laki_laki) + harian
    '2-1-2': { rate_id: 7, rate: 500000 }, // Non Mahasiswa (perempuan) + bulanan
    '2-1-1': { rate_id: 8, rate: 150000 }, // Non Mahasiswa (perempuan) + harian
    '3-2': { rate_id: 9, rate: 500000 }, // Pihak Luar + bulanan
    '3-1': { rate_id: 10, rate: 150000 }, // Pihak Luar + harian
    '4-1': { rate_id: 11, rate: 500000 }, // Ruang Rapat + harian
  };

  // Helper to get the correct rate key
  const getRateKey = () => {
    // If Non Mahasiswa (type_id: 2), always use classification_id 3 for rate mapping
    if (formData.type_id === '2') {
      return `3-${formData.rental_type_id}`;
    }
    return `${formData.classification_id}-${formData.rental_type_id}`;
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
      type_id: '', // 1: mahasiswa, 2: non_mahasiswa, 3: ruang_rapat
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
    const key = getRateKey();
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
    if (!formData.name || !formData.rental_type_id || (formData.type_id !== '3' && !formData.classification_id && formData.type_id !== '2')) {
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
      let submitData = { ...formData };
      if (formData.type_id === '2') {
        submitData.classification_id = '3'; // always VIP for backend
      }
      const response = await roomService.createRoom(submitData);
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

  // Room type options
  const typeOptions = [
    { typeId: 1, name: 'Mahasiswa' },
    { typeId: 2, name: 'Non Mahasiswa' },
    { typeId: 3, name: 'Ruang Rapat' }
  ];

  // Filter classification options based on type
  const getAvailableClassifications = () => {
    if (formData.type_id === '1' || formData.type_id === '2') {
      // Only show perempuan (1) and laki_laki (2)
      return classifications.filter(c => [1,2].includes(c.id));
    }
    return [];
  };

  // When type changes, reset classification/rental type and set type_id logic
  const handleTypeChange = (value) => {
    setFormData(prev => ({
      ...prev,
      type_id: value,
      // For Non Mahasiswa, set classification_id to 3 (VIP) for backend, but keep gender for UI
      classification_id: value === '3' ? '4' : value === '2' ? '1' : '', // default to perempuan for UI
      rental_type_id: '',
      nonMahasiswaGender: '', // for UI only
    }));
  };

  // When classification changes, set type_id automatically for Mahasiswa/Non Mahasiswa
  const handleClassificationChange = (value) => {
    let type_id = formData.type_id;
    // For Non Mahasiswa, store gender in a separate field for UI, but keep classification_id as 3 for backend
    if (type_id === '2') {
      setFormData(prev => ({
        ...prev,
        nonMahasiswaGender: value, // UI only
        classification_id: '3', // always VIP for backend
        type_id,
      }));
    } else {
      setFormData(prev => ({
        ...prev,
        classification_id: value,
        type_id,
      }));
    }
  };

  // In renderBasicInfo, for Non Mahasiswa, show gender dropdown but always set classification_id to 3 for backend
  const renderBasicInfo = () => (
    <VStack spacing={6}>
      <Card w="full">
        <CardBody>
          <VStack spacing={4}>
            {/* Room Type Selection */}
            <FormControl isRequired>
              <FormLabel>Tipe Kamar</FormLabel>
              <Select
                value={formData.type_id}
                onChange={e => handleTypeChange(e.target.value)}
                placeholder="Pilih tipe kamar"
              >
                {typeOptions.map(type => (
                  <option key={type.typeId} value={type.typeId}>{type.name}</option>
                ))}
              </Select>
            </FormControl>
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
            {/* Classification only for Mahasiswa/Non Mahasiswa */}
            {formData.type_id !== '3' && (
              <FormControl isRequired>
                <FormLabel>{formData.type_id === '2' ? 'Gender (for data only, not pricing)' : 'Gender'}</FormLabel>
                <Select
                  placeholder="Pilih gender"
                  value={formData.type_id === '2' ? formData.nonMahasiswaGender : formData.classification_id}
                  onChange={e => handleClassificationChange(e.target.value)}
                >
                  <option value="1">Perempuan (P)</option>
                  <option value="2">Laki-laki (L)</option>
                </Select>
              </FormControl>
            )}
            {/* For Ruang Rapat, set classification_id to 4 automatically and hide classification select */}
            {formData.type_id === '3' && (
              <input type="hidden" value="4" />
            )}
            <FormControl isRequired>
              <FormLabel>Rental Type</FormLabel>
              <Select
                placeholder="Select rental type"
                value={formData.rental_type_id}
                onChange={(e) => updateFormData('rental_type_id', e.target.value)}
                isDisabled={formData.type_id === '' || (formData.type_id !== '3' && !formData.classification_id)}
              >
                {/* Only daily for ruang rapat */}
                {rentalTypes.filter(rt => formData.type_id !== '3' || rt.id === 1).map((rentalType) => (
                  <option key={rentalType.id} value={rentalType.id} disabled={formData.type_id === '3' && rentalType.id === 2}>
                    {rentalType.display_name}
                  </option>
                ))}
              </Select>
              {formData.type_id === '3' && (
                <Text fontSize="sm" color="gray.500" mt={1}>
                  Meeting rooms are only available for daily rental
                </Text>
              )}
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
