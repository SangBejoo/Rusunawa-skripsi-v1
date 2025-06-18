import React, { useState } from 'react';
import {
  Box,
  VStack,
  HStack,
  Text,
  Button,
  Input,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  IconButton,
  Card,
  CardBody,
  Badge,
  Heading,
  FormControl,
  FormLabel,
  Textarea,
  SimpleGrid,
  useToast,
  Flex,
  Divider,
  Tag,
  TagLabel,
  TagCloseButton
} from '@chakra-ui/react';
import {
  FiPlus,
  FiX,
  FiEdit,
  FiSave,
  FiTrash2,
  FiCheck
} from 'react-icons/fi';

const AmenityManager = ({
  amenities = [],
  onAmenitiesChange,
  readOnly = false,
  showStandardOptions = true,
  standardAmenities = [
    { name: 'Air Conditioning', description: 'Climate control system' },
    { name: 'WiFi', description: 'Wireless internet access' },
    { name: 'Private Bathroom', description: 'Individual bathroom facilities' },
    { name: 'Desk', description: 'Study/work desk' },
    { name: 'Wardrobe', description: 'Clothing storage' },
    { name: 'Window', description: 'Natural lighting' },
    { name: 'Balcony', description: 'Outdoor space' },
    { name: 'Mini Fridge', description: 'Small refrigerator' },
    { name: 'TV', description: 'Television' },
    { name: 'Study Lamp', description: 'Reading light' }
  ]
}) => {
  const [newAmenity, setNewAmenity] = useState({
    name: '',
    description: '',
    quantity: 1
  });
  const [editingAmenity, setEditingAmenity] = useState(null);
  const toast = useToast();

  const addStandardAmenity = (standardAmenity) => {
    if (readOnly) return;
    
    // Check if amenity already exists
    const exists = amenities.some(
      a => a.name.toLowerCase() === standardAmenity.name.toLowerCase()
    );
    
    if (exists) {
      toast({
        title: 'Amenity exists',
        description: `${standardAmenity.name} is already added`,
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    const newAmenityData = {
      id: `amenity_${Date.now()}`,
      name: standardAmenity.name,
      description: standardAmenity.description,
      quantity: 1,
      isCustom: false
    };

    onAmenitiesChange([...amenities, newAmenityData]);
    
    toast({
      title: 'Amenity added',
      description: `${standardAmenity.name} has been added`,
      status: 'success',
      duration: 2000,
      isClosable: true,
    });
  };

  const addCustomAmenity = () => {
    if (readOnly) return;
    
    if (!newAmenity.name.trim()) {
      toast({
        title: 'Invalid input',
        description: 'Amenity name is required',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    // Check if amenity already exists
    const exists = amenities.some(
      a => a.name.toLowerCase() === newAmenity.name.toLowerCase()
    );
    
    if (exists) {
      toast({
        title: 'Amenity exists',
        description: `${newAmenity.name} is already added`,
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    const newAmenityData = {
      id: `amenity_${Date.now()}`,
      name: newAmenity.name.trim(),
      description: newAmenity.description.trim(),
      quantity: newAmenity.quantity,
      isCustom: true
    };

    onAmenitiesChange([...amenities, newAmenityData]);
    setNewAmenity({ name: '', description: '', quantity: 1 });
    
    toast({
      title: 'Custom amenity added',
      description: `${newAmenityData.name} has been added`,
      status: 'success',
      duration: 2000,
      isClosable: true,
    });
  };

  const removeAmenity = (amenityId) => {
    if (readOnly) return;
    
    const updatedAmenities = amenities.filter(a => a.id !== amenityId);
    onAmenitiesChange(updatedAmenities);
    
    if (editingAmenity?.id === amenityId) {
      setEditingAmenity(null);
    }
  };

  const startEditAmenity = (amenity) => {
    if (readOnly) return;
    setEditingAmenity({ ...amenity });
  };

  const saveEditAmenity = () => {
    if (!editingAmenity.name.trim()) {
      toast({
        title: 'Invalid input',
        description: 'Amenity name is required',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    const updatedAmenities = amenities.map(a =>
      a.id === editingAmenity.id ? editingAmenity : a
    );
    
    onAmenitiesChange(updatedAmenities);
    setEditingAmenity(null);
    
    toast({
      title: 'Amenity updated',
      description: `${editingAmenity.name} has been updated`,
      status: 'success',
      duration: 2000,
      isClosable: true,
    });
  };

  const cancelEdit = () => {
    setEditingAmenity(null);
  };

  const updateQuantity = (amenityId, newQuantity) => {
    if (readOnly) return;
    
    const updatedAmenities = amenities.map(a =>
      a.id === amenityId ? { ...a, quantity: newQuantity } : a
    );
    
    onAmenitiesChange(updatedAmenities);
  };

  const getAvailableStandardAmenities = () => {
    return standardAmenities.filter(standard =>
      !amenities.some(existing => 
        existing.name.toLowerCase() === standard.name.toLowerCase()
      )
    );
  };

  return (
    <VStack spacing={6} w="full">
      {/* Current Amenities */}
      {amenities.length > 0 && (
        <Box w="full">
          <Heading size="sm" mb={4}>Current Amenities</Heading>
          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={3}>
            {amenities.map((amenity) => (
              <Card key={amenity.id} variant="outline">
                <CardBody p={4}>
                  {editingAmenity?.id === amenity.id ? (
                    // Edit mode
                    <VStack spacing={3}>
                      <FormControl>
                        <FormLabel fontSize="sm">Name</FormLabel>
                        <Input
                          value={editingAmenity.name}
                          onChange={(e) => setEditingAmenity(prev => ({
                            ...prev,
                            name: e.target.value
                          }))}
                          size="sm"
                        />
                      </FormControl>
                      
                      <FormControl>
                        <FormLabel fontSize="sm">Description</FormLabel>
                        <Textarea
                          value={editingAmenity.description}
                          onChange={(e) => setEditingAmenity(prev => ({
                            ...prev,
                            description: e.target.value
                          }))}
                          size="sm"
                          rows={2}
                        />
                      </FormControl>
                      
                      <FormControl>
                        <FormLabel fontSize="sm">Quantity</FormLabel>
                        <NumberInput
                          value={editingAmenity.quantity}
                          onChange={(value) => setEditingAmenity(prev => ({
                            ...prev,
                            quantity: parseInt(value) || 1
                          }))}
                          min={1}
                          max={20}
                          size="sm"
                        >
                          <NumberInputField />
                          <NumberInputStepper>
                            <NumberIncrementStepper />
                            <NumberDecrementStepper />
                          </NumberInputStepper>
                        </NumberInput>
                      </FormControl>
                      
                      <HStack spacing={2} w="full">
                        <Button
                          size="sm"
                          colorScheme="green"
                          leftIcon={<FiSave />}
                          onClick={saveEditAmenity}
                          flex={1}
                        >
                          Save
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          leftIcon={<FiX />}
                          onClick={cancelEdit}
                          flex={1}
                        >
                          Cancel
                        </Button>
                      </HStack>
                    </VStack>
                  ) : (
                    // Display mode
                    <VStack align="stretch" spacing={3}>
                      <Flex justify="space-between" align="start">
                        <VStack align="start" spacing={1} flex={1}>
                          <HStack>
                            <Text fontWeight="semibold" fontSize="sm">
                              {amenity.name}
                            </Text>
                            <Badge colorScheme="blue" size="sm">
                              x{amenity.quantity}
                            </Badge>
                            {amenity.isCustom && (
                              <Badge colorScheme="green" size="sm">
                                Custom
                              </Badge>
                            )}
                          </HStack>
                          {amenity.description && (
                            <Text fontSize="xs" color="gray.600">
                              {amenity.description}
                            </Text>
                          )}
                        </VStack>
                        
                        {!readOnly && (
                          <HStack spacing={1}>
                            <IconButton
                              icon={<FiEdit />}
                              size="xs"
                              variant="ghost"
                              onClick={() => startEditAmenity(amenity)}
                            />
                            <IconButton
                              icon={<FiTrash2 />}
                              size="xs"
                              variant="ghost"
                              colorScheme="red"
                              onClick={() => removeAmenity(amenity.id)}
                            />
                          </HStack>
                        )}
                      </Flex>
                      
                      {!readOnly && !editingAmenity && (
                        <NumberInput
                          value={amenity.quantity}
                          onChange={(value) => updateQuantity(amenity.id, parseInt(value) || 1)}
                          min={1}
                          max={20}
                          size="sm"
                        >
                          <NumberInputField />
                          <NumberInputStepper>
                            <NumberIncrementStepper />
                            <NumberDecrementStepper />
                          </NumberInputStepper>
                        </NumberInput>
                      )}
                    </VStack>
                  )}
                </CardBody>
              </Card>
            ))}
          </SimpleGrid>
        </Box>
      )}

      {!readOnly && (
        <>
          {/* Standard Amenities */}
          {showStandardOptions && getAvailableStandardAmenities().length > 0 && (
            <Box w="full">
              <Heading size="sm" mb={4}>Add Standard Amenities</Heading>
              <Flex wrap="wrap" gap={2}>
                {getAvailableStandardAmenities().map((amenity, index) => (
                  <Tag
                    key={index}
                    size="md"
                    variant="outline"
                    cursor="pointer"
                    _hover={{ bg: 'blue.50', borderColor: 'blue.300' }}
                    onClick={() => addStandardAmenity(amenity)}
                  >
                    <TagLabel>{amenity.name}</TagLabel>
                    <TagCloseButton as={FiPlus} />
                  </Tag>
                ))}
              </Flex>
            </Box>
          )}

          <Divider />

          {/* Add Custom Amenity */}
          <Box w="full">
            <Heading size="sm" mb={4}>Add Custom Amenity</Heading>
            <Card bg="gray.50">
              <CardBody>
                <VStack spacing={4}>
                  <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4} w="full">
                    <FormControl>
                      <FormLabel fontSize="sm">Name *</FormLabel>
                      <Input
                        placeholder="e.g., Mini Fridge, Study Lamp"
                        value={newAmenity.name}
                        onChange={(e) => setNewAmenity(prev => ({
                          ...prev,
                          name: e.target.value
                        }))}
                        bg="white"
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel fontSize="sm">Quantity</FormLabel>
                      <NumberInput
                        value={newAmenity.quantity}
                        onChange={(value) => setNewAmenity(prev => ({
                          ...prev,
                          quantity: parseInt(value) || 1
                        }))}
                        min={1}
                        max={20}
                      >
                        <NumberInputField bg="white" />
                        <NumberInputStepper>
                          <NumberIncrementStepper />
                          <NumberDecrementStepper />
                        </NumberInputStepper>
                      </NumberInput>
                    </FormControl>
                  </SimpleGrid>
                  
                  <FormControl>
                    <FormLabel fontSize="sm">Description</FormLabel>
                    <Textarea
                      placeholder="Optional description of the amenity"
                      value={newAmenity.description}
                      onChange={(e) => setNewAmenity(prev => ({
                        ...prev,
                        description: e.target.value
                      }))}
                      bg="white"
                      rows={2}
                    />
                  </FormControl>
                  
                  <Button
                    leftIcon={<FiPlus />}
                    colorScheme="blue"
                    onClick={addCustomAmenity}
                    isDisabled={!newAmenity.name.trim()}
                    size="sm"
                    alignSelf="flex-start"
                  >
                    Add Amenity
                  </Button>
                </VStack>
              </CardBody>
            </Card>
          </Box>
        </>
      )}

      {/* Empty state */}
      {amenities.length === 0 && (
        <Card w="full">
          <CardBody textAlign="center" py={8}>
            <Text color="gray.500">
              {readOnly ? 'No amenities configured' : 'No amenities added yet. Start by adding standard amenities or creating custom ones.'}
            </Text>
          </CardBody>
        </Card>
      )}
    </VStack>
  );
};

export default AmenityManager;
