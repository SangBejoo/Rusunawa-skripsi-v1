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

const IssueCreateModal = ({ isOpen, onClose, onIssueCreated, currentUser }) => {
  const [formData, setFormData] = useState({
    tenantId: '',
    reportedByUserId: currentUser?.userId || '',
    description: '',
  });
  const [file, setFile] = useState(null);
  const [filePreview, setFilePreview] = useState(null);
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});
  const toast = useToast();

  const handleInputChange = (field, value) => {
    setFormData(prev => ({ ...prev, [field]: value }));
    if (errors[field]) setErrors(prev => ({ ...prev, [field]: null }));
  };

  const handleFileUpload = (event) => {
    const uploadedFile = event.target.files[0];
    setFile(uploadedFile);
    if (uploadedFile && uploadedFile.type.startsWith('image/')) {
      setFilePreview(URL.createObjectURL(uploadedFile));
    } else {
      setFilePreview(null);
    }
  };

  const validateForm = () => {
    const newErrors = {};
    if (!formData.tenantId) newErrors.tenantId = 'Tenant is required';
    if (!formData.reportedByUserId) newErrors.reportedByUserId = 'Reporter is required';
    if (!formData.description.trim()) newErrors.description = 'Description is required';
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async () => {
    if (!validateForm()) return;
    setLoading(true);
    try {
      let fileName = '', fileType = '', content = '';
      if (file) {
        fileName = file.name;
        fileType = file.type;
        content = await new Promise((resolve, reject) => {
          const reader = new FileReader();
          reader.onload = () => resolve(reader.result.split(',')[1]);
          reader.onerror = reject;
          reader.readAsDataURL(file);
        });
      }
      const payload = {
        tenantId: Number(formData.tenantId),
        reportedByUserId: Number(formData.reportedByUserId),
        description: formData.description,
        fileName,
        fileType,
        content
      };
      await issueService.createIssue(payload);
      toast({ title: 'Success', description: 'Issue created successfully', status: 'success', duration: 3000, isClosable: true });
      onIssueCreated && onIssueCreated();
      handleClose();
    } catch (error) {
      toast({ title: 'Error', description: error.message || 'Failed to create issue', status: 'error', duration: 3000, isClosable: true });
    } finally {
      setLoading(false);
    }
  };

  const handleClose = () => {
    if (filePreview) URL.revokeObjectURL(filePreview);
    setFormData({ tenantId: '', reportedByUserId: currentUser?.userId || '', description: '' });
    setFile(null);
    setFilePreview(null);
    setErrors({});
    onClose();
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
                <FormControl isInvalid={errors.tenantId}>
                  <FormLabel>Tenant ID</FormLabel>
                  <Input
                    placeholder="Enter tenant ID"
                    value={formData.tenantId}
                    onChange={(e) => handleInputChange('tenantId', e.target.value)}
                  />
                  {errors.tenantId && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.tenantId}
                    </Text>
                  )}
                </FormControl>

                <FormControl isInvalid={errors.reportedByUserId}>
                  <FormLabel>Reporter User ID</FormLabel>
                  <Input
                    placeholder="Enter your user ID"
                    value={formData.reportedByUserId}
                    onChange={(e) => handleInputChange('reportedByUserId', e.target.value)}
                    isReadOnly
                  />
                  {errors.reportedByUserId && (
                    <Text color="red.500" fontSize="sm" mt={1}>
                      {errors.reportedByUserId}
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
              </VStack>
            </Box>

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

                {filePreview && (
                  <Box position="relative">
                    <Image
                      src={filePreview}
                      alt="Uploaded file preview"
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
                      onClick={() => {
                        setFile(null);
                        setFilePreview(null);
                      }}
                    />
                    <Badge
                      position="absolute"
                      bottom={1}
                      left={1}
                      fontSize="xs"
                      colorScheme="blue"
                    >
                      {(file.size / 1024 / 1024).toFixed(1)} MB
                    </Badge>
                  </Box>
                )}
              </VStack>
            </Box>

            {/* Summary */}
            {(formData.description || file) && (
              <>
                <Divider />
                <Box>
                  <Text fontSize="lg" fontWeight="bold" mb={2}>Issue Summary</Text>
                  <Box p={4} bg="blue.50" borderRadius="md">
                    <VStack align="start" spacing={2}>
                      {formData.description && (
                        <Text fontWeight="medium">{formData.description}</Text>
                      )}
                      {file && (
                        <Text fontSize="sm" color="gray.600">
                          Attachment: {file.name}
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
