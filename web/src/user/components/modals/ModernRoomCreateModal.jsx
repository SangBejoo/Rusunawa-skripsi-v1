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

const CLASSIFICATION_LABELS_ID = {
  1: { name: 'perempuan', display_name: 'Kamar Perempuan', description: 'Kamar untuk penyewa perempuan' },
  2: { name: 'laki_laki', display_name: 'Kamar Laki-laki', description: 'Kamar untuk penyewa laki-laki' },
  3: { name: 'VIP', display_name: 'Kamar VIP', description: 'Kamar premium untuk semua gender' },
  4: { name: 'ruang_rapat', display_name: 'Ruang Rapat', description: 'Ruang konferensi/rapat' }
};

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
    { title: 'Info Dasar', description: 'Detail kamar', icon: FiHome },
    { title: 'Fasilitas', description: 'Fitur kamar', icon: FiUsers },
    { title: 'Gambar', description: 'Galeri foto', icon: FiCamera },
    { title: 'Tinjauan', description: 'Periksa final', icon: FiCheck }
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
        CLASSIFICATION_LABELS_ID[1],
        CLASSIFICATION_LABELS_ID[2],
        CLASSIFICATION_LABELS_ID[3],
        CLASSIFICATION_LABELS_ID[4]
      ].map((item, index) => ({ id: index + 1, ...item }));
      
      setClassifications(predefinedClassifications);
    } catch (error) {
      console.error('Error setting predefined data:', error);
      toast({
        title: 'Kesalahan',
        description: 'Gagal memuat data formulir',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleSubmit = async () => {
    if (!formData.name || !formData.classification_id) {
      toast({
        title: 'Kesalahan Validasi',
        description: 'Harap isi semua kolom yang diperlukan (Nama dan Tipe Kamar)',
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
        title: 'Berhasil',
        description: 'Kamar berhasil dibuat',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onRoomCreated(response.room);
      onClose();
    } catch (error) {
      toast({
        title: 'Kesalahan',
        description: error.message || 'Gagal membuat kamar',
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
              <FormLabel>Nama Kamar</FormLabel>
              <Input
                placeholder="contoh: Kamar A-101"
                value={formData.name}
                onChange={(e) => updateFormData('name', e.target.value)}
              />
            </FormControl>

            <FormControl>
              <FormLabel>Deskripsi</FormLabel>
              <Textarea
                placeholder="Deskripsi singkat tentang kamar"
                value={formData.description}
                onChange={(e) => updateFormData('description', e.target.value)}
                rows={3}
              />
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Tipe Kamar</FormLabel>
              <Select
                placeholder="Pilih tipe kamar"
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
                Pilih tipe kamar. Tarif akan dihitung secara dinamis saat waktu booking.
              </Text>
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Kapasitas</FormLabel>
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
                Maksimal 4 orang per kamar
              </Text>
            </FormControl>

            <Alert status="info">
              <AlertIcon />
              <Text fontSize="sm">
                Tarif kamar dihitung secara dinamis berdasarkan tipe penyewa dan klasifikasi kamar saat waktu booking.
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
            <Heading size="md">Tinjau Detail Kamar</Heading>
            
            <Box>
              <Text fontWeight="semibold" mb={2}>Informasi Dasar</Text>
              <VStack align="start" spacing={1} bg="gray.50" p={3} rounded="md">
                <HStack><Text fontWeight="medium">Nama:</Text><Text>{formData.name}</Text></HStack>
                <HStack><Text fontWeight="medium">Tipe:</Text><Text>{classifications.find(c => c.id === parseInt(formData.classification_id))?.display_name}</Text></HStack>
                <HStack><Text fontWeight="medium">Kapasitas:</Text><Text>{formData.capacity} orang</Text></HStack>
                {formData.description && (
                  <Box>
                    <Text fontWeight="medium">Deskripsi:</Text>
                    <Text fontSize="sm" color="gray.600">{formData.description}</Text>
                  </Box>
                )}
                <Box mt={2}>
                  <Alert status="info" size="sm">
                    <AlertIcon />
                    <Text fontSize="sm">
                      Tarif akan dihitung secara dinamis berdasarkan tipe penyewa saat waktu booking.
                    </Text>
                  </Alert>
                </Box>
              </VStack>
            </Box>

            <Box>
              <Text fontWeight="semibold" mb={2}>Fasilitas ({formData.amenities.length})</Text>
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
                <Text fontSize="sm" color="gray.500">Tidak ada fasilitas ditambahkan</Text>
              )}
            </Box>

            <Box>
              <Text fontWeight="semibold" mb={2}>Gambar ({formData.images.length})</Text>
              {formData.images.length > 0 ? (
                <Text fontSize="sm" color="green.600">
                  {formData.images.length} gambar siap untuk diunggah
                </Text>
              ) : (
                <Text fontSize="sm" color="gray.500">Tidak ada gambar ditambahkan</Text>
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
            <Text>Buat Kamar Baru</Text>
            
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
              Sebelumnya
            </Button>

            <HStack spacing={3}>
              <Button variant="outline" onClick={onClose}>
                Batal
              </Button>
              
              {activeStep === steps.length - 1 ? (
                <Button
                  colorScheme="blue"
                  onClick={handleSubmit}
                  isLoading={loading}
                  loadingText="Membuat..."
                >
                  Buat Kamar
                </Button>
              ) : (
                <Button
                  rightIcon={<FiChevronRight />}
                  colorScheme="blue"
                  onClick={nextStep}
                  isDisabled={!canProceedToNextStep()}
                >
                  Selanjutnya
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
