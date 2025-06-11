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
  Text,
  useToast,
  Alert,
  AlertIcon,
  Divider,
  Box,
  SimpleGrid,
  IconButton,
  Image,
  Badge
} from '@chakra-ui/react';
import {
  FiUpload,
  FiX,
  FiTool,
  FiZap,
  FiDroplet,
  FiWifi,
  FiThermometer,
  FiHome,
  FiAlertCircle
} from 'react-icons/fi';
import issueService from '../../services/issueService';

const IssueCreateModal = ({ isOpen, onClose, onIssueCreated }) => {
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    category: '',
    priority: 'medium',
    room_number: '',
    reporter_id: '', // This would normally come from the current user context
    due_date: ''
  });
  
  const [attachments, setAttachments] = useState([]);
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});
  const toast = useToast();

  const categories = [
    { value: 'maintenance', label: 'General Maintenance', icon: FiTool },
    { value: 'electrical', label: 'Electrical Issues', icon: FiZap },
    { value: 'plumbing', label: 'Plumbing Issues', icon: FiDroplet },
    { value: 'internet', label: 'Internet/WiFi', icon: FiWifi },
    { value: 'hvac', label: 'Heating/Cooling', icon: FiThermometer },
    { value: 'room', label: 'Room Issues', icon: FiHome }
  ];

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

  const handleFileUpload = (event) => {
    const files = Array.from(event.target.files);
    const newAttachments = files.map(file => ({
      file,
      preview: file.type.startsWith('image/') ? URL.createObjectURL(file) : null,
      name: file.name,
      size: file.size
    }));
    setAttachments(prev => [...prev, ...newAttachments]);
  };

  const removeAttachment = (index) => {
    setAttachments(prev => {
      const updated = [...prev];
      if (updated[index].preview) {
        URL.revokeObjectURL(updated[index].preview);
      }
      updated.splice(index, 1);
      return updated;
    });
  };

  const validateForm = () => {
    const newErrors = {};

    if (!formData.title.trim()) {
      newErrors.title = 'Title is required';
    }

    if (!formData.description.trim()) {
      newErrors.description = 'Description is required';
    }

    if (!formData.category) {
      newErrors.category = 'Category is required';
    }

    if (!formData.priority) {
      newErrors.priority = 'Priority is required';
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
        if (formData[key]) {
          submitData.append(key, formData[key]);
        }
      });

      // Append attachments
      attachments.forEach((attachment, index) => {
        submitData.append(`attachments`, attachment.file);
      });

      await issueService.createIssue(submitData);
      
      toast({
        title: 'Success',
        description: 'Issue created successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });

      onIssueCreated();
      handleClose();
    } catch (error) {
      toast({
        title: 'Error',
        description: error.response?.data?.message || 'Failed to create issue',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    // Clean up file previews
    attachments.forEach(attachment => {
      if (attachment.preview) {
        URL.revokeObjectURL(attachment.preview);
      }
    });
    
    // Reset form
    setFormData({
      title: '',
      description: '',
      category: '',
      priority: 'medium',
      room_number: '',
      reporter_id: '',
      due_date: ''
    });
    setAttachments([]);
    setErrors({});
    onClose();
  };

  const getCategoryIcon = (category) => {
    const categoryData = categories.find(cat => cat.value === category);
    return categoryData ? categoryData.icon : FiAlertCircle;
  };

  return (
    <Modal isOpen={isOpen} onClose={handleClose} size="4xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <FiAlertCircle />
            <Text>Create New Issue</Text>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          <VStack spacing={6} align="stretch">
            {/* Basic Information */}
            <Box>
              <Text fontSize="lg" fontWeight="bold" mb={4}>Issue Details</Text>
              <VStack spacing={4} align="stretch">
                <FormControl isInvalid={errors.title}>
                  <FormLabel>Issue Title</FormLabel>
                  <Input
                    placeholder="Brief description of the issue"
                    value={formData.title}
                    onChange={(e) => handleInputChange('title', e.target.value)}
                  />
                  {errors.title && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.title}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.description}>
                  <FormLabel>Detailed Description</FormLabel>
                  <Textarea
                    placeholder="Provide detailed information about the issue..."
                    value={formData.description}
                    onChange={(e) => handleInputChange('description', e.target.value)}
                    rows={4}
                  />
                  {errors.description && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.description}
                    </Text>
                  )}
                </FormControl>

                <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                  <FormControl isInvalid={errors.category}>
                    <FormLabel>Category</FormLabel>
                    <Select
                      placeholder="Select issue category"
                      value={formData.category}
                      onChange={(e) => handleInputChange('category', e.target.value)}
                    >
                      {categories.map((category) => (
                        <option key={category.value} value={category.value}>
                          {category.label}
                        </option>
                      ))}
                    </Select>
                    {errors.category && (
                      <Text color="red.500" fontSize="sm" mt={1}>
                        {errors.category}
                      </Text>
                    )}
                  </FormControl>

                  <FormControl isInvalid={errors.priority}>
                    <FormLabel>Priority</FormLabel>
                    <Select
                      value={formData.priority}
                      onChange={(e) => handleInputChange('priority', e.target.value)}
                    >
                      <option value="low">Low</option>
                      <option value="medium">Medium</option>
                      <option value="high">High</option>
                      <option value="urgent">Urgent</option>
                    </Select>
                    {errors.priority && (
                      <Text color="red.500" fontSize="sm" mt={1}>
                        {errors.priority}
                      </Text>
                    )}
                  </FormControl>
                </SimpleGrid>

                <SimpleGrid columns={{ base: 1, md: 2 }} spacing={4}>
                  <FormControl>
                    <FormLabel>Room Number (if applicable)</FormLabel>
                    <Input
                      placeholder="e.g., A101, B205, or leave blank for common areas"
                      value={formData.room_number}
                      onChange={(e) => handleInputChange('room_number', e.target.value)}
                    />
                  </FormControl>

                  <FormControl>
                    <FormLabel>Due Date (optional)</FormLabel>
                    <Input
                      type="date"
                      value={formData.due_date}
                      onChange={(e) => handleInputChange('due_date', e.target.value)}
                    />
                  </FormControl>
                </SimpleGrid>
              </VStack>
            </Box>

            <Divider />

            {/* Category Preview */}
            {formData.category && (
              <Box>
                <Text fontSize="lg" fontWeight="bold" mb={2}>Selected Category</Text>
                <Box p={4} border="1px solid" borderColor="gray.200" borderRadius="md">
                  <HStack>
                    {React.createElement(getCategoryIcon(formData.category), { size: 24 })}
                    <VStack align="start" spacing={0}>
                      <Text fontWeight="medium">
                        {categories.find(cat => cat.value === formData.category)?.label}
                      </Text>
                      <Text fontSize="sm" color="gray.600">
                        Priority: {formData.priority.toUpperCase()}
                      </Text>
                    </VStack>
                  </HStack>
                </Box>
              </Box>
            )}

            <Divider />

            {/* File Attachments */}
            <Box>
              <Text fontSize="lg" fontWeight="bold" mb={4}>Attachments (Optional)</Text>
              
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
                    accept="image/*,.pdf,.doc,.docx"
                    onChange={handleFileUpload}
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
                      Click to upload photos or documents
                    </Text>
                    <Text fontSize="sm" color="gray.400">
                      Images, PDF, Word documents up to 10MB each
                    </Text>
                  </VStack>
                </Box>

                {attachments.length > 0 && (
                  <SimpleGrid columns={{ base: 2, md: 4 }} spacing={4}>
                    {attachments.map((attachment, index) => (
                      <Box key={index} position="relative">
                        {attachment.preview ? (
                          <Image
                            src={attachment.preview}
                            alt={`Attachment ${index + 1}`}
                            w="100%"
                            h="120px"
                            objectFit="cover"
                            borderRadius="md"
                          />
                        ) : (
                          <Box
                            w="100%"
                            h="120px"
                            bg="gray.100"
                            borderRadius="md"
                            display="flex"
                            alignItems="center"
                            justifyContent="center"
                          >
                            <VStack spacing={1}>
                              <FiUpload size={24} color="gray.400" />
                              <Text fontSize="xs" color="gray.500" textAlign="center">
                                {attachment.name}
                              </Text>
                            </VStack>
                          </Box>
                        )}
                        <IconButton
                          icon={<FiX />}
                          size="sm"
                          colorScheme="red"
                          position="absolute"
                          top={1}
                          right={1}
                          onClick={() => removeAttachment(index)}
                        />
                        <Badge
                          position="absolute"
                          bottom={1}
                          left={1}
                          fontSize="xs"
                          colorScheme="blue"
                        >
                          {(attachment.size / 1024 / 1024).toFixed(1)} MB
                        </Badge>
                      </Box>
                    ))}
                  </SimpleGrid>
                )}
              </VStack>
            </Box>

            {/* Summary */}
            {(formData.title || formData.category) && (
              <>
                <Divider />
                <Box>
                  <Text fontSize="lg" fontWeight="bold" mb={2}>Issue Summary</Text>
                  <Box p={4} bg="blue.50" borderRadius="md">
                    <VStack align="start" spacing={2}>
                      {formData.title && (
                        <Text fontWeight="medium">{formData.title}</Text>
                      )}
                      <HStack spacing={4}>
                        {formData.category && (
                          <Badge colorScheme="blue">
                            {categories.find(cat => cat.value === formData.category)?.label}
                          </Badge>
                        )}
                        <Badge colorScheme={formData.priority === 'urgent' || formData.priority === 'high' ? 'red' : 'orange'}>
                          {formData.priority.toUpperCase()} Priority
                        </Badge>
                        {formData.room_number && (
                          <Badge colorScheme="green">
                            Room {formData.room_number}
                          </Badge>
                        )}
                      </HStack>
                      {attachments.length > 0 && (
                        <Text fontSize="sm" color="gray.600">
                          {attachments.length} attachment(s) included
                        </Text>
                      )}
                    </VStack>
                  </Box>
                </Box>
              </>
            )}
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
            Create Issue
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default IssueCreateModal;
